package servicio_test

import (
	"strings"
	"testing"
	"time"
)

// RF-75 RF-20 (auditoría I45): un turno abierto hace más de 18 horas avisa en pantalla que falta el Cierre Z; en la
// previa del Cierre Z no, porque ahí ya se está cerrando.
func TestAvisosPantalla_TurnoSinCerrar_I45(t *testing.T) {
	s := nuevaSalud(t)
	hay := func() string {
		t.Helper()
		av, err := s.svc.AvisosPantalla(conCaja(t))
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(codigos(av), ",")
	}
	s.reloj.Avanzar(48 * time.Hour)
	if got := hay(); got != "" {
		t.Fatalf("sin turno abierto: %q; quiero sin avisos", got)
	}
	if _, err := s.svc.AbrirTurno(conCaja(t), dineroDe(1000)); err != nil {
		t.Fatal(err)
	}
	s.reloj.Avanzar(18 * time.Hour)
	if got := hay(); got != "" {
		t.Errorf("a las 18 h justas: %q; quiero sin avisos", got)
	}
	s.reloj.Avanzar(time.Minute)
	if got := hay(); got != "TURNO_SIN_CERRAR" {
		t.Errorf("pasadas las 18 h: %q; quiero TURNO_SIN_CERRAR", got)
	}
	av, _ := s.svc.AvisosPantalla(conCaja(t))
	if len(av) == 1 && (av[0].Nivel != "advertencia" || av[0].Texto != "El turno lleva más de 18 horas abierto: falta el Cierre Z.") {
		t.Errorf("aviso = %+v", av[0])
	}
	salud, err := s.svc.Avisos(conCaja(t))
	if err != nil || len(salud) != 0 {
		t.Errorf("avisos del Cierre Z = %v, %v; quiero vacío", codigos(salud), err)
	}
}
