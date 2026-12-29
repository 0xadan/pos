// RF-80 RNF-15 (FIX-20261229-simulacion-3): una espera pedida por Mercado Pago con la hora de la PC adelantada no deja la
// cuenta sin consultar cuando la hora se corrige.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/servicio"
)

func TestHoraCorregida_LimiteMPNoFrena(t *testing.T) {
	buena := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	falsa := buena.Add(720 * time.Hour)
	c := servicio.NuevoControlLimiteMP()
	c.Registrar429(1, falsa, time.Minute)
	c.RegistrarSinRespuesta(1, falsa)
	if _, ok := c.PuedeConsultar(1, buena); !ok {
		t.Error("la cuenta quedó sin consultar hasta la fecha falsa")
	}
	if _, ok := c.PuedeComprobar(1, buena); !ok {
		t.Error("la comprobación quedó frenada hasta la fecha falsa")
	}
}

// RF-77: la espera que se muestra y los 60 s para pasar a Manual se cuentan desde la hora buena.
func TestHoraCorregida_LimiteMPOfreceManual(t *testing.T) {
	buena := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	c := servicio.NuevoControlLimiteMP()
	c.Registrar429(1, buena.Add(720*time.Hour), time.Minute)
	if limitado, hasta, manual := c.Estado(1, buena); !limitado || hasta.After(buena) || manual {
		t.Errorf("Estado = %v, %s, %v; quiero limitada, sin la hora falsa y todavía sin Manual", limitado, hasta, manual)
	}
	c.Registrar429(1, buena, time.Minute)
	if _, hasta, manual := c.Estado(1, buena.Add(time.Minute)); !manual || !hasta.Equal(buena.Add(time.Minute)) {
		t.Errorf("al minuto = %s, %v; quiero la espera nueva y Manual", hasta, manual)
	}
}
