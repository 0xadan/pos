package servicio

import (
	"context"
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
