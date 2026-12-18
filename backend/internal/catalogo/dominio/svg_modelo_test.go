// RF-15 CP-76 (T-PC6-21, tanda 1): validador de SVG de modelos de etiqueta del
// Dueño (lista blanca, plan «Diseño > Validador» y ajustes A1, A4, A6).
//
// Contrato asumido (catalogo/dominio):
//
//	type Analisis struct { AltoPx int; ParaPesables bool; Marcas []string; TieneCodigoBarras bool; Avisos []string; SVG []byte }
//	func ValidarSVGModelo(svg []byte) (Analisis, error) // error: *dominio.Error con Codigo svg_* o modelo_muy_grande
//
// Analisis.SVG es el documento re-serializado desde el árbol validado.
package dominio_test

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

const (
	nombreOK = `<text x="10" y="40" font-family="Liberation Sans" font-size="28" fill="black">{{nombre}}</text>`
	precioOK = `<text x="10" y="120" font-family="Liberation Sans" font-size="64" fill="black">{{precio}}</text>`
)

// svgDe arma un SVG de 576 x 200 con el cuerpo dado.
func svgDe(cuerpo string) string {
	return svgConCabecera(`viewBox="0 0 576 200" width="576" height="200"`, cuerpo)
}

func svgConCabecera(attrs, cuerpo string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" ` + attrs + `>` + cuerpo + `</svg>`
}

func codigoSVG(t *testing.T, err error) string {
	t.Helper()
	var e *dominio.Error
	if !errors.As(err, &e) {
		t.Fatalf("error = %v (%T); quiero *dominio.Error", err, err)
	}
	return e.Codigo
}

