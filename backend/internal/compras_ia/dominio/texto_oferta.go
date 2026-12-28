package dominio

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// «Proponer con IA» (RF-57, RN-24, ADR 0089): lo que sale a Gemini de cada oferta elegida y el control del texto
// que vuelve. Solo nombres, precios de venta y vigencia: nunca costos, márgenes ni datos de clientes.

// OfertaParaTexto es la lista blanca de una oferta. Los importes van ya formateados.
type OfertaParaTexto struct {
	Titulo    string   `json:"titulo"`
	Productos []string `json:"productos"`
	Oferta    string   `json:"oferta"`
	Detalle   string   `json:"detalle,omitempty"`
	Vigencia  string   `json:"vigencia"`
	// En una venta cruzada van vacíos: la suma de los productos no es un precio que se ofrezca.
	PrecioNormal string `json:"precio_normal,omitempty"`
	PrecioOferta string `json:"precio_oferta,omitempty"`
}

// MaxTextoOferta es el largo máximo del texto propuesto, en letras.
const MaxTextoOferta = 600

// ErrTextoNumeroInventado: el texto trae un precio, un número o una promoción que no está en las ofertas.
var ErrTextoNumeroInventado = errors.New("la IA puso un número o una promoción que no está en las ofertas")

// Cortes de «Proponer con IA»: no son falta de conexión.
var (
	ErrTextoCancelado = errors.New("el Dueño canceló el texto de ofertas")
	ErrTextoPlazo     = errors.New("venció el plazo del texto de ofertas")
)

const numero = `(\d+(?:[.,]\d+)*)`

// Antes y después de una palabra o un fragmento: nada que sea letra o número.
const (
	borde    = `(?:^|[^\p{L}\p{N}])`
	finBorde = `(?:$|[^\p{L}\p{N}])`
)

var (
	reNumero        = regexp.MustCompile(numero)
	rePrecioDelante = regexp.MustCompile(`\$[^\p{L}\p{N}]*` + numero)
	// El segundo grupo dice si el $ es en realidad el del número que sigue («9/12 $3.500»).
	rePrecioDetras = regexp.MustCompile(numero + ` *\$ *(\d)?`)
	rePrecioPesos  = regexp.MustCompile(numero + ` *pesos`)
	rePorcentaje   = regexp.MustCompile(numero + ` *(?:%|por ciento)`)
	reMiles        = regexp.MustCompile(`\d *(?:mil|k|lucas)\b`)
	reConPuntos    = regexp.MustCompile(`^\d{1,3}(?:\.\d{3})+(?:,\d+)?$`)
	reNxM          = regexp.MustCompile(`(\d+) *(?:x|×|\*) *(\d+)`)
	reNporM        = regexp.MustCompile(`(\d+) +por +(\d)(?:$|[^\d.,])`)
	rePromo        = regexp.MustCompile(borde + `(gratis|gratuit[oa]s?|regal\p{L}*|mitad)`)
	reDominio      = regexp.MustCompile(`([\p{L}\p{N}-]+\.(?:com|ar|me|ly|net))` + finBorde)
	reFormato      = regexp.MustCompile("[*_~`]+")
	reUnidadLarga  = regexp.MustCompile(`(\d) *(gramos|grs|gr|kilos|kilo|litros|litro|lts|lt)(` + finBorde + `)`)
	reUnidadPegada = regexp.MustCompile(`(\d)(g|kg|ml|l|cc|u)(` + finBorde + `)`)
	reFecha        = regexp.MustCompile(`(\d{1,2})[/-](\d{1,2})(?:[/-](\d{2,4}))?`)
	reDesdeFecha   = regexp.MustCompile(`(\d{1,2}) +(?:al|y) +(?:el +)?\d{1,2}/(\d{1,2})`)
	reDesdeMes     = regexp.MustCompile(`(\d{1,2}) +(?:al|y) +(?:el +)?\d{1,2} +de +(` + meses + `)`)
	reFechaMes     = regexp.MustCompile(`(\d{1,2}) +de +(` + meses + `)(?: +(?:de|del) +(\d{4}))?`)
	reCantidadX    = regexp.MustCompile(`(\d+) +x +`)
)

const meses = `enero|febrero|marzo|abril|mayo|junio|julio|agosto|septiembre|setiembre|octubre|noviembre|diciembre`

