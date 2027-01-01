// T-NUE-161: el importe devuelto trae prorrateado el recargo de tarjeta, que nunca sumó números. RN-32.
package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RN-32: $30.000 más 10 % de recargo. Devolver $11.000 (un tercio) resta $10.000; devolver todo, $30.000.
func TestSorteoDevuelto_SacaElRecargoProrrateado_RN32(t *testing.T) {
	prod := soRenglon(1, dominio.ItemProducto, 3_000_000)
	prod.CantidadMilesimas = 3000
	recargo := soRenglon(2, dominio.ItemAjuste, 300_000)
	recargo.CantidadMilesimas = 1000
	v := &dominio.Venta{Items: []dominio.ItemVenta{prod, recargo}, TotalFinalCentavos: 3_300_000}
	for devuelto, quiero := range map[dinero.Centavos]dinero.Centavos{1_100_000: 1_000_000, 2_200_000: 2_000_000, 3_300_000: 3_000_000} {
		// Un tercio de la cantidad por cada $11.000 devueltos.
		v.Items[0].DevueltoMilesimas = dinero.Milesimas(devuelto / 1100)
		got, err := dominio.DevueltoSinRecargos(v, map[int64]dinero.Centavos{1: devuelto})
		if err != nil || got != quiero {
			t.Errorf("devuelto %d: cuenta %d (%v); quiero %d", devuelto, got, err, quiero)
		}
	}
	if len(v.Items) != 2 || v.Items[1].ImporteCentavos != 300_000 {
		t.Errorf("la venta cambió: %+v", v.Items)
	}
}
