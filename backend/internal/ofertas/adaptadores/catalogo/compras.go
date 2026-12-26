package catalogo

import "context"

// UltimaCompraDeProducto es el día de la última compra no anulada del producto (nil = sin compras).
func (a *Adaptador) UltimaCompraDeProducto(ctx context.Context, productoID int64) (*string, error) {
	r, err := a.svc.ResumenVentasProducto(ctx, productoID)
	if err != nil {
		return nil, err
	}
	return r.UltimaCompra, nil
}