var numeroDeMes = map[string]int{"enero": 1, "febrero": 2, "marzo": 3, "abril": 4, "mayo": 5, "junio": 6, "julio": 7,
	"agosto": 8, "septiembre": 9, "setiembre": 9, "octubre": 10, "noviembre": 11, "diciembre": 12}

var unidades = map[string]bool{"g": true, "kg": true, "ml": true, "l": true, "cc": true, "u": true, "unidades": true}

var unidadCorta = map[string]string{"gramos": "g", "grs": "g", "gr": "g", "kilos": "kg", "kilo": "kg",
	"litros": "l", "litro": "l", "lts": "l", "lt": "l"}

// limpiar deja el texto como se lee, para controlarlo (no es el que se devuelve): sin invisibles ni marcas de
// formato de WhatsApp, en minúsculas y con las unidades escritas de una sola forma.
func limpiar(t string) string {
	t = strings.Map(func(r rune) rune {
		switch {
		case unicode.In(r, unicode.Cf, unicode.Mn, unicode.Me, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector):
			return -1
		case unicode.Is(unicode.Zs, r) || r == '\u2800':
			return ' '
		case r == '＄' || r == '﹩':
			return '$'
		case r == '％' || r == '﹪':
			return '%'
		}
		return unicode.ToLower(r)
	}, t)
	// Entre dos cifras se dejan: «2*1» es una promoción, no «21».
	var b strings.Builder
	desde := 0
	for _, m := range reFormato.FindAllStringIndex(t, -1) {
		if m[0] > 0 && m[1] < len(t) && esCifra(t[m[0]-1]) && esCifra(t[m[1]]) {
			continue
		}
		b.WriteString(t[desde:m[0]])
		desde = m[1]
	}
	b.WriteString(t[desde:])
	t = reUnidadLarga.ReplaceAllStringFunc(b.String(), func(x string) string {
		m := reUnidadLarga.FindStringSubmatch(x)
		return m[1] + " " + unidadCorta[m[2]] + m[3]
	})
	return reUnidadPegada.ReplaceAllString(t, "$1 $2$3")
}

func esCifra(c byte) bool { return c >= '0' && c <= '9' }

// normalizarNumero iguala "3.500", "3500" y "3500,00", y "09" con "9".
func normalizarNumero(n string) string {
	if reConPuntos.MatchString(n) {
		n = strings.ReplaceAll(n, ".", "")
	}
	if i := strings.IndexByte(n, ','); i >= 0 && strings.Trim(n[i+1:], "0") == "" {
		n = n[:i]
	}
	for len(n) > 1 && n[0] == '0' && esCifra(n[1]) {
		n = n[1:]
	}
	return n
}

// permitidos es lo que las ofertas dejan repetir.
type permitidos struct {
	texto                                    string
	precios, porcentajes, fechas, cantidades map[string]bool
	promos, nombres                          map[string]bool
	fragmentos                               []*regexp.Regexp
}

// control marca qué cifras del texto ya quedaron explicadas por los datos.
type control struct {
	t     string
	visto []bool
}

func (c control) marcar(desde, hasta int) {
	for i := desde; i < hasta; i++ {
		c.visto[i] = true
	}
}

// cada llama a f con los índices de cada aparición de re.
func (c control) cada(re *regexp.Regexp, f func(m []int, g func(int) string)) {
	for _, m := range re.FindAllStringSubmatchIndex(c.t, -1) {
		f(m, func(n int) string {
			if m[2*n] < 0 {
				return ""
			}
			return c.t[m[2*n]:m[2*n+1]]
		})
	}
}

// importes recorre precios y porcentajes; ok recibe el número y si es un precio.
func (c control) importes(f func(desde, hasta int, n string, esPrecio bool)) {
	for _, re := range []*regexp.Regexp{rePrecioDelante, rePrecioPesos} {
		c.cada(re, func(m []int, g func(int) string) { f(m[2], m[3], normalizarNumero(g(1)), true) })
	}
	c.cada(rePrecioDetras, func(m []int, g func(int) string) {
		if g(2) == "" {
			f(m[2], m[3], normalizarNumero(g(1)), true)
		}
	})
	c.cada(rePorcentaje, func(m []int, g func(int) string) { f(m[2], m[3], normalizarNumero(g(1)), false) })
}

func dia(d, mes string) string {
	a, _ := strconv.Atoi(d)
	b, _ := strconv.Atoi(mes)
	return strconv.Itoa(a) + "/" + strconv.Itoa(b)
}

