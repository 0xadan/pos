// RF-87 y RNF-01 (I1 de RENDIMIENTO-PC-6): después de abrir el turno, AbrirTurno avisa
// (para precalentar la búsqueda del catálogo) fuera de la transacción; el aviso no
// cambia el resultado de la apertura.
package servicio_test

import (
	"context"
	"errors"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
)

// RF-87 I1: el aviso llega una vez, con el turno nuevo ya confirmado (se lee abierto
// desde otra conexión), y un error del aviso no deshace la apertura.
func TestAbrirTurno_AvisaDespuesDelCommit_I1(t *testing.T) {
	e := nuevoEntorno(t)
	var avisos []int64
	e.svc.ConAlAbrirTurno(func(ctx context.Context, turnoID int64) error {
		var estado string
		if err := e.base.Lector().QueryRowContext(ctx, "SELECT estado FROM caja_turno WHERE id = ?", turnoID).Scan(&estado); err != nil {
			t.Errorf("en el aviso, el turno %d no se lee desde otra conexión: %v (¿aviso dentro de la transacción?)", turnoID, err)
		} else if estado != "ABIERTO" {
			t.Errorf("en el aviso, el turno %d está %q; quiero ABIERTO", turnoID, estado)
		}
		avisos = append(avisos, turnoID)
		return errors.New("precalentado roto")
	})

	tu := e.abrir(2_000_000)
	if tu.ID <= 0 || tu.Estado != dominio.EstadoAbierto {
		t.Fatalf("turno = %+v; quiero ABIERTO aunque el aviso falle", tu)
	}
	if len(avisos) != 1 || avisos[0] != tu.ID {
		t.Fatalf("avisos = %v; quiero uno con el turno %d", avisos, tu.ID)
	}
	if n := e.contar("SELECT count(*) FROM caja_turno WHERE estado = 'ABIERTO'"); n != 1 {
		t.Errorf("turnos abiertos = %d; quiero 1", n)
	}

	// Con el turno ya abierto la apertura falla y no avisa.
	if _, err := e.svc.AbrirTurno(conCaja(t), dineroDe(1)); !errors.Is(err, dominio.ErrTurnoAbierto) {
		t.Fatalf("segunda apertura = %v; quiero ErrTurnoAbierto", err)
	}
	if len(avisos) != 1 {
		t.Errorf("avisos tras una apertura fallida = %v; quiero solo el primero", avisos)
	}
}
