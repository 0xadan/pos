// Package cartel maqueta el cartel A4 de una oferta sobre shared/pdf (RF-16, ADR 0061):
// una hoja vertical, todo centrado, sin foto ni logo. Lo que no entra se corta con «…»:
// nada se sale de los márgenes ni de la hoja.
package cartel

import (
	"strings"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/pdf"
)

const (
	margen    = 40
	anchoUtil = pdf.AnchoA4 - 2*margen // 515 pt
	elipsis   = "…"
)

// Generar devuelve el PDF A4 (una página) del cartel.
func Generar(c dominio.Cartel) ([]byte, error) {
	d := pdf.Nuevo()
	p := d.Pagina()

	if c.Comercio != "" {
		linea(p, 780, pdf.Normal, 22, 12, c.Comercio)
	}
	// Título: Bold 54 → 28, hasta 3 líneas, zona entre y=730 y y=590.
	bloque(p, 730, pdf.Negrita, 54, 28, 3, c.Titulo)

	productos(p, c.Productos)

	// Destacado: Bold 150 → hasta que entre en una línea.
	linea(p, 330, pdf.Negrita, 150, 30, c.Destacado)
	if c.Detalle != "" {
		bloque(p, 270, pdf.Negrita, 30, 16, 3, c.Detalle)
	}
	linea(p, 60, pdf.Normal, 22, 12, c.Vigencia)
	return d.Bytes(), nil
}

// centrado escribe una línea centrada en el ancho útil.
func centrado(p *pdf.Pagina, y int, f pdf.Fuente, puntos int, texto string) {
	x := margen + (anchoUtil*1000-pdf.Ancho(f, puntos, texto))/2000
	p.Texto(x, y, f, puntos, texto)
}

// linea escribe una sola línea: baja el tamaño hasta que entre; en el mínimo la corta con «…».
func linea(p *pdf.Pagina, y int, f pdf.Fuente, max, min int, texto string) {
	if texto == "" {
		return
	}
	pt := max
	for pt > min && pdf.Ancho(f, pt, texto) > anchoUtil*1000 {
		pt -= 2
	}
	centrado(p, y, f, pt, cortar(f, pt, texto))
}

// bloque escribe un texto en hasta maxLineas líneas; la primera tiene su base en yTope.
func bloque(p *pdf.Pagina, yTope int, f pdf.Fuente, max, min, maxLineas int, texto string) {
	if texto == "" {
		return
	}
	// Primero se prefiere una sola línea (bajando el tamaño); si no entra, se reparte en líneas.
	pt := max
	lineas := partir(f, pt, texto)
	for _, tope := range []int{1, maxLineas} {
		pt = max
		lineas = partir(f, pt, texto)
		for len(lineas) > tope && pt > min {
			pt -= 2
			lineas = partir(f, pt, texto)
		}
		if len(lineas) <= tope {
			break
		}
	}
	if len(lineas) > maxLineas {
		lineas = lineas[:maxLineas]
		lineas[maxLineas-1] = cortar(f, pt, lineas[maxLineas-1]+" "+elipsis)
	}
	paso := pt * 11 / 10
	for i, l := range lineas {
		centrado(p, yTope-i*paso, f, pt, l)
	}
}

// productos: lista centrada de Helvetica 26 → 14 en la zona y=560..430.
func productos(p *pdf.Pagina, ps []string) {
	const tope, zona = 560, 150
	pt := 26
	for pt > 14 && len(ps)*(pt*5/4) > zona {
		pt -= 2
	}
	paso := pt * 5 / 4
	n := min(len(ps), zona/paso)
	for i := range n {
		t := ps[i]
		if i == n-1 && n < len(ps) {
			t += " " + elipsis
		}
		centrado(p, tope-i*paso, pdf.Normal, pt, cortar(pdf.Normal, pt, t))
	}
}

// partir corta el texto en líneas de hasta anchoUtil, por palabras (y por letras si una palabra no entra).
func partir(f pdf.Fuente, pt int, texto string) []string {
	var lineas []string
	actual := ""
	entra := func(s string) bool { return pdf.Ancho(f, pt, s) <= anchoUtil*1000 }
	for _, pal := range strings.Fields(texto) {
		for !entra(pal) { // palabra más ancha que la línea: se parte por letras
			if actual != "" {
				lineas, actual = append(lineas, actual), ""
			}
			r := []rune(pal)
			k := 1
			for k < len(r) && entra(string(r[:k+1])) {
				k++
			}
			lineas = append(lineas, string(r[:k]))
			pal = string(r[k:])
		}
		switch {
		case pal == "":
		case actual == "":
			actual = pal
		case entra(actual + " " + pal):
			actual += " " + pal
		default:
			lineas, actual = append(lineas, actual), pal
		}
	}
	if actual != "" {
		lineas = append(lineas, actual)
	}
	return lineas
}

// cortar deja el texto en el ancho útil; si no entra, lo acorta y agrega «…».
func cortar(f pdf.Fuente, pt int, texto string) string {
	if pdf.Ancho(f, pt, texto) <= anchoUtil*1000 {
		return texto
	}
	r := []rune(strings.TrimSuffix(texto, elipsis))
	for len(r) > 0 {
		r = r[:len(r)-1]
		t := strings.TrimRight(string(r), " ") + elipsis
		if pdf.Ancho(f, pt, t) <= anchoUtil*1000 {
			return t
		}
	}
	return elipsis
}
