package servicio

import (
	"context"
	"time"

	"pos/backend/internal/shared/db"
)

// Lo que muestra «Ventas sin factura» (lámina I-Facturas-todo-en-orden): de qué se cobró y las facturas descartadas.

// DatosSinFactura es lo cobrado que no tiene factura.
type DatosSinFactura struct {
	// Medio: "Efectivo", "Transferencia", "QR", "Tarjeta con Point", "Tarjeta a mano", "Tarjeta", "Fiado", "Varios" o
	// "Mercado Pago" (cobro sin venta); vacío si no se sabe.
	Medio         string
	CuentaNombre  *string
	MontoCentavos int64
	NumeroTicket  *int64
}

// Descartado es una factura que el Dueño decidió no hacer.
type Descartado struct {
	ComprobanteID      int64
	VentaID            *int64
	Creado, Descartado time.Time
	Motivo             string
	DatosSinFactura
}

// RepoSinFactura lee esos datos. Solo lectura.
type RepoSinFactura interface {
	// SinFactura resume los pagos sin factura de la venta (o el pago pedido); manual suma el efectivo y el fiado.
	SinFactura(ctx context.Context, q db.Ejecutor, ventaID, pagoID int64, manual bool) (DatosSinFactura, error)
	// SinFacturaCobro: el medio, la cuenta y el monto de un cobro recibido sin venta; vacío si no existe.
	SinFacturaCobro(ctx context.Context, q db.Ejecutor, cobroID int64) (DatosSinFactura, error)
	Descartados(ctx context.Context, q db.Ejecutor, desde time.Time) ([]Descartado, error)
}
