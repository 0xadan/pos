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

// Lectura de boletas (RF-41, RN-24).
var (
	ErrBoletaInvalida = errors.New("la imagen de la boleta no es válida")
	ErrLeyendoBoleta  = errors.New("ya se está leyendo una boleta")
	ErrBoletaNoExiste = errors.New("la boleta no existe")
	ErrBoletaVencida  = errors.New("pasaron más de 24 horas desde que se leyó la boleta")
	ErrBoletaRepetida = errors.New("esa misma foto ya se cargó como compra")
	ErrTopeLecturas   = errors.New("se llegó al tope de lecturas de boletas de hoy")
	// ErrBoletaMuyGrande: la foto pasa de 10 MiB.
	ErrBoletaMuyGrande = errors.New("la foto de la boleta es muy pesada")
)

// ErrorCompra es un error del catálogo al registrar la compra o validar el proveedor, ya
// traducido por el adaptador: lleva el código de API y el mensaje para el Dueño (T-PC5-09).
type ErrorCompra struct {
	Codigo  string
	Mensaje string
}

func (e *ErrorCompra) Error() string { return e.Codigo + ": " + e.Mensaje }
