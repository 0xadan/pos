package servicio

import (
	"context"
	"slices"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// TicketProductos son los productos distintos de una venta (RF-85 a).
type TicketProductos = dominio.TicketProductos

// ProductosPorTicket lista los productos NORMAL de cada venta confirmada de [desde, hasta), en el pool de lectura.
func (s *Servicio) ProductosPorTicket(ctx context.Context, desde, hasta time.Time) ([]TicketProductos, error) {
	var out []TicketProductos
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		out, err = s.repo.ProductosPorTicket(ctx, q, desde, hasta)
		return err
	})
	return out, err
}

// RentabilidadOferta arma el resultado de ventas y margen de una oferta con las ventas que tienen líneas
// suyas (por oferta_id, sin rango de fechas) y todas sus devoluciones hasta ahora (RF-85 b, RN-25).
func (s *Servicio) RentabilidadOferta(ctx context.Context, ofertaID int64, disparadores []int64, margenMinimoPB dinero.PuntosBasicos) (dominio.RentabilidadOferta, error) {
	var datos dominio.DatosRentabilidad
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		ids, err := s.repo.VentasDeOferta(ctx, q, ofertaID)
		if err != nil {
			return err
		}
		datos, err = s.repo.DatosRentabilidadVentas(ctx, q, ids)
		return err
	})
	if err != nil {
		return dominio.RentabilidadOferta{}, err
	}
	if s.comisiones != nil {
		if datos.Tarifas, err = s.comisiones.Tarifas(ctx); err != nil {
			return dominio.RentabilidadOferta{}, err
		}
	}
	datos.Zona = zonaInformes
	return dominio.ArmarRentabilidadOferta(datos, dominio.FiltroOferta{OfertaID: ofertaID, Disparadores: disparadores, MargenMinimoPB: margenMinimoPB})
}

// UnidadesPorTicketDeOferta son las unidades que llevó con la oferta cada venta confirmada que la tiene (RF-93).
func (s *Servicio) UnidadesPorTicketDeOferta(ctx context.Context, ofertaID int64) ([]int64, error) {
	return s.repo.UnidadesPorTicketDeOferta(ctx, s.base.Lector(), ofertaID)
}

// VendidoPorOferta es lo vendido en las líneas de cada oferta (T-NUE-32).
func (s *Servicio) VendidoPorOferta(ctx context.Context) (map[int64]dinero.Milesimas, error) {
	return s.repo.VendidoPorOferta(ctx, s.base.Lector())
}

// VendidoDeProducto es lo vendido del producto en [desde, hasta).
func (s *Servicio) VendidoDeProducto(ctx context.Context, productoID int64, desde, hasta time.Time) (dinero.Milesimas, error) {
	return s.repo.VendidoDeProducto(ctx, s.base.Lector(), productoID, desde, hasta)
}

// VendidoEnOferta son las unidades (en milésimas) y los gramos vendidos en las líneas de una oferta.
func (s *Servicio) VendidoEnOferta(ctx context.Context, ofertaID int64) (dinero.Milesimas, dinero.Milesimas, error) {
	return s.repo.VendidoEnOferta(ctx, s.base.Lector(), ofertaID)
}

// VendidoDeProductos es VendidoDeProducto de varios, en una sola lectura.
func (s *Servicio) VendidoDeProductos(ctx context.Context, ids []int64, desde, hasta time.Time) (map[int64]dinero.Milesimas, error) {
	return s.repo.VendidoDeProductos(ctx, s.base.Lector(), ids, desde, hasta)
}

// GananciaDeOfertas es la ganancia neta de las líneas con oferta vendidas en [desde, hasta); estimada dice
// si algún costo o comisión no es real.
func (s *Servicio) GananciaDeOfertas(ctx context.Context, desde, hasta time.Time) (dinero.Centavos, bool, error) {
	var (
		porOferta map[int64][]int64
		datos     dominio.DatosRentabilidad
	)
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		if porOferta, err = s.repo.VentasConOfertas(ctx, q, desde, hasta); err != nil {
			return err
		}
		vistas := map[int64]bool{}
		var ids []int64
		for _, vs := range porOferta {
			for _, v := range vs {
				if !vistas[v] {
					vistas[v] = true
					ids = append(ids, v)
				}
			}
		}
		slices.Sort(ids)
		datos, err = s.repo.DatosRentabilidadVentas(ctx, q, ids)
		return err
	})
	if err != nil {
		return 0, false, err
	}
	if s.comisiones != nil {
		if datos.Tarifas, err = s.comisiones.Tarifas(ctx); err != nil {
			return 0, false, err
		}
	}
	datos.Zona = zonaInformes
	var (
		total    dinero.Centavos
		estimada bool
	)
	for id := range porOferta {
		r, err := dominio.ArmarRentabilidadOferta(datos, dominio.FiltroOferta{OfertaID: id})
		if err != nil {
			return 0, false, err
		}
		total += r.Oferta.NetaCentavos
		estimada = estimada || r.Oferta.GananciaEstimada || r.Oferta.ComisionEstimada
	}
	return total, estimada, nil
}
