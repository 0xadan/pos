// T-NUE-161: la base y lo devuelto usan el mismo prorrateo del descuento global (RN-08). RN-32, CP-148.
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RN-32: A $20.000 y B $10.000 con −10 % desde $30.000 y $2.700 de recargo. Al devolver B vuelven $7.900 (se pierde el
// descuento de A, que no tiene recargo): restan $7.000 y quedan los $20.000 de A, o sea 2 números de $10.000.
func TestSorteoDevuelto_DescuentoPerdidoSinEscalar_RN32(t *testing.T) {
	oferta := int64(7)
	a, b := soRenglon(1, dominio.ItemProducto, 2_000_000), soRenglon(2, dominio.ItemProducto, 1_000_000)
	desc, recargo := soRenglon(3, dominio.ItemAjuste, -300_000), soRenglon(4, dominio.ItemAjuste, 270_000)
	desc.OfertaID = &oferta
	for _, it := range []*dominio.ItemVenta{&a, &b, &desc, &recargo} {
		it.CantidadMilesimas = 1000
	}
	b.DevueltoMilesimas = 1000
	v := &dominio.Venta{Items: []dominio.ItemVenta{a, b, desc, recargo}}
	base := dominio.BaseSorteo(v.Items, 0)
	got, err := dominio.DevueltoSinRecargos(v, map[int64]dinero.Centavos{2: 790_000})
	if err != nil || base != 2_700_000 || got != 700_000 {
		t.Errorf("base %d, devuelto %d (%v); quiero 2700000 y 700000", base, got, err)
	}
}

// RN-32 RN-08: A $10.000, B $10.000 y un envase $10.000 con $3.000 de descuento: cada uno pagó $9.000. La base son
// los $18.000 de A y B; devolver B deja $9.000 y devolver los dos, cero. Con recargo de tarjeta da lo mismo.
func TestSorteoBase_DescuentoGlobalConEnvase_RN32(t *testing.T) {
	renglon := func(id int64, tipo dominio.TipoItem, importe dinero.Centavos) dominio.ItemVenta {
		it := soRenglon(id, tipo, importe)
		it.CantidadMilesimas = 1000
		return it
	}
	items := []dominio.ItemVenta{
		renglon(1, dominio.ItemProducto, 1_000_000), renglon(2, dominio.ItemProducto, 1_000_000),
		renglon(3, dominio.ItemEnvase, 1_000_000), renglon(4, dominio.ItemAjuste, -300_000),
	}
	for nombre, v := range map[string]*dominio.Venta{
		"sin recargo": {Items: items},
		"con recargo": {Items: append(items[:4:4], renglon(5, dominio.ItemAjuste, 270_000))},
	} {
		base := dominio.BaseSorteo(v.Items, 0)
		if base != 1_800_000 {
			t.Errorf("%s: base %d; quiero 1800000", nombre, base)
		}
		partes, err := dominio.ProrratearItemsVenta(v)
		if err != nil {
			t.Fatal(err)
		}
		pagado := map[int64]dinero.Centavos{}
		for _, p := range partes {
			pagado[p.ItemID] = p.ValorTotalCentavos
		}
		for _, c := range []struct {
			ids    []int64
			quedan dinero.Centavos
		}{{[]int64{2}, 900_000}, {[]int64{1, 2}, 0}, {[]int64{1, 2, 3}, 0}} {
			devuelto := map[int64]dinero.Centavos{}
			tras := &dominio.Venta{Items: slices.Clone(v.Items)}
			for _, id := range c.ids {
				devuelto[id] = pagado[id]
				tras.Items[id-1].DevueltoMilesimas = 1000
			}
			got, err := dominio.DevueltoSinRecargos(tras, devuelto)
			if err != nil || base-got != c.quedan {
				t.Errorf("%s: devolver %v deja %d (%v); quiero %d", nombre, c.ids, base-got, err, c.quedan)
			}
		}
	}
}
