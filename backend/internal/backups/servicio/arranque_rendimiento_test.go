// RN-07 RF-75 RNF-01 (RENDIMIENTO-PC-6, I4): AnotarZSinBackup corre en el arranque sin plazo. Con
// muchos turnos cerrados sin fila en `backup` (base importada o restaurada) y mucha auditoría
// posterior a sus cierres, la consulta no puede mirar `log_auditoria` una vez por turno: elige
// primero el último turno cerrado y recién ahí busca su backup y una RESTAURAR_BACKUP posterior.
package servicio_test

import (
	"testing"
	"time"
)

func TestAnotarZSinBackup_MuchosTurnosSinFila_I4(t *testing.T) {
	const turnos, auditoria = 1000, 50000
	e := nuevoEntorno(t)
	// Turnos 1..1000 cerrados en días seguidos de 2023 a 2025, todos sin fila en backup.
	e.exec(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < ?)
		INSERT INTO caja_turno (id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos,
			esperado_efectivo_centavos, contado_efectivo_centavos, diferencia_centavos, apertura, cierre, created_at)
		SELECT i, ?, ?, 'CERRADO', 2000000, 2000000, 2000000, 0,
			strftime('%Y-%m-%dT10:00:00.000Z', '2023-01-01', '+' || i || ' days'),
			strftime('%Y-%m-%dT20:00:00.000Z', '2023-01-01', '+' || i || ' days'),
			strftime('%Y-%m-%dT10:00:00.000Z', '2023-01-01', '+' || i || ' days') FROM n`, turnos, e.dueno, e.caja)
	// Auditoría posterior a todos los cierres y sin RESTAURAR_BACKUP: con la consulta por turno,
	// cada turno recorre las 50.000 filas (ni un índice por fecha la salva).
	e.exec(`WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < ?)
		INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, fecha_hora, created_at)
		SELECT ?, ?, 'ABRIR_CAJON', 'caja', '2030-01-01T00:00:00.000Z', '2030-01-01T00:00:00.000Z' FROM n`,
		auditoria, e.dueno, e.caja)

	inicio := time.Now()
	if err := e.svc.AnotarZSinBackup(conCaja(t)); err != nil {
		t.Fatalf("AnotarZSinBackup = %v", err)
	}
	// Con el arreglo tarda milisegundos; la consulta por turno tardaba más de 10 s.
	d := time.Since(inicio)
	t.Logf("AnotarZSinBackup con %d turnos sin fila: %v", turnos, d)
	if d > time.Second {
		t.Fatalf("AnotarZSinBackup tardó %v con %d turnos sin fila; quiero menos de 1 s", d, turnos)
	}
	if e.filasBackup() != 1 || e.backup(turnos).estado != "FALLIDO" || e.backup(turnos).errCorto != "fallo_crear" {
		t.Fatalf("filas = %d, último = %+v; quiero solo el turno %d FALLIDO/fallo_crear", e.filasBackup(), e.backup(turnos), turnos)
	}
}
