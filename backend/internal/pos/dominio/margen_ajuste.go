package dominio

import "pos/backend/internal/shared/dinero"

// OfertasBajoMargen nombra, en el orden del ticket, los renglones con precio o descuento de oferta a los que el
// descuento les baja el neto (v lo tiene y antes no) y que, repartidos los descuentos como en la devolución, quedan por
// debajo del costo más el margen mínimo de esa oferta (RN-31). margenes va por ID de oferta. No devuelve costos ni
// márgenes (RN-21) y no cambia ninguna de las dos ventas.
func (v *Venta) OfertasBajoMargen(antes *Venta, margenes map[int64]dinero.PuntosBasicos) ([]string, error) {
	netoAntes, err := netosPorItem(antes)
	if err != nil {
		return nil, err
	}
	neto, err := netosPorItem(v)
	if err != nil {
		return nil, err
	}
	var nombres []string
	for _, l := range v.Items {
		if l.Tipo == ItemAjuste || l.CantidadMilesimas <= 0 {
			continue
		}
		margen, conOferta := v.margenDeOferta(l, margenes)
		if !conOferta {
			continue
		}
		costo, err := dinero.ImporteLinea(l.CostoUnitarioCentavos, l.CantidadMilesimas)
		if err != nil {
			return nil, err
		}
		requerido, err := dinero.MargenRequerido(costo, margen)
		if err != nil {
			return nil, err
		}
		minimo, err := sumarCentavos(costo, requerido)
		if err != nil {
			return nil, err
		}
		if neto[l.ID] < netoAntes[l.ID] && neto[l.ID] < minimo {
			nombres = append(nombres, l.Descripcion)
		}
	}
	return nombres, nil
}

func netosPorItem(v *Venta) (map[int64]dinero.Centavos, error) {
	partes, err := ProrratearItemsVenta(v)
	if err != nil {
		return nil, err
	}
	netos := make(map[int64]dinero.Centavos, len(partes))
	for _, p := range partes {
		netos[p.ItemID] = p.ValorTotalCentavos
	}
	return netos, nil
}

// margenDeOferta dice si la línea tiene una oferta (un AJUSTE, o el precio puesto) y el mayor margen mínimo de las que
// tiene. Una marcada por cantidad, combo o escalera que todavía no descuenta está a precio normal: no cuenta.
func (v *Venta) margenDeOferta(l ItemVenta, margenes map[int64]dinero.PuntosBasicos) (margen dinero.PuntosBasicos, hay bool) {
	if l.OfertaID != nil && (l.OfertaTipo == OfertaPrecio || l.OfertaTipo == OfertaCategoria || l.OfertaTipo == "") {
		margen, hay = margenes[*l.OfertaID], true
	}
	for _, a := range v.Items {
		if a.esAjusteOferta() && a.ItemAjustadoID != nil && *a.ItemAjustadoID == l.ID {
			margen, hay = max(margen, margenes[*a.OfertaID]), true
		}
	}
	return margen, hay
}
