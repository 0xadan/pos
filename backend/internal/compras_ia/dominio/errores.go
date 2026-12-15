// Package dominio tiene el puerto del LLM y las reglas de la IA de
// compras_ia (RF-62, RNF-07). No importa infraestructura.
package dominio

import "errors"

// Errores del módulo. Son sentinelas fijas: nunca llevan la clave ni el
// cuerpo o las cabeceras de una respuesta del proveedor (RNF-04).
var (
	ErrLLMClaveRechazada    = errors.New("la IA rechazó la clave")
	ErrLLMNoDisponible      = errors.New("la IA no está disponible")
	ErrLLMRespuestaInvalida = errors.New("la respuesta de la IA no es válida")
	ErrClaveInvalida        = errors.New("la clave de la IA no es válida")
	ErrSinClave             = errors.New("falta la clave de la IA")
	ErrIADesactivada        = errors.New("la IA está desactivada")
	// ErrPedidoInvalido: categoría, desde o límite fuera de rango al sugerir.
	ErrPedidoInvalido = errors.New("el pedido de sugerencias no es válido")

	// Quitar el fondo de la foto (RF-56).
	ErrSinFoto          = errors.New("el producto no tiene foto")
	ErrFotoCambio       = errors.New("la foto cambió mientras se quitaba el fondo")
	ErrQuitandoFondo    = errors.New("ya se está quitando el fondo de esta foto")
	ErrYaSinFondo       = errors.New("la foto ya no tiene fondo")
	ErrProductoNoExiste = errors.New("el producto no existe")
)

// Asistente IA de consultas (RF-82, RN-24).
var (
	ErrArgumentosInvalidos = errors.New("los argumentos de la función no son válidos")
	ErrCatalogoVacio       = errors.New("el catálogo del asistente está vacío")
	ErrHerramientaInvalida = errors.New("la función del asistente no es válida")
)
