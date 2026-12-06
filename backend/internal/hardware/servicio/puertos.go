package servicio

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/hardware/dominio"
)

// Errores de la impresora (ADR 0018). El adaptador real los envuelve junto con
// la causa del sistema operativo.
var (
	// ErrNoEnviado: no salió ningún byte (no existe, sin permiso, ocupada, sin
	// dispositivo o venció sin escribir). Reintentar no duplica nada.
	ErrNoEnviado = errors.New("la impresora no recibió nada")
	// ErrIncierto: salió una parte o falló después de empezar. Reintentar
	// puede duplicar (un pulso de más abriría el cajón dos veces).
	ErrIncierto = errors.New("no se sabe si la impresora recibió todo")
)

// Impresora manda bytes ESC/POS crudos a la impresora.
type Impresora interface {
	Enviar(ctx context.Context, datos []byte) error
}

// FuenteTicket da los datos del ticket de una venta confirmada (sin comercio
// ni marca de reimpresión: los completa el manejador).
type FuenteTicket interface {
	DatosTicket(ctx context.Context, ventaID int64) (dominio.DatosTicket, error)
}

// FuenteCaja da los datos de los impresos de caja: ticket interno de un
// movimiento y Cierre X o Z de un turno (hasta nil = cierre si está cerrado,
// ahora si no). Sin comercio, tipo de cierre ni marca de reimpresión: los
// completa el manejador.
type FuenteCaja interface {
	DatosMovimiento(ctx context.Context, movimientoID int64) (dominio.DatosMovimiento, error)
	DatosCierre(ctx context.Context, turnoID int64, hasta *time.Time) (dominio.DatosCierre, error)
}

// Estados y objetos de los avisos a la caja (WS "impresora").
const (
	AvisoReintentando = "reintentando"
	AvisoDescartado   = "descartado"
	AvisoOK           = "ok"

	ObjetoTicket = "ticket"
	ObjetoCajon  = "cajon"
	ObjetoCaja   = "caja"
)

// Aviso es lo que ve la caja cuando la impresora falla o se recupera.
type Aviso struct {
	Estado        string
	Objeto        string
	NumeroTicket  int64
	DispositivoID int64
	Mensaje       string
}

// Avisador lleva los avisos a la caja. No bloquea.
type Avisador interface {
	Avisar(a Aviso)
}
