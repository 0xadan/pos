package dominio

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// «Proponer con IA» (RF-57, RN-24, ADR 0089): lo que sale a Gemini de cada oferta elegida y el control del texto
// que vuelve. Solo nombres, precios de venta y vigencia: nunca costos, márgenes ni datos de clientes.

// OfertaParaTexto es la lista blanca de una oferta. Los importes van ya formateados.
type OfertaParaTexto struct {
	Titulo       string   `json:"titulo"`
	Productos    []string `json:"productos"`
	Oferta       string   `json:"oferta"`
	Detalle      string   `json:"detalle,omitempty"`
	Vigencia     string   `json:"vigencia"`
	PrecioNormal string   `json:"precio_normal"`
	PrecioOferta string   `json:"precio_oferta"`
}

// MaxTextoOferta es el largo máximo del texto propuesto, en letras.
const MaxTextoOferta = 600

// ErrTextoNumeroInventado: el texto trae un precio o un número que no está en las ofertas.
var ErrTextoNumeroInventado = errors.New("la IA puso un número que no está en las ofertas")

const numero = `(\d+(?:[.,]\d+)*)`

var (
	reNumero     = regexp.MustCompile(numero)
	rePrecio     = regexp.MustCompile(`\$[\s\p{Zs}]*` + numero + `|` + numero + `[\s\p{Zs}]*(?i:pesos)`)
	rePorcentaje = regexp.MustCompile(numero + `[\s\p{Zs}]*(?:%|(?i:por ciento))`)
	reMiles      = regexp.MustCompile(`\d[\s\p{Zs}]*(?i:mil|k|lucas)\b`)
	reConPuntos  = regexp.MustCompile(`^\d{1,3}(?:\.\d{3})+(?:,\d+)?$`)
)

// normalizarNumero iguala "3.500", "3500" y "3500,00", y "09" con "9".
func normalizarNumero(n string) string {
	if reConPuntos.MatchString(n) {
		n = strings.ReplaceAll(n, ".", "")
	}
	if i := strings.IndexByte(n, ','); i >= 0 && strings.Trim(n[i+1:], "0") == "" {
		n = n[:i]
	}
	for len(n) > 1 && n[0] == '0' && n[1] >= '0' && n[1] <= '9' {
		n = n[1:]
	}
	return n
}

func hallados(re *regexp.Regexp, texto string) []string {
	var out []string
	for _, m := range re.FindAllStringSubmatch(texto, -1) {
		for _, g := range m[1:] {
			if g != "" {
				out = append(out, normalizarNumero(g))
			}
		}
	}
	return out
}

// ValidarTextoOfertas rechaza un texto vacío, largo, con enlaces o caracteres raros (ErrLLMRespuestaInvalida) y
// uno con precios, porcentajes o números que no estén en lo que se mandó (ErrTextoNumeroInventado). No detecta
// números escritos con letras ni precios cambiados de una oferta a otra: el Dueño revisa antes de mandar.
func ValidarTextoOfertas(texto string, enviado []OfertaParaTexto) error {
	bajo := strings.ToLower(texto)
	if strings.TrimSpace(texto) == "" || !utf8.ValidString(texto) || utf8.RuneCountInString(texto) > MaxTextoOferta ||
		strings.Contains(bajo, "http") || strings.Contains(bajo, "www.") ||
		strings.IndexFunc(texto, func(r rune) bool { return unicode.IsControl(r) && r != '\n' }) >= 0 {
		return ErrLLMRespuestaInvalida
	}
	var partes []string
	for _, o := range enviado {
		partes = append(partes, o.Titulo, o.Oferta, o.Detalle, o.Vigencia, o.PrecioNormal, o.PrecioOferta)
		partes = append(partes, o.Productos...)
	}
	datos := strings.Join(partes, "\n")
	for _, c := range []struct{ re *regexp.Regexp }{{rePrecio}, {rePorcentaje}, {reNumero}} {
		permitidos := hallados(c.re, datos)
		for _, n := range hallados(c.re, texto) {
			if !slices.Contains(permitidos, n) {
				return ErrTextoNumeroInventado
			}
		}
	}
	if reMiles.MatchString(texto) && !reMiles.MatchString(datos) {
		return ErrTextoNumeroInventado
	}
	// Dígitos de otros alfabetos (ancho completo, etc.) esquivarían el control.
	if strings.IndexFunc(texto, func(r rune) bool {
		return unicode.IsNumber(r) && (r < '0' || r > '9') && !strings.ContainsRune(datos, r)
	}) >= 0 {
		return ErrTextoNumeroInventado
	}
	return nil
}
