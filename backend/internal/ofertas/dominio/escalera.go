package dominio

import (
	"slices"
	"strconv"
	"strings"

	"pos/backend/internal/shared/dinero"
)

// La oferta por escalera (RF-14, RN-31): de 1 a 3 escalones; todas las unidades llevan el precio del alcanzado.

// Escalon es un precio por unidad desde cierta cantidad de unidades.
type Escalon struct {
	CantidadDesde  int64
	PrecioCentavos dinero.Centavos
}

// EscalonEvaluado es el piso de margen de un escalón, por unidad.
type EscalonEvaluado struct {
	CantidadDesde        int64
	PrecioCentavos       dinero.Centavos
	MargenCentavos       dinero.Centavos
	MargenPB             *dinero.PuntosBasicos // sobre costo; nil si el costo es 0
	CumplePiso           bool
	PrecioMinimoCentavos dinero.Centavos
	VecesDecimas         *int64 // cuánto más hay que vender para ganar lo mismo: 13 = 1,3 veces; nil sin ganancia
}

const (
	maxEscalones = 3
	campoDesde   = "cantidad_desde"
	campoPrecio  = "precio_centavos"
)

func errorDeEscalon(i int, campo, mensaje string) error {
	return &Error{Codigo: CodigoDatosInvalidos, Mensaje: mensaje, Escalon: &i, Campo: campo}
}

// validarEscalera controla la forma de una escalera; lo común a todos los tipos ya lo miró Validar.
func (o Oferta) validarEscalera() error {
	for _, it := range o.Items {
		if it.TipoProducto == TipoProductoPesable {
			return datosInvalidos("Los productos por peso no van en una escalera.")
		}
	}
	if len(o.ComoUno().Items) != 1 {
		return datosInvalidos("Una escalera lleva un solo producto o un grupo.")
	}
	if o.DescuentoCentavos != 0 || o.DescuentoPB != 0 {
		return datosInvalidos(msgDescuento)
	}
	if o.PrecioCentavos != 0 || o.CantidadMinima != 0 {
		return datosInvalidos("Una escalera lleva el precio y la cantidad en cada escalón.")
	}
	if len(o.Escalones) == 0 {
		return datosInvalidos("Agregá al menos un escalón.")
	}
	if len(o.Escalones) > maxEscalones {
		return datosInvalidos("Hasta 3 escalones.")
	}
	for i, e := range o.Escalones {
		switch {
		case e.CantidadDesde < 2:
			return errorDeEscalon(i, campoDesde, "Cada escalón va desde 2 unidades.")
		case e.CantidadDesde > maxCantidadMinima:
			return errorDeEscalon(i, campoDesde, "Esa cantidad es demasiado grande.")
		case i > 0 && e.CantidadDesde <= o.Escalones[i-1].CantidadDesde:
			return errorDeEscalon(i, campoDesde, "Cada escalón tiene que pedir más unidades que el anterior.")
		case e.PrecioCentavos <= 0:
			return errorDeEscalon(i, campoPrecio, msgPrecio)
		case i > 0 && e.PrecioCentavos >= o.Escalones[i-1].PrecioCentavos:
			return errorDeEscalon(i, campoPrecio, "Cada escalón tiene que ser más barato que el anterior.")
		}
	}
	return nil
}

// menorPrecioNormal es el precio normal del producto o, en un grupo, el menor de los que se venden.
func (o Oferta) menorPrecioNormal() dinero.Centavos {
	var menor dinero.Centavos
	for _, it := range o.Items {
		if it.PrecioNormalCentavos > 0 && (menor == 0 || it.PrecioNormalCentavos < menor) {
			menor = it.PrecioNormalCentavos
		}
	}
	return menor
}

// ValidarContraPrecioNormal pide cada escalón menor al precio normal de hoy. Va aparte de Validar, que también corre
// sobre ofertas con ventas: el precio normal puede haber cambiado desde que se armaron.
func (o Oferta) ValidarContraPrecioNormal() error {
	if o.Tipo != TipoEscalera {
		return nil
	}
	normal := o.menorPrecioNormal()
	for i, e := range o.Escalones {
		if e.PrecioCentavos >= normal {
			return errorDeEscalon(i, campoPrecio, "El precio de cada escalón tiene que ser menor al normal ("+
				dinero.FormatearPantalla(normal)+").")
		}
	}
	return nil
}

