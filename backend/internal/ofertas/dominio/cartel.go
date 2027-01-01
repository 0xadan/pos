package dominio

import (
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Cartel son los textos de un cartel A4 de oferta (RF-16). La maqueta es de otro módulo.
type Cartel struct {
	Comercio  string
	Titulo    string
	Productos []string
	Destacado string
	Detalle   string
	Vigencia  string
}

// llevandoDesde es «llevando $30.000 o más», de la oferta por monto.
func llevandoDesde(monto dinero.Centavos) string {
	return "llevando " + dinero.FormatearPantalla(monto) + " o más"
}

// FraseMonto es «*5 % menos* llevando $30.000 o más, en productos participantes», el renglón de WhatsApp.
func FraseMonto(descuento dinero.PuntosBasicos, monto dinero.Centavos) string {
	return "*" + FormatearPorcentaje(descuento) + " menos* " + llevandoDesde(monto) + ", " + EnProductosParticipantes
}

// EnProductosParticipantes es lo que dicen el cartel y WhatsApp de una oferta en porcentaje (RF-16).
const EnProductosParticipantes = "en productos participantes"

// FraseCategoria es «*10 % menos* en Lácteos, en productos participantes», el renglón de WhatsApp: sin precios.
func FraseCategoria(descuento dinero.PuntosBasicos, categoria string) string {
	return "*" + FormatearPorcentaje(descuento) + " menos* en " + categoria + ", " + EnProductosParticipantes
}

// ArmarCartel arma los textos del cartel según el tipo de oferta. Pura: sin base ni reloj.
func ArmarCartel(o Oferta, comercio string, zona *time.Location) (Cartel, error) {
	o = o.ComoUno()
	c := Cartel{Comercio: comercio, Titulo: o.Titulo, Vigencia: vigenciaCartel(o, zona)}
	for _, it := range o.Items {
		c.Productos = append(c.Productos, textoProducto(it))
	}
	switch o.Tipo {
	case TipoPrecio, TipoCombo:
		c.Destacado = dinero.FormatearPantalla(o.PrecioCentavos)
		if o.PorKilo() {
			c.Productos, c.Destacado = []string{o.Items[0].Nombre}, c.Destacado+" el kilo"
		}
	case TipoCantidad:
		c.Destacado = fmt.Sprintf("%d x %s", o.CantidadMinima, dinero.FormatearPantalla(o.PrecioCentavos))
	case TipoEscalera:
		c.Destacado = textoEscalones(o.Escalones, "")
		if len(o.Items) > 0 {
			c.Detalle = "Llevando 1: " + dinero.FormatearPantalla(o.Items[0].PrecioNormalCentavos)
		}
	case TipoCategoria: // sin precios; el nombre de la categoría lo suma el servicio
		c.Destacado, c.Detalle = FormatearPorcentaje(o.DescuentoPB)+" menos", EnProductosParticipantes
	case TipoMonto:
		c.Destacado = FormatearPorcentaje(o.DescuentoPB) + " menos"
		c.Detalle = llevandoDesde(o.MontoMinimoCentavos) + ", " + EnProductosParticipantes
	case TipoCruzada:
		t := TextosDeCruzada(o)
		c.Destacado, c.Detalle = t.Menos, t.Frase()
	default:
		return Cartel{}, fmt.Errorf("cartel: tipo de oferta desconocido %q", o.Tipo)
	}
	return c, nil
}

// TextosCruzada son las partes escritas de una venta cruzada: qué hay que llevar, cuánto menos y en qué producto.
// Nunca un precio total: la suma de los productos no es un precio que se ofrezca.
type TextosCruzada struct {
	Lleva, Menos, En string
}

// Frase es «Llevando A y B: $300 menos en C», igual en el cartel y en WhatsApp.
func (t TextosCruzada) Frase() string {
	return "Llevando " + t.Lleva + ": " + t.Menos + " en " + t.En
}

// TextosDeCruzada arma las partes de una venta cruzada.
func TextosDeCruzada(o Oferta) TextosCruzada {
	menos := FormatearPorcentaje(o.DescuentoPB) + " menos"
	if o.DescuentoCentavos > 0 {
		menos = dinero.FormatearPantalla(o.DescuentoCentavos) + " menos"
	}
	var disp, comp []string
	for _, it := range o.Items {
		if it.Rol == RolComplemento {
			comp = append(comp, textoProducto(it))
		} else {
			disp = append(disp, textoProducto(it))
		}
	}
	return TextosCruzada{Lleva: unir(disp), Menos: menos, En: unir(comp)}
}

// unir une con «, » y « y » antes del último.
func unir(xs []string) string {
	if len(xs) < 2 {
		return strings.Join(xs, "")
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " y " + xs[len(xs)-1]
}

func textoProducto(it ItemOferta) string {
	if it.TipoProducto == TipoProductoPesable {
		return textoPesable(it)
	}
	if it.CantidadMilesimas == 1000 {
		return it.Nombre
	}
	return decimal(int64(it.CantidadMilesimas)) + " x " + it.Nombre
}

func vigenciaCartel(o Oferta, zona *time.Location) string {
	const formato = "02/01/2006"
	d, h := o.VigenciaDesde.In(zona).Format(formato), ultimoDiaVigencia(o.VigenciaHasta, zona).Format(formato)
	texto := "Del " + d + " al " + h
	if d == h {
		texto = "Válida el " + d
	}
	if ds := textoDias(o.DiasSemana); ds != "" {
		texto += ", " + ds
	}
	return texto
}
