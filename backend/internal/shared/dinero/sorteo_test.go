// T-NUE-161 (tanda 1): cuánto hay que vender de más para cubrir el premio. RF-100.
//
// Contrato (shared/dinero/dinero.go):
//
//	func VentasDeMas(costo Centavos, margen PuntosBasicos) (Centavos, bool)  // hacia arriba al peso; false si margen <= 0
package dinero_test

import (
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RF-100: $22.501,60 de premio con $21 de cada $100 → $107.151,00.
func TestSorteoVentasDeMas_HaciaArribaAlPeso(t *testing.T) {
	for _, c := range []struct {
		costo  dinero.Centavos
		margen dinero.PuntosBasicos
		quiero dinero.Centavos
		ok     bool
	}{
		{2_250_160, 2100, 10_715_100, true},
		{2_100_000, 2100, 10_000_000, true}, // justo: no suma un peso
		{1, 10_000, 100, true},
		{0, 2100, 0, true},
		{2_250_160, 0, 0, false},
		{2_250_160, -500, 0, false},
	} {
		got, ok := dinero.VentasDeMas(c.costo, c.margen)
		if got != c.quiero || ok != c.ok {
			t.Errorf("VentasDeMas(%d, %d) = %d, %v; quiero %d, %v", c.costo, c.margen, got, ok, c.quiero, c.ok)
		}
	}
}
