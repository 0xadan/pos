package dominio

import "pos/backend/internal/shared/dinero"

// La devolución de una venta con descuento por monto (RN-18, CP-144). La regla es la guardada en la venta, no la de la
// oferta de hoy. Mientras lo que el cliente se queda llegue al monto, se devuelve lo pagado por cada línea. Si no llega,
// se devuelve el total menos lo que se queda a precio sin ese descuento y menos lo ya devuelto: así se pierde una vez.

// montoMinimoVendido es el monto mínimo guardado en los AJUSTE del descuento por monto de la venta.
func montoMinimoVendido(items []ItemVenta) (dinero.Centavos, bool) {
	for _, a := range items {
		if a.Tipo == ItemAjuste && a.CantidadMilesimas > 0 && a.MontoMinimoCentavos > 0 && a.MontoDescuentoPB > 0 {
			return a.MontoMinimoCentavos, true
		}
	}
	return 0, false
}

// parteDe es lo que corresponde a devuelto de cantidad, con el redondeo de la devolución.
func parteDe(valor dinero.Centavos, devuelto, cantidad dinero.Milesimas) (dinero.Centavos, error) {
	v, err := dinero.MultiplicarDividir(int64(valor), int64(devuelto), int64(cantidad))
	return dinero.Centavos(v), err
}

// devolucionConMonto recibe lo que se devolvería por lo pagado (pagado, con el importe de cada línea en items) y
// devuelve el importe que corresponde, repartiéndolo en items si cambia. remanente es el total menos lo ya devuelto.
func devolucionConMonto(v *Venta, minimo, remanente, pagado dinero.Centavos, completa bool,
	prorrateados []ItemProrrateado, items []ItemADevolver) (dinero.Centavos, error) {
	deMonto := map[int64]dinero.Centavos{}
	for _, a := range v.Items {
		if a.esDeMonto() && a.CantidadMilesimas > 0 && a.ItemAjustadoID != nil {
			deMonto[*a.ItemAjustadoID] -= a.ImporteCentavos
		}
	}
	pedido := make(map[int64]int, len(items))
	for i, it := range items {
		pedido[it.ItemID] = i
	}
	netos := netosParaMonto(v.Items)

	// lleno es el valor de cada línea sin el descuento por monto.
	sinDescuento := make([]dinero.Centavos, len(items))
	var base, conservado, sumaSin dinero.Centavos
	for _, p := range prorrateados {
		nuevo := p.DevueltoMilesimas
		i, sale := pedido[p.ItemID]
		if sale {
			nuevo = items[i].NuevoDevueltoMilesimas
		}
		lleno := p.ValorTotalCentavos + deMonto[p.ItemID]
		llenoNuevo, err := parteDe(lleno, nuevo, p.CantidadMilesimas)
		if err != nil {
			return 0, err
		}
		if sale {
			llenoPrevio, err := parteDe(lleno, p.DevueltoMilesimas, p.CantidadMilesimas)
			if err != nil {
				return 0, err
			}
			sinDescuento[i] = llenoNuevo - llenoPrevio
			sumaSin += sinDescuento[i]
		}
		netoDevuelto, err := parteDe(netos[p.ItemID], nuevo, p.CantidadMilesimas)
		if err != nil {
			return 0, err
		}
		if conservado, err = sumarCentavos(conservado, lleno-llenoNuevo); err != nil {
			return 0, err
		}
		if base, err = sumarCentavos(base, netos[p.ItemID]-netoDevuelto); err != nil {
			return 0, err
		}
	}

	monto := pagado
	switch {
	case completa:
		monto = remanente
	case base < minimo:
		monto = v.TotalFinalCentavos - conservado - (v.TotalFinalCentavos - remanente)
	}
	if monto <= 0 {
		return 0, ErrSinPlataParaDevolver
	}
	if monto == pagado {
		return monto, nil
	}
	// Con el descuento ya perdido cada línea va por su valor sin él; en la devolución que lo pierde, según lo pagado.
	partes := sinDescuento
	if sumaSin != monto {
		pesos := make([]dinero.Centavos, len(items))
		for i := range items {
			pesos[i] = items[i].MontoCentavos
		}
		var err error
		if partes, err = dinero.Prorratear(monto, pesos); err != nil {
			return 0, err
		}
	}
	for i := range items {
		items[i].MontoCentavos = partes[i]
	}
	return monto, nil
}
