package dominio

import "time"

// Registros del asistente (tablas de solo agregado, 7.2). Son lo que se guarda
// y lo que muestra la API.

// RolMensaje distingue el pedido del Dueño de la respuesta del asistente.
type RolMensaje string

// Roles de un mensaje.
const (
	RolDueno     RolMensaje = "DUENO"
	RolAsistente RolMensaje = "ASISTENTE"
)

// MensajeAsistente es un pedido (sin estado) o una respuesta (con el resultado).
type MensajeAsistente struct {
	ID             int64
	ConversacionID int64
	Rol            RolMensaje
	Texto          string
	Estado         EstadoMensaje // vacío en el pedido
	Modelo         string        // vacío en el pedido
	CreadoEn       time.Time
}

// PasoAsistente es una función que pidió el modelo en un pedido.
type PasoAsistente struct {
	ID             int64
	ConversacionID int64
	MensajeID      int64 // el pedido
	Numero         int
	Herramienta    string
	ArgumentosJSON string
	Estado         EstadoPaso
	ResultadoJSON  string
	Filas          int
	Recortado      bool
	CreadoEn       time.Time
}

// ResumenConversacion es una fila de la lista de conversaciones.
type ResumenConversacion struct {
	ID              int64
	CreadoEn        time.Time
	PrimeraPregunta string // hasta 120 letras
	Mensajes        int
	UltimoEstado    EstadoMensaje
}

// MensajeConPasos es un mensaje con los pasos de su pedido (solo en el pedido del Dueño).
type MensajeConPasos struct {
	MensajeAsistente
	Pasos []PasoAsistente
	// Adjunto es la foto adjunta del pedido (nil si no hay); solo se llena en un pedido.
	Adjunto *AdjuntoAsistente
}

// ConversacionCompleta es una conversación con todos sus mensajes y pasos.
type ConversacionCompleta struct {
	ID       int64
	CreadoEn time.Time
	Mensajes []MensajeConPasos
}

// AdjuntoAsistente es la foto de boleta adjunta a un pedido del Dueño (asistente_adjunto, solo
// agregado). Los bytes no se guardan acá: viven como foto pendiente de la lectura.
type AdjuntoAsistente struct {
	ID             int64
	ConversacionID int64
	MensajeID      int64
	ProveedorID    int64
	Mime           string
	Bytes          int
	SHA256         string
	Nombre         string // nombre del archivo elegido; "" = sin dato
	CreadoEn       time.Time
}
