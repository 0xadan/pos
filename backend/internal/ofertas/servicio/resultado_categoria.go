package servicio

import (
	"context"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// «Cómo le fue» de una oferta por categoría: las unidades y los gramos van separados (RF-85 b, RN-31).

// VentasPorUnidad es la parte opcional del puerto Ventas que necesita una oferta por categoría.
type VentasPorUnidad interface {
	VendidoEnOferta(ctx context.Context, ofertaID int64) (unidades, gramos dinero.Milesimas, err error)
	VendidoDeProductos(ctx context.Context, productoIDs []int64, desde, hasta time.Time) (map[int64]dinero.Milesimas, error)
}

// resultadoCategoria completa lo vendido, lo que se vendía antes (de los que entraron, llevado a los días que rigió) y
// lo que se habría ganado a ese ritmo y a precio normal.
func (s *Servicio) resultadoCategoria(ctx context.Context, d VentasPorUnidad, g Guardada, res *ResultadoOferta) error {
	unidades, gramos, err := d.VendidoEnOferta(ctx, g.ID)
	if err != nil {
		return err
	}
	res.Vendidas, res.Dias = unidades, diasQueRigio(g, s.ahora())
	var items []dominio.ItemOferta
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		comision, err := s.comisionMasAlta(ctx, q)
		if err != nil {
			return err
		}
		items, err = s.itemsDeCaja(ctx, q, g, comision)
		return err
	}); err != nil {
		return err
	}
	ids := make([]int64, 0, len(items))
	for _, it := range items {
		ids = append(ids, it.ProductoID)
	}
	hasta := s.ahora()
	if g.VigenciaDesde.Before(hasta) {
		hasta = g.VigenciaDesde
	}
	antes, err := d.VendidoDeProductos(ctx, ids, hasta.AddDate(0, 0, -DiasRitmo), hasta)
	if err != nil {
		return err
	}
	var antesUnidades, antesGramos dinero.Milesimas
	var sinOferta dinero.Centavos
	vendia := false
	for _, it := range items {
		n := antes[it.ProductoID]
		if it.TipoProducto == dominio.TipoProductoPesable {
			antesGramos += n
		} else {
			antesUnidades += n
		}
		if n <= 0 || res.Dias <= 0 {
			continue
		}
		costo, _, err := dominio.CostoUnitario(it)
		if err != nil {
			continue
		}
		v, err := dinero.MultiplicarDividir(int64(it.PrecioNormalCentavos-costo), int64(n)*int64(res.Dias), 1000*DiasRitmo)
		if err != nil {
			continue // fuera de rango: no se informa
		}
		sinOferta, vendia = sinOferta+dinero.Centavos(v), true
	}
	res.AntesPorDia = antesUnidades / DiasRitmo
	antesGramos = antesGramos * dinero.Milesimas(res.Dias) / DiasRitmo
	res.VendidasGramos, res.AntesGramos = &gramos, &antesGramos
	if vendia {
		res.SinOferta = &sinOferta
	}
	return nil
}
