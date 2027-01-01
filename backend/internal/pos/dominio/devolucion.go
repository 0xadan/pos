package dominio

import (
	"slices"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// ItemProrrateado representa una línea devolvible de una venta con sus ajustes
// propios y su parte prorrateada de los ajustes globales (RN-08).
type ItemProrrateado struct {
	ItemID               int64
	Tipo                 TipoItem
	Descripcion          string
	CantidadMilesimas    dinero.Milesimas
	DevueltoMilesimas    dinero.Milesimas
	DisponibleMilesimas  dinero.Milesimas
	NetoPropioCentavos   dinero.Centavos
	AjusteGlobalCentavos dinero.Centavos
	ValorTotalCentavos   dinero.Centavos
}

// ItemDevolucionSolicitado identifica un ítem y cantidad a devolver en una devolución parcial.
type ItemDevolucionSolicitado struct {
	ItemID            int64
	CantidadMilesimas dinero.Milesimas
}

// TramoDevolucion indica cuánto devolver por cada medio de pago.
type TramoDevolucion struct {
	Medio         MedioPago       `json:"medio"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	// ComprobanteID es la factura que anula este tramo (0 = automático) y SinNotaCredito marca un pago que no se facturó
	// (RF-38, E4/V2). Los valida fiscal al repartir las Notas de Crédito.
	ComprobanteID  int64 `json:"comprobante_id,omitempty"`
	SinNotaCredito bool  `json:"sin_nota_credito"`
}

// PedidoDevolucion es la entrada pura para validar una devolución parcial o total (RF-33).
type PedidoDevolucion struct {
	Motivo string
	Total  bool
	Items  []ItemDevolucionSolicitado
	Tramos []TramoDevolucion // nil/vacío autocompleta si hay un único medio disponible (o en Total)
}

// ItemADevolver describe la actualización de cantidad devuelta e importe de una línea.
type ItemADevolver struct {
	ItemID                 int64
	CantidadMilesimas      dinero.Milesimas
	NuevoDevueltoMilesimas dinero.Milesimas
	MontoCentavos          dinero.Centavos
}

// ResumenDevolucion contiene el resultado validado para persistir la devolución y sus efectos.
type ResumenDevolucion struct {
	Motivo           string
	Total            bool
	MontoCentavos    dinero.Centavos
	NuevoEstado      EstadoVenta
	Items            []ItemADevolver
	Tramos           []TramoDevolucion
	EfectivoCentavos dinero.Centavos
	FiadoCentavos    dinero.Centavos
	IncluyeEfectivo  bool
	IncluyeFiado     bool
	// PagadoCentavos es lo pagado por lo que devuelve; DescuentoPerdidoCentavos, lo que se le descuenta porque lo que
	// se queda ya no llega al descuento por monto (PagadoCentavos − MontoCentavos).
	PagadoCentavos           dinero.Centavos
	DescuentoPerdidoCentavos dinero.Centavos
}

// ProrratearItemsVenta calcula el valor neto de cada ítem activo no-ajuste de
// la venta aplicando ajustes propios y el prorrateo truncado RN-08 de los ajustes globales.
func ProrratearItemsVenta(v *Venta) ([]ItemProrrateado, error) {
	if v == nil {
		return nil, ErrTicketVacioCobro
	}

	ajustePropio := make(map[int64]dinero.Centavos)
	var ajusteGlobal dinero.Centavos

	for _, it := range v.Items {
		if it.Tipo != ItemAjuste || it.CantidadMilesimas <= 0 {
			continue
		}
		var err error
		if it.ItemAjustadoID != nil {
			ajustePropio[*it.ItemAjustadoID], err = sumarCentavos(ajustePropio[*it.ItemAjustadoID], it.ImporteCentavos)
		} else {
			ajusteGlobal, err = sumarCentavos(ajusteGlobal, it.ImporteCentavos)
		}
		if err != nil {
			return nil, err
		}
	}

	res := make([]ItemProrrateado, 0, len(v.Items))
	pesos := make([]dinero.Centavos, 0, len(v.Items))
	for _, it := range v.Items {
		if it.Tipo == ItemAjuste || it.CantidadMilesimas <= 0 {
			continue
		}
		netoPropio, err := sumarCentavos(it.ImporteCentavos, ajustePropio[it.ID])
		if err != nil {
			return nil, err
		}
		disp := it.CantidadMilesimas - it.DevueltoMilesimas
		if disp < 0 {
			disp = 0
		}
		res = append(res, ItemProrrateado{
			ItemID:              it.ID,
			Tipo:                it.Tipo,
			Descripcion:         it.Descripcion,
			CantidadMilesimas:   it.CantidadMilesimas,
			DevueltoMilesimas:   it.DevueltoMilesimas,
			DisponibleMilesimas: disp,
			NetoPropioCentavos:  netoPropio,
			ValorTotalCentavos:  netoPropio,
		})
		pesos = append(pesos, netoPropio)
	}

	if len(res) == 0 || ajusteGlobal == 0 {
		return res, nil
	}

	partes := make([]dinero.Centavos, len(pesos))
	if slices.ContainsFunc(pesos, func(p dinero.Centavos) bool { return p != 0 }) {
		var err error
		if partes, err = dinero.Prorratear(ajusteGlobal, pesos); err != nil {
			return nil, err
		}
	} else { // solo productos a $0: no hay con qué repartir y el ajuste va entero al primero
		partes[0] = ajusteGlobal
	}
	for i := range res {
		var err error
		res[i].AjusteGlobalCentavos = partes[i]
		res[i].ValorTotalCentavos, err = sumarCentavos(res[i].NetoPropioCentavos, partes[i])
		if err != nil {
			return nil, err
		}
	}
	return res, nil
}

// ValidarDevolucion verifica estados 7.4, motivo, límites por ítem, fórmula
// acumulativa Acum(D+Δ)-Acum(D) y reparto sin exceder lo cobrado por medio (RF-33, RN-08, CP-41, HU-17).
func ValidarDevolucion(
	v *Venta,
	yaDevueltoCentavos dinero.Centavos,
	disponiblePorMedio map[MedioPago]dinero.Centavos,
	req PedidoDevolucion,
) (ResumenDevolucion, error) {
	if v == nil {
		return ResumenDevolucion{}, ErrTicketVacioCobro
	}

	evInicial := EvDevolucionParcial
	if req.Total {
		evInicial = EvDevolucionTotal
	}
	if _, err := v.Estado.Aplicar(evInicial); err != nil {
		return ResumenDevolucion{}, err
	}

	motivo := strings.TrimSpace(req.Motivo)
	n := utf8.RuneCountInString(motivo)
	if n == 0 || n > maxMotivoCancelacion {
		return ResumenDevolucion{}, DatosInvalidos("Ingresá un motivo de hasta 500 caracteres para registrar la devolución.")
	}

	prorrateados, err := ProrratearItemsVenta(v)
	if err != nil {
		return ResumenDevolucion{}, err
	}
	if len(prorrateados) == 0 {
		return ResumenDevolucion{}, DatosInvalidos("La venta no tiene ítems devolvibles.")
	}

	remanenteVenta := v.TotalFinalCentavos - yaDevueltoCentavos
	if remanenteVenta <= 0 {
		return ResumenDevolucion{}, DatosInvalidos("Esta venta ya fue devuelta por completo.")
	}

	porID := make(map[int64]ItemProrrateado, len(prorrateados))
	for _, it := range prorrateados {
		porID[it.ItemID] = it
	}

	var (
		itemsADevolver []ItemADevolver
		montoDevolver  dinero.Centavos
		completaTodo   bool
	)

	if req.Total {
		montoDevolver = remanenteVenta
		completaTodo = true
		itemsADevolver = make([]ItemADevolver, 0, len(prorrateados))
		for _, it := range prorrateados {
			if it.DisponibleMilesimas <= 0 {
				continue
			}
			acumPrev, err := dinero.MultiplicarDividir(int64(it.ValorTotalCentavos), int64(it.DevueltoMilesimas), int64(it.CantidadMilesimas))
			if err != nil {
				return ResumenDevolucion{}, err
			}
			itemsADevolver = append(itemsADevolver, ItemADevolver{
				ItemID:                 it.ItemID,
				CantidadMilesimas:      it.DisponibleMilesimas,
				NuevoDevueltoMilesimas: it.CantidadMilesimas,
				MontoCentavos:          it.ValorTotalCentavos - dinero.Centavos(acumPrev),
			})
		}
		if len(itemsADevolver) == 0 {
			return ResumenDevolucion{}, DatosInvalidos("Esta venta ya fue devuelta por completo.")
		}
	} else {
		if len(req.Items) == 0 {
			return ResumenDevolucion{}, DatosInvalidos("Elegí al menos un ítem para devolver.")
		}
		vistosItem := make(map[int64]bool, len(req.Items))
		devueltoEnPedido := make(map[int64]dinero.Milesimas, len(req.Items))
		itemsADevolver = make([]ItemADevolver, 0, len(req.Items))

		for _, sol := range req.Items {
			if vistosItem[sol.ItemID] {
				return ResumenDevolucion{}, DatosInvalidos("No repitas el mismo ítem en la devolución.")
			}
			vistosItem[sol.ItemID] = true

			it, ok := porID[sol.ItemID]
			if !ok {
				return ResumenDevolucion{}, DatosInvalidos("Ese ítem no se puede devolver.")
			}
			if sol.CantidadMilesimas <= 0 {
				return ResumenDevolucion{}, DatosInvalidos("La cantidad a devolver tiene que ser mayor a 0.")
			}
			if sol.CantidadMilesimas > it.DisponibleMilesimas {
				return ResumenDevolucion{}, DatosInvalidos("No podés devolver más cantidad de la disponible.")
			}
			if it.Tipo != ItemPesable && sol.CantidadMilesimas%1000 != 0 {
				return ResumenDevolucion{}, DatosInvalidos("La cantidad a devolver para este producto tiene que ser entera.")
			}
			if it.ValorTotalCentavos <= 0 {
				return ResumenDevolucion{}, DatosInvalidos("Ese ítem quedó en $0 o menos por un descuento; hacé una devolución total.")
			}

			nuevoDevuelto := it.DevueltoMilesimas + sol.CantidadMilesimas
			acumNuevo, err := dinero.MultiplicarDividir(int64(it.ValorTotalCentavos), int64(nuevoDevuelto), int64(it.CantidadMilesimas))
			if err != nil {
				return ResumenDevolucion{}, err
			}
			acumPrev, err := dinero.MultiplicarDividir(int64(it.ValorTotalCentavos), int64(it.DevueltoMilesimas), int64(it.CantidadMilesimas))
			if err != nil {
				return ResumenDevolucion{}, err
			}
			montoItem := dinero.Centavos(acumNuevo - acumPrev)
			if montoItem <= 0 {
				return ResumenDevolucion{}, DatosInvalidos("Ese ítem quedó con monto $0 en devolución parcial; hacé una devolución total.")
			}

			montoDevolver, err = sumarCentavos(montoDevolver, montoItem)
			if err != nil {
				return ResumenDevolucion{}, err
			}
			devueltoEnPedido[sol.ItemID] = sol.CantidadMilesimas
			itemsADevolver = append(itemsADevolver, ItemADevolver{
				ItemID:                 it.ItemID,
				CantidadMilesimas:      sol.CantidadMilesimas,
				NuevoDevueltoMilesimas: nuevoDevuelto,
				MontoCentavos:          montoItem,
			})
		}

		completaTodo = true
		for _, it := range prorrateados {
			if it.DisponibleMilesimas-devueltoEnPedido[it.ItemID] > 0 {
				completaTodo = false
				break
			}
		}
	}

	pagado := montoDevolver
	if minimo, hay := montoMinimoVendido(v.Items); hay {
		var porLineas dinero.Centavos // en una total no es el remanente si ya se había perdido el descuento
		for _, it := range itemsADevolver {
			porLineas += it.MontoCentavos
		}
		montoDevolver, err = devolucionConMonto(v, minimo, remanenteVenta, porLineas, completaTodo, prorrateados, itemsADevolver)
		if err != nil {
			return ResumenDevolucion{}, err
		}
		pagado = max(porLineas, montoDevolver) // las líneas que ya lo habían perdido vuelven a su valor sin descuento
	}
	if !req.Total {
		if montoDevolver > remanenteVenta {
			return ResumenDevolucion{}, DatosInvalidos("El monto calculado supera el remanente de la venta.")
		}
		if montoDevolver == remanenteVenta && !completaTodo {
			return ResumenDevolucion{}, DatosInvalidos("Esta devolución cubre todo el remanente de la venta; hacé una devolución total.")
		}
	}

	evFinal := EvDevolucionParcial
	if completaTodo {
		evFinal = EvDevolucionTotal
	}
	nuevoEstado, err := v.Estado.Aplicar(evFinal)
	if err != nil {
		return ResumenDevolucion{}, err
	}

	tramosFinal, err := resolverTramosDevolucion(montoDevolver, disponiblePorMedio, req.Tramos, req.Total || completaTodo)
	if err != nil {
		return ResumenDevolucion{}, err
	}

	var (
		efectivoCentavos dinero.Centavos
		fiadoCentavos    dinero.Centavos
		incluyeEfectivo  bool
		incluyeFiado     bool
	)
	for _, tr := range tramosFinal {
		switch tr.Medio {
		case MedioEfectivo:
			incluyeEfectivo = true
			efectivoCentavos = tr.MontoCentavos
		case MedioFiado:
			incluyeFiado = true
			fiadoCentavos = tr.MontoCentavos
		}
	}

	return ResumenDevolucion{
		Motivo:           motivo,
		Total:            req.Total,
		MontoCentavos:    montoDevolver,
		NuevoEstado:      nuevoEstado,
		Items:            itemsADevolver,
		Tramos:           tramosFinal,
		EfectivoCentavos: efectivoCentavos,
		FiadoCentavos:    fiadoCentavos,
		IncluyeEfectivo:  incluyeEfectivo,
		IncluyeFiado:     incluyeFiado,

		PagadoCentavos:           pagado,
		DescuentoPerdidoCentavos: pagado - montoDevolver,
	}, nil
}

func resolverTramosDevolucion(
	montoDevolver dinero.Centavos,
	disponiblePorMedio map[MedioPago]dinero.Centavos,
	solicitados []TramoDevolucion,
	esTotal bool,
) ([]TramoDevolucion, error) {
	if len(solicitados) == 0 {
		var mediosActivos []MedioPago
		var sumaDisp dinero.Centavos
		for m, disp := range disponiblePorMedio {
			if disp <= 0 {
				continue
			}
			if !esMedioPagoValido(m) {
				return nil, DatosInvalidos("Ese medio de pago no está habilitado para devoluciones.")
			}
			mediosActivos = append(mediosActivos, m)
			var err error
			sumaDisp, err = sumarCentavos(sumaDisp, disp)
			if err != nil {
				return nil, err
			}
		}
		if len(mediosActivos) == 0 {
			return nil, DatosInvalidos("No hay pagos disponibles para devolver.")
		}
		slices.Sort(mediosActivos)

		if len(mediosActivos) == 1 {
			m := mediosActivos[0]
			if montoDevolver > disponiblePorMedio[m] {
				return nil, DatosInvalidos("El monto a devolver supera lo cobrado en ese medio.")
			}
			return []TramoDevolucion{{Medio: m, MontoCentavos: montoDevolver}}, nil
		}

		if esTotal && sumaDisp == montoDevolver {
			res := make([]TramoDevolucion, 0, len(mediosActivos))
			for _, m := range mediosActivos {
				res = append(res, TramoDevolucion{Medio: m, MontoCentavos: disponiblePorMedio[m]})
			}
			return res, nil
		}

		return nil, DatosInvalidos("Indicá cuánto devolver por cada medio de pago.")
	}

	vistos := make(map[MedioPago]bool, len(solicitados))
	copia := make([]TramoDevolucion, 0, len(solicitados))
	var suma dinero.Centavos

	for _, tr := range solicitados {
		if !esMedioPagoValido(tr.Medio) {
			return nil, DatosInvalidos("Ese medio de pago no está habilitado para devoluciones.")
		}
		if vistos[tr.Medio] {
			return nil, DatosInvalidos("No repitas el mismo medio de pago.")
		}
		vistos[tr.Medio] = true

		if tr.MontoCentavos <= 0 || tr.MontoCentavos > dinero.MaxImporteCentavos {
			return nil, DatosInvalidos("El monto de cada medio tiene que ser mayor a $0 y hasta $100.000.000.")
		}
		disp := disponiblePorMedio[tr.Medio]
		if tr.MontoCentavos > disp {
			return nil, DatosInvalidos("No podés devolver más de lo cobrado en ese medio.")
		}
		var err error
		suma, err = sumarCentavos(suma, tr.MontoCentavos)
		if err != nil {
			return nil, err
		}
		copia = append(copia, TramoDevolucion{
			Medio:          tr.Medio,
			MontoCentavos:  tr.MontoCentavos,
			ComprobanteID:  tr.ComprobanteID,
			SinNotaCredito: tr.SinNotaCredito,
		})
	}

	if suma != montoDevolver {
		return nil, DatosInvalidos("La suma por medios tiene que ser igual al monto a devolver.")
	}
	return copia, nil
}