// RF-15 CP-76: lo que se acepta y lo que se rechaza, con un código por motivo.
func TestValidarSVGModelo(t *testing.T) {
	validoConPesable := nombreOK + precioOK +
		`<text x="10" y="150" font-size="20" fill="black">{{precio_kilo}}</text><text x="300" y="150" font-size="20" fill="black">{{precio_100g}}</text>`
	casos := []struct {
		nombre string
		svg    string
		codigo string // "" = válido; "svg_*" = cualquier código svg_
	}{
		{"válido", svgDe(`<rect x="0" y="0" width="576" height="200" fill="white"/>` + nombreOK + precioOK), ""},
		{"válido con todas las marcas", svgDe(validoConPesable + `<text x="10" y="180" font-size="12" fill="black">{{antes}} {{fecha}}</text>`), ""},
		{"sin precio", svgDe(nombreOK), "svg_sin_precio"},
		{"sin nombre", svgDe(precioOK), "svg_sin_nombre"},
		{"marca desconocida", svgDe(nombreOK + precioOK + `<text x="1" y="190" font-size="9" fill="black">{{descuento}}</text>`), "svg_marca_desconocida"},
		{"href externo", svgDe(nombreOK + precioOK + `<rect x="0" y="0" width="5" height="5" href="http://x.com/a.png"/>`), "svg_enlace"},
		{"xlink:href", svgConCabecera(`xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 576 200"`, nombreOK+precioOK+
			`<rect x="0" y="0" width="5" height="5" xlink:href="http://x.com"/>`), "svg_enlace"},
		{"url() en fill", svgDe(nombreOK + precioOK + `<rect x="0" y="0" width="5" height="5" fill="url(#g)"/>`), "svg_enlace"},
		{"image", svgDe(nombreOK + precioOK + `<image x="0" y="0" width="5" height="5"/>`), "svg_enlace"},
		{"script", svgDe(nombreOK + precioOK + `<script>alert(1)</script>`), "svg_no_permitido"},
		{"style", svgDe(nombreOK + precioOK + `<style>text{fill:red}</style>`), "svg_no_permitido"},
		{"foreignObject", svgDe(nombreOK + precioOK + `<foreignObject x="0" y="0" width="5" height="5"/>`), "svg_no_permitido"},
		{"use", svgDe(nombreOK + precioOK + `<use x="0" y="0"/>`), "svg_no_permitido"},
		{"defs", svgDe(`<defs></defs>` + nombreOK + precioOK), "svg_no_permitido"},
		{"onload", svgConCabecera(`viewBox="0 0 576 200" onload="x()"`, nombreOK+precioOK), "svg_atributo"},
		{"style como atributo", svgDe(nombreOK + precioOK + `<rect x="0" y="0" width="5" height="5" style="fill:red"/>`), "svg_atributo"},
		{"class", svgDe(nombreOK + precioOK + `<rect x="0" y="0" width="5" height="5" class="a"/>`), "svg_atributo"},
		{"DOCTYPE", `<!DOCTYPE svg [<!ENTITY a "b">]>` + svgDe(nombreOK+precioOK), "svg_no_permitido"},
		{"instrucción de proceso", `<?xml-stylesheet href="a.css"?>` + svgDe(nombreOK+precioOK), "svg_*"},
		{"entidad &", svgDe(nombreOK + precioOK + `<text x="1" y="190" font-size="9" fill="black">a &amp; b</text>`), "svg_*"},
		{"ancho 500", svgConCabecera(`viewBox="0 0 500 200"`, nombreOK+precioOK), "svg_ancho"},
		{"width 600 con viewBox 576", svgConCabecera(`viewBox="0 0 576 200" width="600"`, nombreOK+precioOK), "svg_ancho"},
		{"sin viewBox", svgConCabecera(`width="576"`, nombreOK+precioOK), "svg_ancho"},
		{"576px y 576pt son 576", svgConCabecera(`viewBox="0 0 576 200" width="576px" height="200px"`, nombreOK+precioOK), ""},
		{"alto 0", svgConCabecera(`viewBox="0 0 576 0"`, nombreOK+precioOK), "svg_alto"},
		{"alto 4001", svgConCabecera(`viewBox="0 0 576 4001"`, nombreOK+precioOK), "svg_alto"},
		{"alto 4000", svgConCabecera(`viewBox="0 0 576 4000"`, nombreOK+precioOK), ""},
		{"alto decimal", svgConCabecera(`viewBox="0 0 576 200.5"`, nombreOK+precioOK), "svg_alto"},
		{"color gris", svgDe(nombreOK + precioOK + `<rect x="0" y="0" width="5" height="5" fill="#888"/>`), "svg_color"},
		{"color nombrado", svgDe(nombreOK + precioOK + `<rect x="0" y="0" width="5" height="5" stroke="red"/>`), "svg_color"},
		{"colores #000 y #fff y none", svgDe(nombreOK + precioOK + `<rect x="0" y="0" width="5" height="5" fill="#fff" stroke="#000"/><rect x="9" y="9" width="5" height="5" fill="none"/>`), ""},
		{"no es XML", `esto no es un svg`, "svg_invalido"},
		{"otra raíz", `<html xmlns="http://www.w3.org/2000/svg"></html>`, "svg_invalido"},
		{"raíz sin espacio SVG", `<svg viewBox="0 0 576 200">` + nombreOK + precioOK + `</svg>`, "svg_invalido"},
		{"vacío", ``, "svg_invalido"},
		// A6: font-family solo [A-Za-z0-9 ,-]
		{"font-family con punto y coma", svgDe(`<text x="1" y="40" font-family="a;b" font-size="20" fill="black">{{nombre}}</text>` + precioOK), "svg_*"},
		{"font-family con comillas", svgDe(`<text x="1" y="40" font-family="'a'" font-size="20" fill="black">{{nombre}}</text>` + precioOK), "svg_*"},
		// {{nombre}} sola en su text, sin tspan; data-ancho 1..576
		{"nombre con tspan", svgDe(`<text x="1" y="40" font-size="20" fill="black"><tspan>{{nombre}}</tspan></text>` + precioOK), "svg_*"},
		{"data-ancho 0", svgDe(`<text x="1" y="40" font-size="20" fill="black" data-ancho="0">{{nombre}}</text>` + precioOK), "svg_*"},
		{"data-ancho 577", svgDe(`<text x="1" y="40" font-size="20" fill="black" data-ancho="577">{{nombre}}</text>` + precioOK), "svg_*"},
		{"data-ancho 300", svgDe(`<text x="1" y="40" font-size="20" fill="black" data-ancho="300">{{nombre}}</text>` + precioOK), ""},
		// Código de barras
		{"codigo_barras válido", svgDe(nombreOK + precioOK + `<rect id="codigo_barras" x="10" y="150" width="300" height="40"/>`), ""},
		{"codigo_barras sin width", svgDe(nombreOK + precioOK + `<rect id="codigo_barras" x="10" y="150" height="40"/>`), "svg_codigo_barras"},
		{"codigo_barras fuera del viewBox", svgDe(nombreOK + precioOK + `<rect id="codigo_barras" x="500" y="150" width="200" height="40"/>`), "svg_codigo_barras"},
		{"codigo_barras no es rect", svgDe(nombreOK + precioOK + `<circle id="codigo_barras" cx="50" cy="50" r="20"/>`), "svg_codigo_barras"},
		{"dos codigo_barras", svgDe(nombreOK + precioOK + `<rect id="codigo_barras" x="1" y="1" width="9" height="9"/><rect id="codigo_barras" x="20" y="1" width="9" height="9"/>`), "svg_codigo_barras"},
		// A1: comentarios, CDATA, codificación
		{"comentario", svgDe(`<!-- hola -->` + nombreOK + precioOK), "svg_no_permitido"},
		{"marca partida por comentario", svgDe(nombreOK + `<text x="10" y="120" font-size="64" fill="black">{{pre<!-- x -->cio}}</text>`), "svg_*"},
		{"CDATA", svgDe(nombreOK + `<text x="10" y="120" font-size="64" fill="black"><![CDATA[{{precio}}]]></text>`), "svg_*"},
		{"codificación ISO-8859-1", `<?xml version="1.0" encoding="ISO-8859-1"?>` + svgDe(nombreOK+precioOK), "svg_*"},
		{"declaración UTF-8 es válida", `<?xml version="1.0" encoding="UTF-8"?>` + svgDe(nombreOK+precioOK), ""},
		{"bytes no UTF-8", svgDe(nombreOK + precioOK + "<text x=\"1\" y=\"1\" font-size=\"9\" fill=\"black\">\xff\xfe</text>"), "svg_*"},
		// A4: la marca de precio tiene que ser legible
		{"precio con transform", svgDe(nombreOK + `<text x="10" y="120" font-size="64" fill="black" transform="scale(0.01)">{{precio}}</text>`), "svg_precio_ilegible"},
		{"precio bajo un g con transform", svgDe(nombreOK + `<g transform="translate(0,0) scale(0.01)">` + precioOK + `</g>`), "svg_precio_ilegible"},
		{"precio blanco", svgDe(nombreOK + `<text x="10" y="120" font-size="64" fill="white">{{precio}}</text>`), "svg_precio_ilegible"},
		{"precio sin fill", svgDe(nombreOK + `<text x="10" y="120" font-size="64">{{precio}}</text>`), "svg_precio_ilegible"},
		{"precio tamaño 7", svgDe(nombreOK + `<text x="10" y="120" font-size="7" fill="black">{{precio}}</text>`), "svg_precio_ilegible"},
		{"precio tamaño 8", svgDe(nombreOK + `<text x="10" y="120" font-size="8" fill="black">{{precio}}</text>`), ""},
		{"precio fuera del viewBox (y)", svgDe(nombreOK + `<text x="10" y="300" font-size="64" fill="black">{{precio}}</text>`), "svg_precio_ilegible"},
		{"precio fuera del viewBox (x)", svgDe(nombreOK + `<text x="900" y="120" font-size="64" fill="black">{{precio}}</text>`), "svg_precio_ilegible"},
		{"precio_kilo blanco", svgDe(nombreOK + precioOK + `<text x="10" y="150" font-size="20" fill="white">{{precio_kilo}}</text>`), "svg_precio_ilegible"},
		{"precio_100g con transform", svgDe(nombreOK + precioOK + `<text x="10" y="150" font-size="20" fill="black" transform="rotate(1)">{{precio_100g}}</text>`), "svg_precio_ilegible"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := dominio.ValidarSVGModelo([]byte(c.svg))
			switch {
			case c.codigo == "" && err != nil:
				t.Fatalf("error = %v; quiero que lo acepte", err)
			case c.codigo == "":
			case err == nil:
				t.Fatalf("lo aceptó; quiero %s", c.codigo)
			case c.codigo == "svg_*":
				if cod := codigoSVG(t, err); !strings.HasPrefix(cod, "svg_") {
					t.Errorf("código = %s; quiero svg_*", cod)
				}
			default:
				if cod := codigoSVG(t, err); cod != c.codigo {
					t.Errorf("código = %s (%v); quiero %s", cod, err, c.codigo)
				}
			}
		})
	}
}

