// RF-39 RNF-15 (FIX-20261229-simulacion-3, decisión del Dueño del 2026-12-29): lo que se pidió con la hora de la PC
// adelantada se descarta al corregirla: el cajón no se abre solo ni sale un ticket viejo.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
)

func TestHoraCorregida_CajonYTicketSeDescartan(t *testing.T) {
	e := nuevoEntornoHW(t, dominio.ConfigImpresora{Columnas: 48, CajonPin: 2})
	e.reloj.Avanzar(48 * time.Hour)
	e.imp.FallarProximos(servicio.ErrNoEnviado, servicio.ErrNoEnviado)
	cajon, ticket := e.cajon(vence(48*time.Hour+60*time.Second)), e.ticket(vence(48*time.Hour+120*time.Second), false)
	for range 2 {
		if _, err := e.outbox.ProcesarUno(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	e.reloj.Avanzar(-48 * time.Hour)
	for range 2 {
		if hubo, err := e.outbox.ProcesarUno(t.Context()); err != nil || !hubo {
			t.Fatalf("ProcesarUno = (%v, %v)", hubo, err)
		}
	}
	if c, k := e.estado(cajon).Estado, e.estado(ticket).Estado; c != "PROCESADO" || k != "PROCESADO" {
		t.Fatalf("cajón %s, ticket %s; quiero los dos cerrados", c, k)
	}
	if n := len(e.imp.Envios()); n != 0 {
		t.Fatalf("salieron %d impresos o pulsos; quiero 0", n)
	}
	e.conWarn()
	e.sinErrorEnLog()
}
