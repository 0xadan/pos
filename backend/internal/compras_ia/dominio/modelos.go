package dominio

import (
	"context"
	"errors"
	"regexp"

	"pos/backend/internal/shared/registro"
)

// Elección del modelo de la IA (T-NUE-156).

// ModelosElegidos son los dos modelos que usa la IA: el de texto (asistente, lecturas, categorías y textos) y
// el de imágenes (Quitar fondo).
type ModelosElegidos struct{ Texto, Imagen string }

// ModeloDisponible es un modelo que ofrece el proveedor y que el adaptador puede usar.
type ModeloDisponible struct {
	ID, Nombre    string
	Texto, Imagen bool
}

// ProveedorModelos lista y prueba modelos. Ninguna de las dos manda datos del local. Errores:
// ErrLLMClaveRechazada, ErrLLMNoDisponible, ErrLLMRespuestaInvalida y, al probar, ErrModeloNoExiste,
// ErrModeloNoSirve o ErrModeloSinCupo.
type ProveedorModelos interface {
	ListarModelos(ctx context.Context, clave registro.Secreto) ([]ModeloDisponible, error)
	// ProbarModelo comprueba con pedidos mínimos que el modelo de texto acepta funciones y salida estructurada.
	ProbarModelo(ctx context.Context, clave registro.Secreto, modelo string) error
}

// Errores de la elección del modelo.
var (
	ErrModeloInvalido = errors.New("el nombre del modelo no es válido")
	ErrModeloNoExiste = errors.New("el modelo no existe")
	ErrModeloNoSirve  = errors.New("el modelo no sirve para este uso")
	ErrModeloSinCupo  = errors.New("el proveedor no acepta más pedidos por ahora")
	// ErrModeloOcupado: ya hay un cambio de modelo en curso.
	ErrModeloOcupado = errors.New("ya se está probando un modelo")
)

var nombreModeloRe = regexp.MustCompile(`^[a-z][a-z0-9.-]{1,63}$`)

// ValidarModelo controla el formato del nombre: va dentro del pedido y en la auditoría.
func ValidarModelo(m string) error {
	if !nombreModeloRe.MatchString(m) {
		return ErrModeloInvalido
	}
	return nil
}