// RF-15 CP-76 D6: topes de bytes (256 KiB), elementos (2000) y profundidad (32).
func TestValidarSVGModelo_Topes(t *testing.T) {
	t.Run("más de 256 KiB", func(t *testing.T) {
		relleno := strings.Repeat(" ", 256*1024)
		_, err := dominio.ValidarSVGModelo([]byte(svgDe(nombreOK + precioOK + relleno)))
		if err == nil || codigoSVG(t, err) != "modelo_muy_grande" {
			t.Errorf("err = %v; quiero modelo_muy_grande", err)
		}
	})
	t.Run("2001 elementos", func(t *testing.T) {
		rects := strings.Repeat(`<rect x="0" y="0" width="1" height="1"/>`, 2000) // + svg + 2 text = 2003
		_, err := dominio.ValidarSVGModelo([]byte(svgDe(nombreOK + precioOK + rects)))
		if err == nil || codigoSVG(t, err) != "svg_muy_complejo" {
			t.Errorf("err = %v; quiero svg_muy_complejo", err)
		}
	})
	t.Run("profundidad 33", func(t *testing.T) {
		g := strings.Repeat("<g>", 33) + strings.Repeat("</g>", 33)
		_, err := dominio.ValidarSVGModelo([]byte(svgDe(nombreOK + precioOK + g)))
		if err == nil || codigoSVG(t, err) != "svg_muy_complejo" {
			t.Errorf("err = %v; quiero svg_muy_complejo", err)
		}
	})
	t.Run("profundidad 30 pasa", func(t *testing.T) {
		g := strings.Repeat("<g>", 30) + strings.Repeat("</g>", 30)
		if _, err := dominio.ValidarSVGModelo([]byte(svgDe(nombreOK + precioOK + g))); err != nil {
			t.Errorf("err = %v; quiero que lo acepte", err)
		}
	})
}

