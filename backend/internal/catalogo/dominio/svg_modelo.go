package dominio

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Validador de SVG de modelos de etiqueta (T-PC6-21, RF-15, CP-76). Lista blanca: todo lo
// que no está permitido se rechaza. El SVG que se guarda es el re-serializado desde el
// árbol validado (A1), nunca los bytes subidos.

const nsSVG = "http://www.w3.org/2000/svg"

var (
	elementosSVG = setDe("svg", "g", "rect", "circle", "ellipse", "line", "polyline", "polygon", "path", "text", "tspan", "title", "desc")
	atributosSVG = setDe("id", "x", "y", "x1", "y1", "x2", "y2", "cx", "cy", "r", "rx", "ry", "width", "height", "d", "points",
		"transform", "fill", "stroke", "stroke-width", "stroke-linecap", "stroke-linejoin", "fill-rule", "font-family",
		"font-size", "font-weight", "font-style", "text-anchor", "dominant-baseline", "letter-spacing", "viewBox",
		"version", "xmlns", "data-ancho")
	coloresSVG    = setDe("none", "black", "white", "#000", "#fff", "#000000", "#ffffff")
	negrosSVG     = setDe("black", "#000", "#000000")
	marcasSVG     = setDe("nombre", "precio", "precio_kilo", "precio_100g", "antes", "fecha")
	letrasLista   = setDe("liberation sans", "liberation serif", "sans-serif", "serif")
	reMarca       = regexp.MustCompile(`\{\{(.*?)\}\}`)
	reFamilia     = regexp.MustCompile(`^[A-Za-z0-9 ,-]*$`)
	reHref        = regexp.MustCompile(`(?i)\bhref\s*=`)
	reID          = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	enlacesProhib = []string{"url(", "javascript:", "data:", "@import", "expression("}
)

func setDe(v ...string) map[string]bool {
	m := make(map[string]bool, len(v))
	for _, s := range v {
		m[s] = true
	}
	return m
}

func errSVG(codigo, mensaje string) *Error { return &Error{codigo, mensaje} }

func errNoPermitido(x string) *Error {
	return errSVG("svg_no_permitido", fmt.Sprintf("El modelo trae %s, que no se permite.", x))
}

var errEnlace = errSVG("svg_enlace", "El modelo trae un enlace o una imagen de afuera. Tiene que estar todo dentro del archivo: sacá el enlace y volvé a subirlo.")

var errSVGInvalido = errSVG("svg_invalido", "Este archivo no es un modelo. Tiene que ser un archivo SVG.")

type nodoSVG struct {
	nombre string
	attrs  []xml.Attr
	hijos  []itemSVG
	padre  *nodoSVG
}

type itemSVG struct {
	nodo  *nodoSVG
	texto string
}

func (n *nodoSVG) attr(nombre string) (string, bool) {
	for _, a := range n.attrs {
		if a.Name.Local == nombre {
			return a.Value, true
		}
	}
	return "", false
}

// reglasSVG son las marcas de cada tipo de modelo (T-DIS-14, ADR 0078): el resto de la lista blanca
// es la misma para etiquetas y carteles.
type reglasSVG struct {
	marcas map[string]bool
	// precios son las marcas que tienen que ser legibles (negras, tamaño ≥ 8, dentro del papel).
	precios map[string]bool
	// obligatorias, en el orden en que se avisa la que falta.
	obligatorias []string
	// pieza dice qué es, para los mensajes («la etiqueta», «el cartel»).
	pieza string
}

var reglasEtiqueta = reglasSVG{
	marcas:       marcasSVG,
	precios:      setDe("precio", "precio_kilo", "precio_100g"),
	obligatorias: []string{"nombre", "precio"},
	pieza:        "la etiqueta",
}

// MarcasCartel son las marcas que completa un cartel de oferta (RF-16, propuesta 0060).
var MarcasCartel = []string{"nombre", "precio", "precio_antes", "ahorro", "porcentaje", "condicion", "vigencia",
	"precio_kilo", "precio_litro", "precio_100g", "precio_100ml", "presentacion", "comercio"}

