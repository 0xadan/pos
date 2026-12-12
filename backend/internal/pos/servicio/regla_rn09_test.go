// RN-09 CP-08 @PC-3 (corrección H3 de PC-3): la apertura del cobro usa la regla de RN-09 inyectada (la canónica es
// fiscal/dominio.ExigeIdentificacion, cableada en main.go) y no una copia propia. Una regla espía que contradice la
// canónica tiene que cambiar el resultado; sin regla con tope > 0 se falla cerrado; con tope 0 la regla no se consulta.
package servicio_test

import (
	"sync/atomic"
	"testing"

	"pos/backend/internal/shared/dinero"
)

func conRegla(c *casoApertura, regla func(monto, tope dinero.Centavos) bool) {
	c.e.pos.ConTopeReceptor(func() dinero.Centavos { return dinero.Centavos(c.tope.Load()) }, regla)
}

func TestAperturaCobro_RN09_ReglaInyectada(t *testing.T) {
	t.Run("regla espía que exige bajo el tope: pide receptor", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", topeRN09-1)
		conRegla(c, func(dinero.Centavos, dinero.Centavos) bool { return true })
		if got := codigoPos(c.abrir(nil, false)); got != "falta_receptor" {
			t.Fatalf("regla que exige: error = %q; quiero falta_receptor", got)
		}
		c.e.quieroNada(c.venta)
	})
	t.Run("regla espía que no exige sobre el tope: abre sin receptor", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", topeRN09)
		conRegla(c, func(dinero.Centavos, dinero.Centavos) bool { return false })
		if err := c.abrir(nil, false); err != nil {
			t.Fatalf("regla que no exige: %v", err)
		}
		c.e.quieroSinReceptor(c.venta)
	})
	t.Run("sin regla y tope > 0: falla cerrado (pide receptor)", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", topeRN09-1)
		conRegla(c, nil)
		if got := codigoPos(c.abrir(nil, false)); got != "falta_receptor" {
			t.Fatalf("regla nil: error = %q; quiero falta_receptor", got)
		}
		c.e.quieroNada(c.venta)
	})
	t.Run("tope 0: la regla no se consulta y el receptor es opcional", func(t *testing.T) {
		c := casoTransferencia(t, "Almacén", topeRN09)
		c.tope.Store(0)
		var llamadas atomic.Int32
		conRegla(c, func(dinero.Centavos, dinero.Centavos) bool { llamadas.Add(1); return true })
		if err := c.abrir(nil, false); err != nil {
			t.Fatalf("tope 0: %v", err)
		}
		c.e.quieroSinReceptor(c.venta)
		if n := llamadas.Load(); n != 0 {
			t.Fatalf("la regla se consultó %d veces con tope 0; quiero 0", n)
		}
	})
}
