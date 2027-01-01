// T-NUE-161 (tanda 1): qué parte de una venta y de una devolución cuenta para el sorteo. RN-32, CP-148.
//
// Contrato (pos/dominio/base_sorteo.go):
//
//	func BaseSorteo(items []ItemVenta, fiado dinero.Centavos) dinero.Centavos
//	    // suma de ImporteCentavos sin SENA, ENVASE ni recargos (AJUSTE positivo sin OfertaID), menos el fiado; nunca < 0.
//	func DevueltoSorteo(items []ItemVenta, devuelto map[int64]dinero.Centavos) dinero.Centavos
//	    // devuelto: importe devuelto por ID de renglón. Suma sin los de SENA, ENVASE ni recargos.
package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

func soRenglon(id int64, tipo dominio.TipoItem, importe dinero.Centavos) dominio.ItemVenta {
	return dominio.ItemVenta{ID: id, Tipo: tipo, ImporteCentavos: importe}
}

// RN-32: no cuentan señas, envases ni recargos; las ofertas y los descuentos restan.
func TestSorteoBase_SinSenasEnvasesNiRecargos(t *testing.T) {
	oferta := int64(7)
	conOferta := soRenglon(2, dominio.ItemAjuste, -120_000)
	conOferta.OfertaID = &oferta
	for _, c := range []struct {
		nombre string
		items  []dominio.ItemVenta
		fiado  dinero.Centavos
		quiero dinero.Centavos
	}{
		{"recargo, seña y envase", []dominio.ItemVenta{
			soRenglon(1, dominio.ItemProducto, 3_000_000), soRenglon(2, dominio.ItemAjuste, 150_000),
			soRenglon(3, dominio.ItemSena, 500_000), soRenglon(4, dominio.ItemEnvase, 200_000),
		}, 0, 3_000_000},
		{"envase devuelto en la misma venta", []dominio.ItemVenta{
			soRenglon(1, dominio.ItemProducto, 3_000_000), soRenglon(4, dominio.ItemEnvase, -200_000),
		}, 0, 3_000_000},
		{"oferta", []dominio.ItemVenta{soRenglon(1, dominio.ItemProducto, 1_200_000), conOferta}, 0, 1_080_000},
		{"descuento a mano", []dominio.ItemVenta{soRenglon(1, dominio.ItemGenerico, 1_000_000), soRenglon(2, dominio.ItemAjuste, -100_000)}, 0, 900_000},
		{"pesable", []dominio.ItemVenta{soRenglon(1, dominio.ItemPesable, 280_000)}, 0, 280_000},
		{"CP-148: 25.000 en efectivo y 15.000 fiados", []dominio.ItemVenta{soRenglon(1, dominio.ItemProducto, 4_000_000)}, 1_500_000, 2_500_000},
		{"fiado mayor que lo que cuenta", []dominio.ItemVenta{
			soRenglon(1, dominio.ItemProducto, 1_000_000), soRenglon(3, dominio.ItemSena, 500_000),
		}, 1_200_000, 0},
	} {
		if got := dominio.BaseSorteo(c.items, c.fiado); got != c.quiero {
			t.Errorf("%s: base %d; quiero %d", c.nombre, got, c.quiero)
		}
	}
}

// RN-32 (fila 47): devolver un envase, una seña o un recargo no resta.
func TestSorteoDevuelto_SinSenasEnvasesNiRecargos(t *testing.T) {
	items := []dominio.ItemVenta{
		soRenglon(1, dominio.ItemProducto, 3_000_000), soRenglon(2, dominio.ItemAjuste, 150_000),
		soRenglon(3, dominio.ItemSena, 500_000), soRenglon(4, dominio.ItemEnvase, 200_000),
	}
	got := dominio.DevueltoSorteo(items, map[int64]dinero.Centavos{1: 1_000_000, 2: 150_000, 3: 500_000, 4: 200_000})
	if got != 1_000_000 {
		t.Errorf("devuelto que cuenta = %d; quiero 1000000", got)
	}
	if got := dominio.DevueltoSorteo(items, map[int64]dinero.Centavos{2: 150_000}); got != 0 {
		t.Errorf("devolver solo el recargo = %d; quiero 0", got)
	}
}
