package catalogo

import (
	"context"
	"errors"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// GrupoParaOferta devuelve el nombre del grupo de precio y los ids de sus productos activos (propuesta 0144).
func (a *Adaptador) GrupoParaOferta(ctx context.Context, q db.Ejecutor, id int64) (string, []int64, bool, error) {
	g, ids, err := a.svc.GrupoConIDs(ctx, q, id)
	if errors.Is(err, catdominio.ErrGrupoNoExiste) {
		return "", nil, false, nil
	}
	return g.Nombre, ids, err == nil, err
}
