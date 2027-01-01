package dominio

import (
	"slices"
	"strconv"

	"pos/backend/internal/shared/dinero"
)

// RenglonTicket es una línea del ticket con los descuentos de oferta que van debajo. Es solo cómo se muestra: los
// AJUSTE siguen repartidos por línea en la venta. La pantalla usa el mismo orden (frontend/src/lib/lineaTicket.ts).
type RenglonTicket struct {
	Item    ItemVenta
	Ofertas []OfertaRenglon
}

// OfertaRenglon es el descuento de una oferta, sumado si viene de varias líneas.
type OfertaRenglon struct {
	Descripcion     string
	ImporteCentavos dinero.Centavos
}

func (it ItemVenta) esAjusteOferta() bool {
	return it.Tipo == ItemAjuste && it.OfertaID != nil && it.CantidadMilesimas > 0
}

// seJunta: el descuento sale de varias líneas a la vez, así que se muestra una sola vez.
func (it ItemVenta) seJunta() bool {
	return it.esAjusteOferta() && it.ItemAjustadoID != nil && (it.OfertaTipo == OfertaCantidad || it.OfertaTipo == OfertaCombo || it.OfertaTipo == OfertaEscalera)
}

// RenglonesConOfertas ordena las líneas activas para mostrarlas: las que entraron en la misma oferta CANTIDAD o COMBO
// van juntas, desde el lugar de la primera, y el descuento una sola vez debajo de la última. Los demás descuentos de
// oferta van debajo de su línea. El resto de los AJUSTE (descuentos y recargos) se devuelve aparte.
func RenglonesConOfertas(items []ItemVenta) (renglones []RenglonTicket, ajustes []ItemVenta) {
	activa := map[int64]bool{}
	for _, it := range items {
		if it.Tipo != ItemAjuste && it.CantidadMilesimas != 0 {
			activa[it.ID] = true
		}
	}
	var deOferta []ItemVenta
	for _, it := range items {
		switch {
		case it.Tipo != ItemAjuste || it.CantidadMilesimas == 0:
		case it.esDeMonto(): // va en un solo renglón, al final
		case it.esAjusteOferta() && it.ItemAjustadoID != nil && activa[*it.ItemAjustadoID]:
			deOferta = append(deOferta, it)
		default:
			ajustes = append(ajustes, it)
		}
	}
	puesta := map[int64]bool{}
	for _, it := range items {
		if !activa[it.ID] || puesta[it.ID] {
			continue
		}
		// Todas las líneas unidas a esta por una oferta, directa o indirectamente.
		juntas, ofertas := map[int64]bool{it.ID: true}, []int64{}
		for crecio := true; crecio; {
			crecio = false
			for _, a := range deOferta {
				if !a.seJunta() || !(juntas[*a.ItemAjustadoID] || slices.Contains(ofertas, *a.OfertaID)) {
					continue
				}
				if !juntas[*a.ItemAjustadoID] {
					juntas[*a.ItemAjustadoID], crecio = true, true
				}
				if !slices.Contains(ofertas, *a.OfertaID) {
					ofertas, crecio = append(ofertas, *a.OfertaID), true
				}
			}
		}
		for _, l := range items {
			if !juntas[l.ID] || !activa[l.ID] {
				continue
			}
			puesta[l.ID] = true
			r := RenglonTicket{Item: l}
			for _, a := range deOferta {
				if !a.seJunta() && *a.ItemAjustadoID == l.ID {
					r.Ofertas = append(r.Ofertas, OfertaRenglon{a.Descripcion, a.ImporteCentavos})
				}
			}
			renglones = append(renglones, r)
		}
		ultima := &renglones[len(renglones)-1]
		for _, id := range ofertas {
			var o OfertaRenglon
			for _, a := range deOferta {
				if a.seJunta() && *a.OfertaID == id {
					o.Descripcion = a.Descripcion
					o.ImporteCentavos += a.ImporteCentavos
				}
			}
			if n := VecesDeOferta(items, id); n > 1 {
				o.Descripcion += " (" + strconv.FormatInt(n, 10) + " veces)"
			}
			ultima.Ofertas = append(ultima.Ofertas, o)
		}
	}
	if d := descuentoMontoDe(items); d != nil && len(renglones) > 0 {
		ultima := &renglones[len(renglones)-1]
		ultima.Ofertas = append(ultima.Ofertas, OfertaRenglon{textoDescuentoMonto(d.DescuentoPB, d.MontoMinimoCentavos) +
			", sobre " + dinero.FormatearPantalla(d.BaseCentavos), d.ImporteCentavos})
	}
	return renglones, ajustes
}

// VecesDeOferta dice cuántas veces entró una oferta CANTIDAD o COMBO: el descuento total sobre el de un juego. Si no da
// exacto o un mismo producto está a dos precios, devuelve 0 (no se sabe) y no se muestra.
func VecesDeOferta(items []ItemVenta, ofertaID int64) int64 {
	var descuento, normal, precio dinero.Centavos
	precios := map[int64]dinero.Centavos{} // por producto; en CANTIDAD, uno solo para todos
	for _, a := range items {
		if !a.seJunta() || *a.OfertaID != ofertaID {
			continue
		}
		i := slices.IndexFunc(items, func(l ItemVenta) bool { return l.ID == *a.ItemAjustadoID })
		if i < 0 || items[i].ProductoID == nil || a.OfertaPideMilesimas <= 0 {
			return 0
		}
		descuento -= a.ImporteCentavos
		precio = a.OfertaPrecioCentavos
		clave := *items[i].ProductoID
		if a.OfertaTipo == OfertaCantidad {
			clave = 0
		}
		unitario := items[i].PrecioUnitarioCentavos
		if p, ya := precios[clave]; ya {
			if p != unitario {
				return 0
			}
			continue
		}
		precios[clave] = unitario
		imp, err := dinero.ImporteLinea(unitario, a.OfertaPideMilesimas)
		if err != nil {
			return 0
		}
		normal += imp
	}
	ahorro := normal - precio
	if ahorro <= 0 || descuento <= 0 || descuento%ahorro != 0 {
		return 0
	}
	return int64(descuento / ahorro)
}

// pideDeLinea es cuánto pide un juego de la oferta del producto de esa línea.
func (v *Venta) pideDeLinea(o OfertaTicket, lineaID int64) dinero.Milesimas {
	if o.Tipo == OfertaCantidad {
		return dinero.Milesimas(o.CantidadMinima * 1000)
	}
	if o.Tipo != OfertaCombo {
		return 0
	}
	for _, l := range v.Items {
		if l.ID != lineaID || l.ProductoID == nil {
			continue
		}
		for _, it := range o.Items {
			if it.ProductoID == *l.ProductoID {
				return it.CantidadMilesimas
			}
		}
	}
	return 0
}