// textoEscalones dice los escalones al cliente, «2 o más a $1.750 c/u, 3 o más a…»; marca envuelve cada precio (la
// negrita de WhatsApp).
func textoEscalones(escalones []Escalon, marca string) string {
	textos := make([]string, len(escalones))
	for i, e := range escalones {
		textos[i] = strconv.FormatInt(e.CantidadDesde, 10) + " o más a " + marca + dinero.FormatearPantalla(e.PrecioCentavos) + marca + " c/u"
	}
	return strings.Join(textos, ", ")
}

// TicketsEscalon es cuántos tickets llevaron desde esa cantidad sin llegar a la siguiente.
type TicketsEscalon struct {
	CantidadDesde int64
	Tickets       int
}

// TicketsPorEscalon reparte los tickets de una escalera por el escalón que alcanzaron sus unidades (RF-93): la primera
// fila, desde 1, son los que no llegaron a ninguno. Van todas las filas, también las vacías.
func TicketsPorEscalon(escalones []Escalon, unidadesPorTicket []int64) []TicketsEscalon {
	out := []TicketsEscalon{{CantidadDesde: 1}}
	for _, e := range escalones {
		out = append(out, TicketsEscalon{CantidadDesde: e.CantidadDesde})
	}
	for _, u := range unidadesPorTicket {
		i := 0
		for i+1 < len(out) && u >= out[i+1].CantidadDesde {
			i++
		}
		out[i].Tickets++
	}
	return out
}

// precioMasBarato es el del escalón más barato (0 = sin escalones).
func (o Oferta) precioMasBarato() dinero.Centavos {
	if len(o.Escalones) == 0 {
		return 0
	}
	return slices.MinFunc(o.Escalones, func(a, b Escalon) int { return int(a.PrecioCentavos - b.PrecioCentavos) }).PrecioCentavos
}

// evaluarEscalera mira cada escalón por unidad; en un grupo, con el mayor costo y el menor precio normal. La evaluación
// general es la del más barato y cumple el piso solo si cumplen todos.
func evaluarEscalera(o Oferta) (Evaluacion, error) {
	var ev Evaluacion
	var costo dinero.Centavos
	for _, it := range o.Items {
		if o.DeGrupo() && it.PrecioNormalCentavos <= 0 { // dado de baja: no se vende
			continue
		}
		c, estimado, err := CostoUnitario(it)
		if err != nil {
			return ev, err
		}
		costo = max(costo, c)
		ev.CostoEstimado = ev.CostoEstimado || estimado
	}
	normal := o.menorPrecioNormal()
	requerido, err := dinero.MargenRequerido(costo, o.MargenMinimoPB)
	if err != nil {
		return ev, err
	}
	ev.PrecioNormalCentavos, ev.CostoTotalCentavos = normal, costo
	ev.MargenSinOfertaCentavos, ev.MargenRequeridoCentavos = normal-costo, requerido
	ev.CumplePiso = true
	barato := o.precioMasBarato()
	for _, e := range o.Escalones {
		x := EscalonEvaluado{CantidadDesde: e.CantidadDesde, PrecioCentavos: e.PrecioCentavos,
			MargenCentavos: e.PrecioCentavos - costo, PrecioMinimoCentavos: costo + requerido}
		x.CumplePiso = x.MargenCentavos >= requerido
		if costo > 0 {
			pb, err := dinero.ProporcionPB(x.MargenCentavos, costo)
			if err != nil {
				return ev, err
			}
			x.MargenPB = &pb
		}
		if x.MargenCentavos > 0 {
			veces, err := dinero.MultiplicarDividir(int64(ev.MargenSinOfertaCentavos), 10, int64(x.MargenCentavos))
			if err != nil {
				return ev, err
			}
			x.VecesDecimas = &veces
		}
		ev.CumplePiso = ev.CumplePiso && x.CumplePiso
		ev.Escalones = append(ev.Escalones, x)
		if e.PrecioCentavos == barato {
			ev.PrecioOfertaCentavos, ev.MargenCentavos, ev.MargenPB = x.PrecioCentavos, x.MargenCentavos, x.MargenPB
		}
	}
	ev.DescuentoCentavos = ev.PrecioNormalCentavos - ev.PrecioOfertaCentavos
	if seguro := ev.MargenSinOfertaCentavos - requerido; seguro > 0 {
		ev.DescuentoMaximoSeguroCentavos = seguro
	}
	return ev, ev.ventasExtra()
}