// RF-15 CP-76 D7 D13: alto, marcas, pesables y código de barras derivados.
func TestValidarSVGModelo_Analisis(t *testing.T) {
	solo := svgDe(nombreOK + precioOK)
	a, err := dominio.ValidarSVGModelo([]byte(solo))
	if err != nil {
		t.Fatal(err)
	}
	if a.AltoPx != 200 || a.ParaPesables || a.TieneCodigoBarras {
		t.Errorf("análisis = %+v; quiero alto 200, no pesable, sin código de barras", a)
	}
	if m := slices.Sorted(slices.Values(a.Marcas)); !slices.Equal(m, []string{"nombre", "precio"}) {
		t.Errorf("marcas = %v; quiero [nombre precio]", a.Marcas)
	}

	completo := svgDe(nombreOK + precioOK +
		`<text x="10" y="150" font-size="20" fill="black">{{precio_kilo}}</text>` +
		`<text x="300" y="150" font-size="20" fill="black">{{precio_100g}}</text>` +
		`<text x="10" y="180" font-size="12" fill="black">{{antes}}</text><text x="200" y="180" font-size="12" fill="black">{{fecha}}</text>` +
		`<rect id="codigo_barras" x="10" y="150" width="300" height="40"/>`)
	a, err = dominio.ValidarSVGModelo([]byte(completo))
	if err != nil {
		t.Fatal(err)
	}
	if !a.ParaPesables || !a.TieneCodigoBarras {
		t.Errorf("análisis = %+v; quiero pesables y código de barras", a)
	}
	todas := []string{"antes", "fecha", "nombre", "precio", "precio_100g", "precio_kilo"}
	if m := slices.Sorted(slices.Values(a.Marcas)); !slices.Equal(m, todas) {
		t.Errorf("marcas = %v; quiero %v", a.Marcas, todas)
	}
}

