// RN-21, RF-20, ADR 0141: el Cajero ve y reimprime solo los cierres que abrió o cerró él; el Dueño, todos.
package servicio_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/operador"
)

func TestCierres_ElCajeroVeSoloLosSuyos(t *testing.T) {
	e := nuevaCaja(t)
	como := func(id int64, rol string) context.Context {
		return operador.Con(conCaja(t), operador.Operador{UsuarioID: id, Rol: rol, DispositivoID: e.caja})
	}
	ana, beto := como(e.cajero("Ana"), "CAJERO"), como(e.cajero("Beto"), "CAJERO")
	dueno := como(e.dueno, "DUENO")

	// Tres turnos: lo abre y lo cierra Ana; lo abre Ana y lo cierra Beto; lo abre y lo cierra el Dueño.
	turno := func(abre, cierra context.Context) int64 {
		t.Helper()
		tu, err := e.svc.AbrirTurno(abre, cents(1_000_000))
		if err != nil {
			t.Fatal(err)
		}
		e.reloj.Avanzar(time.Hour)
		if _, err := e.svc.CerrarZ(cierra, cents(999_900), 1_000_000); err != nil {
			t.Fatal(err)
		}
		e.reloj.Avanzar(time.Hour)
		return tu.ID
	}
	deAna, compartido, delDueno := turno(ana, ana), turno(ana, beto), turno(dueno, dueno)

	for _, c := range []struct {
		nombre string
		ctx    context.Context
		quiero []int64
	}{
		{"Ana", ana, []int64{compartido, deAna}},
		{"Beto", beto, []int64{compartido}},
		{"Dueño", dueno, []int64{delDueno, compartido, deAna}},
	} {
		l, err := e.svc.ListarCierres(c.ctx, 10)
		if err != nil {
			t.Fatal(err)
		}
		var ids []int64
		for _, x := range l {
			ids = append(ids, x.TurnoID)
		}
		if !slices.Equal(ids, c.quiero) {
			t.Errorf("%s ve %v; quiero %v", c.nombre, ids, c.quiero)
		}
	}

	// Reimprimir por número el de otro es como si no existiera, y no deja rastro ni imprime.
	antes := len(e.eventosCaja())
	if err := e.svc.ReimprimirCierre(beto, deAna); !errors.Is(err, dominio.ErrCierreNoExiste) {
		t.Errorf("Beto reimprime el de Ana: %v; quiero ErrCierreNoExiste", err)
	}
	if n := len(e.eventosCaja()); n != antes {
		t.Errorf("se mandó a imprimir igual: %d eventos, había %d", n, antes)
	}
	for _, ctx := range []context.Context{ana, dueno} {
		if err := e.svc.ReimprimirCierre(ctx, deAna); err != nil {
			t.Errorf("reimprimir el de Ana: %v", err)
		}
	}

	// Al abrir la caja todos ven cuánto quedó del último, pero la diferencia de otro no.
	for _, c := range []struct {
		ctx context.Context
		ve  bool
	}{{beto, false}, {dueno, true}} {
		u, err := e.svc.UltimoCierre(c.ctx)
		if err != nil || u == nil || u.TurnoID != delDueno || u.ContadoCentavos != 999_900 || u.VeDiferencia != c.ve {
			t.Errorf("último cierre = %+v, %v; quiero el turno %d con VeDiferencia=%v", u, err, delDueno, c.ve)
		}
	}
}