var reglasCartel = reglasSVG{
	marcas:       setDe(MarcasCartel...),
	precios:      setDe("precio", "precio_kilo", "precio_litro", "precio_100g", "precio_100ml"),
	obligatorias: []string{"precio"},
	pieza:        "el cartel",
}

// ValidarSVGModelo revisa un SVG de etiqueta contra la lista blanca del plan. Los errores son *Error
// con código svg_* (o modelo_muy_grande).
func ValidarSVGModelo(svg []byte) (Analisis, error) {
	return validarSVG(svg, reglasEtiqueta)
}

// ValidarSVGCartel revisa un SVG de cartel de oferta con la misma lista blanca que las etiquetas;
// cambian las marcas y solo {{precio}} es obligatoria (RF-16, ADR 0078).
func ValidarSVGCartel(svg []byte) (Analisis, error) {
	return validarSVG(svg, reglasCartel)
}

func validarSVG(svg []byte, r reglasSVG) (Analisis, error) {
	if len(svg) > MaxBytesModeloSVG {
		return Analisis{}, ErrModeloMuyGrande
	}
	if !utf8.Valid(svg) {
		return Analisis{}, errSVGInvalido
	}
	if bytes.Contains(svg, []byte("<![CDATA[")) {
		return Analisis{}, errNoPermitido("CDATA")
	}
	if bytes.IndexByte(svg, '&') >= 0 {
		return Analisis{}, errNoPermitido("&")
	}
	if reHref.Match(svg) {
		return Analisis{}, errEnlace
	}
	raiz, err := armarArbol(svg)
	if err != nil {
		return Analisis{}, err
	}
	alto, err := medidasRaiz(raiz)
	if err != nil {
		return Analisis{}, err
	}
	a := Analisis{AltoPx: alto}
	if err := revisarMarcas(raiz, r, &a); err != nil {
		return Analisis{}, err
	}
	if err := revisarCodigoBarras(raiz, alto, &a); err != nil {
		return Analisis{}, err
	}
	a.Avisos = avisosDeLetra(raiz)
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	escribirNodo(&b, raiz)
	a.SVG = b.Bytes()
	return a, nil
}

func armarArbol(svg []byte) (*nodoSVG, error) {
	d := xml.NewDecoder(bytes.NewReader(svg))
	var raiz, actual *nodoSVG
	elementos, profundidad := 0, 0
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errSVGInvalido
		}
		switch t := tok.(type) {
		case xml.ProcInst:
			if t.Target != "xml" || raiz != nil {
				return nil, errNoPermitido("una instrucción de proceso")
			}
		case xml.Directive:
			return nil, errNoPermitido("DOCTYPE")
		case xml.Comment:
			return nil, errNoPermitido("un comentario")
		case xml.StartElement:
			if raiz != nil && actual == nil {
				return nil, errSVGInvalido
			}
			if raiz == nil && (t.Name.Space != nsSVG || t.Name.Local != "svg") {
				return nil, errSVGInvalido
			}
			elementos++
			profundidad++
			if elementos > MaxElementosModeloSVG || profundidad > MaxProfundidadSVG {
				return nil, errSVG("svg_muy_complejo", "El modelo tiene demasiados elementos.")
			}
			n, err := nodoDe(t)
			if err != nil {
				return nil, err
			}
			n.padre = actual
			if actual == nil {
				raiz = n
			} else {
				actual.hijos = append(actual.hijos, itemSVG{nodo: n})
			}
			actual = n
		case xml.EndElement:
			profundidad--
			actual = actual.padre
		case xml.CharData:
			txt := string(t)
			if actual == nil {
				if strings.TrimSpace(txt) != "" {
					return nil, errSVGInvalido
				}
				continue
			}
			if esTexto(actual.nombre) {
				actual.hijos = append(actual.hijos, itemSVG{texto: txt})
			} else if strings.TrimSpace(txt) != "" {
				return nil, errNoPermitido("texto suelto")
			}
		}
	}
	if raiz == nil || actual != nil {
		return nil, errSVGInvalido
	}
	return raiz, nil
}

