package servicio_test

import (
	"testing"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
)

// T-NUE-64, RF-82: si la IA rechaza la clave, el estado lo dice; vuelve a «configurada» cuando la IA contesta.
// La fecha es la de la carga y la clave no sale de ningún lado.
func TestAsistente_ClaveRechazada(t *testing.T) {
	a := nuevoAsistente(t, []dominio.Herramienta{nuevaHerr(dominio.HerrVentasResumen, nil)}, nil)
	estado := func() servicio.EstadoIA {
		t.Helper()
		e, err := a.entorno.svc.Estado(a.ctx)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	if e := estado(); e.Clave != servicio.ClaveConfigurada || e.CargadaEn == nil || !e.CargadaEn.Equal(a.reloj.Ahora()) {
		t.Fatalf("al cargar = %+v", e)
	}
	a.conv.Error = dominio.ErrLLMClaveRechazada
	if _, err := a.preguntar("¿cuánto vendí?"); err != nil {
		t.Fatal(err)
	}
	if e := estado(); e.Clave != servicio.ClaveRechazada || e.CargadaEn == nil {
		t.Errorf("después del rechazo = %+v", e)
	}
	a.conv.Error = dominio.ErrLLMNoDisponible
	_, _ = a.preguntar("¿y ayer?")
	if e := estado(); e.Clave != servicio.ClaveRechazada {
		t.Errorf("sin conexión no cambia lo que se sabe: %+v", e)
	}
	a.conv.Error, a.conv.Guion = nil, []dominio.RespuestaTurno{fin("Listo.")}
	if _, err := a.preguntar("¿y hoy?"); err != nil {
		t.Fatal(err)
	}
	if e := estado(); e.Clave != servicio.ClaveConfigurada {
		t.Errorf("después de contestar = %+v", e)
	}
}
