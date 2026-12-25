package servicio_test

import (
	"context"
	"strings"
	"testing"
	"time"
)

// RF-75 RNF-15 (auditoría M122): la caja avisa si la PC no confirmó la hora por red desde que arrancó o si la hora es
// anterior a lo último registrado. En la previa del Cierre Z no sale.
func TestAvisosPantalla_RelojSinConfirmar_M122(t *testing.T) {
	s := nuevaSalud(t)
	confirmada, sabe := true, true
	s.svc.ConReloj(func(context.Context) (bool, bool) { return confirmada, sabe })
	espera := func(caso, nivel string) {
		t.Helper()
		av, err := s.svc.AvisosPantalla(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		if nivel == "" {
			if len(av) != 0 {
				t.Errorf("%s: %v; quiero sin avisos", caso, codigos(av))
			}
			return
		}
		if len(av) != 1 || av[0].Codigo != "RELOJ_SIN_CONFIRMAR" || av[0].Nivel != nivel {
			t.Errorf("%s: %+v; quiero RELOJ_SIN_CONFIRMAR %s", caso, av, nivel)
			return
		}
		if !strings.HasPrefix(av[0].Texto, "La PC no pudo confirmar la hora. Dice ") || !strings.HasSuffix(av[0].Texto, ". ¿Está bien?") {
			t.Errorf("%s: texto = %q", caso, av[0].Texto)
		}
	}
	// Queda auditado con la hora buena; la venta es una hora posterior.
	turno, err := s.svc.AbrirTurno(conCaja(t), dineroDe(1000))
	if err != nil {
		t.Fatal(err)
	}
	s.reloj.Avanzar(time.Hour)
	s.venta(turno.ID, 1000, "Confirmada")
	s.reloj.Avanzar(time.Minute)
	espera("confirmada por red", "")
	confirmada = false
	espera("sin confirmar, posterior a la última venta (pila gastada)", "advertencia")
	sabe = false
	espera("no se pudo preguntar, hora posterior", "")
	s.reloj.Avanzar(-30 * time.Minute)
	espera("no se pudo preguntar, anterior a la última venta", "grave")
	confirmada, sabe = false, true
	espera("sin confirmar y anterior a la última venta", "grave")
	confirmada = true
	espera("confirmada por red: lo viejo quedó adelantado, no la PC", "")

	confirmada = false
	if salud, err := s.svc.Avisos(conCaja(t)); err != nil || len(salud) != 0 {
		t.Errorf("avisos del Cierre Z = %v, %v; quiero vacío", codigos(salud), err)
	}
}
