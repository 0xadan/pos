// RF-57 RF-73 @PC-5 HU-11 HU-22 T-PC5-02: texto propuesto y vigencia escrita de la imagen de una oferta.
//
// API que dev-backend tiene que crear (ofertas/dominio/publicacion.go, funciones puras):
//
//	func TextoMensaje(rs []RenglonMensaje, comercio, direccion string, loc *time.Location) string
//	func TextoVigencia(desde, hasta time.Time, dias uint8, loc *time.Location) string
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
)

var ba = time.FixedZone("America/Argentina/Buenos_Aires", -3*3600)

// Del 18/12 00:00 BA al 20/12 23:59:59.999 BA (UTC-3), como lo guarda el ABM.
var (
	desde18 = time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	hasta20 = time.Date(2026, 12, 21, 2, 59, 59, int(999*time.Millisecond), time.UTC)
)

// RF-57 RF-73 HU-11 HU-22 (lámina P-WhatsApp): saludo, un renglón por oferta con su precio, vigencia y dirección.
func TestTextoMensaje(t *testing.T) {
	coca := dominio.RenglonMensaje{Nombre: "Coca-Cola 2,25 L", PrecioCentavos: 350000, Hasta: hasta20.AddDate(0, 0, 3)}
	yerba := dominio.RenglonMensaje{Nombre: "Yerba Playadito 1 kg", Lote: 2, PrecioCentavos: 840000, Hasta: hasta20}
	jamon := dominio.RenglonMensaje{Nombre: "Jamón cocido", PorKilo: true, PrecioCentavos: 1290000, Hasta: hasta20.AddDate(0, 0, 5)}
	combo := dominio.RenglonMensaje{Nombre: "Fernet + Coca", Varios: true, PrecioCentavos: 125050, Hasta: hasta20}
	// I54: ofertas que rigen solo algunos días (bit 0 = lunes).
	cocaMie, yerbaMie, jamonFinde := coca, yerba, jamon
	cocaMie.Dias, yerbaMie.Dias, jamonFinde.Dias = 1<<2, 1<<2, 1<<5|1<<6
	casos := []struct {
		nombre, comercio, direccion string
		rs                          []dominio.RenglonMensaje
		quiero                      string
	}{
		{"varias: la que vence primero manda", "El Molino", "Av. San Martín 1420", []dominio.RenglonMensaje{coca, yerba, jamon},
			"🛒 ¡Ofertas de la semana en El Molino!\n• Coca-Cola 2,25 L a $3.500\n• 2 × Yerba Playadito 1 kg por $8.400\n" +
				"• Jamón cocido a $12.900 el kilo\nHasta el 20/12 o hasta agotar stock.\n📍 Av. San Martín 1420"},
		{"una, sin comercio ni dirección", "", "", []dominio.RenglonMensaje{combo},
			"🛒 ¡Oferta de la semana!\n• Fernet + Coca por $1.250,50\nHasta el 20/12 o hasta agotar stock."},
		{"sin precio no inventa uno", "", "", []dominio.RenglonMensaje{{Nombre: "Viejo", Hasta: hasta20}},
			"🛒 ¡Oferta de la semana!\n• Viejo\nHasta el 20/12 o hasta agotar stock."},
		{"una por días: dice cuáles", "", "", []dominio.RenglonMensaje{yerbaMie},
			"🛒 ¡Oferta de la semana!\n• 2 × Yerba Playadito 1 kg por $8.400\nSolo los miércoles, hasta el 20/12 o hasta agotar stock."},
		{"varias con los mismos días: una sola vez", "", "", []dominio.RenglonMensaje{cocaMie, yerbaMie},
			"🛒 ¡Ofertas de la semana!\n• Coca-Cola 2,25 L a $3.500\n• 2 × Yerba Playadito 1 kg por $8.400\n" +
				"Solo los miércoles, hasta el 20/12 o hasta agotar stock."},
		{"varias con días distintos: en cada renglón", "", "", []dominio.RenglonMensaje{cocaMie, yerba, jamonFinde},
			"🛒 ¡Ofertas de la semana!\n• Coca-Cola 2,25 L a $3.500 (solo los miércoles)\n• 2 × Yerba Playadito 1 kg por $8.400\n" +
				"• Jamón cocido a $12.900 el kilo (solo los sábados y domingos)\nHasta el 20/12 o hasta agotar stock."},
		{"combo con el precio ya en el título: una sola vez", "", "", []dominio.RenglonMensaje{{Nombre: "Combo merienda a $2.300", Varios: true, PrecioCentavos: 230000, Hasta: hasta20}},
			"🛒 ¡Oferta de la semana!\n• Combo merienda a $2.300\nHasta el 20/12 o hasta agotar stock."},
		{"un precio que solo termina parecido no cuenta", "", "", []dominio.RenglonMensaje{{Nombre: "Combo de $12.300", Varios: true, PrecioCentavos: 230000, Hasta: hasta20}},
			"🛒 ¡Oferta de la semana!\n• Combo de $12.300 por $2.300\nHasta el 20/12 o hasta agotar stock."},
		{"venta cruzada: el descuento, nunca un total", "", "", []dominio.RenglonMensaje{{Nombre: "Hamburguesa + pan", Frase: "Llevando Hamburguesas y Pan: $300 menos en Manteca", Varios: true, PrecioCentavos: 960000, Hasta: hasta20}},
			"🛒 ¡Oferta de la semana!\n• Llevando Hamburguesas y Pan: $300 menos en Manteca\nHasta el 20/12 o hasta agotar stock."},
		{"ninguna", "El Molino", "", nil, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.TextoMensaje(c.rs, c.comercio, c.direccion, ba); got != c.quiero {
				t.Errorf("TextoMensaje =\n%q\nquiero\n%q", got, c.quiero)
			}
		})
	}
}

