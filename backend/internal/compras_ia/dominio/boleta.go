package dominio

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// Topes de lo que devuelve el LLM (RN-24: dato hostil).
const (
	MaxLineasBoleta   = 200
	maxTextoNumero    = 64
	maxDescripcion    = 100
	maxPack           = 9999
	maxCantidadMilesi = 9_999_999
)

// Motivos por los que una línea queda dudosa.
const (
	MotivoConfianzaBaja    = "confianza_baja"
	MotivoSinCruce         = "sin_cruce"
	MotivoAmbiguo          = "ambiguo"
	MotivoCodigoSinNombre  = "codigo_sin_nombre"
	MotivoSinCosto         = "sin_costo"
	MotivoSinCantidad      = "sin_cantidad"
	MotivoPackInvalido     = "pack_invalido"
	MotivoRepetido         = "repetido"
	MotivoVariacionGrande  = "variacion_grande"
	MotivoFactorSospechoso = "factor_sospechoso"
	MotivoUnidadDistinta   = "unidad_distinta"
)

// LineaBoletaCruda es una línea tal como la dijo el LLM: texto literal, sin
// convertir ni validar. Confianza nil = faltaba o no era un entero.
type LineaBoletaCruda struct {
	Descripcion, Codigo, PrecioTexto, CantidadTexto, PackTexto string
	Confianza                                                  *int
	// Clase: "" = producto; ClaseDescuento = renglón de bonificación; ClaseTotal = el total de la boleta.
	Clase string
}

// Clases de renglón que no son un producto.
const (
	ClaseDescuento = "descuento"
	ClaseTotal     = "total"
	// MotivoNoEsProducto marca un renglón que no se carga como producto.
	MotivoNoEsProducto = "no_es_producto"
)

// LineaBoleta es una línea ya validada y convertida por Go. Los punteros nil
// son campos vacíos o inválidos.
type LineaBoleta struct {
	Indice                                        int // posición (desde 0) en lo que devolvió el LLM
	Descripcion                                   string
	Codigo, PrecioTexto, CantidadTexto, PackTexto *string
	UnidadPack                                    *int64
	PrecioCostoCentavos                           *dinero.Centavos
	CantidadMilesimas                             *dinero.Milesimas
	Confianza                                     *int
	UnidadCantidad                                string // "", "u", "kg" o "g" (lo que dijo la boleta)
	Dudosa, Tildable                              bool
	Motivos                                       []string
	// DescuentoCentavos es lo que resta un renglón de bonificación (positivo); nil en un producto.
	DescuentoCentavos *dinero.Centavos
}

// LecturaBoleta es el resultado de validar lo que devolvió el LLM.
type LecturaBoleta struct {
	Lineas      []LineaBoleta
	Descartadas int
	// TotalCentavos es el total que dice la boleta; nil = no se leyó.
	TotalCentavos *dinero.Centavos
}

// ContextoLinea es lo que se sabe de una línea después de cruzarla con el
// catálogo. Cruce: "" (exacto) o un motivo de cruce.
type ContextoLinea struct {
	Cruce                                      string
	Pesable, VariacionGrande, FactorSospechoso bool
	ConProducto                                bool // la línea cruzó con un producto (habilita el chequeo de unidad)
}

// ValidarLecturaBoleta convierte y valida las líneas crudas (RN-24). Una
// línea sin descripción se descarta; pasadas MaxLineasBoleta, el resto
// también. Los campos inválidos quedan en nil y la línea, dudosa.
func ValidarLecturaBoleta(crudas []LineaBoletaCruda, confianzaMinima int) LecturaBoleta {
	var r LecturaBoleta
	for i, c := range crudas {
		if c.Clase == ClaseTotal {
			r.TotalCentavos = importePositivo(c.PrecioTexto)
			continue
		}
		if len(r.Lineas) >= MaxLineasBoleta {
			r.Descartadas++
			continue
		}
		desc := limpiarTexto(c.Descripcion, maxDescripcion)
		if desc == "" {
			r.Descartadas++
			continue
		}
		l := LineaBoleta{Indice: i, Descripcion: desc, Tildable: true}
		if c.Clase == ClaseDescuento {
			l.Tildable = false
			l.PrecioTexto = textoNumero(c.PrecioTexto)
			l.DescuentoCentavos = importePositivo(c.PrecioTexto)
			l.Motivos = []string{MotivoNoEsProducto}
			r.Lineas = append(r.Lineas, l)
			continue
		}
		if soloDigitos(c.Codigo) && len(c.Codigo) >= 8 && len(c.Codigo) <= 14 {
			cod := c.Codigo
			l.Codigo = &cod
		}
		if c.Confianza != nil && *c.Confianza >= 0 && *c.Confianza <= 100 {
			v := *c.Confianza
			l.Confianza = &v
		}
		l.PrecioTexto = textoNumero(c.PrecioTexto)
		if l.PrecioTexto != nil {
			if cent, err := dinero.ParsearImporteAR(*l.PrecioTexto); err == nil && cent > 0 && cent <= dinero.MaxImporteCentavos {
				l.PrecioCostoCentavos = &cent
			}
		}
		l.CantidadTexto = textoNumero(c.CantidadTexto)
		if l.CantidadTexto != nil {
			if mil, unidad, err := ParsearCantidadBoleta(*l.CantidadTexto); err == nil && mil >= 1 && mil <= maxCantidadMilesi &&
				!(unidad != "" && unidad != "u" && milesAmbiguos.MatchString(*l.CantidadTexto)) {
				l.CantidadMilesimas = &mil
				l.UnidadCantidad = unidad
			}
		}
		l.PackTexto = textoNumero(c.PackTexto)
		if l.PackTexto != nil {
			if p, err := ParsearPack(*l.PackTexto); err == nil {
				l.UnidadPack = &p
			}
		}
		r.Lineas = append(r.Lineas, ClasificarLinea(l, ContextoLinea{}, confianzaMinima))
	}
	return r
}

