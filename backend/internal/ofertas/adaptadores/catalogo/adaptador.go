// Package catalogo conecta ofertas/servicio.Catalogo con el módulo catálogo sin
// que ofertas dependa de sus tablas (RNF-07, RNF-08).
package catalogo

import (
	"context"
	"errors"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Adaptador implementa servicio.Catalogo sobre *catservicio.Servicio.
type Adaptador struct{ svc *catservicio.Servicio }

var _ servicio.Catalogo = (*Adaptador)(nil)

// Nuevo arma el adaptador.
func Nuevo(svc *catservicio.Servicio) *Adaptador { return &Adaptador{svc: svc} }

// ProductosParaOferta devuelve nombre, tipo, precio normal, costo y margen estimado
// (del producto o, si no tiene, el objetivo de su categoría, RN-17). Los pesables van
// por kilo (RN-06). Un producto ausente o dado de baja no está en el mapa.
func (a *Adaptador) ProductosParaOferta(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]dominio.ItemOferta, error) {
	out := make(map[int64]dominio.ItemOferta, len(ids))
	categorias := map[int64]dinero.PuntosBasicos{}
	for _, id := range ids {
		pv, ok, err := a.svc.BuscarActivoPorID(ctx, q, id)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		it, err := a.item(ctx, q, pv, categorias)
		if err != nil {
			return nil, err
		}
		if it.TipoProducto == dominio.TipoProductoNormal {
			codigos, err := a.svc.CodigosProductoEn(ctx, q, id)
			if err != nil {
				return nil, err
			}
			for _, c := range codigos { // el primero de unidad que sea EAN-13 o EAN-8 válido
				if c.UnidadesPorPack == 1 && catdominio.EsEANConsultable(c.Codigo) {
					it.CodigoBarras = c.Codigo
					break
				}
			}
		}
		out[id] = it
	}
	return out, nil
}

// item pasa un producto del catálogo a ítem de oferta, sin código de barras. categorias guarda los márgenes ya leídos.
func (a *Adaptador) item(ctx context.Context, q db.Ejecutor, pv catservicio.ProductoParaVenta,
	categorias map[int64]dinero.PuntosBasicos) (dominio.ItemOferta, error) {
	p := pv.Producto
	it := dominio.ItemOferta{ProductoID: p.ID, Nombre: p.Nombre, CostoCentavos: p.CostoCentavos, CostoReal: p.CostoReal,
		RubroNombre: pv.RubroNombre, CategoriaID: p.CategoriaID}
	switch p.Tipo {
	case catdominio.TipoNormal:
		it.TipoProducto = dominio.TipoProductoNormal
		if p.PrecioVentaCentavos != nil {
			it.PrecioNormalCentavos = *p.PrecioVentaCentavos
		}
		if p.ContenidoMilesimas != nil && p.UnidadContenido != nil {
			it.ContenidoMilesimas, it.UnidadContenido = *p.ContenidoMilesimas, *p.UnidadContenido
		}
	case catdominio.TipoPesable:
		it.TipoProducto = dominio.TipoProductoPesable
		if p.PrecioKgCentavos != nil {
			it.PrecioNormalCentavos = *p.PrecioKgCentavos
		}
	default:
		it.TipoProducto = dominio.TipoProductoPrecioLibre
	}
	if p.MargenEstimadoPB != nil {
		it.MargenEstimadoPB = *p.MargenEstimadoPB
		return it, nil
	}
	pb, visto := categorias[p.CategoriaID]
	if !visto {
		c, err := a.svc.CategoriaEn(ctx, q, p.CategoriaID)
		if err != nil {
			return it, err
		}
		pb = c.MargenObjetivoPB
		categorias[p.CategoriaID] = pb
	}
	it.MargenEstimadoPB = pb
	return it, nil
}

// ProductosDeCategoria son los activos de la categoría, por nombre.
func (a *Adaptador) ProductosDeCategoria(ctx context.Context, q db.Ejecutor, categoriaID int64) ([]dominio.ItemOferta, error) {
	vs, err := a.svc.ActivosDeCategoria(ctx, q, categoriaID)
	if err != nil {
		return nil, err
	}
	return a.items(ctx, q, vs)
}

// ProductosActivos son todos los activos, por nombre.
func (a *Adaptador) ProductosActivos(ctx context.Context, q db.Ejecutor) ([]dominio.ItemOferta, error) {
	vs, err := a.svc.Activos(ctx, q)
	if err != nil {
		return nil, err
	}
	return a.items(ctx, q, vs)
}

func (a *Adaptador) items(ctx context.Context, q db.Ejecutor, vs []catservicio.ProductoParaVenta) ([]dominio.ItemOferta, error) {
	categorias := map[int64]dinero.PuntosBasicos{}
	out := make([]dominio.ItemOferta, 0, len(vs))
	for _, pv := range vs {
		it, err := a.item(ctx, q, pv, categorias)
		if err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, nil
}

// ProductosPorID son los activos de esos ids, leídos de una vez y sin códigos.
func (a *Adaptador) ProductosPorID(ctx context.Context, q db.Ejecutor, ids []int64) (map[int64]dominio.ItemOferta, error) {
	vs, err := a.svc.ActivosPorID(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	categorias := map[int64]dinero.PuntosBasicos{}
	out := make(map[int64]dominio.ItemOferta, len(vs))
	for _, pv := range vs {
		it, err := a.item(ctx, q, pv, categorias)
		if err != nil {
			return nil, err
		}
		out[it.ProductoID] = it
	}
	return out, nil
}

// NombreCategoria dice si la categoría existe y está activa.
func (a *Adaptador) NombreCategoria(ctx context.Context, q db.Ejecutor, id int64) (string, bool, error) {
	c, err := a.svc.CategoriaEn(ctx, q, id)
	if errors.Is(err, catdominio.ErrNoExiste) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return c.Nombre, c.Activo, nil
}