func esTexto(nombre string) bool {
	return nombre == "text" || nombre == "tspan" || nombre == "title" || nombre == "desc"
}

// nodoDe valida el elemento y sus atributos.
func nodoDe(t xml.StartElement) (*nodoSVG, error) {
	if t.Name.Space != nsSVG {
		return nil, errNoPermitido("un elemento de otro espacio de nombres")
	}
	l := t.Name.Local
	if !elementosSVG[l] {
		switch l {
		case "image", "a":
			return nil, errEnlace
		}
		return nil, errNoPermitido("<" + l + ">")
	}
	// Primero los enlaces (cualquier espacio de nombres), después la lista blanca.
	for _, a := range t.Attr {
		if a.Name.Local == "href" {
			return nil, errEnlace
		}
		low := strings.ToLower(a.Value)
		for _, p := range enlacesProhib {
			if strings.Contains(low, p) {
				return nil, errEnlace
			}
		}
	}
	n := &nodoSVG{nombre: l}
	for _, a := range t.Attr {
		nom := a.Name.Local
		if _, dup := n.attr(nom); dup {
			return nil, errSVG("svg_atributo", fmt.Sprintf("El modelo repite el atributo %s en un mismo elemento.", nom))
		}
		if a.Name.Space != "" || !atributosSVG[nom] {
			return nil, errSVG("svg_atributo", fmt.Sprintf("El modelo usa el atributo %s, que no se permite.", nom))
		}
		if strings.ContainsAny(a.Value, "\"<\r\n\t") {
			return nil, errSVG("svg_atributo", fmt.Sprintf("El modelo usa el atributo %s, que no se permite.", nom))
		}
		if err := valorDeAtributo(nom, a.Value); err != nil {
			return nil, err
		}
		n.attrs = append(n.attrs, xml.Attr{Name: xml.Name{Local: nom}, Value: a.Value})
	}
	if l != "text" {
		if _, ok := n.attr("data-ancho"); ok {
			return nil, errSVG("svg_atributo", "El modelo usa el atributo data-ancho, que no se permite.")
		}
	}
	return n, nil
}

func valorDeAtributo(nom, v string) error {
	switch nom {
	case "fill", "stroke":
		if !coloresSVG[strings.ToLower(strings.TrimSpace(v))] {
			return errSVG("svg_color", fmt.Sprintf("El modelo usa el color %s: solo blanco y negro.", v))
		}
	case "font-family":
		if !reFamilia.MatchString(v) {
			return errSVG("svg_atributo", "El modelo usa el atributo font-family, que no se permite.")
		}
	case "id":
		if !reID.MatchString(v) {
			return errSVG("svg_atributo", "El modelo usa el atributo id, que no se permite.")
		}
	case "data-ancho":
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil || n < 1 || n > AnchoEtiquetaPx {
			return errSVG("svg_atributo", "El modelo usa el atributo data-ancho, que no se permite.")
		}
	}
	return nil
}

// medidasRaiz revisa viewBox, width y height de la raíz y devuelve el alto.
func medidasRaiz(r *nodoSVG) (int, error) {
	vb, ok := r.attr("viewBox")
	if !ok {
		return 0, errSVG("svg_ancho", "El modelo no dice su ancho. Tiene que medir 576, que es el ancho del papel.")
	}
	p := strings.FieldsFunc(vb, func(c rune) bool { return c == ' ' || c == ',' })
	if len(p) != 4 {
		return 0, errSVG("svg_ancho", "El modelo no dice su ancho. Tiene que medir 576, que es el ancho del papel.")
	}
	ancho, okA := numSVG(p[2])
	if !okA {
		return 0, errSVG("svg_ancho", "El modelo no dice su ancho. Tiene que medir 576, que es el ancho del papel.")
	}
	if ancho != AnchoEtiquetaPx {
		return 0, errAncho(p[2])
	}
	if x, ok1 := numSVG(p[0]); !ok1 || x != 0 {
		return 0, errSVGInvalido
	}
	if y, ok2 := numSVG(p[1]); !ok2 || y != 0 {
		return 0, errSVGInvalido
	}
	if w, ok := r.attr("width"); ok && sinUnidad(w) != "576" {
		return 0, errAncho(w)
	}
	alto, err := strconv.Atoi(p[3])
	if err != nil || alto < 1 || alto > MaxAltoEtiquetaPx {
		return 0, errSVG("svg_alto", "El alto del modelo tiene que ir de 1 a 4000.")
	}
	if h, ok := r.attr("height"); ok && sinUnidad(h) != strconv.Itoa(alto) {
		return 0, errSVG("svg_alto", "El alto del modelo tiene que ir de 1 a 4000.")
	}
	return alto, nil
}

