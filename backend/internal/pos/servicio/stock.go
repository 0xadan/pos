package servicio

import (
	"context"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

// Stock opcional (RF-19, RN-05, T-PC6-04). El stock se mueve en la misma transacción que confirma la venta o registra
// la devolución, nunca por el outbox, y nunca la frena: el puerto saltea lo que no puede mover.

// Stock es el puerto hacia el catálogo que mueve el stock de los productos con control efectivo.
type Stock interface {
	// DescontarVentaTx baja el stock de cada línea; idempotente por ítem de venta.
	DescontarVentaTx(ctx context.Context, tx db.Ejecutor, lineas []dominio.LineaStock) error
	// ReponerDevolucionTx sube el stock de los ítems devueltos que habían descontado; idempotente por devolución e ítem.
	ReponerDevolucionTx(ctx context.Context, tx db.Ejecutor, devolucionID int64, lineas []dominio.LineaStock) error
	// ControlGlobal dice si el interruptor global del control de stock está prendido.
	ControlGlobal() bool
}

// descontarStock descuenta las líneas de la venta que se acaba de confirmar (antes de publicar VentaConfirmada).
func (s *Servicio) descontarStock(ctx context.Context, tx db.Ejecutor, v *dominio.Venta) error {
	if s.stock == nil || !s.stock.ControlGlobal() {
		return nil
	}
	return s.stock.DescontarVentaTx(ctx, tx, dominio.LineasStockVenta(v))
}

// reponerStock repone lo devuelto (solo lo que descontó una venta, aunque hoy el control esté apagado).
func (s *Servicio) reponerStock(ctx context.Context, tx db.Ejecutor, devolucionID int64, v *dominio.Venta, items []dominio.ItemADevolver) error {
	if s.stock == nil {
		return nil
	}
	return s.stock.ReponerDevolucionTx(ctx, tx, devolucionID, dominio.LineasStockDevolucion(v, items))
}
