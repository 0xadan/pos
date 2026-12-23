package dominio

import (
	"context"
	"time"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// PedidoOrdenQR son los datos de una orden en la caja. Con el mismo intento
// se arma siempre el mismo pedido (misma clave, mismo cuerpo).
type PedidoOrdenQR struct {
	ClaveIdempotencia string
	ReferenciaExterna string
	ExternalPosID     string
	Monto             dinero.Centavos
	Vencimiento       time.Duration
}

// OrdenMP es una orden de Mercado Pago. PagoID viene vacío si no hay pago.
type OrdenMP struct {
	ID                string
	ReferenciaExterna string
	Status            string
	PagoID            string
	Monto             dinero.Centavos
}

// OrdenesMP maneja las órdenes del QR estático (RF-08). Devuelve
// ErrMPSinConexion (red, 5xx o timeout), *LimiteMP (429: Mercado Pago pide
// esperar; no es un corte), ErrMPTokenRechazado o uno de los errores de orden,
// nunca el token ni la respuesta.
type OrdenesMP interface {
	CrearOrdenQR(ctx context.Context, token registro.Secreto, pedido PedidoOrdenQR) (OrdenMP, error)
	ConsultarOrden(ctx context.Context, token registro.Secreto, ordenID string) (OrdenMP, error)
	CancelarOrden(ctx context.Context, token registro.Secreto, ordenID, claveIdempotencia string) error
}

// ReembolsoOrdenes devuelve entera una orden ya cobrada (POST /v1/orders/{id}/refund). Lo implementan los
// adaptadores de órdenes que saben hacerlo.
type ReembolsoOrdenes interface {
	DevolverOrden(ctx context.Context, token registro.Secreto, ordenID, claveIdempotencia string) error
}
