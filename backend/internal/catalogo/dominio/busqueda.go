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
	CoincidenciaNombre                            // por palabras en nombre y marca (RF-01; con tolerante apagado, todo cae acá)
	// Con la búsqueda tolerante (RF-87) «por nombre» se abre en cuatro, de la
	// mejor a la peor; las palabras exactas son las de CoincidenciaNombre.
	CoincidenciaNombreExacta    // todas las palabras son palabras del producto
	CoincidenciaNombrePrefijo   // alguna es el comienzo de una palabra del producto
	CoincidenciaNombreContenida // alguna está dentro de una palabra (como en RF-01)
	CoincidenciaNombreTolerante // alguna por error de tipeo o por sinónimo
)

// Candidato es un producto que coincide con la búsqueda.
type Candidato struct {
	ProductoID   int64
	Nombre       string // tal cual; se ordena por NormalizarTexto(Nombre)
	Coincidencia Coincidencia
	// Normal es NormalizarTexto(Nombre) si quien llama ya lo calculó (vacío:
	// lo calcula OrdenarYRecortar). Evita normalizar dos veces.
	Normal string
	// Vendidos son los tickets distintos de los últimos días con este
	// producto (RF-87): dentro de cada coincidencia, el que más vendió va primero.
	Vendidos int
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
			cmp.Compare(b.Vendidos, a.Vendidos),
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

// ---- Búsqueda tolerante (RF-87, T-PC5-11) ----

// ErroresPermitidos son los errores de tipeo que admite una palabra buscada
// (RF-87): de 1 a 3 letras o con algún número, ninguno; de 4 a 7, uno; de 8
// o más, dos. La palabra ya viene normalizada.
func ErroresPermitidos(palabra string) int {
	n := utf8.RuneCountInString(palabra)
	for _, r := range palabra {
		if r >= '0' && r <= '9' {
			return 0
		}
	}
	switch {
	case n <= 3:
		return 0
	case n <= 7:
		return 1
	default:
		return 2
	}
}

// DistanciaTipeo dice si a y b están a max errores o menos: letra de más, de
// menos, cambiada o dos letras seguidas invertidas (Damerau con
// transposición adyacente). Devuelve la distancia y si entra en max.
func DistanciaTipeo(a, b string, max int) (int, bool) {
	ra, rb := []rune(a), []rune(b)
	if d := len(ra) - len(rb); d > max || -d > max {
		return 0, false
	}
	prev2 := make([]int, len(rb)+1)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		menor := cur[0]
		for j := 1; j <= len(rb); j++ {
			costo := 1
			if ra[i-1] == rb[j-1] {
				costo = 0
			}
			v := min(prev[j]+1, cur[j-1]+1, prev[j-1]+costo)
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] {
				v = min(v, prev2[j-2]+1)
			}
			cur[j] = v
			menor = min(menor, v)
		}
		if menor > max {
			return 0, false
		}
		prev2, prev, cur = prev, cur, prev2
	}
	d := prev[len(rb)]
	return d, d <= max
}

// Sinonimos son los sinónimos activos ya normalizados (RF-87). Palabras lleva,
// por cada palabra, las que la reemplazan (las dos direcciones ya
// expandidas); Categorias, por cada palabra, las categorías a las que lleva.
type Sinonimos struct {
	Palabras   map[string][]string
	Categorias map[string][]int64
}

// ProductoBuscable es lo que la búsqueda mira de un producto.
type ProductoBuscable struct {
	Palabras    []string // nombre y marca normalizados, separados por espacios
	CategoriaID int64
}

// NuevoProductoBuscable parte nombre y marca (ya normalizados o no) en palabras.
func NuevoProductoBuscable(nombre string, marca *string, categoriaID int64) ProductoBuscable {
	t := NormalizarTexto(nombre)
	if marca != nil {
		t += " " + NormalizarTexto(*marca)
	}
	return ProductoBuscable{Palabras: strings.Fields(t), CategoriaID: categoriaID}
}

// nivelPalabra mide una palabra buscada contra las del producto: 0 exacta, 1
// prefijo, 2 contenida; ok=false si no coincide sin errores.
func nivelPalabra(buscada string, palabras []string) (nivel int, ok bool) {
	nivel = 3
	for _, w := range palabras {
		switch {
		case w == buscada:
			return 0, true
		case strings.HasPrefix(w, buscada):
			nivel = min(nivel, 1)
		case strings.Contains(w, buscada):
			nivel = min(nivel, 2)
		}
	}
	return nivel, nivel < 3
}

// CoincidenciaNombrePorPalabras clasifica un producto contra las palabras
// buscadas: todas tienen que coincidir y gana la peor (RF-87). Con
// tolerante=false solo cuenta lo de RF-01 (contenida) y todo es
// CoincidenciaNombre. ok=false si el producto no coincide.
func CoincidenciaNombrePorPalabras(buscadas []string, p ProductoBuscable, tolerante bool, sin Sinonimos) (Coincidencia, bool) {
	if len(buscadas) == 0 {
		return 0, false
	}
	peor := CoincidenciaNombreExacta
	for _, b := range buscadas {
		c, ok := coincidenciaPalabra(b, p, tolerante, sin)
		if !ok {
			return 0, false
		}
		peor = max(peor, c)
	}
	if !tolerante {
		return CoincidenciaNombre, true
	}
	return peor, true
}

func coincidenciaPalabra(b string, p ProductoBuscable, tolerante bool, sin Sinonimos) (Coincidencia, bool) {
	if n, ok := nivelPalabra(b, p.Palabras); ok {
		return CoincidenciaNombreExacta + Coincidencia(n), true
	}
	if !tolerante {
		return 0, false
	}
	if e := ErroresPermitidos(b); e > 0 {
		for _, w := range p.Palabras {
			if _, ok := DistanciaTipeo(b, w, e); ok {
				return CoincidenciaNombreTolerante, true
			}
		}
	}
	for _, eq := range sin.Palabras[b] {
		if _, ok := nivelPalabra(eq, p.Palabras); ok {
			return CoincidenciaNombreTolerante, true
		}
	}
	if p.CategoriaID != 0 {
		for _, c := range sin.Categorias[b] {
			if c == p.CategoriaID {
				return CoincidenciaNombreTolerante, true
			}
		}
	}
	return 0, false
}
