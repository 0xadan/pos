package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Anotaciones que un celular guardó sin conexión con el local (RN-29). Ninguna mueve plata ni precios.

// TipoAnotacion es qué se anotó.
type TipoAnotacion string

const (
	AnotacionFaltante   TipoAnotacion = "FALTANTE"    // «Se acabó» (RF-18)
	AnotacionEtiqueta   TipoAnotacion = "ETIQUETA"    // pedir la etiqueta de un producto (RF-15)
	AnotacionCostoVisto TipoAnotacion = "COSTO_VISTO" // la calculadora de pack (RF-42)
	AnotacionNota       TipoAnotacion = "NOTA"        // nota del turno (RF-91)
	AnotacionFoto       TipoAnotacion = "FOTO"        // foto rápida de un producto (RF-56); va por su propia ruta
	AnotacionControl    TipoAnotacion = "CONTROL"     // control de góndola (RF-96)
	// Compra encargada (RF-78): solo de la persona a la que se la mandaron.
	AnotacionRespuesta TipoAnotacion = "COMPRA_RESPUESTA"
	AnotacionTerminada TipoAnotacion = "COMPRA_TERMINADA"
)

// DeCompra dice si es de una compra encargada.
func (t TipoAnotacion) DeCompra() bool { return t == AnotacionRespuesta || t == AnotacionTerminada }

// Anotacion es una de la cola del celular. Según el tipo usa unos campos u otros.
type Anotacion struct {
	Clave string
	Tipo  TipoAnotacion
	// Hora es cuándo se anotó, con el reloj del celular.
	Hora time.Time
	// UsuarioID es quién la anotó; 0 si no había nadie adentro.
	UsuarioID       int64
	ProductoID      int64
	ProveedorID     int64
	UnidadesPorPack int64
	PrecioPack      dinero.Centavos
	Texto           string
	// Nivel de un faltante; vacío = «Se acabó» (así los manda una app anterior).
	Nivel NivelFaltante
	// De un control de góndola: si el cartel decía el precio que mostró el celular, y cuál era.
	Coincide    bool
	PrecioVisto dinero.Centavos
	// De una compra encargada: el pedido, el renglón con su respuesta, o lo gastado al terminar.
	PedidoID int64
	ItemID   int64
	Compra   RespuestaCompra
	Gastado  dinero.Centavos
}

// EstadoAnotacion es qué pasó con una anotación al subirla.
type EstadoAnotacion string

const (
	AnotacionAplicada  EstadoAnotacion = "APLICADA"
	AnotacionRepetida  EstadoAnotacion = "REPETIDA"  // ya se había aplicado con esa clave
	AnotacionRechazada EstadoAnotacion = "RECHAZADA" // no se puede: el celular muestra el motivo (CP-115)
	AnotacionFallo     EstadoAnotacion = "FALLO"     // error de la PC: el celular la vuelve a mandar
)

// ResultadoAnotacion es lo que se le contesta al celular por cada una.
type ResultadoAnotacion struct {
	Clave  string
	Estado EstadoAnotacion
	Motivo string // solo en una rechazada
}

// Errores de las anotaciones.
var (
	ErrAnotacionTipo        = &Error{CodigoDatosInvalidos, "Esta anotación no se puede subir. Actualizá la app."}
	ErrAnotacionSoloDueno   = &Error{"sin_permiso", "Un costo visto lo sube solo el Dueño."}
	ErrFotoSoloDueno        = &Error{"sin_permiso", "La foto de un producto la sube solo el Dueño."}
	ErrAnotacionNoEncargado = &Error{"sin_permiso", "Una nota del turno la sube el Dueño o un Cajero."}
)
