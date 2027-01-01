// Package ventas conecta ofertas/servicio.Ventas con el módulo pos sin que ofertas dependa de
// sus tablas (RNF-07, RNF-08). Sin red: solo lecturas de SQLite (RF-85, CP-61).
package ventas

import (
	"context"
	"time"

	ofdominio "pos/backend/internal/ofertas/dominio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	posdominio "pos/backend/internal/pos/dominio"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
)

// Adaptador implementa servicio.Ventas sobre *posservicio.Servicio.
type Adaptador struct{ svc *posservicio.Servicio }

var (
	_ ofservicio.Ventas          = (*Adaptador)(nil)
	_ ofservicio.VentasDetalle   = (*Adaptador)(nil)
	_ ofservicio.VentasPorTicket = (*Adaptador)(nil)

	_ ofservicio.VentasPorUnidad = (*Adaptador)(nil)
)

// UnidadesPorTicket son las unidades que llevó cada venta con la oferta.
func (a *Adaptador) UnidadesPorTicket(ctx context.Context, ofertaID int64) ([]int64, error) {
	return a.svc.UnidadesPorTicketDeOferta(ctx, ofertaID)
}

// VendidoPorOferta es lo vendido en las líneas de cada oferta.
func (a *Adaptador) VendidoPorOferta(ctx context.Context) (map[int64]dinero.Milesimas, error) {
	return a.svc.VendidoPorOferta(ctx)
}

// VendidoDeProducto es lo vendido del producto en [desde, hasta).
func (a *Adaptador) VendidoDeProducto(ctx context.Context, productoID int64, desde, hasta time.Time) (dinero.Milesimas, error) {
	return a.svc.VendidoDeProducto(ctx, productoID, desde, hasta)
}

// VendidoEnOferta son las unidades y los gramos de las líneas de una oferta.
func (a *Adaptador) VendidoEnOferta(ctx context.Context, ofertaID int64) (dinero.Milesimas, dinero.Milesimas, error) {
	return a.svc.VendidoEnOferta(ctx, ofertaID)
}

// VendidoDeProductos es VendidoDeProducto de varios.
func (a *Adaptador) VendidoDeProductos(ctx context.Context, ids []int64, desde, hasta time.Time) (map[int64]dinero.Milesimas, error) {
	return a.svc.VendidoDeProductos(ctx, ids, desde, hasta)
}

// GananciaDeOfertas es la ganancia neta de lo vendido con oferta en [desde, hasta).
func (a *Adaptador) GananciaDeOfertas(ctx context.Context, desde, hasta time.Time) (dinero.Centavos, bool, error) {
	return a.svc.GananciaDeOfertas(ctx, desde, hasta)
}

// Nuevo arma el adaptador.
func Nuevo(svc *posservicio.Servicio) *Adaptador { return &Adaptador{svc: svc} }

// ProductosPorTicket devuelve los productos distintos de cada venta confirmada de [desde, hasta).
func (a *Adaptador) ProductosPorTicket(ctx context.Context, desde, hasta time.Time) ([]ofdominio.TicketProductos, error) {
	ts, err := a.svc.ProductosPorTicket(ctx, desde, hasta)
	if err != nil {
		return nil, err
	}
	out := make([]ofdominio.TicketProductos, 0, len(ts))
	for _, t := range ts {
		out = append(out, ofdominio.TicketProductos{VentaID: t.VentaID, Productos: t.ProductoIDs})
	}
	return out, nil
}

func importes(i posdominio.ImportesRentabilidad) ofservicio.ImportesVentas {
	return ofservicio.ImportesVentas{MontoCentavos: i.MontoCentavos, CostoCentavos: i.CostoCentavos, GananciaCentavos: i.GananciaCentavos,
		ComisionCentavos: i.ComisionCentavos, NetaCentavos: i.NetaCentavos, GananciaEstimada: i.GananciaEstimada, ComisionEstimada: i.ComisionEstimada,
		TuvoPagosDigitales: i.TuvoPagosDigitales}
}

// ResultadoVentas devuelve ventas asociadas y margen de la oferta y de su conjunto.
func (a *Adaptador) ResultadoVentas(ctx context.Context, ofertaID int64, disparadores []int64, margenMinimoPB dinero.PuntosBasicos) (ofservicio.ResultadoVentas, error) {
	r, err := a.svc.RentabilidadOferta(ctx, ofertaID, disparadores, margenMinimoPB)
	if err != nil {
		return ofservicio.ResultadoVentas{}, err
	}
	out := ofservicio.ResultadoVentas{VentasAsociadas: r.VentasAsociadas, Oferta: importes(r.Oferta),
		Conjunto: ofservicio.ConjuntoVentas{ImportesVentas: importes(r.Conjunto.ImportesRentabilidad),
			MargenRequeridoCentavos: r.Conjunto.MargenRequeridoCentavos, CumplePiso: r.Conjunto.CumplePiso}}
	for _, av := range r.Avisos {
		out.Avisos = append(out.Avisos, ofservicio.AvisoComision{CuentaCobroID: av.CuentaCobroID, Mensaje: av.Mensaje})
	}
	return out, nil
}
