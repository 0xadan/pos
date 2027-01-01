// RF-14, RN-31, RN-18 (T-NUE-159): la única cuenta del descuento en porcentaje, para el piso (ofertas) y el ticket (pos).
//
// Contrato:
//
//	func DescuentoTruncado(importe Centavos, pb PuntosBasicos) Centavos // positivo, truncado hacia cero
package dinero_test

import (
	"math"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RN-31, CP-134: trunca hacia cero, nunca descuenta de más.
func TestDescuentoTruncado_RN31(t *testing.T) {
	casos := []struct {
		importe dinero.Centavos
		pb      dinero.PuntosBasicos
		quiero  dinero.Centavos
	}{
		{100_000, 1000, 10_000}, // CP-134: 10 % de $1.000
		{10_009, 1000, 1_000},   // 1.000,9
		{999, 1000, 99},         // 99,9
		{9, 1000, 0},
		{1, 9999, 0},
		{10_000, 1, 1},
		{9_999, 1, 0},
		{100_000, 0, 0},
		{100_000, 9999, 99_990},
		{0, 1000, 0},
		{-999, 1000, -99}, // hacia cero también en negativo
		{dinero.MaxImporteCentavos, 9999, 9_999_000_000},
		// El producto no entra en int64: se calcula a 128 bits.
		{math.MaxInt64, 9999, 9_222_449_699_651_090_329},
		{math.MaxInt64, 1000, 922_337_203_685_477_580},
	}
	for _, c := range casos {
		if got := dinero.DescuentoTruncado(c.importe, c.pb); got != c.quiero {
			t.Errorf("DescuentoTruncado(%d, %d) = %d; quiero %d", c.importe, c.pb, got, c.quiero)
		}
	}
}
