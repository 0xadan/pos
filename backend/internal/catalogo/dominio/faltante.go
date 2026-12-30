package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// «Se acabó»: lo que alguien anotó que falta (T-NUE-136, RF-18, CP-87, ADR 0118).

// VigenciaFaltante es lo que dura una marca que nadie quitó y sin compra.
const VigenciaFaltante = 30 * 24 * time.Hour

// ErrFaltantePrecioLibre: un genérico de precio libre tampoco se puede poner en un pedido.
var ErrFaltantePrecioLibre = &Error{"faltante_precio_libre", "Un producto de precio libre no se puede anotar."}

// Faltante es la marca vigente de un producto (una por producto), con quién la anotó y cuándo.
type Faltante struct {
	ProductoID     int64
	ProductoNombre string
	UsuarioID      int64
	UsuarioNombre  string
	// Nivel: «Se acabó» o «Queda poco».
	Nivel     NivelFaltante
	AnotadoEn time.Time
}

// SugeridaAnotado es lo que se sugiere pedir de un producto anotado: lo de siempre o, si no hay nada, una unidad (o un
// kilo), que SugeridaEnPacks lleva al pack.
func SugeridaAnotado(sugerida dinero.Milesimas) dinero.Milesimas {
	if sugerida <= 0 {
		return 1000
	}
	return sugerida
}