// RF-15 CP-76: para_pesables pide precio por kilo Y cada 100 g.
func TestValidarSVGModelo_ParaPesables(t *testing.T) {
	kilo := `<text x="10" y="150" font-size="20" fill="black">{{precio_kilo}}</text>`
	cien := `<text x="300" y="150" font-size="20" fill="black">{{precio_100g}}</text>`
	for nombre, c := range map[string]struct {
		extra string
		want  bool
	}{"ninguna": {"", false}, "solo kilo": {kilo, false}, "solo 100 g": {cien, false}, "las dos": {kilo + cien, true}} {
		t.Run(nombre, func(t *testing.T) {
			a, err := dominio.ValidarSVGModelo([]byte(svgDe(nombreOK + precioOK + c.extra)))
			if err != nil {
				t.Fatal(err)
			}
			if a.ParaPesables != c.want {
				t.Errorf("ParaPesables = %v; quiero %v", a.ParaPesables, c.want)
			}
		})
	}
}

// RF-15 CP-76 D3: una letra fuera de lista se acepta con aviso; las de lista, sin aviso.
func TestValidarSVGModelo_AvisosDeLetra(t *testing.T) {
	con := func(fam string) string {
		return svgDe(`<text x="10" y="40" font-family="` + fam + `" font-size="28" fill="black">{{nombre}}</text>` + precioOK)
	}
	for _, fam := range []string{"Liberation Sans", "Liberation Serif", "sans-serif", "serif"} {
		a, err := dominio.ValidarSVGModelo([]byte(con(fam)))
		if err != nil || len(a.Avisos) != 0 {
			t.Errorf("%s: err=%v avisos=%v; quiero válido y sin avisos", fam, err, a.Avisos)
		}
	}
	a, err := dominio.ValidarSVGModelo([]byte(con("Comic Sans MS")))
	if err != nil {
		t.Fatalf("Comic Sans: %v; quiero que lo acepte con aviso", err)
	}
	if len(a.Avisos) == 0 {
		t.Errorf("Comic Sans sin aviso; quiero uno (sale en Liberation Sans)")
	}
}