// RF-57: fechas dd/mm en hora argentina; el último día es el de hasta − 1 ms.
func TestTextoVigencia(t *testing.T) {
	ms := time.Millisecond
	casos := []struct {
		nombre       string
		desde, hasta time.Time
		quiero       string
		dias         uint8
	}{
		{"varios días", desde18, hasta20, "Válido del 18/12 al 20/12.", 0},
		{"mismo día: solo el", desde18, time.Date(2026, 12, 19, 2, 59, 59, int(999*ms), time.UTC), "Válido solo el 18/12.", 0},
		{"fin a las 23:59:59.999 BA", desde18, time.Date(2026, 12, 20, 2, 59, 59, int(999*ms), time.UTC), "Válido del 18/12 al 19/12.", 0},
		{"fin justo a las 00:00 BA no muestra el día siguiente", desde18, time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC), "Válido del 18/12 al 20/12.", 0},
		{"inicio 23:00 BA del día anterior (ya es día siguiente en UTC)", time.Date(2026, 12, 18, 2, 0, 0, 0, time.UTC), hasta20, "Válido del 17/12 al 20/12.", 0},
		{"cruce de año", time.Date(2026, 12, 30, 3, 0, 0, 0, time.UTC), time.Date(2027, 1, 3, 3, 0, 0, 0, time.UTC), "Válido del 30/12 al 02/01.", 0},
		{"por días: dice cuáles", desde18, hasta20, "Válido del 18/12 al 20/12, solo los sábados y domingos.", 1<<5 | 1<<6},
		{"un solo día: la fecha alcanza", desde18, time.Date(2026, 12, 19, 2, 59, 59, int(999*ms), time.UTC), "Válido solo el 18/12.", 1 << 4},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.TextoVigencia(c.desde, c.hasta, c.dias, ba); got != c.quiero {
				t.Errorf("TextoVigencia = %q; quiero %q", got, c.quiero)
			}
		})
	}
}
