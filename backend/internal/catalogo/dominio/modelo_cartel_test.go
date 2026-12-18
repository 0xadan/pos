// RF-16 (T-DIS-14, propuesta 0060, ADR 0078): el validador de modelos de cartel es el mismo de las
// etiquetas (RF-15, CP-76) con otras marcas: {{precio}} es obligatoria y {{nombre}} no.
package dominio_test

import (
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

// svgCartel arma un SVG de cartel de 576 x 800 con el cuerpo dado.
func svgCartel(cuerpo string) string {
	return svgConCabecera(`viewBox="0 0 576 800" width="576" height="800"`, cuerpo)
}

const precioCartel = `<text x="288" y="500" text-anchor="middle" font-family="Liberation Sans" font-size="180" fill="black">{{precio}}</text>`

// RF-16: lo que se acepta y lo que se rechaza, igual que en las etiquetas.
func TestValidarSVGCartel(t *testing.T) {
	todas := `<text x="10" y="60" font-size="40" fill="black">{{nombre}}</text>` +
		`<text x="10" y="120" font-size="20" fill="black">{{presentacion}} {{comercio}} {{condicion}}</text>` +
		`<text x="10" y="600" font-size="30" fill="black">Antes {{precio_antes}} · Ahorrás {{ahorro}} ({{porcentaje}})</text>` +
		`<text x="10" y="650" font-size="20" fill="black">{{precio_kilo}} {{precio_100g}}</text>` +
		`<text x="10" y="690" font-size="20" fill="black">{{precio_litro}} {{precio_100ml}}</text>` +
		`<text x="10" y="730" font-size="20" fill="black">{{vigencia}}</text>` +
		`<rect id="codigo_barras" x="100" y="740" width="376" height="50" fill="white"/>`
	casos := []struct {
		nombre string
		svg    string
		codigo string // "" = válido
	}{
		{"válido solo con el precio", svgCartel(precioCartel), ""},
		{"válido con todas las marcas", svgCartel(precioCartel + todas), ""},
		{"sin precio", svgCartel(`<text x="10" y="60" font-size="40" fill="black">{{nombre}}</text>`), "svg_sin_precio"},
		{"marca de etiqueta que el cartel no usa", svgCartel(precioCartel + `<text x="1" y="790" font-size="9" fill="black">{{antes}}</text>`), "svg_marca_desconocida"},
		{"marca desconocida", svgCartel(precioCartel + `<text x="1" y="790" font-size="9" fill="black">{{descuento}}</text>`), "svg_marca_desconocida"},
		{"enlace externo", svgCartel(precioCartel + `<rect x="0" y="0" width="5" height="5" href="https://x.com/a.png"/>`), "svg_enlace"},
		{"imagen", svgCartel(precioCartel + `<image x="0" y="0" width="5" height="5"/>`), "svg_enlace"},
		{"url() en un relleno", svgCartel(precioCartel + `<rect x="0" y="0" width="5" height="5" fill="url(#a)"/>`), "svg_enlace"},
		{"script", svgCartel(precioCartel + `<script>alert(1)</script>`), "svg_no_permitido"},
		{"color", svgCartel(precioCartel + `<rect x="0" y="0" width="5" height="5" fill="red"/>`), "svg_color"},
		{"ancho distinto", svgConCabecera(`viewBox="0 0 400 800"`, precioCartel), "svg_ancho"},
		{"precio gris o chico", svgCartel(`<text x="10" y="500" font-size="6" fill="black">{{precio}}</text>`), "svg_precio_ilegible"},
		{"precio por litro fuera del papel", svgCartel(precioCartel + `<text x="10" y="900" font-size="20" fill="black">{{precio_litro}}</text>`), "svg_precio_ilegible"},
		{"nombre con otro texto", svgCartel(precioCartel + `<text x="10" y="60" font-size="40" fill="black">Oferta {{nombre}}</text>`), "svg_sin_nombre"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a, err := dominio.ValidarSVGCartel([]byte(c.svg))
			if c.codigo == "" {
				if err != nil {
					t.Fatalf("lo rechazó: %v", err)
				}
				if a.AltoPx != 800 || !slices.Contains(a.Marcas, "precio") || !strings.Contains(string(a.SVG), "{{precio}}") {
					t.Errorf("análisis = %+v", a)
				}
				return
			}
			if err == nil {
				t.Fatal("lo aceptó")
			}
			if got := codigoSVG(t, err); got != c.codigo {
				t.Errorf("código = %s; quiero %s", got, c.codigo)
			}
		})
	}
}

// RF-16: el código de barras del cartel usa el mismo recuadro que la etiqueta; el mismo SVG de etiqueta
// (con nombre y precio) sirve de cartel, y uno de cartel sin nombre no sirve de etiqueta.
func TestValidarSVGCartel_MismoValidador(t *testing.T) {
	a, err := dominio.ValidarSVGCartel([]byte(svgCartel(precioCartel + `<rect id="codigo_barras" x="100" y="700" width="376" height="80" fill="white"/>`)))
	if err != nil || !a.TieneCodigoBarras {
		t.Fatalf("código de barras: %+v %v", a, err)
	}
	etiqueta := svgDe(nombreOK + precioOK)
	if _, err := dominio.ValidarSVGCartel([]byte(etiqueta)); err != nil {
		t.Errorf("un modelo de etiqueta con nombre y precio tiene que servir de cartel: %v", err)
	}
	if _, err := dominio.ValidarSVGModelo([]byte(svgCartel(precioCartel))); codigoSVG(t, err) != "svg_sin_nombre" {
		t.Errorf("la etiqueta sigue exigiendo el nombre: %v", err)
	}
}
