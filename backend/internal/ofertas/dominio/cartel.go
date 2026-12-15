package dominio

import (
	"fmt"
	"strconv"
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

// ArmarCartel arma los textos del cartel según el tipo de oferta. Pura: sin base ni reloj.
func ArmarCartel(o Oferta, comercio string, zona *time.Location) (Cartel, error) {
	c := Cartel{Comercio: comercio, Titulo: o.Titulo, Vigencia: vigenciaCartel(o, zona)}
	for _, it := range o.Items {
		c.Productos = append(c.Productos, textoProducto(it))
	}
	switch o.Tipo {
	case TipoPrecio, TipoCombo:
		c.Destacado = dinero.FormatearPantalla(o.PrecioCentavos)
	case TipoCantidad:
		c.Destacado = fmt.Sprintf("%d x %s", o.CantidadMinima, dinero.FormatearPantalla(o.PrecioCentavos))
	case TipoCruzada:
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
		c.Destacado = menos
		c.Detalle = "Llevando " + unir(disp) + ": " + menos + " en " + unir(comp)
	default:
		return Cartel{}, fmt.Errorf("cartel: tipo de oferta desconocido %q", o.Tipo)
	}
	return c, nil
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
		if it.CantidadMilesimas >= 1000 {
			return decimal(int64(it.CantidadMilesimas), 3) + " kg de " + it.Nombre
		}
		return strconv.FormatInt(int64(it.CantidadMilesimas), 10) + " g de " + it.Nombre
	}
	if it.CantidadMilesimas == 1000 {
		return it.Nombre
	}
	return decimal(int64(it.CantidadMilesimas), 3) + " x " + it.Nombre
}

// decimal escribe v / 10^dec con coma y sin ceros sobrantes.
func decimal(v int64, dec int) string {
	div := int64(1)
	for range dec {
		div *= 10
	}
	txt := strconv.FormatInt(v/div, 10)
	if r := v % div; r != 0 {
		frac := strings.TrimRight(fmt.Sprintf("%0*d", dec, r), "0")
		txt += "," + frac
	}
	return txt
}

func vigenciaCartel(o Oferta, zona *time.Location) string {
	const formato = "02/01/2006"
	d, h := o.VigenciaDesde.In(zona).Format(formato), o.VigenciaHasta.In(zona).Format(formato)
	if d == h {
		return "Válida el " + d
	}
	return "Del " + d + " al " + h
}