// ClasificarLinea suma a los motivos de la lectura los del cruce y de la
// revisión de costo. Dudosa = tiene motivos; no se puede tildar si está
// repetida o su pack es inválido. No duplica motivos.
func ClasificarLinea(l LineaBoleta, c ContextoLinea, confianzaMinima int) LineaBoleta {
	motivos := slices.Clone(l.Motivos)
	agregar := func(m string) {
		if !slices.Contains(motivos, m) {
			motivos = append(motivos, m)
		}
	}
	if l.Confianza == nil || *l.Confianza < confianzaMinima {
		agregar(MotivoConfianzaBaja)
	}
	if l.PrecioCostoCentavos == nil {
		agregar(MotivoSinCosto)
	}
	if l.CantidadMilesimas == nil {
		agregar(MotivoSinCantidad)
	}
	switch c.Cruce {
	case MotivoSinCruce, MotivoAmbiguo, MotivoCodigoSinNombre, MotivoRepetido:
		agregar(c.Cruce)
	}
	if c.Pesable && l.UnidadPack != nil && *l.UnidadPack >= 2 {
		agregar(MotivoPackInvalido)
	}
	// La unidad de la boleta tiene que ser la del producto ya cruzado (500 g de algo que se vende por unidad).
	if c.ConProducto && c.Cruce == "" && l.UnidadCantidad != "" {
		if (c.Pesable && l.UnidadCantidad == "u") || (!c.Pesable && l.UnidadCantidad != "u") {
			agregar(MotivoUnidadDistinta)
		}
	}
	if c.VariacionGrande {
		agregar(MotivoVariacionGrande)
	}
	if c.FactorSospechoso {
		agregar(MotivoFactorSospechoso)
	}
	l.Motivos = motivos
	l.Dudosa = len(motivos) > 0
	l.Tildable = !slices.Contains(motivos, MotivoRepetido) && !slices.Contains(motivos, MotivoPackInvalido)
	return l
}

var (
	// «1.250 kg»: con unidad de peso, punto + 3 dígitos sin coma es ambiguo (¿1,250 kg o 1250 kg?).
	milesAmbiguos = regexp.MustCompile(`^[0-9]+\.[0-9]{3}\s*[a-z]+$`)
	cantidadRe    = regexp.MustCompile(`^([0-9][0-9.,]*)\s*(kg|gr|g|un|u)?$`)
	packXRe       = regexp.MustCompile(`^(?:[a-záéíóúñ]+\s+)?x\s*([0-9]+)$`)
	packUnidRe    = regexp.MustCompile(`^([0-9]+)\s*(?:un|u)$`)
	errCantidad   = errors.New("cantidad no válida")
	errPack       = errors.New("pack no válido")
)

// ParsearCantidadBoleta convierte «5 kg», «500 g», «3» o «2,350» en milésimas
// y la unidad ("", "u", "kg" o "g"). Los gramos pasan a milésimas de kg.
func ParsearCantidadBoleta(texto string) (dinero.Milesimas, string, error) {
	m := cantidadRe.FindStringSubmatch(strings.ToLower(strings.TrimSpace(texto)))
	if m == nil {
		return 0, "", errCantidad
	}
	mil, err := dinero.ParsearCantidadAR(m[1])
	if err != nil || mil <= 0 {
		return 0, "", errCantidad
	}
	unidad := m[2]
	switch unidad {
	case "gr", "g":
		// gramos = milésimas de kg: «500 g» es 500, no 500000.
		if mil%1000 != 0 {
			return 0, "", errCantidad
		}
		mil /= 1000
		unidad = "g"
	case "un":
		unidad = "u"
	}
	if mil <= 0 {
		return 0, "", errCantidad
	}
	return mil, unidad, nil
}

// ParsearPack convierte «x12», «12 u» o «caja x 12» en unidades por pack
// (1 a 9999).
func ParsearPack(texto string) (int64, error) {
	t := strings.ToLower(strings.TrimSpace(texto))
	m := packXRe.FindStringSubmatch(t)
	if m == nil {
		m = packUnidRe.FindStringSubmatch(t)
	}
	if m == nil {
		return 0, errPack
	}
	n, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil || n < 1 || n > maxPack {
		return 0, errPack
	}
	return n, nil
}

// textoNumero deja el texto leído para mostrarlo (nil si está vacío, es
// largo o tiene controles).
func textoNumero(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > maxTextoNumero || !utf8.ValidString(s) || strings.IndexFunc(s, esInvisible) >= 0 {
		return nil
	}
	return &s
}

func esInvisible(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }

// limpiarTexto cambia controles por espacios, junta espacios y recorta a
// max runas.
func limpiarTexto(s string, max int) string {
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	s = strings.Map(func(r rune) rune {
		if esInvisible(r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = strings.TrimSpace(string([]rune(s)[:max]))
	}
	return s
}

func soloDigitos(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// importePositivo lee un importe sin mirar el signo ni el «$»; nil si no se entiende o es 0.
func importePositivo(texto string) *dinero.Centavos {
	t := textoNumero(strings.NewReplacer("-", "", "−", "", "(", "", ")", "").Replace(texto))
	if t == nil {
		return nil
	}
	v, err := dinero.ParsearImporteAR(*t)
	if err != nil || v <= 0 || v > dinero.MaxImporteCentavos {
		return nil
	}
	return &v
}
