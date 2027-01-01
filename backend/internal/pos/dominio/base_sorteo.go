package dominio

import (
	"slices"

	"pos/backend/internal/shared/dinero"
)

// cuentaParaSorteo: las señas, los envases y los recargos no suman números. Un recargo es un AJUSTE positivo que no
// viene de una oferta; los descuentos y las ofertas sí cuentan (restan). RN-32.
func cuentaParaSorteo(it ItemVenta) bool {
	switch it.Tipo {
	case ItemSena, ItemEnvase:
		return false
	case ItemAjuste:
		return it.OfertaID != nil || it.ImporteCentavos <= 0
	}
	return true
}

// BaseSorteo es lo que cuenta de una venta para dar números, sin lo fiado; nunca menos de cero. El descuento global se
// reparte como en la devolución (RN-08): la parte que le toca a la seña y al envase no la restan los productos. RN-32.
func BaseSorteo(items []ItemVenta, fiado dinero.Centavos) dinero.Centavos {
	var base dinero.Centavos
	for _, it := range items {
		if cuentaParaSorteo(it) {
			base += it.ImporteCentavos
		}
	}
	// Solo falla con importes que una venta no tiene; ahí queda la suma simple y el cobro no se frena.
	if partes, err := ProrratearItemsVenta(&Venta{Items: sinRecargos(items)}); err == nil {
		for _, p := range partes {
			if p.Tipo == ItemSena || p.Tipo == ItemEnvase {
				base -= p.AjusteGlobalCentavos
			}
		}
	}
	return max(base-fiado, 0)
}

// sinRecargos son los renglones sin los AJUSTE que no suman números.
func sinRecargos(items []ItemVenta) []ItemVenta {
	return slices.DeleteFunc(slices.Clone(items), func(it ItemVenta) bool {
		return it.Tipo == ItemAjuste && !cuentaParaSorteo(it)
	})
}

// DevueltoSinRecargos es DevueltoSorteo para una venta real: el importe devuelto de un renglón trae su parte de los
// recargos, que nunca sumaron números, y se le resta la de la cantidad devuelta. No se escala el importe: lo que se
// descuenta por perder el descuento por monto no tiene recargo. v trae DevueltoMilesimas con esta devolución ya
// sumada, y devuelto es también el acumulado. RN-32.
func DevueltoSinRecargos(v *Venta, devuelto map[int64]dinero.Centavos) (dinero.Centavos, error) {
	sin := *v
	sin.Items = sinRecargos(v.Items)
	if len(sin.Items) == len(v.Items) {
		return DevueltoSorteo(v.Items, devuelto), nil
	}
	conRecargo, err := ProrratearItemsVenta(v)
	if err != nil {
		return 0, err
	}
	sinRecargo, err := ProrratearItemsVenta(&sin)
	if err != nil {
		return 0, err
	}
	valor := make(map[int64]dinero.Centavos, len(sinRecargo))
	for _, it := range sinRecargo {
		valor[it.ItemID] = it.ValorTotalCentavos
	}
	limpio := make(map[int64]dinero.Centavos, len(devuelto))
	for _, it := range conRecargo {
		con, err := dinero.MultiplicarDividir(int64(it.ValorTotalCentavos), int64(it.DevueltoMilesimas), int64(it.CantidadMilesimas))
		if err != nil {
			return 0, err
		}
		limpia, err := dinero.MultiplicarDividir(int64(valor[it.ItemID]), int64(it.DevueltoMilesimas), int64(it.CantidadMilesimas))
		if err != nil {
			return 0, err
		}
		limpio[it.ItemID] = devuelto[it.ItemID] - dinero.Centavos(con-limpia)
	}
	return max(DevueltoSorteo(v.Items, limpio), 0), nil
}

// DevueltoSorteo es la parte de una devolución que resta del sorteo. devuelto trae el importe devuelto por ID de
// renglón de la venta. RN-32.
func DevueltoSorteo(items []ItemVenta, devuelto map[int64]dinero.Centavos) dinero.Centavos {
	var total dinero.Centavos
	for _, it := range items {
		if cuentaParaSorteo(it) {
			total += devuelto[it.ID]
		}
	}
	return total
}