func conAnio(fecha, anio string) string {
	if anio == "" {
		return fecha
	}
	if len(anio) == 2 {
		anio = "20" + anio
	}
	return fecha + "/" + anio
}

// fechas recorre lo que tiene forma de fecha; f recibe cada tramo de cifras y la fecha que tiene que existir.
func (c control) fechas(f func(desde, hasta int, fecha string)) {
	c.cada(reFecha, func(m []int, g func(int) string) {
		f(m[0], m[1], conAnio(dia(g(1), g(2)), g(3)))
	})
	c.cada(reDesdeFecha, func(m []int, g func(int) string) { f(m[2], m[3], dia(g(1), g(2))) })
	c.cada(reDesdeMes, func(m []int, g func(int) string) {
		f(m[2], m[3], dia(g(1), strconv.Itoa(numeroDeMes[g(2)])))
	})
	c.cada(reFechaMes, func(m []int, g func(int) string) {
		f(m[0], m[1], conAnio(dia(g(1), strconv.Itoa(numeroDeMes[g(2)])), g(3)))
	})
}

// palabra recorta la puntuación de los bordes; "" si no sirve como vecina de un número (corta o sin letras).
func palabra(t string) string {
	t = strings.TrimFunc(t, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	if utf8.RuneCountInString(t) < 3 || strings.IndexFunc(t, unicode.IsLetter) < 0 {
		return ""
	}
	return t
}

func fragmento(partes ...string) *regexp.Regexp {
	for i := range partes {
		partes[i] = regexp.QuoteMeta(partes[i])
	}
	return regexp.MustCompile(borde + `(` + strings.Join(partes, ` +`) + `)` + finBorde)
}

// sumarNombre anota cómo puede aparecer cada número de un nombre: con su medida o, si no la tiene, pegado a la
// palabra de al lado. Nunca solo.
func (p *permitidos) sumarNombre(t string) {
	c := control{t: t, visto: make([]bool, len(t))}
	// Lo que en el nombre es precio, porcentaje o fecha no es parte del nombre.
	c.importes(func(desde, hasta int, _ string, _ bool) { c.marcar(desde, hasta) })
	c.fechas(func(desde, hasta int, _ string) { c.marcar(desde, hasta) })
	campos := strings.Fields(t)
	pos := 0
	for i, campo := range campos {
		pos += strings.Index(t[pos:], campo)
		ini := pos
		pos += len(campo)
		if i == 0 || campos[i-1] == "x" {
			if w := palabra(campo); w != "" {
				p.nombres[w] = true
			}
		}
		m := reNumero.FindStringIndex(campo)
		if m == nil || c.visto[ini+m[0]] {
			continue
		}
		n := strings.TrimRight(strings.TrimLeft(campo, "(¡¿\"'"), ".,;:!?)\"'")
		if n != campo[m[0]:m[1]] { // letras y números juntos: «7up», «x6»
			p.fragmentos = append(p.fragmentos, fragmento(n))
			continue
		}
		if i+1 < len(campos) {
			if u := strings.Trim(campos[i+1], ".,;:!?()"); unidades[u] {
				p.fragmentos = append(p.fragmentos, fragmento(n, u))
				continue
			}
			if w := palabra(campos[i+1]); w != "" {
				p.fragmentos = append(p.fragmentos, fragmento(n, w))
			}
		}
		if i > 0 {
			if w := palabra(campos[i-1]); w != "" {
				p.fragmentos = append(p.fragmentos, fragmento(w, n))
			}
		}
	}
}

func leerDatos(enviado []OfertaParaTexto) permitidos {
	p := permitidos{precios: map[string]bool{}, porcentajes: map[string]bool{}, fechas: map[string]bool{},
		cantidades: map[string]bool{}, promos: map[string]bool{}, nombres: map[string]bool{}}
	var todo []string
	for _, o := range enviado {
		nombres := append([]string{o.Titulo, o.Detalle}, o.Productos...)
		for _, t := range nombres {
			p.sumarNombre(limpiar(t))
		}
		for _, t := range append(nombres, o.Oferta, o.Vigencia, o.PrecioNormal, o.PrecioOferta) {
			todo = append(todo, limpiar(t))
		}
	}
	p.texto = strings.Join(todo, "\n")
	c := control{t: p.texto, visto: make([]bool, len(p.texto))}
	c.importes(func(_, _ int, n string, esPrecio bool) {
		if esPrecio {
			p.precios[n] = true
		} else {
			p.porcentajes[n] = true
		}
	})
	c.cada(reFecha, func(_ []int, g func(int) string) {
		p.fechas[dia(g(1), g(2))] = true
		p.fechas[conAnio(dia(g(1), g(2)), g(3))] = true
	})
	for _, re := range []*regexp.Regexp{reNxM, reNporM} {
		c.cada(re, func(_ []int, g func(int) string) { p.promos[g(1)+"x"+g(2)] = true })
	}
	c.cada(reCantidadX, func(_ []int, g func(int) string) { p.cantidades[g(1)] = true })
	return p
}

// ValidarTextoOfertas rechaza un texto vacío, largo, con enlaces o caracteres raros (ErrLLMRespuestaInvalida) y
// uno con precios, porcentajes, fechas, números o promociones que no estén en lo que se mandó
// (ErrTextoNumeroInventado). No detecta números escritos con letras, precios cambiados de una oferta a otra ni
// «antes» y «ahora» invertidos: el Dueño revisa antes de mandar.
func ValidarTextoOfertas(texto string, enviado []OfertaParaTexto) error {
	if strings.TrimSpace(texto) == "" || !utf8.ValidString(texto) || utf8.RuneCountInString(texto) > MaxTextoOferta ||
		strings.IndexFunc(texto, func(r rune) bool { return unicode.IsControl(r) && r != '\n' }) >= 0 {
		return ErrLLMRespuestaInvalida
	}
	t := limpiar(texto)
	if strings.Contains(t, "http") || strings.Contains(t, "www.") {
		return ErrLLMRespuestaInvalida
	}
	p := leerDatos(enviado)
	c := control{t: t, visto: make([]bool, len(t))}
	for _, m := range reDominio.FindAllStringSubmatch(t, -1) {
		if !strings.Contains(p.texto, m[1]) {
			return ErrLLMRespuestaInvalida
		}
	}

	inventado := false
	for _, m := range rePromo.FindAllStringSubmatch(t, -1) {
		inventado = inventado || !strings.Contains(p.texto, m[1])
	}
	for _, re := range []*regexp.Regexp{reNxM, reNporM} {
		c.cada(re, func(m []int, g func(int) string) {
			if !p.promos[g(1)+"x"+g(2)] {
				inventado = true
				return
			}
			c.marcar(m[2], m[5])
		})
	}
	c.importes(func(desde, hasta int, n string, esPrecio bool) {
		lista := p.porcentajes
		if esPrecio {
			lista = p.precios
		}
		if !lista[n] {
			inventado = true
			return
		}
		c.marcar(desde, hasta)
	})
	c.fechas(func(desde, hasta int, fecha string) {
		if p.fechas[fecha] {
			c.marcar(desde, hasta)
		}
	})
	for _, re := range p.fragmentos {
		c.cada(re, func(m []int, _ func(int) string) { c.marcar(m[2], m[3]) })
	}
	// Una cantidad («2 x $3.500») vale como cantidad: llevando 2, 2 unidades, 2 Cocas.
	antes := []string{"llevando", "llevá", "lleva", "llevás", "llevas", "llevate", "con"}
	for n := range p.cantidades {
		formas := []string{n + ` +(?:x|por) *\$`, n + ` +(?:unidades|u)` + finBorde, `(?:` + strings.Join(antes, "|") + `) +(` + n + `)` + finBorde}
		for w := range p.nombres {
			formas = append(formas, n+` +(?:x +)?`+regexp.QuoteMeta(w))
		}
		for _, forma := range formas {
			c.cada(regexp.MustCompile(borde+`(?:`+forma+`)`), func(m []int, _ func(int) string) {
				desde := strings.Index(c.t[m[0]:m[1]], n) + m[0]
				c.marcar(desde, desde+len(n))
			})
		}
	}
	if reMiles.MatchString(t) && !reMiles.MatchString(p.texto) {
		return ErrTextoNumeroInventado
	}
	// Una cifra sin explicar, o un número de otro alfabeto, es inventada.
	sobra := slices.ContainsFunc(reNumero.FindAllStringIndex(t, -1), func(m []int) bool { return slices.Contains(c.visto[m[0]:m[1]], false) })
	raro := strings.IndexFunc(t, func(r rune) bool {
		return unicode.IsNumber(r) && (r < '0' || r > '9') && !strings.ContainsRune(p.texto, r)
	}) >= 0
	if inventado || sobra || raro {
		return ErrTextoNumeroInventado
	}
	return nil
}
