package dominio

import (
	"math"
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

// ahorroConUnaMas prueba en una copia del ticket sumar una unidad a la línea: cuánto menos se paga que llevándola sin
// la oferta, con las demás compitiendo igual (de precio, por cantidad o combo). 0 si la oferta no entraría, por ejemplo
// porque conviene otra. El ticket no cambia.
func (v *Venta) ahorroConUnaMas(ofertas []OfertaTicket, ofertaID int64, linea int) dinero.Centavos {
	con, ok := v.copiaConUnaMas(linea, ofertas)
	if !ok || !slices.ContainsFunc(con.Items, func(a ItemVenta) bool { return a.esAjusteOferta() && *a.OfertaID == ofertaID }) {
		return 0
	}
	// La oferta y sus repetidas (del mismo producto, con igual «lleve» y precio) quedan en la lista sin descuento, para que no se tapen entre sí.
	o := ofertas[slices.IndexFunc(ofertas, func(o OfertaTicket) bool { return o.ID == ofertaID })]
	sinElla := slices.Clone(ofertas)
	for i := range sinElla {
		if sinElla[i].Tipo == OfertaCantidad && sinElla[i].CantidadMinima == o.CantidadMinima && sinElla[i].PrecioCentavos == o.PrecioCentavos &&
			incluye(sinElla[i], *v.Items[linea].ProductoID) {
			sinElla[i].PrecioCentavos = math.MaxInt64
		}
	}
	sin, ok := v.copiaConUnaMas(linea, sinElla)
	if !ok {
		return 0
	}
	return sin.TotalFinalCentavos - con.TotalFinalCentavos
}

// copiaConUnaMas devuelve una copia del ticket con una unidad más en la línea y las ofertas aplicadas.
func (v *Venta) copiaConUnaMas(linea int, ofertas []OfertaTicket) (*Venta, bool) {
	copia := *v
	copia.Items = slices.Clone(v.Items)
	l := &copia.Items[linea]
	l.CantidadMilesimas += 1000
	importe, err := dinero.ImporteLinea(l.PrecioUnitarioCentavos, l.CantidadMilesimas)
	if err != nil {
		return nil, false
	}
	l.ImporteCentavos = importe
	cuando := l.CreatedAt
	if err := copia.RecalcularTotales(); err != nil {
		return nil, false
	}
	if _, err := copia.AplicarOfertas(ofertas, cuando); err != nil {
		return nil, false
	}
	return &copia, true
}