var reNumSVG = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// numSVG parsea un número decimal simple (sin NaN, Inf, hexadecimales ni exponentes).
func numSVG(v string) (float64, bool) { // guardarrailes:permitir coordenadas geométricas del SVG, no importes
	v = strings.TrimSpace(v)
	if !reNumSVG.MatchString(v) {
		return 0, false
	}
	f, err := strconv.ParseFloat(v, 64) // guardarrailes:permitir coordenadas geométricas del SVG, no importes
	if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
		return 0, false
	}
	return f, true
}

func errAncho(n string) *Error {
	return errSVG("svg_ancho", fmt.Sprintf("El modelo mide %s de ancho. Tiene que medir 576, que es el ancho del papel.", strings.TrimSpace(n)))
}

func sinUnidad(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimSuffix(v, "px")
	v = strings.TrimSuffix(v, "pt")
	return v
}

// recorrer visita el árbol en orden de documento.
func recorrer(n *nodoSVG, f func(*nodoSVG)) {
	f(n)
	for _, h := range n.hijos {
		if h.nodo != nil {
			recorrer(h.nodo, f)
		}
	}
}

func textoPropio(n *nodoSVG) string {
	var b strings.Builder
	for _, h := range n.hijos {
		if h.nodo == nil {
			b.WriteString(h.texto)
		}
	}
	return b.String()
}

func revisarMarcas(raiz *nodoSVG, r reglasSVG, a *Analisis) error {
	vistas := map[string]bool{}
	var err error
	recorrer(raiz, func(n *nodoSVG) {
		if err != nil || (n.nombre != "text" && n.nombre != "tspan") {
			return
		}
		propio := textoPropio(n)
		marcas := reMarca.FindAllStringSubmatch(propio, -1)
		resto := reMarca.ReplaceAllString(propio, "")
		if strings.Contains(resto, "{{") || strings.Contains(resto, "}}") {
			err = errSVG("svg_marca_desconocida", "La marca {{ }} no existe.")
			return
		}
		for _, m := range marcas {
			if !r.marcas[m[1]] {
				err = errSVG("svg_marca_desconocida", fmt.Sprintf("La marca {{%s}} no existe.", m[1]))
				return
			}
			vistas[m[1]] = true
			switch m[1] {
			case "nombre":
				sola := n.nombre == "text" && len(marcas) == 1 && strings.TrimSpace(propio) == "{{nombre}}" && !tieneHijosNodo(n)
				if !sola {
					err = errSVG("svg_sin_nombre", "A este modelo le falta el nombre del producto. Tiene que decir {{nombre}} donde va el nombre.")
					return
				}
			}
			if r.precios[m[1]] && !precioLegible(n, a.AltoPx) {
				err = errSVG("svg_precio_ilegible", "El precio del modelo tiene que ser negro, de tamaño 8 o más y quedar dentro de "+r.pieza+".")
				return
			}
		}
	})
	if err != nil {
		return err
	}
	for _, o := range r.obligatorias {
		if vistas[o] {
			continue
		}
		if o == "nombre" {
			return errSVG("svg_sin_nombre", "A este modelo le falta el nombre del producto. Tiene que decir {{nombre}} donde va el nombre.")
		}
		return errSVG("svg_sin_precio", "A este modelo le falta el precio. Tiene que decir {{precio}} donde va el precio.")
	}
	for m := range vistas {
		a.Marcas = append(a.Marcas, m)
	}
	slices.Sort(a.Marcas)
	a.ParaPesables = vistas["precio_kilo"] && vistas["precio_100g"]
	return nil
}

