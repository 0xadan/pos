// Package ofertas adapta el módulo de ofertas a «Proponer con IA» (RF-57, RN-24, ADR 0089). No es una función del
// asistente: el modelo no puede llamarlo.
package ofertas

import (
	"context"
	"errors"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	ofdominio "pos/backend/internal/ofertas/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/dinero"
)

// Ofertas es lo que se usa de ofertas/servicio.
type Ofertas interface {
	PublicacionVarias(ctx context.Context, ofertaIDs, productoIDs []int64) (ofservicio.Pieza, error)
	Cartel(ctx context.Context, id int64) (ofdominio.Cartel, error)
}

type adaptador struct{ of Ofertas }

// Nuevo da la lista blanca que sale a la IA: nombres, precios de venta y vigencia.
func Nuevo(of Ofertas) servicio.OfertasParaTexto { return adaptador{of} }

// OfertasParaTexto valida las ofertas como la pieza y devuelve solo lo publicable.
func (a adaptador) OfertasParaTexto(ctx context.Context, ids []int64) ([]dominio.OfertaParaTexto, error) {
	pieza, err := a.of.PublicacionVarias(ctx, ids, nil)
	if err != nil {
		if e, ok := errors.AsType[*ofdominio.Error](err); ok {
			return nil, &dominio.ErrorCompra{Codigo: e.Codigo, Mensaje: e.Mensaje}
		}
		return nil, err
	}
	out := make([]dominio.OfertaParaTexto, 0, len(pieza.Ofertas))
	for _, p := range pieza.Ofertas {
		c, err := a.of.Cartel(ctx, p.OfertaID)
		if err != nil {
			return nil, err
		}
		t := dominio.OfertaParaTexto{Titulo: c.Titulo, Productos: c.Productos, Oferta: c.Destacado, Detalle: c.Detalle, Vigencia: c.Vigencia}
		if p.Tipo != ofdominio.TipoCruzada && p.Tipo != ofdominio.TipoCategoria { // ninguna de las dos tiene un precio
			t.PrecioNormal = dinero.FormatearPantalla(p.PrecioNormalCentavos)
			if p.Tipo != ofdominio.TipoEscalera { // la escalera no tiene un precio solo: van todos en Oferta
				t.PrecioOferta = dinero.FormatearPantalla(p.PrecioOfertaCentavos)
			}
		}
		out = append(out, t)
	}
	return out, nil
}
