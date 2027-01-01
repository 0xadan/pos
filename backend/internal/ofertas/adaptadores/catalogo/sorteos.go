package catalogo

import (
	"context"

	"pos/backend/internal/ofertas/servicio"
)

var _ servicio.CatalogoSorteos = (*Adaptador)(nil)

// NombreProducto es el nombre de hoy, aunque el producto esté dado de baja (premio de un sorteo).
func (a *Adaptador) NombreProducto(ctx context.Context, id int64) (string, error) {
	p, err := a.svc.Producto(ctx, id)
	return p.Nombre, err
}
