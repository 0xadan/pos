package dominio

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// TextoPropuesto arma el texto de la oferta por plantilla fija, sin IA (RF-57, RF-73):
// título y vigencia, en dos líneas.
func TextoPropuesto(o Oferta, loc *time.Location) string {
	return "¡Oferta! " + o.Titulo + "\n" + TextoVigencia(o.VigenciaDesde, o.VigenciaHasta, loc)
}

// TextoVigencia escribe la vigencia en hora local: el último día es el de hasta − 1 ms.
func TextoVigencia(desde, hasta time.Time, loc *time.Location) string {
	d := desde.In(loc)
	h := ultimoDiaVigencia(hasta, loc)
	if d.Year() == h.Year() && d.YearDay() == h.YearDay() {
		return "Válido solo el " + d.Format("02/01") + "."
	}
	return "Válido del " + d.Format("02/01") + " al " + h.Format("02/01") + "."
}

// decimal escribe n milésimas con coma y sin ceros finales.
func decimal(n int64) string {
	ent, frac := n/1000, n%1000
	if frac == 0 {
		return strconv.FormatInt(ent, 10)
	}
	return strconv.FormatInt(ent, 10) + "," + strings.TrimRight(fmt.Sprintf("%03d", frac), "0")
}
