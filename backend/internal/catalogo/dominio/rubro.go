package dominio

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// Límites de texto (plan T-PC1-05, "Reglas del servicio"), en caracteres.
const (
	MaxNombre = 100
	MaxMarca  = 60
	MaxNotas  = 500
)

// MaxMargenPB es el tope de los márgenes (resolución 13: 1.000.000 pb).
const MaxMargenPB dinero.PuntosBasicos = 1_000_000

// Rubro (RF-54). Activo = sin deleted_at.
type Rubro struct {
	ID        int64
	Nombre    string
	Activo    bool
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
	// Color es el color de la guía (nil = sin color propio) y BotonEnCaja dice si el rubro tiene
	// pestaña en el panel de la caja (RF-54, RF-63).
	Color       *string
	BotonEnCaja bool
}

// coloresRubro son los colores de rubro de la guía Almacén (§1).
var coloresRubro = []string{"#B94F78", "#A06A1F", "#6F8222", "#4A6FA5", "#24808D", "#7563B0", "#7B706A"}

// ValidarColorRubro acepta nil (sin color) o uno de la guía, y lo devuelve en mayúsculas.
func ValidarColorRubro(color *string) (*string, error) {
	if color == nil {
		return nil, nil
	}
	c := strings.ToUpper(strings.TrimSpace(*color))
	if !slices.Contains(coloresRubro, c) {
		return nil, DatosInvalidos("Elegí uno de los colores de la lista.")
	}
	return &c, nil
}

// DatosCategoria es lo que se escribe de una categoría.
type DatosCategoria struct {
	RubroID          int64
	Nombre           string
	MargenObjetivoPB dinero.PuntosBasicos
	// ControlaStock: marca de stock de la categoría (RF-19); nil = conserva (alta: false).
	ControlaStock *bool
}

// Categoria (RF-54, RN-17). Activa = sin deleted_at.
type Categoria struct {
	ID               int64
	RubroID          int64
	Nombre           string
	MargenObjetivoPB dinero.PuntosBasicos
	ControlaStock    bool
	Activo           bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        *time.Time
}

// ValidarNombre recorta el nombre y exige de 1 a MaxNombre caracteres.
func ValidarNombre(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", DatosInvalidos("Falta el nombre.")
	}
	if utf8.RuneCountInString(s) > MaxNombre {
		return "", DatosInvalidos("El nombre es muy largo (hasta 100 letras).")
	}
	return s, nil
}

// ClaveNombre normaliza un nombre para usarlo como clave sin distinguir
// mayúsculas (con el mismo plegado Unicode que MismoNombre), conservando
// acentos: ClaveNombre(a) == ClaveNombre(b) equivale a MismoNombre(a, b).
func ClaveNombre(s string) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		min := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			if f < min {
				min = f
			}
		}
		b.WriteRune(min)
	}
	return b.String()
}

// MismoNombre compara sin distinguir mayúsculas (también las acentuadas),
// pero sí acentos: «Almacén» = «ALMACÉN» ≠ «Almacen» (resolución 9).
// Es más amplio que el COLLATE NOCASE de los índices únicos (que solo pliega
// ASCII) a propósito: el servicio encuentra el duplicado «ALMACÉN»/«almacén»
// que el índice dejaría pasar; todo lo que NOCASE da por igual, EqualFold
// también, así que el índice nunca rechaza algo que el servicio aceptó.
func MismoNombre(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// ValidarMargen exige un margen entre 0 y MaxMargenPB.
func ValidarMargen(m dinero.PuntosBasicos) error {
	if m < 0 || m > MaxMargenPB {
		return DatosInvalidos("El margen tiene que estar entre 0% y 10.000%.")
	}
	return nil
}

// ValidarCategoria recorta el nombre y valida rubro y margen objetivo.
func ValidarCategoria(d DatosCategoria) (DatosCategoria, error) {
	if d.RubroID <= 0 {
		return d, DatosInvalidos("Falta el rubro.")
	}
	n, err := ValidarNombre(d.Nombre)
	if err != nil {
		return d, err
	}
	d.Nombre = n
	if err := ValidarMargen(d.MargenObjetivoPB); err != nil {
		return d, err
	}
	return d, nil
}
