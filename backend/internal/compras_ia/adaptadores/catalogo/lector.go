// Package catalogo es el adaptador de compras_ia que lee el catálogo a
// través de su servicio (RF-62). No escribe nada.
package catalogo

import (
	"context"
	"fmt"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
)

// Nombres de la categoría a la que llegan los productos importados.
const (
	rubroAlmacen     = "Almacén"
	categoriaGeneral = "General"
)

// Lector implementa servicio.LectorCatalogo.
type Lector struct{ svc *catservicio.Servicio }

var _ servicio.LectorCatalogo = (*Lector)(nil)

// NuevoLector arma el lector sobre el servicio del catálogo.
func NuevoLector(svc *catservicio.Servicio) *Lector { return &Lector{svc: svc} }

// CategoriaGeneral devuelve la categoría activa "General" del rubro activo "Almacén".
func (l *Lector) CategoriaGeneral(ctx context.Context) (int64, error) {
	rubros, err := l.svc.Rubros(ctx, false)
	if err != nil {
		return 0, err
	}
	for _, r := range rubros {
		if !catdominio.MismoNombre(r.Nombre, rubroAlmacen) {
			continue
		}
		cats, err := l.svc.Categorias(ctx, r.ID, false)
		if err != nil {
			return 0, err
		}
		for _, c := range cats {
			if catdominio.MismoNombre(c.Nombre, categoriaGeneral) {
				return c.ID, nil
			}
		}
	}
	return 0, fmt.Errorf("no está la categoría %s/%s: %w", rubroAlmacen, categoriaGeneral, catdominio.ErrNoExiste)
}

// ProductosACategorizar devuelve hasta limite productos activos, sin
// genéricos, con id > desdeID, en orden de id (categoriaID 0 = todas). El
// siguiente es el último id revisado si quedan más (la página puede venir
// corta, o vacía, por los genéricos salteados); nil si no hay más.
func (l *Lector) ProductosACategorizar(ctx context.Context, categoriaID, desdeID int64, limite int) ([]dominio.ProductoCatalogo, *int64, error) {
	if limite <= 0 {
		return nil, nil, catdominio.DatosInvalidos("El límite tiene que ser mayor que cero.")
	}
	ps, err := l.svc.Productos(ctx, catservicio.FiltroProductos{CategoriaID: categoriaID, DesdeID: desdeID, Limite: limite + 1})
	if err != nil {
		return nil, nil, err
	}
	var siguiente *int64
	if len(ps) > limite {
		ps = ps[:limite]
		ultimo := ps[limite-1].ID
		siguiente = &ultimo
	}
	cats, err := l.svc.Categorias(ctx, 0, true)
	if err != nil {
		return nil, nil, err
	}
	porID := make(map[int64]catdominio.Categoria, len(cats))
	for _, c := range cats {
		porID[c.ID] = c
	}
	out := []dominio.ProductoCatalogo{}
	for _, p := range ps {
		if p.CodigoGenerico != nil {
			continue
		}
		c := porID[p.CategoriaID]
		marca := ""
		if p.Marca != nil {
			marca = *p.Marca
		}
		out = append(out, dominio.ProductoCatalogo{
			ID: p.ID, Nombre: p.Nombre, Marca: marca, CategoriaID: p.CategoriaID, Categoria: c.Nombre, RubroID: c.RubroID,
		})
	}
	return out, siguiente, nil
}

// RubrosConCategorias devuelve los rubros activos con sus categorías activas, por id.
func (l *Lector) RubrosConCategorias(ctx context.Context) ([]dominio.RubroCatalogo, error) {
	rubros, err := l.svc.Rubros(ctx, false)
	if err != nil {
		return nil, err
	}
	cats, err := l.svc.Categorias(ctx, 0, false)
	if err != nil {
		return nil, err
	}
	porRubro := map[int64][]dominio.CategoriaCatalogo{}
	for _, c := range cats {
		porRubro[c.RubroID] = append(porRubro[c.RubroID], dominio.CategoriaCatalogo{ID: c.ID, Nombre: c.Nombre})
	}
	out := make([]dominio.RubroCatalogo, 0, len(rubros))
	for _, r := range rubros {
		out = append(out, dominio.RubroCatalogo{ID: r.ID, Nombre: r.Nombre, Categorias: porRubro[r.ID]})
	}
	return out, nil
}