func tieneHijosNodo(n *nodoSVG) bool {
	for _, h := range n.hijos {
		if h.nodo != nil {
			return true
		}
	}
	return false
}

// precioLegible aplica A4: fill negro, tamaño ≥ 8, x/y dentro y sin transform en la cadena.
func precioLegible(n *nodoSVG, alto int) bool {
	var fill, size, x, y string
	var tieneFill, tieneSize bool
	for c := n; c != nil; c = c.padre {
		if _, ok := c.attr("transform"); ok {
			return false
		}
		if v, ok := c.attr("fill"); ok && !tieneFill {
			fill, tieneFill = v, true
		}
		if v, ok := c.attr("font-size"); ok && !tieneSize {
			size, tieneSize = v, true
		}
		if v, ok := c.attr("x"); ok && x == "" {
			x = v
		}
		if v, ok := c.attr("y"); ok && y == "" {
			y = v
		}
	}
	if !tieneFill || !negrosSVG[strings.ToLower(strings.TrimSpace(fill))] || !tieneSize {
		return false
	}
	if s, ok := numSVG(sinUnidad(size)); !ok || s < 8 {
		return false
	}
	return dentro(x, AnchoEtiquetaPx) && dentro(y, alto)
}

func dentro(v string, max int) bool {
	if v == "" {
		return true
	}
	f, ok := numSVG(v)
	return ok && f >= 0 && f <= float64(max) // guardarrailes:permitir coordenadas geométricas del SVG, no importes
}

func revisarCodigoBarras(raiz *nodoSVG, alto int, a *Analisis) error {
	var err error
	n := 0
	recorrer(raiz, func(e *nodoSVG) {
		if id, ok := e.attr("id"); !ok || id != "codigo_barras" || err != nil {
			return
		}
		n++
		mal := errSVG("svg_codigo_barras", "El recuadro codigo_barras tiene que ser un rectángulo dentro del modelo.")
		if n > 1 || e.nombre != "rect" {
			err = mal
			return
		}
		var v [4]float64 // guardarrailes:permitir coordenadas geométricas del SVG, no importes
		for i, k := range []string{"x", "y", "width", "height"} {
			s, ok := e.attr(k)
			f, okN := numSVG(s)
			if !ok || !okN {
				err = mal
				return
			}
			v[i] = f
		}
		if v[0] < 0 || v[1] < 0 || v[2] <= 0 || v[3] <= 0 || v[0]+v[2] > AnchoEtiquetaPx || v[1]+v[3] > float64(alto) { // guardarrailes:permitir coordenadas geométricas del SVG, no importes
			err = mal
		}
	})
	a.TieneCodigoBarras = n > 0 && err == nil
	return err
}

// avisosDeLetra avisa de las letras que no están en la lista (salen en Liberation Sans).
func avisosDeLetra(raiz *nodoSVG) []string {
	var avisos []string
	visto := map[string]bool{}
	recorrer(raiz, func(n *nodoSVG) {
		v, ok := n.attr("font-family")
		if !ok {
			return
		}
		fams := strings.Split(v, ",")
		for _, f := range fams {
			if letrasLista[strings.ToLower(strings.TrimSpace(f))] {
				return
			}
		}
		if f := strings.TrimSpace(fams[0]); f != "" && !visto[f] {
			visto[f] = true
			avisos = append(avisos, fmt.Sprintf("La letra %s no está disponible: sale en Liberation Sans.", f))
		}
	})
	return avisos
}

func escribirNodo(b *bytes.Buffer, n *nodoSVG) {
	b.WriteString("<" + n.nombre)
	for _, a := range n.attrs {
		fmt.Fprintf(b, ` %s="%s"`, a.Name.Local, a.Value)
	}
	if len(n.hijos) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteString(">")
	for _, h := range n.hijos {
		if h.nodo != nil {
			escribirNodo(b, h.nodo)
			continue
		}
		b.WriteString(strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(h.texto))
	}
	b.WriteString("</" + n.nombre + ">")
}
