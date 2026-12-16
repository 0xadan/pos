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

// Errores del servicio del asistente (RN-24). Los chequeos previos no registran
// nada ni llaman al proveedor.
var (
	ErrDuenoSinVerificar    = errors.New("el Dueño no está verificado en este dispositivo")
	ErrAsistenteDesactivado = errors.New("el asistente está desactivado")
	ErrTextoPedido          = errors.New("el texto del pedido no es válido")
	ErrTextoConDocumento    = errors.New("el pedido tiene un número de documento o teléfono")
	ErrConversacionNoExiste = errors.New("la conversación no existe")
	ErrAsistenteOcupado     = errors.New("el asistente está respondiendo otra consulta")
	ErrCupoAgotado          = errors.New("se agotó el cupo diario del asistente")
	ErrSinConsultaEnCurso   = errors.New("no hay ninguna consulta en curso")
	ErrRegistroAsistente    = errors.New("no se pudo registrar el paso del asistente")
	ErrPedidoListaInvalido  = errors.New("el pedido de la lista de conversaciones no es válido")
)

// Lectura de boletas (RF-41, RN-24).
var (
	ErrBoletaInvalida = errors.New("la imagen de la boleta no es válida")
	ErrLeyendoBoleta  = errors.New("ya se está leyendo una boleta")
	ErrBoletaNoExiste = errors.New("la boleta no existe")
	ErrBoletaVencida  = errors.New("pasaron más de 24 horas desde que se leyó la boleta")
	ErrBoletaRepetida = errors.New("esa misma foto ya se cargó como compra")
	ErrTopeLecturas   = errors.New("se llegó al tope de lecturas de boletas de hoy")
	// ErrTopeQuitarFondo: se llegó al tope diario de «Quitar fondo» (RF-56).
	ErrTopeQuitarFondo = errors.New("se llegó al tope de fondos quitados de hoy")
	// ErrBoletaMuyGrande: la foto pasa de 10 MiB.
	ErrBoletaMuyGrande = errors.New("la foto de la boleta es muy pesada")
)

// Lectura de listas de corredores (RF-17, RN-24, T-PC6-01).
var (
	ErrListaInvalida     = errors.New("el archivo de la lista no es válido")
	ErrListaMuyGrande    = errors.New("el archivo de la lista es muy pesado")
	ErrLeyendoLista      = errors.New("ya se está leyendo una lista")
	ErrListaNoExiste     = errors.New("la lista no existe")
	ErrListaVencida      = errors.New("pasaron más de 24 horas desde que se leyó la lista")
	ErrListaYaCargada    = errors.New("esa lista ya se guardó")
	ErrListaRepetida     = errors.New("ese mismo archivo ya se cargó como lista")
	ErrTopeLecturasLista = errors.New("se llegó al tope de lecturas de listas de hoy")
	// ErrListaOtroProveedor: la lista se leyó para otro proveedor que el de la confirmación.
	ErrListaOtroProveedor = errors.New("la lista se leyó para otro proveedor")
)

// ErrorCompra es un error del catálogo al registrar la compra o validar el proveedor, ya
// traducido por el adaptador: lleva el código de API y el mensaje para el Dueño (T-PC5-09).
type ErrorCompra struct {
	Codigo  string
	Mensaje string
}

func (e *ErrorCompra) Error() string { return e.Codigo + ": " + e.Mensaje }
