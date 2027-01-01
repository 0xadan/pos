// Package ofertas es el adaptador de los puertos OfertasVigentes (T-NUE-80) y AlCambiarPrecios (RN-25) del catálogo.
package ofertas

import (
	"context"

	"pos/backend/internal/catalogo/servicio"
	ofertasdominio "pos/backend/internal/ofertas/dominio"
	ofertas "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Adaptador lee las ofertas que rigen hoy.
type Adaptador struct{ svc *ofertas.Servicio }

var (
	_ servicio.OfertasVigentes  = Adaptador{}
	_ servicio.AlCambiarPrecios = Adaptador{}
)

// Nuevo arma el adaptador.
func Nuevo(svc *ofertas.Servicio) Adaptador { return Adaptador{svc: svc} }

// OfertaDeProducto elige, entre las vigentes que incluyen el producto, la de precio directo más barata; si no
// hay de precio, la primera.
func (a Adaptador) OfertaDeProducto(ctx context.Context, q db.Ejecutor, productoID int64) (*servicio.OfertaDeProducto, error) {
	vigentes, err := a.svc.VigentesParaCaja(ctx, q)
	if err != nil {
		return nil, err
	}
	var elegida *servicio.OfertaDeProducto
	for _, o := range vigentes {
		var item *ofertasdominio.ItemOferta
		for _, i := range o.Items {
			if i.ProductoID == productoID && !i.Fuera {
				item = &i
				break
			}
		}
		if item == nil {
			continue
		}
		c := &servicio.OfertaDeProducto{ID: o.ID, Titulo: o.Titulo, Tipo: string(o.Tipo),
			CantidadMinima: o.CantidadMinima, Hasta: o.VigenciaHasta}
		for _, e := range o.Escalones {
			c.Escalones = append(c.Escalones, servicio.EscalonDeProducto{CantidadDesde: e.CantidadDesde, PrecioCentavos: e.PrecioCentavos})
		}
		switch o.Tipo {
		case ofertasdominio.TipoCruzada, ofertasdominio.TipoEscalera, ofertasdominio.TipoMonto:
		case ofertasdominio.TipoCategoria: // un porcentaje sobre el precio de hoy
			precio := item.PrecioNormalCentavos - dinero.DescuentoTruncado(item.PrecioNormalCentavos, o.DescuentoPB)
			c.PrecioCentavos = &precio
		default:
			precio := o.PrecioCentavos
			c.PrecioCentavos = &precio
		}
		switch {
		case elegida == nil:
			elegida = c
		case directa(o.Tipo) && (!directa(ofertasdominio.TipoOferta(elegida.Tipo)) || *c.PrecioCentavos < *elegida.PrecioCentavos):
			elegida = c
		}
	}
	return elegida, nil
}

// directa dice si la oferta es un precio por unidad o por kilo.
func directa(t ofertasdominio.TipoOferta) bool {
	return t == ofertasdominio.TipoPrecio || t == ofertasdominio.TipoCategoria
}

// PreciosCambiados apaga las ofertas que quedaron bajo el costo y saca de las categorías a los que ya no cumplen, en la
// transacción del cambio.
func (a Adaptador) PreciosCambiados(ctx context.Context, tx db.Ejecutor, cambios []servicio.CambioProducto) error {
	productos := make(map[int64]bool, len(cambios))
	for _, c := range cambios {
		productos[c.ProductoID] = c.SubioCosto
	}
	return a.svc.RevisarCostos(ctx, tx, productos)
}
