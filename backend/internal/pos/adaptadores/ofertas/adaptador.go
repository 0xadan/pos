// Package ofertas conecta pos/servicio.Ofertas con el módulo ofertas sin que pos
// dependa de sus tablas (RNF-07, RNF-08). Sin red: solo lecturas de SQLite.
package ofertas

import (
	"context"
	"errors"

	ofdominio "pos/backend/internal/ofertas/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

// Adaptador implementa servicio.Ofertas sobre *ofservicio.Servicio.
type Adaptador struct{ svc *ofservicio.Servicio }

var _ servicio.Ofertas = (*Adaptador)(nil)

// Nuevo arma el adaptador.
func Nuevo(svc *ofservicio.Servicio) *Adaptador { return &Adaptador{svc: svc} }

func aOfertaTicket(o ofservicio.Oferta) dominio.OfertaTicket {
	t := dominio.OfertaTicket{
		ID:                o.ID,
		Titulo:            o.Titulo,
		Tipo:              dominio.TipoOferta(o.Tipo),
		PrecioCentavos:    o.PrecioCentavos,
		CantidadMinima:    o.CantidadMinima,
		DescuentoCentavos: o.DescuentoCentavos,
		DescuentoPB:       o.DescuentoPB,
		VigenciaDesde:     o.VigenciaDesde,
		VigenciaHasta:     o.VigenciaHasta,
		Vigente:           o.Vigente,
		Apagada:           o.Apagada != nil,
		Mezcla:            o.DeGrupo(),
		GrupoNombre:       o.Grupo.Nombre,
		Items:             make([]dominio.ItemOfertaTicket, 0, len(o.Items)),
	}
	t.MargenMinimoPB = o.MargenMinimoPB
	t.MontoMinimoCentavos = o.MontoMinimoCentavos
	for _, e := range o.Escalones {
		t.Escalones = append(t.Escalones, dominio.Escalon{CantidadDesde: e.CantidadDesde, PrecioCentavos: e.PrecioCentavos})
	}
	for _, it := range o.Items {
		// La escalera solo toma productos NORMAL: el que dejó de serlo sale (lo ya cargado se conserva).
		if o.Tipo == ofdominio.TipoEscalera && it.TipoProducto != ofdominio.TipoProductoNormal {
			continue
		}
		t.Items = append(t.Items, dominio.ItemOfertaTicket{
			ProductoID:           it.ProductoID,
			Rol:                  dominio.RolOferta(it.Rol),
			CantidadMilesimas:    it.CantidadMilesimas,
			PrecioNormalCentavos: it.PrecioNormalCentavos,
			Pesable:              it.TipoProducto == ofdominio.TipoProductoPesable,
			Fuera:                it.Fuera,
		})
	}
	return t
}

// Aplicables devuelve las vigentes ahora más las ya presentes en el ticket.
func (a *Adaptador) Aplicables(ctx context.Context, q db.Ejecutor, presentes []int64) ([]dominio.OfertaTicket, error) {
	vigentes, err := a.svc.VigentesParaCaja(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]dominio.OfertaTicket, 0, len(vigentes)+len(presentes))
	vistas := make(map[int64]bool, len(vigentes))
	for _, o := range vigentes {
		vistas[o.ID] = true
		out = append(out, aOfertaTicket(o))
	}
	for _, id := range presentes {
		if vistas[id] {
			continue
		}
		vistas[id] = true
		o, ok, err := a.svc.ParaCaja(ctx, q, id)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, aOfertaTicket(o))
		}
	}
	return out, nil
}

// ParticipaEnMonto son las ofertas por monto vigentes en las que hoy participa el producto.
func (a *Adaptador) ParticipaEnMonto(ctx context.Context, q db.Ejecutor, productoID int64) ([]int64, error) {
	return a.svc.ParticipaEnMonto(ctx, q, productoID)
}

// Oferta devuelve una oferta en cualquier estado.
func (a *Adaptador) Oferta(ctx context.Context, q db.Ejecutor, id int64) (dominio.OfertaTicket, bool, error) {
	o, ok, err := a.svc.ParaCaja(ctx, q, id)
	if err != nil || !ok {
		return dominio.OfertaTicket{}, false, err
	}
	return aOfertaTicket(o), true, nil
}

func aAviso(a ofservicio.Aviso) servicio.AvisoOferta {
	return servicio.AvisoOferta{ID: a.ID, OfertaID: a.OfertaID, VentaID: a.VentaID, Aceptado: a.Aceptado}
}

// MarcarAviso registra que se mostró o se aceptó la venta cruzada (RF-84).
func (a *Adaptador) MarcarAviso(ctx context.Context, ventaID, ofertaID int64, aceptado bool) (servicio.AvisoOferta, error) {
	av, err := a.svc.MarcarAviso(ctx, ventaID, ofertaID, aceptado)
	if err != nil {
		if e, ok := errors.AsType[*ofdominio.Error](err); ok && e.Codigo == ofdominio.CodigoAvisoNoCorresponde {
			return servicio.AvisoOferta{}, &dominio.Error{Codigo: dominio.CodigoAvisoNoCorresponde, Mensaje: e.Mensaje}
		}
		return servicio.AvisoOferta{}, err
	}
	return aAviso(av), nil
}

// AvisoDe devuelve el aviso de la oferta en la venta, si existe.
func (a *Adaptador) AvisoDe(ctx context.Context, q db.Ejecutor, ventaID, ofertaID int64) (servicio.AvisoOferta, bool, error) {
	av, ok, err := a.svc.AvisoDe(ctx, q, ventaID, ofertaID)
	if err != nil || !ok {
		return servicio.AvisoOferta{}, false, err
	}
	return aAviso(av), true, nil
}
