package dominio

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// RenglonMensaje es una oferta dentro del mensaje de WhatsApp.
type RenglonMensaje struct {
	// Nombre es el del producto, o el título de la oferta si lleva varios.
	Nombre string
	// Frase reemplaza al nombre y al precio en una venta cruzada («Llevando A: $300 menos en B»).
	Frase string
	// Escalones es de una escalera: van después del nombre, en lugar del precio.
	Escalones []Escalon
	// Lote es cuántas unidades hay que llevar (0 = una sola cosa); Varios, que la oferta junta productos.
	Lote           int64
	Varios         bool
	PorKilo        bool
	PrecioCentavos dinero.Centavos
	// Precio100Centavos es el de los 100 g en una oferta por kilo de fiambrería (0 = solo el kilo), como en el cartel.
	Precio100Centavos dinero.Centavos
	Hasta             time.Time
	// Dias es la máscara de días en que rige (0 = todos).
	Dias uint8
}

// TextoMensaje arma el texto para WhatsApp por plantilla fija, sin IA (RF-57, RF-73; lámina P-WhatsApp): saludo con el
// nombre del local, un renglón por oferta con su precio, hasta cuándo vale (la que vence primero) y la dirección.
// Los días en que rige van una sola vez al final si son los mismos en todas; si no, en el renglón de cada una.
func TextoMensaje(rs []RenglonMensaje, comercio, direccion string, loc *time.Location) string {
	if len(rs) == 0 {
		return ""
	}
	saludo := "🛒 ¡Ofertas de la semana"
	if len(rs) == 1 {
		saludo = "🛒 ¡Oferta de la semana"
	}
	if comercio != "" {
		saludo += " en " + comercio
	}
	lineas := []string{saludo + "!"}
	hasta := rs[0].Hasta
	mismosDias := !slices.ContainsFunc(rs, func(r RenglonMensaje) bool { return r.Dias != rs[0].Dias })
	for _, r := range rs {
		l := "• "
		if r.Lote > 0 {
			l += strconv.FormatInt(r.Lote, 10) + " × "
		}
		if r.Frase != "" {
			l += r.Frase
		} else {
			l += r.Nombre
		}
		if len(r.Escalones) > 0 {
			l += ": " + textoEscalones(r.Escalones, "*")
		} else if r.PrecioCentavos > 0 && r.Frase == "" && !terminaEnPrecio(r.Nombre, r.PrecioCentavos) {
			prep := " a "
			if r.Lote > 0 || r.Varios {
				prep = " por "
			}
			l += prep
			if r.Precio100Centavos > 0 {
				l += dinero.FormatearPantalla(r.Precio100Centavos) + " los 100 g · "
			}
			l += dinero.FormatearPantalla(r.PrecioCentavos)
			if r.PorKilo {
				l += " el kilo"
			}
		}
		if ds := textoDias(r.Dias); ds != "" && !mismosDias {
			l += " (solo los " + ds + ")"
		}
		lineas = append(lineas, l)
		if r.Hasta.Before(hasta) {
			hasta = r.Hasta
		}
	}
	vale := "Hasta el "
	if ds := textoDias(rs[0].Dias); ds != "" && mismosDias {
		vale = "Solo los " + ds + ", hasta el "
	}
	lineas = append(lineas, vale+ultimoDiaVigencia(hasta, loc).Format("02/01")+" o hasta agotar stock.")
	if direccion != "" {
		lineas = append(lineas, "📍 "+direccion)
	}
	return strings.Join(lineas, "\n")
}

// terminaEnPrecio dice si el nombre ya termina con ese precio, para no escribirlo dos veces.
func terminaEnPrecio(nombre string, precio dinero.Centavos) bool {
	return strings.HasSuffix(strings.TrimRight(nombre, " ."), dinero.FormatearPantalla(precio))
}

// TextoVigencia escribe la vigencia en hora local: el último día es el de hasta − 1 ms. Con días elegidos, los nombra.
func TextoVigencia(desde, hasta time.Time, dias uint8, loc *time.Location) string {
	d := desde.In(loc)
	h := ultimoDiaVigencia(hasta, loc)
	if d.Year() == h.Year() && d.YearDay() == h.YearDay() {
		return "Válido solo el " + d.Format("02/01") + "."
	}
	texto := "Válido del " + d.Format("02/01") + " al " + h.Format("02/01")
	if ds := textoDias(dias); ds != "" {
		texto += ", solo los " + ds
	}
	return texto + "."
}

// decimal escribe n milésimas con coma y sin ceros finales.
func decimal(n int64) string {
	ent, frac := n/1000, n%1000
	if frac == 0 {
		return strconv.FormatInt(ent, 10)
	}
	return strconv.FormatInt(ent, 10) + "," + strings.TrimRight(fmt.Sprintf("%03d", frac), "0")
}
