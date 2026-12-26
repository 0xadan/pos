package dominio

import (
	"slices"

	"pos/backend/internal/shared/dinero"
)

// AvisoFaltaUna devuelve la oferta CANTIDAD a la que le falta exactamente una unidad para entrar por primera vez en el
// ticket (RF-84, propuesta 0145); entre varias, la que más ahorra. Nada con el cobro abierto. ofertas son las
// vigentes; pasa dice cuáles se pueden avisar.
func (v *Venta) AvisoFaltaUna(ofertas []OfertaTicket, pasa func(ofertaID int64) bool) *AvisoCruzada {
	if v.Estado != VentaEnCurso {
		return nil
	}
	var mejor *AvisoCruzada
	for i := range ofertas {
		o := ofertas[i]
		if o.Tipo != OfertaCantidad || len(o.Items) == 0 || !pasa(o.ID) {
			continue
		}
		var unidades dinero.Milesimas
		ultima := -1
		for j, l := range v.Items {
			if l.Tipo != ItemProducto || !l.activaDeProducto() || l.UnidadesPorPack > 1 || !o.sirve(o.Items[0].ProductoID, *l.ProductoID) || !usable(o, l) {
				continue
			}
			unidades += l.CantidadMilesimas
			ultima = j
		}
		if ultima < 0 || unidades != dinero.Milesimas((o.CantidadMinima-1)*1000) {
			continue
		}
		ahorro := v.ahorroConUnaMas(ofertas, o.ID, ultima)
		if ahorro <= 0 || (mejor != nil && (ahorro < mejor.DescuentoCentavos || (ahorro == mejor.DescuentoCentavos && !masReciente(o, *mejor.FaltaUna)))) {
			continue
		}
		mejor = &AvisoCruzada{OfertaID: o.ID, Titulo: o.Titulo, DescuentoCentavos: ahorro, FaltaUna: &ofertas[i],
			ComplementoProductoID: *v.Items[ultima].ProductoID, ComplementoCantidadMilesimas: 1000}
	}
	return mejor
}

// ahorroConUnaMas prueba en una copia del ticket sumar una unidad a la línea: cuánto menos se paga que sin la oferta.
// 0 si la oferta no entraría (por ejemplo, porque conviene otra).
func (v *Venta) ahorroConUnaMas(ofertas []OfertaTicket, ofertaID int64, linea int) dinero.Centavos {
	copia := *v
	copia.Items = slices.Clone(v.Items)
	l := &copia.Items[linea]
	l.CantidadMilesimas += 1000
	importe, err := dinero.ImporteLinea(l.PrecioUnitarioCentavos, l.CantidadMilesimas)
	if err != nil {
		return 0
	}
	l.ImporteCentavos = importe
	if err := copia.RecalcularTotales(); err != nil {
		return 0
	}
	if _, err := copia.AplicarOfertas(ofertas, l.CreatedAt); err != nil {
		return 0
	}
	entra := slices.ContainsFunc(copia.Items, func(a ItemVenta) bool { return a.esAjusteOferta() && *a.OfertaID == ofertaID })
	if !entra {
		return 0
	}
	unaMas := v.Items[linea].PrecioUnitarioCentavos
	if p := MejorPrecioOferta(ofertas, *l.ProductoID, &unaMas); p != nil {
		unaMas = p.PrecioCentavos
	}
	return v.TotalFinalCentavos + unaMas - copia.TotalFinalCentavos
}
