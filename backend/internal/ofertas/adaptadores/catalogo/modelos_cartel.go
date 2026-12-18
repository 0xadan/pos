package catalogo

import (
	"context"
	"errors"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
)

var _ servicio.ModelosCartel = (*Adaptador)(nil)

// AltoModeloCartel devuelve el alto de un modelo de cartel activo (T-DIS-14, ADR 0078) y traduce los errores del
// catálogo a los de ofertas: no_existe (404) y modelo_de_baja (409).
func (a *Adaptador) AltoModeloCartel(ctx context.Context, id int64) (int, error) {
	alto, err := a.svc.ModeloCartelParaImprimir(ctx, id)
	if err == nil {
		return alto, nil
	}
	if e, ok := errors.AsType[*catdominio.Error](err); ok {
		switch e.Codigo {
		case catdominio.CodigoNoExiste:
			return 0, dominio.NuevoError(dominio.CodigoNoExiste, "Ese modelo de cartel no existe.")
		case catdominio.ErrModeloDeBaja.Codigo:
			return 0, dominio.NuevoError(dominio.CodigoModeloDeBaja, "Ese modelo ya se eliminó. Elegí otro.")
		}
	}
	return 0, err
}
