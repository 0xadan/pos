package dominio

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// MaxNombreGrupo es el largo máximo del nombre de un grupo de precio (RF-93).
const MaxNombreGrupo = 60

// GrupoPrecio es un GRUPO_PRECIO (7.2, RF-93): un nombre y el precio, el costo y el margen que
// comparten sus productos. Con el grupo vacío el precio, el costo y el margen son nil. El margen
// es el implícito sobre el costo (dinero.MargenSobreCosto); nil sin costo.
type GrupoPrecio struct {
	ID                  int64
	Nombre              string
	CostoCentavos       *dinero.Centavos
	CostoReal           bool
	MargenPB            *dinero.PuntosBasicos
	PrecioVentaCentavos *dinero.Centavos
	// CantidadProductos es la cantidad de productos del grupo (calculada al leer).
	CantidadProductos int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// GrupoDeProducto es el grupo de un producto, tal como lo ve la ficha (solo lectura): sin importes.
type GrupoDeProducto struct {
	ID                int64
	Nombre            string
	CantidadProductos int
}

// Vacio dice si el grupo no tiene productos (y por eso no tiene precio).
func (g GrupoPrecio) Vacio() bool { return g.PrecioVentaCentavos == nil }

// Precios devuelve los importes del grupo como los de un producto agrupado: la copia que cada
// producto tiene que llevar (ADR 0081). Un grupo vacío da todo en cero / nil.
func (g GrupoPrecio) Precios() Precios {
	p := Precios{PrecioVentaCentavos: copiar(g.PrecioVentaCentavos)}
	if g.CostoCentavos != nil {
		p.CostoCentavos = *g.CostoCentavos
	}
	return p
}

// ValidarNombreGrupo recorta el nombre y exige de 1 a 60 letras (RF-93).
func ValidarNombreGrupo(nombre string) (string, error) {
	n := strings.TrimSpace(nombre)
	if n == "" || utf8.RuneCountInString(n) > MaxNombreGrupo || strings.IndexFunc(n, unicode.IsControl) >= 0 {
		return "", DatosInvalidos("Escribí el nombre del grupo (hasta 60 letras).")
	}
	return n, nil
}

// PuedeAgruparse dice si un producto de ese tipo puede ir en un grupo: solo los normales (RF-93).
func PuedeAgruparse(t Tipo) bool { return t == TipoNormal }

// DifiereDelGrupo dice si un precio y un costo son distintos de los del grupo. Un grupo vacío no
// tiene precio: nunca difiere (toma el del primero que se suma).
func DifiereDelGrupo(g GrupoPrecio, precio *dinero.Centavos, costo dinero.Centavos) bool {
	if g.Vacio() {
		return false
	}
	if precio == nil || *precio != *g.PrecioVentaCentavos {
		return true
	}
	return costo != g.Precios().CostoCentavos
}
