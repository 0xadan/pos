package dominio

import (
	"strings"
	"unicode/utf8"
)

// MaxItemsCategorizacion es el tope de ítems por pedido de aplicar. El plan
// (T-PC1-07, "API") decía 200, pero en el peor caso (marca de 60 y categoría
// nueva de 100 letras con tildes) no entran en los 64 KiB del cuerpo: queda
// en 100, igual que el tope de sugerir (revisión ronda 1).
const MaxItemsCategorizacion = 100

// MargenCategoriaNueva es el margen objetivo de una categoría creada al
// aplicar la categorización (plan T-PC1-07, "Reglas de diseño").
const MargenCategoriaNueva = 3000

// CategoriaNueva es una categoría a crear (o reutilizar si hay una activa con
// el mismo nombre en el rubro) al aplicar la categorización.
type CategoriaNueva struct {
	RubroID int64
	Nombre  string
}

// CambioCategorizacion es un ítem confirmado por el Dueño (RF-62, HU-05).
// CategoriaIDActual y MarcaActual son lo que vio al pedir la sugerencia
// ("" = sin marca). CategoriaID y CategoriaNueva son excluyentes; nil = no
// cambia. Marca nil = no cambia ("" no borra: es inválido).
type CambioCategorizacion struct {
	ProductoID        int64
	CategoriaIDActual int64
	MarcaActual       string
	CategoriaID       *int64
	CategoriaNueva    *CategoriaNueva
	Marca             *string
}

// Motivos de un ítem rechazado.
const (
	MotivoCambiado = "cambiado"
	MotivoInvalido = "invalido"
)

// MensajeCambiado es el mensaje del rechazo "cambiado".
const MensajeCambiado = "El producto cambió mientras revisabas. Volvé a pedir la sugerencia."

// RechazoCategorizacion es un ítem que no se aplicó.
type RechazoCategorizacion struct {
	ProductoID int64
	Motivo     string
	Mensaje    string
}

// ResultadoCategorizacion es lo que devuelve aplicar: aplicados y rechazados
// en el orden de los ítems; las categorías creadas, en el orden de creación.
type ResultadoCategorizacion struct {
	Aplicados         []int64
	CategoriasCreadas []Categoria
	Rechazados        []RechazoCategorizacion
}

// ValidarLoteCategorizacion exige de 1 a MaxItemsCategorizacion ítems y sin
// productos repetidos.
func ValidarLoteCategorizacion(items []CambioCategorizacion) error {
	if len(items) == 0 {
		return DatosInvalidos("No hay nada para aplicar.")
	}
	if len(items) > MaxItemsCategorizacion {
		return DatosInvalidos("Son demasiados productos juntos (hasta 100).")
	}
	vistos := make(map[int64]bool, len(items))
	for _, it := range items {
		if vistos[it.ProductoID] {
			return DatosInvalidos("Un producto está repetido.")
		}
		vistos[it.ProductoID] = true
	}
	return nil
}

// NormalizarCambio valida la forma de un ítem sin mirar la base: al menos
// un cambio, categoría existente o nueva (no las dos), nombre de categoría
// nueva y marca válidos. Devuelve el ítem con nombre y marca recortados, o
// el mensaje de por qué no es válido.
func NormalizarCambio(c CambioCategorizacion) (CambioCategorizacion, string) {
	if c.CategoriaID != nil && c.CategoriaNueva != nil {
		return c, "Elegí una categoría existente o una nueva, no las dos."
	}
	if c.CategoriaID == nil && c.CategoriaNueva == nil && c.Marca == nil {
		return c, "No hay nada para cambiar."
	}
	if c.CategoriaNueva != nil {
		n, err := ValidarNombre(c.CategoriaNueva.Nombre)
		if err != nil {
			return c, "El nombre de la categoría nueva no es válido."
		}
		c.CategoriaNueva = &CategoriaNueva{RubroID: c.CategoriaNueva.RubroID, Nombre: n}
	}
	if c.Marca != nil {
		m := strings.TrimSpace(*c.Marca)
		if m == "" {
			return c, "Falta la marca."
		}
		if utf8.RuneCountInString(m) > MaxMarca {
			return c, "La marca es muy larga (hasta 60 letras)."
		}
		c.Marca = &m
	}
	return c, ""
}
