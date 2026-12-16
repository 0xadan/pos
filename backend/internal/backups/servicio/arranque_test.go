// RN-07 RF-75 CP-19 @PC-4 T-PC6-11 §8 b: si el proceso muere entre el commit del Cierre Z y
// RegistrarBackup, el Z queda sin fila en `backup`. Al arrancar, AnotarZSinBackup mira solo el
// ÚLTIMO turno cerrado: si no tiene fila lo deja FALLIDO / fallo_crear (el aviso BACKUP_NO_CREADO
// sale solo). No rehace el backup ni toca los Z históricos.
//
// Contrato asumido (backups/servicio):
//
//	func (s *Servicio) AnotarZSinBackup(ctx context.Context) error
//
// Esta prueba no compila hasta que exista AnotarZSinBackup (rojo esperado: «undefined»).
package servicio_test

import (
	"pos/backend/internal/shared/db"
	"testing"
	"time"
)

// turnoAbierto inserta un turno ABIERTO (sin Z).
func (e *entorno) turnoAbierto(id int64) {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	e.exec(`INSERT INTO caja_turno (id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
		VALUES (?, ?, ?, 'ABIERTO', 2000000, ?, ?)`, id, e.dueno, e.caja, f, f)
}

func (e *entorno) filasBackup() int { return e.contar("SELECT count(*) FROM backup") }

// RN-07 RF-75 CP-19 @PC-4.
func TestAnotarZSinBackup(t *testing.T) {
	casos := []struct {
		nombre string
		armar  func(e *entorno)
		quiero map[int64]string // turno → estado esperado después; los demás no tienen fila
		error  string           // error corto esperado en el turno anotado ("" = ninguno)
	}{
		{"Z sin fila: queda FALLIDO", func(e *entorno) { e.turno(7) },
			map[int64]string{7: "FALLIDO"}, "fallo_crear"},
		{"Z con fila CREADO: no cambia", func(e *entorno) { e.registrar(7) },
			map[int64]string{7: "CREADO"}, ""},
		{"Z con fila SIN_FRASE: no cambia", func(e *entorno) {
			e.turno(7)
			if err := e.svc.RegistrarBackup(conCaja(e.t), 7, "", nil, true); err != nil {
				e.t.Fatal(err)
			}
		}, map[int64]string{7: "SIN_FRASE"}, ""},
		{"sin turnos: nada", func(e *entorno) {}, map[int64]string{}, ""},
		{"turno abierto sin Z: nada", func(e *entorno) { e.turnoAbierto(7) }, map[int64]string{}, ""},
		{"Z sin fila pero restaurado después del cierre: nada", func(e *entorno) {
			e.turno(7)
			e.reloj.Avanzar(time.Minute)
			f := db.Fecha(e.reloj.Ahora())
			e.exec(`INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, fecha_hora, created_at)
				VALUES (?, ?, 'RESTAURAR_BACKUP', 'backup', ?, ?)`, e.dueno, e.caja, f, f)
		}, map[int64]string{}, ""},
		{"Z sin fila y restauración anterior al cierre: se anota", func(e *entorno) {
			f := db.Fecha(e.reloj.Ahora())
			e.exec(`INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, fecha_hora, created_at)
				VALUES (?, ?, 'RESTAURAR_BACKUP', 'backup', ?, ?)`, e.dueno, e.caja, f, f)
			e.reloj.Avanzar(time.Minute)
			e.turno(7)
		}, map[int64]string{7: "FALLIDO"}, "fallo_crear"},
		{"Z viejo sin fila y el último con fila: nada", func(e *entorno) {
			e.turno(5)
			e.reloj.Avanzar(time.Hour)
			e.registrar(6)
		}, map[int64]string{6: "CREADO"}, ""},
		{"Z viejo sin fila y un turno abierto posterior: se anota el Z", func(e *entorno) {
			e.turno(5)
			e.reloj.Avanzar(time.Hour)
			e.turnoAbierto(6)
		}, map[int64]string{5: "FALLIDO"}, "fallo_crear"},
		{"Z viejo sin fila y el último sin fila: solo el último", func(e *entorno) {
			e.turno(5)
			e.reloj.Avanzar(time.Hour)
			e.turno(6)
		}, map[int64]string{6: "FALLIDO"}, "fallo_crear"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			c.armar(e)
			antes := e.contar("SELECT count(*) FROM caja_turno")
			if err := e.svc.AnotarZSinBackup(conCaja(t)); err != nil {
				t.Fatalf("AnotarZSinBackup = %v", err)
			}
			if e.filasBackup() != len(c.quiero) {
				t.Fatalf("filas en backup = %d; quiero %d", e.filasBackup(), len(c.quiero))
			}
			for turno, estado := range c.quiero {
				if got := e.backup(turno); got.estado != estado || (c.error != "" && got.errCorto != c.error) || got.hayArchivo != (estado == "CREADO") {
					t.Fatalf("backup del turno %d = %+v; quiero %s (%s)", turno, got, estado, c.error)
				}
			}
			if e.contar("SELECT count(*) FROM caja_turno") != antes {
				t.Fatal("cambió la tabla de turnos")
			}
			if e.contar("SELECT count(*) FROM backup_subida") != 0 {
				t.Fatal("un backup FALLIDO no se encola para subir")
			}
		})
	}

	t.Run("doble llamada: una sola fila", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.turno(7)
		for range 2 {
			if err := e.svc.AnotarZSinBackup(conCaja(t)); err != nil {
				t.Fatalf("AnotarZSinBackup = %v", err)
			}
		}
		if e.filasBackup() != 1 || e.backup(7).estado != "FALLIDO" {
			t.Fatalf("filas = %d, estado = %s; quiero 1 y FALLIDO", e.filasBackup(), e.backup(7).estado)
		}
	})

	t.Run("el repositorio falla: error y ninguna fila", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.turno(7)
		e.exec(`CREATE TRIGGER falla_backup BEFORE INSERT ON backup BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`)
		if err := e.svc.AnotarZSinBackup(conCaja(t)); err == nil {
			t.Fatal("AnotarZSinBackup devolvió nil con el repositorio roto")
		}
		if e.filasBackup() != 0 {
			t.Fatalf("filas en backup = %d; quiero 0", e.filasBackup())
		}
	})
}
