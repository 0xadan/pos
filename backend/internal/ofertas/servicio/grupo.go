package servicio

import (
	"context"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
)

// gruposDePrecio es la parte opcional del puerto Catalogo que da un grupo de precio (RF-93) con los ids de sus
// productos; ok = false si no existe.
type gruposDePrecio interface {
	GrupoParaOferta(ctx context.Context, q db.Ejecutor, id int64) (nombre string, productoIDs []int64, ok bool, err error)
}

// itemsDeGrupo son los productos de hoy del grupo, de a uno (propuesta 0144).
func (s *Servicio) itemsDeGrupo(ctx context.Context, q db.Ejecutor, id int64) (dominio.GrupoOferta, []dominio.ItemOferta, error) {
	c, puede := s.cat.(gruposDePrecio)
	if !puede {
		return dominio.GrupoOferta{}, nil, dominio.DatosInvalidos("No se puede armar una oferta para un grupo.")
	}
	nombre, ids, ok, err := c.GrupoParaOferta(ctx, q, id)
	if err != nil {
		return dominio.GrupoOferta{}, nil, err
	}
	if !ok {
		return dominio.GrupoOferta{}, nil, dominio.DatosInvalidos("Ese grupo de precio no existe.")
	}
	if len(ids) == 0 {
		return dominio.GrupoOferta{}, nil, dominio.DatosInvalidos("Ese grupo de precio no tiene productos.")
	}
	items := make([]dominio.ItemOferta, 0, len(ids))
	for _, p := range ids {
		items = append(items, dominio.ItemOferta{ProductoID: p, CantidadMilesimas: 1000, Rol: dominio.RolItem})
	}
	return dominio.GrupoOferta{ID: id, Nombre: nombre}, items, nil
}
