package servicio

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/db"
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

// FacturaImprimible es una Factura C con CAE lista para imprimir. Datos va sin Comercio: lo completa el manejador.
type FacturaImprimible struct {
	ComprobanteID int64
	Datos         dominio.DatosFactura
	// Impresa: ya figuraba entregada en papel; el papel único del botón sale marcado como copia.
	Impresa bool
}

// FacturasVenta es el estado de la facturación de una venta y sus facturas con CAE (T-PC3-06, RF-55, RN-13).
type FacturasVenta struct {
	// Resuelta: el evento de facturación de la venta ya terminó (con o sin comprobantes).
	Resuelta bool
	// Pendientes: comprobantes de la venta en PendienteCAE.
	Pendientes int
	// ConError: el evento de facturación ya falló o quedó incierto, o la serie está bloqueada: no vale esperar.
	ConError bool
	// Facturas: solo las que tienen CAE, en orden de id.
	Facturas []FacturaImprimible
}

// FuenteFacturas da las facturas de una venta. facturacionEventoID 0 = no hay evento que esperar (reimpresión).
type FuenteFacturas interface {
	FacturasDeVenta(ctx context.Context, ventaID, facturacionEventoID int64) (FacturasVenta, error)
	Factura(ctx context.Context, comprobanteID int64) (FacturaImprimible, error)
}

// FuenteCobroCC da lo que lleva el comprobante de un cobro de cuenta y su factura (T-NUE-43).
type FuenteCobroCC interface {
	DatosCobroCC(ctx context.Context, pagoID int64) (dominio.DatosCobroCC, error)
	FacturasDeCobro(ctx context.Context, pagoID, facturacionEventoID int64) (FacturasVenta, error)
}

// RegistroEntrega marca IMPRESO en los comprobantes, dentro de la transacción que cierra el evento.
// sobrescribir=false (impresión automática y P) no pisa DIGITAL ni RECHAZADO; true es el botón "Imprimir factura".
type RegistroEntrega interface {
	MarcarImpresos(ctx context.Context, tx db.Ejecutor, ids []int64, sobrescribir bool) error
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
