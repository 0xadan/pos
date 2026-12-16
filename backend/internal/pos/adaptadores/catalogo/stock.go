package catalogo

import (
	"context"

	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

// Stock opcional (RF-19, T-PC6-04): el adaptador del puerto servicio.Stock sobre el catálogo.

var _ servicio.Stock = (*Adaptador)(nil)

func aLineasMovimiento(lineas []dominio.LineaStock) []catservicio.LineaMovimientoStock {
	out := make([]catservicio.LineaMovimientoStock, len(lineas))
	for i, l := range lineas {
		out[i] = catservicio.LineaMovimientoStock{ProductoID: l.ProductoID, ItemVentaID: l.ItemID, Delta: l.DeltaMilesimas}
	}
	return out
}

// DescontarVentaTx baja el stock de las líneas de una venta confirmada.
func (a *Adaptador) DescontarVentaTx(ctx context.Context, tx db.Ejecutor, lineas []dominio.LineaStock) error {
	return a.svc.MoverStockTx(ctx, tx, aLineasMovimiento(lineas))
}

// ReponerDevolucionTx sube el stock de los ítems devueltos.
func (a *Adaptador) ReponerDevolucionTx(ctx context.Context, tx db.Ejecutor, devolucionID int64, lineas []dominio.LineaStock) error {
	return a.svc.ReponerDevolucionTx(ctx, tx, devolucionID, aLineasMovimiento(lineas))
}

// ControlGlobal dice si el interruptor global de stock está prendido.
func (a *Adaptador) ControlGlobal() bool { return a.svc.StockGlobal() }
