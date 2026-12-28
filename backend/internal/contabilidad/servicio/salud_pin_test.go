package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/usuarios"
)

// RF-75 RN-21 (auditoría 2026-12-26, B-022): si en las últimas 24 horas se bloqueó un PIN por intentos fallidos, «Hoy»
// lo avisa y dice de quién. Los rechazos sueltos no avisan, y pasadas las 24 horas el aviso se va.
func TestAvisosPantalla_BloqueosDePIN_B022(t *testing.T) {
	s := nuevaSalud(t)
	aviso := func() *dominio.Aviso {
		t.Helper()
		av, err := s.svc.AvisosPantalla(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		for _, a := range av {
			if a.Codigo == dominio.CodigoPINBloqueado {
				return &a
			}
		}
		return nil
	}
	anotar := func(accion string, usuario int64) {
		t.Helper()
		ahora := db.Fecha(s.reloj.Ahora())
		if _, err := s.base.Escritor().ExecContext(t.Context(), `INSERT INTO log_auditoria
			(usuario_id, dispositivo_id, accion, entidad, entidad_id, detalle_json, fecha_hora, created_at)
			VALUES (?, ?, ?, 'usuario', ?, '{}', ?, ?)`, s.dueno, s.caja, accion, usuario, ahora, ahora); err != nil {
			t.Fatal(err)
		}
	}
	var cajero int64
	if err := s.base.Escritor().QueryRowContext(t.Context(), `INSERT INTO usuario (nombre, rol, pin_hash, activo, created_at, updated_at)
		SELECT 'Ana', 'CAJERO', pin_hash, 1, created_at, updated_at FROM usuario WHERE id = ? RETURNING id`, s.dueno).Scan(&cajero); err != nil {
		t.Fatal(err)
	}

	anotar(usuarios.AccionPINRechazado, s.dueno)
	if a := aviso(); a != nil {
		t.Fatalf("con un rechazo suelto: %+v; quiero sin aviso", a)
	}
	anotar(usuarios.AccionUsuarioBloqueado, cajero)
	a := aviso()
	if a == nil || a.Nivel != dominio.NivelAdvertencia || a.Texto != "Hubo 1 bloqueo de PIN en las últimas 24 horas: Ana." {
		t.Fatalf("con un bloqueo: %+v", a)
	}
	s.reloj.Avanzar(time.Hour)
	anotar(usuarios.AccionUsuarioBloqueado, cajero)
	anotar(usuarios.AccionUsuarioBloqueado, s.dueno)
	a = aviso()
	if a == nil || a.Datos["cantidad"] != 3 {
		t.Fatalf("con tres bloqueos: %+v", a)
	}
	var nombreDueno string
	if err := s.base.Lector().QueryRowContext(t.Context(), `SELECT nombre FROM usuario WHERE id = ?`, s.dueno).Scan(&nombreDueno); err != nil {
		t.Fatal(err)
	}
	if quiero := "Hubo 3 bloqueos de PIN en las últimas 24 horas: " + nombreDueno + " y Ana."; a.Texto != quiero {
		t.Errorf("texto = %q; quiero %q", a.Texto, quiero)
	}
	s.reloj.Avanzar(23*time.Hour + time.Minute) // el primero ya tiene más de 24 horas
	if a = aviso(); a == nil || a.Datos["cantidad"] != 2 {
		t.Errorf("a las 24 h del primero: %+v; quiero 2 bloqueos", a)
	}
	s.reloj.Avanzar(time.Hour)
	if a = aviso(); a != nil {
		t.Errorf("pasadas las 24 horas: %+v; quiero sin aviso", a)
	}
}
