package dominio

import "pos/backend/internal/shared/dinero"

// «Ganás con este ticket de ejemplo» de la oferta por monto (RF-14, RN-18).

// LineaEjemplo es un renglón del ticket de ejemplo. Motivo "" = recibe el descuento.
type LineaEjemplo struct {
	Descripcion       string
	CantidadMilesimas dinero.Milesimas
	Pesable           bool
	PrecioCentavos    dinero.Centavos // por unidad o por kg
	ImporteCentavos   dinero.Centavos
	CostoCentavos     dinero.Centavos // de todo el renglón
	Motivo            Motivo
}

// LineaConDescuento es el renglón con su descuento y lo que deja.
type LineaConDescuento struct {
	LineaEjemplo
	DescuentoCentavos dinero.Centavos
	GanaCentavos      dinero.Centavos
}

// EjemploMonto es el ticket de ejemplo calculado. BaseCentavos es lo que suman los renglones que reciben.
type EjemploMonto struct {
	Lineas                   []LineaConDescuento
	TotalCentavos            dinero.Centavos
	BaseCentavos             dinero.Centavos
	DescuentoCentavos        dinero.Centavos
	PagaCentavos             dinero.Centavos
	GanaCentavos             dinero.Centavos
	SinDescuentoGanaCentavos dinero.Centavos
	ConComisionGanaCentavos  dinero.Centavos
	GanaPB                   *dinero.PuntosBasicos // sobre costo; nil si el costo es 0
}

// ArmarEjemplo descuenta como la caja (RN-31): por unidad se trunca una y se multiplica; por peso, sobre el importe.
func ArmarEjemplo(lineas []LineaEjemplo, descuentoPB, comisionPB dinero.PuntosBasicos) (EjemploMonto, error) {
	e := EjemploMonto{Lineas: make([]LineaConDescuento, 0, len(lineas))}
	var costo dinero.Centavos
	for _, l := range lineas {
		var descuento dinero.Centavos
		switch {
		case l.Motivo != "":
		case l.Pesable:
			descuento = dinero.DescuentoTruncado(l.ImporteCentavos, descuentoPB)
		default:
			v, err := dinero.ImporteLinea(dinero.DescuentoTruncado(l.PrecioCentavos, descuentoPB), l.CantidadMilesimas)
			if err != nil {
				return EjemploMonto{}, err
			}
			descuento = v
		}
		if l.Motivo == "" {
			e.BaseCentavos += l.ImporteCentavos
		}
		e.TotalCentavos += l.ImporteCentavos
		e.DescuentoCentavos += descuento
		costo += l.CostoCentavos
		e.Lineas = append(e.Lineas, LineaConDescuento{LineaEjemplo: l, DescuentoCentavos: descuento,
			GanaCentavos: l.ImporteCentavos - descuento - l.CostoCentavos})
	}
	e.PagaCentavos = e.TotalCentavos - e.DescuentoCentavos
	e.GanaCentavos = e.PagaCentavos - costo
	e.SinDescuentoGanaCentavos = e.TotalCentavos - costo
	comision, err := dinero.AplicarPorcentaje(e.PagaCentavos, comisionPB)
	if err != nil {
		return EjemploMonto{}, err
	}
	e.ConComisionGanaCentavos = e.GanaCentavos - comision
	if costo > 0 {
		pb, err := dinero.ProporcionPB(e.GanaCentavos, costo)
		if err != nil {
			return EjemploMonto{}, err
		}
		e.GanaPB = &pb
	}
	return e, nil
}
