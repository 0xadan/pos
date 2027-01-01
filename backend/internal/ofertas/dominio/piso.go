package dominio

import (
	"pos/backend/internal/shared/dinero"
)

// CostoUnitario devuelve el costo por unidad (o por kg) del ítem y si es
// estimado. Real si CostoReal; si no, ⌈precio × 10000 / (10000 + margen)⌉ (RN-17).
func CostoUnitario(it ItemOferta) (dinero.Centavos, bool, error) {
	if it.CostoReal {
		return it.CostoCentavos, false, nil
	}
	v, err := dinero.CostoEstimado(it.PrecioNormalCentavos, it.MargenEstimadoPB)
	if err != nil {
		return 0, true, err
	}
	return v, true, nil
}

// Evaluacion es el resultado del piso de margen y del simulador (RN-25, RF-85 b).
type Evaluacion struct {
	PrecioNormalCentavos          dinero.Centavos
	PrecioOfertaCentavos          dinero.Centavos
	DescuentoCentavos             dinero.Centavos
	CostoTotalCentavos            dinero.Centavos
	CostoEstimado                 bool
	MargenCentavos                dinero.Centavos
	MargenPB                      *dinero.PuntosBasicos // sobre costo; nil si el costo es 0
	MargenSinOfertaCentavos       dinero.Centavos
	MargenRequeridoCentavos       dinero.Centavos
	CumplePiso                    bool
	DescuentoMaximoSeguroCentavos dinero.Centavos
	VentasExtraCada100            *int64
	NoAlcanza                     bool
	Escalones                     []EscalonEvaluado // solo en una escalera
}

// Evaluar calcula el piso y el simulador sobre el conjunto mínimo de la oferta:
// 1 unidad (PRECIO), N (CANTIDAD), los ítems (COMBO) o disparadores y
// complemento (CRUZADA); una ESCALERA, 1 unidad por escalón (ver escalera.go); una CATEGORIA o un MONTO, el
// participante que menos deja (ver participantes.go). Un grupo de precio se evalúa como un producto. No valida la forma: eso es Validar.
func Evaluar(o Oferta) (Evaluacion, error) {
	switch o.Tipo {
	case TipoEscalera:
		return evaluarEscalera(o)
	case TipoCategoria, TipoMonto:
		return evaluarParticipantes(o)
	}
	o = o.ComoUno()
	var ev Evaluacion
	var complemento dinero.Centavos
	for _, it := range o.Items {
		cant := it.CantidadMilesimas
		switch o.Tipo {
		case TipoPrecio:
			cant = 1000
		case TipoCantidad:
			cant = dinero.Milesimas(o.CantidadMinima * 1000)
		}
		normal, err := dinero.ImporteLinea(it.PrecioNormalCentavos, cant)
		if err != nil {
			return ev, err
		}
		costo, est, err := CostoUnitario(it)
		if err != nil {
			return ev, err
		}
		c, err := dinero.ImporteLinea(costo, cant)
		if err != nil {
			return ev, err
		}
		ev.PrecioNormalCentavos += normal
		ev.CostoTotalCentavos += c
		ev.CostoEstimado = ev.CostoEstimado || est
		if it.Rol == RolComplemento {
			complemento += normal
		}
	}

	if o.Tipo == TipoCruzada {
		desc := o.DescuentoCentavos
		if o.DescuentoPB > 0 {
			v, err := dinero.MultiplicarDividirHaciaCero(int64(complemento), int64(o.DescuentoPB), 10_000)
			if err != nil {
				return ev, err
			}
			desc = dinero.Centavos(v)
		}
		ev.PrecioOfertaCentavos = ev.PrecioNormalCentavos - desc
	} else {
		ev.PrecioOfertaCentavos = o.PrecioCentavos
	}
	ev.DescuentoCentavos = ev.PrecioNormalCentavos - ev.PrecioOfertaCentavos
	ev.MargenCentavos = ev.PrecioOfertaCentavos - ev.CostoTotalCentavos
	ev.MargenSinOfertaCentavos = ev.PrecioNormalCentavos - ev.CostoTotalCentavos

	if ev.CostoTotalCentavos > 0 {
		pb, err := dinero.ProporcionPB(ev.MargenCentavos, ev.CostoTotalCentavos)
		if err != nil {
			return ev, err
		}
		ev.MargenPB = &pb
	}
	r, err := dinero.MargenRequerido(ev.CostoTotalCentavos, o.MargenMinimoPB)
	if err != nil {
		return ev, err
	}
	ev.MargenRequeridoCentavos = r
	ev.CumplePiso = ev.MargenCentavos >= ev.MargenRequeridoCentavos
	if seguro := ev.MargenSinOfertaCentavos - ev.MargenRequeridoCentavos; seguro > 0 {
		ev.DescuentoMaximoSeguroCentavos = seguro
	}

	return ev, ev.ventasExtra()
}

// ventasExtra llena cuánto más hay que vender cada 100 para ganar lo mismo que sin la oferta.
func (ev *Evaluacion) ventasExtra() error {
	if ev.MargenCentavos <= 0 {
		ev.NoAlcanza = true
		return nil
	}
	n, err := dinero.MultiplicarDividirHaciaArriba(100, int64(ev.MargenSinOfertaCentavos), int64(ev.MargenCentavos))
	if err != nil {
		return err
	}
	extra := n - 100
	ev.VentasExtraCada100 = &extra
	return nil
}