// A1: el SVG que se guarda es el re-serializado; sin comentarios ni bytes crudos, y estable.
func TestValidarSVGModelo_ReSerializa_A1(t *testing.T) {
	crudo := "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n\n  " +
		svgDe("\n\t"+nombreOK+"\n\t"+precioOK+"\n") + "\n\n"
	a, err := dominio.ValidarSVGModelo([]byte(crudo))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.SVG) == 0 {
		t.Fatal("Analisis.SVG vacío; quiero el SVG re-serializado")
	}
	if bytes.Equal(a.SVG, []byte(crudo)) {
		t.Errorf("Analisis.SVG son los bytes subidos; quiero el documento re-serializado desde el árbol")
	}
	if bytes.Contains(a.SVG, []byte("<?")) && bytes.Contains(a.SVG, []byte("encoding=\"ISO")) {
		t.Errorf("re-serializado con codificación rara")
	}
	b, err := dominio.ValidarSVGModelo(a.SVG)
	if err != nil {
		t.Fatalf("el re-serializado no pasa el validador: %v", err)
	}
	if !bytes.Equal(a.SVG, b.SVG) {
		t.Errorf("re-serializar dos veces cambia el documento:\n%s\n%s", a.SVG, b.SVG)
	}
	// Sin comentarios ni CDATA en la salida, y las marcas intactas.
	for _, malo := range []string{"<!--", "<![CDATA["} {
		if bytes.Contains(a.SVG, []byte(malo)) {
			t.Errorf("el SVG guardado contiene %s", malo)
		}
	}
	for _, marca := range []string{"{{nombre}}", "{{precio}}"} {
		if !bytes.Contains(a.SVG, []byte(marca)) {
			t.Errorf("el SVG guardado perdió %s", marca)
		}
	}
	// Un SVG con texto UTF-8 (ñ, acentos) conserva los caracteres.
	u := svgDe(`<text x="10" y="40" font-size="20" fill="black">{{nombre}}</text>` + precioOK +
		`<text x="10" y="190" font-size="12" fill="black">Año ñandú</text>`)
	r, err := dominio.ValidarSVGModelo([]byte(u))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(r.SVG), "Año ñandú") {
		t.Errorf("se perdió el UTF-8: %s", r.SVG)
	}
}

// RF-15 CP-76: números estrictos (sin NaN, Inf ni hexadecimales) y atributos duplicados.
func TestValidarSVGModelo_NumerosEstrictosYDuplicados(t *testing.T) {
	casos := map[string]string{
		"nan":       svgDe(`<rect id="codigo_barras" x="NaN" y="0" width="100" height="50"/>`),
		"inf":       svgDe(`<rect id="codigo_barras" x="0" y="0" width="Inf" height="50"/>`),
		"hex":       svgDe(`<rect id="codigo_barras" x="0" y="0" width="0x240p0" height="50"/>`),
		"alto nan":  svgDe(`<rect id="codigo_barras" x="0" y="0" width="100" height="NaN"/>`),
		"duplicado": svgDe(`<rect x="1" x="2" width="10" height="10"/>`),
	}
	for nombre, svg := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := dominio.ValidarSVGModelo([]byte(svg))
			if err == nil {
				t.Fatal("tendría que rechazarlo")
			}
		})
	}
	_, err := dominio.ValidarSVGModelo([]byte(svgConCabecera(`viewBox="0 0 0x240p0 200"`, nombreOK)))
	if err == nil {
		t.Fatal("viewBox hexadecimal tendría que rechazarse")
	}
	_, err = dominio.ValidarSVGModelo([]byte(svgDe(`<text x="NaN" y="40" font-family="Liberation Sans" font-size="28" fill="black">{{precio}}</text>`)))
	if err == nil {
		t.Fatal("x NaN en el precio tendría que rechazarse")
	}
}

// RF-15 CP-76: el rechazo de href por atributo (nodoDe) es defensa en profundidad del regex
// reHref, que ya lo ve en los bytes crudos. Mutante equivalente: sacar uno de los dos no cambia
// el resultado, porque todo atributo con nombre local «href» (con o sin prefijo, con espacios
// antes del «=») también lo ve el regex. Lo que sí se fija acá es que cada variante dé svg_enlace.
func TestValidarSVGModelo_HrefVariantes(t *testing.T) {
	variantes := []string{
		`href="a"`, `href = "a"`, "href\n=\n\"a\"", `HREF="a"`, `xlink:href="a"`, `href='#x'`,
	}
	for _, v := range variantes {
		svg := svgConCabecera(`xmlns:xlink="http://www.w3.org/1999/xlink" viewBox="0 0 576 200"`,
			nombreOK+precioOK+`<rect x="0" y="0" width="5" height="5" `+v+`/>`)
		_, err := dominio.ValidarSVGModelo([]byte(svg))
		if err == nil || codigoSVG(t, err) != "svg_enlace" {
			t.Errorf("href %q: error = %v; quiero svg_enlace", v, err)
		}
	}
}
