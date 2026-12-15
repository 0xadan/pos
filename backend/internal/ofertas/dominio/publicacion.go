package dominio

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// TextoPropuesto arma el texto de la oferta por plantilla fija, sin IA (RF-57, RF-73):
// título, descripción según el tipo y vigencia, en tres líneas.
func TextoPropuesto(o Oferta, loc *time.Location) string {
	precio := dinero.FormatearPantalla(o.PrecioCentavos)
	var desc string
	switch o.Tipo {
	case TipoPrecio:
		desc = nombreItem(o.Items, 0) + " a " + precio + "."
	case TipoCantidad:
		desc = strconv.FormatInt(o.CantidadMinima, 10) + " " + nombreItem(o.Items, 0) + " por " + precio + "."
	case TipoCombo:
		desc = strings.Join(textosItems(o.Items, ""), " + ") + " por " + precio + "."
	case TipoCruzada:
		menos := dinero.FormatearPantalla(o.DescuentoCentavos)
		if o.DescuentoPB != 0 {
			menos = porcentajeTexto(o.DescuentoPB)
		}
		desc = "Llevando " + strings.Join(textosItems(o.Items, RolDisparador), " + ") + ", " +
			strings.Join(textosItems(o.Items, RolComplemento), " + ") + " con " + menos + " menos."
	}
	return "¡Oferta! " + o.Titulo + "\n" + desc + "\n" + TextoVigencia(o.VigenciaDesde, o.VigenciaHasta, loc)
}

// TextoVigencia escribe la vigencia en hora local: el último día es el de hasta − 1 ms.
func TextoVigencia(desde, hasta time.Time, loc *time.Location) string {
	d := desde.In(loc)
	h := hasta.Add(-time.Millisecond).In(loc)
	if d.Year() == h.Year() && d.YearDay() == h.YearDay() {
		return "Válido solo el " + d.Format("02/01") + "."
	}
	return "Válido del " + d.Format("02/01") + " al " + h.Format("02/01") + "."
}

func nombreItem(items []ItemOferta, i int) string {
	if i >= len(items) {
		return ""
	}
	return items[i].Nombre
}

// textosItems describe los ítems del rol dado ("" = todos).
func textosItems(items []ItemOferta, rol Rol) []string {
	var out []string
	for _, it := range items {
		if rol == "" || it.Rol == rol {
			out = append(out, textoItem(it))
		}
	}
	return out
}

func textoItem(it ItemOferta) string {
	if it.TipoProducto == TipoProductoPesable {
		g := int64(it.CantidadMilesimas)
		if g < 1000 {
			return fmt.Sprintf("%d g de %s", g, it.Nombre)
		}
		return decimal(g) + " kg de " + it.Nombre
	}
	if it.CantidadMilesimas == 1000 {
		return it.Nombre
	}
	return decimal(int64(it.CantidadMilesimas)) + " " + it.Nombre
}

// decimal escribe n milésimas con coma y sin ceros finales.
func decimal(n int64) string {
	ent, frac := n/1000, n%1000
	if frac == 0 {
		return strconv.FormatInt(ent, 10)
	}
	return strconv.FormatInt(ent, 10) + "," + strings.TrimRight(fmt.Sprintf("%03d", frac), "0")
}

func porcentajeTexto(pb dinero.PuntosBasicos) string {
	ent, dec := int64(pb)/100, int64(pb)%100
	if dec == 0 {
		return strconv.FormatInt(ent, 10) + " %"
	}
	return strconv.FormatInt(ent, 10) + "," + strings.TrimRight(fmt.Sprintf("%02d", dec), "0") + " %"
}
