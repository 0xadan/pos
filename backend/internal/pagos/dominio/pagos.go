package dominio

import (
	"context"
	"time"

	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// Tipos de pagos recibidos (T-PC2-05).

// PagoMP es un pago de Mercado Pago (id, estado, tipos, monto en centavos, UTC).
type PagoMP struct {
	ID                int64
	Estado            string
	Detalle           string
	TipoPago          string
	MedioPago         string
	Operacion         string
	Monto             dinero.Centavos
	Creado            time.Time
	E2EID             string
	CollectorID       int64
	ExternalReference string
	OrderID           string
}

// FiltroPagos acota la búsqueda de pagos.
type FiltroPagos struct {
	Desde, Hasta  time.Time
	MontoSimulado dinero.Centavos // solo el adaptador falso
}

// PagosMP busca pagos recibidos.
type PagosMP interface {
	BuscarPagos(ctx context.Context, token registro.Secreto, filtro FiltroPagos) ([]PagoMP, error)
}
