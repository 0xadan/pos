package dominio

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TipoBusqueda es el tipo de búsqueda por texto de la caja (RF-01, RF-27).
type TipoBusqueda string

// Tipos de búsqueda: A, M y B.
const (
	BusquedaArticulo   TipoBusqueda = "articulo"   // A: nombre, marca, referencia o CODIGO_BARRA
	BusquedaNombre     TipoBusqueda = "nombre"     // M: nombre y marca
	BusquedaReferencia TipoBusqueda = "referencia" // B: referencia (exacta o prefijo)
)

// Valido dice si t es uno de los tres tipos de búsqueda.
func (t TipoBusqueda) Valido() bool {
	return t == BusquedaArticulo || t == BusquedaNombre || t == BusquedaReferencia
}

// TopeBusqueda son las filas por respuesta; la siguiente solo prende «hay más».
const TopeBusqueda = 50

// MaxTextoBusqueda es el largo máximo del texto buscado, en runas, después de
// recortar los espacios de los extremos.
const MaxTextoBusqueda = 100

// LetrasConVariante son las únicas letras ASCII que salen de sinAcento. El
// prefiltro SQL de la búsqueda las trata como comodín (junto con toda runa
// no ASCII) para no perder filas; una prueba exige que sigan coincidiendo.
const LetrasConVariante = "aeiounc"

// sinAcento es la tabla propia de runas que cambian al normalizar (no depende
// de tablas Unicode externas): vocales con acento o diéresis y la ñ.
var sinAcento = map[rune]rune{
	'á': 'a', 'é': 'e', 'í': 'i', 'ó': 'o', 'ú': 'u', 'ü': 'u', 'ñ': 'n',
	'Á': 'a', 'É': 'e', 'Í': 'i', 'Ó': 'o', 'Ú': 'u', 'Ü': 'u', 'Ñ': 'n',
	'à': 'a', 'è': 'e', 'ì': 'i', 'ò': 'o', 'ù': 'u',
	'À': 'a', 'È': 'e', 'Ì': 'i', 'Ò': 'o', 'Ù': 'u',
	'â': 'a', 'ê': 'e', 'î': 'i', 'ô': 'o', 'û': 'u',
	'Â': 'a', 'Ê': 'e', 'Î': 'i', 'Ô': 'o', 'Û': 'u',
	'ä': 'a', 'ë': 'e', 'ï': 'i', 'ö': 'o',
	'Ä': 'a', 'Ë': 'e', 'Ï': 'i', 'Ö': 'o',
	'ç': 'c', 'Ç': 'c',
}

// NormalizarTexto pasa a minúsculas, saca acentos y diéresis (ñ → n),
// recorta los extremos y junta los espacios internos en uno. Dígitos,
// guiones, puntos y demás quedan igual (RF-01). Recorre bytes y solo
// decodifica las runas no ASCII: corre por cada producto en cada búsqueda.
func NormalizarTexto(s string) string {
	b := make([]byte, 0, len(s))
	espacio := false
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			i++
			switch {
			case c == ' ' || (c >= '\t' && c <= '\r'):
				espacio = len(b) > 0
				continue
			case c >= 'A' && c <= 'Z':
				c += 'a' - 'A'
			}
			if espacio {
				b = append(b, ' ')
				espacio = false
			}
			b = append(b, c)
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		i += n
		if unicode.IsSpace(r) {
			espacio = len(b) > 0
			continue
		}
		if espacio {
			b = append(b, ' ')
			espacio = false
		}
		if a, ok := sinAcento[r]; ok {
			b = utf8.AppendRune(b, a)
		} else if l := unicode.ToLower(r); l >= utf8.RuneSelf {
			b = utf8.AppendRune(b, l)
		} else {
			// Una runa no ASCII nunca se vuelve ASCII (el signo Kelvin queda
			// igual): así el prefiltro SQL de la búsqueda no pierde filas.
			b = utf8.AppendRune(b, r)
		}
	}
	return string(b)
}

// Palabras devuelve las palabras normalizadas del texto; nunca vacías.
func Palabras(texto string) []string {
	n := NormalizarTexto(texto)
	if n == "" {
		return nil
	}
	return strings.Split(n, " ")
}

// CoincideTodas dice si cada palabra aparece (como subcadena, en cualquier
// orden y posición) en el texto ya normalizado. Sin palabras, false.
func CoincideTodas(palabras []string, normalizado string) bool {
	if len(palabras) == 0 {
		return false
	}
	for _, p := range palabras {
		if !strings.Contains(normalizado, p) {
			return false
		}
	}
	return true
}

// Coincidencia es por qué un producto entró en la búsqueda; menor es mejor.
type Coincidencia int

// Coincidencias, de la mejor a la peor.
const (
	CoincidenciaCodigoExacto  Coincidencia = iota // referencia o CODIGO_BARRA igual al texto
	CoincidenciaCodigoPrefijo                     // referencia o CODIGO_BARRA que empieza con el texto
	CoincidenciaNombre                            // por palabras en nombre y marca
)

// Candidato es un producto que coincide con la búsqueda.
type Candidato struct {
	ProductoID   int64
	Nombre       string // tal cual; se ordena por NormalizarTexto(Nombre)
	Coincidencia Coincidencia
	// Normal es NormalizarTexto(Nombre) si quien llama ya lo calculó (vacío:
	// lo calcula OrdenarYRecortar). Evita normalizar dos veces.
	Normal string
}

// OrdenarYRecortar deja un candidato por producto (el de mejor coincidencia),
// ordena por coincidencia, nombre normalizado e id, y devuelve hasta tope;
// hayMas dice si había más de tope productos.
func OrdenarYRecortar(cs []Candidato, tope int) (salida []Candidato, hayMas bool) {
	type clave struct {
		Candidato
		normal string
	}
	normalDe := func(c Candidato) string {
		if c.Normal != "" || c.Nombre == "" {
			return c.Normal
		}
		return NormalizarTexto(c.Nombre)
	}
	pos := make(map[int64]int, len(cs))
	unicos := make([]clave, 0, len(cs))
	for _, c := range cs {
		if i, ok := pos[c.ProductoID]; ok {
			if c.Coincidencia < unicos[i].Coincidencia {
				unicos[i].Coincidencia = c.Coincidencia
			}
			continue
		}
		pos[c.ProductoID] = len(unicos)
		unicos = append(unicos, clave{Candidato: c, normal: normalDe(c)})
	}
	slices.SortFunc(unicos, func(a, b clave) int {
		return cmp.Or(
			cmp.Compare(a.Coincidencia, b.Coincidencia),
			strings.Compare(a.normal, b.normal),
			cmp.Compare(a.ProductoID, b.ProductoID),
		)
	})
	if len(unicos) > tope {
		hayMas = true
		unicos = unicos[:tope]
	}
	salida = make([]Candidato, len(unicos))
	for i, u := range unicos {
		salida[i] = u.Candidato
	}
	return salida, hayMas
}
