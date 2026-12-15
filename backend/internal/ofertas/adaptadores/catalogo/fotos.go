package catalogo

import (
	"context"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
)

var _ servicio.FotosProductos = (*Adaptador)(nil)

// FotosDe devuelve la dirección de la foto de cada producto; sin foto o dado de baja no está en el mapa.
func (a *Adaptador) FotosDe(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string, len(ids))
	for _, id := range ids {
		pv, ok, err := a.svc.BuscarActivoPorID(ctx, q, id)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if u := catdominio.URLFoto(id, pv.Producto.FotoPath); u != nil {
			out[id] = *u
		}
	}
	return out, nil
}
