package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/reloj"
)

// RF-30 RF-84 (ADR 0086): el texto de la oferta vigente en el consultor.
func TestTextoOfertaConsultor(t *testing.T) {
	hasta := time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC) // 00:00 locales del 1/1: el último día es el 31/12
	for _, c := range []struct {
		o      dominio.OfertaTicket
		quiero string
	}{
		{dominio.OfertaTicket{Tipo: dominio.OfertaPrecio, PrecioCentavos: 250_000}, "$2.500 hasta el 31/12"},
		{dominio.OfertaTicket{Tipo: dominio.OfertaCantidad, CantidadMinima: 2, PrecioCentavos: 580_000}, "2 × $5.800 hasta el 31/12"},
		{dominio.OfertaTicket{Tipo: dominio.OfertaCombo, PrecioCentavos: 580_000}, "Combo a $5.800 hasta el 31/12"},
		{dominio.OfertaTicket{Tipo: dominio.OfertaCruzada, DescuentoCentavos: 30_000}, "Combinada: $300 menos hasta el 31/12"},
		{dominio.OfertaTicket{Tipo: dominio.OfertaCruzada, DescuentoPB: 1250}, "Combinada: 12,5 % menos hasta el 31/12"},
	} {
		c.o.VigenciaHasta = hasta
		if got := dominio.TextoOfertaConsultor(c.o, reloj.ZonaAR()); got != c.quiero {
			t.Errorf("%s = %q; quiero %q", c.o.Tipo, got, c.quiero)
		}
	}
}
