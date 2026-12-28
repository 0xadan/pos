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
	// ComisionCentavos es la comisión que MP le cobra al vendedor (fee_details
	// con fee_payer collector, RN-26). nil = MP no la informó o no se entiende.
	ComisionCentavos *dinero.Centavos
	Cuotas           int // las del pago; 0 = no las informó
	// NombrePagador es «Juan P.» (ver NombreCorto) y Medio "qr" o "point"; "" si Mercado Pago no lo informa. El nombre
	// nunca va a los logs ni al asistente de IA (ADR 0100).
	NombrePagador string
	Medio         string
	// Devuelto es lo devuelto del pago (transaction_amount_refunded); con algo devuelto no se factura solo (ADR 0114).
	Devuelto dinero.Centavos
}

// FiltroPagos acota la búsqueda de pagos.
type FiltroPagos struct {
	Desde, Hasta  time.Time
	MontoSimulado dinero.Centavos // solo el adaptador falso
	// Completa: si hay más pagos de los que se leen de una vez, devolver ErrMPLecturaCortada en vez de una parte.
	Completa bool
	// CualquierEstado: sin filtrar por aprobados. Un pago devuelto entero pasa a «refunded» y la búsqueda de siempre ya no
	// lo trae: hace falta para saber si un cobro se devolvió (ADR 0114, enmienda de 2026-12-26).
	CualquierEstado bool
}

// PagosMP busca pagos recibidos.
type PagosMP interface {
	BuscarPagos(ctx context.Context, token registro.Secreto, filtro FiltroPagos) ([]PagoMP, error)
}
