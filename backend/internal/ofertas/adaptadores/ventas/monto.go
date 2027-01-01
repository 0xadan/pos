package ventas

import (
	"context"
	"time"

	ofservicio "pos/backend/internal/ofertas/servicio"
	posdominio "pos/backend/internal/pos/dominio"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
)

// Lo que la oferta por monto lee de las ventas (RF-14).

var _ ofservicio.VentasPorMonto = (*Adaptador)(nil)

// ResumenMonto cuenta las ventas de esos días locales.
func (a *Adaptador) ResumenMonto(ctx context.Context, ofertaID int64, minimo dinero.Centavos, dias []time.Time) (ofservicio.ResumenMonto, error) {
	periodos := make([]posservicio.Periodo, 0, len(dias))
	for _, d := range dias {
		periodos = append(periodos, posservicio.Periodo{Desde: d, Hasta: d.AddDate(0, 0, 1)})
	}
	r, err := a.svc.ResumenPorMonto(ctx, ofertaID, minimo, periodos)
	if err != nil {
		return ofservicio.ResumenMonto{}, err
	}
	return ofservicio.ResumenMonto{Tickets: r.Llegaron, ConDescuento: r.ConDescuento, Descontado: r.Descontado}, nil
}

// UltimoTicketDe es el último ticket que llega al monto: sus renglones de producto, cada uno con sus descuentos menos el
// de monto.
func (a *Adaptador) UltimoTicketDe(ctx context.Context, minimo dinero.Centavos) (ofservicio.TicketVendido, bool, error) {
	var out ofservicio.TicketVendido
	ventaID, ok, err := a.svc.UltimaVentaDeMonto(ctx, minimo)
	if err != nil || !ok {
		return out, false, err
	}
	d, err := a.svc.DetalleVenta(ctx, ventaID)
	if err != nil {
		return out, false, err
	}
	pos := map[int64]int{}
	for _, it := range d.Venta.Items {
		if it.CantidadMilesimas <= 0 {
			continue
		}
		if it.Tipo != posdominio.ItemProducto && it.Tipo != posdominio.ItemPesable && it.Tipo != posdominio.ItemGenerico {
			continue
		}
		unidades := max(it.UnidadesPorPack, 1)
		costo, err := dinero.ImporteLinea(it.CostoUnitarioCentavos, it.CantidadMilesimas)
		if err != nil {
			return out, false, err
		}
		r := ofservicio.RenglonVendido{Descripcion: it.Descripcion, Pesable: it.Tipo == posdominio.ItemPesable,
			Generico: it.Tipo == posdominio.ItemGenerico, PorImporte: it.PorImporte, CantidadMilesimas: it.CantidadMilesimas,
			UnidadesPorPack: unidades, PrecioCentavos: it.PrecioUnitarioCentavos, ImporteCentavos: it.ImporteCentavos,
			CostoCentavos: costo * dinero.Centavos(unidades), SinCosto: it.CostoEstimado || it.CostoUnitarioCentavos <= 0,
			ConOferta: it.OfertaID != nil && it.OfertaTipo == posdominio.OfertaPrecio}
		if it.ProductoID != nil {
			r.ProductoID = *it.ProductoID
		}
		pos[it.ID] = len(out.Renglones)
		out.Renglones = append(out.Renglones, r)
	}
	for _, it := range d.Venta.Items {
		// Como en la caja: no cambian la base el descuento por monto, los ajustes al total ni el recargo a mano.
		if it.Tipo != posdominio.ItemAjuste || it.CantidadMilesimas <= 0 || it.MontoMinimoCentavos > 0 ||
			it.ItemAjustadoID == nil || (it.OfertaID == nil && it.ImporteCentavos > 0) {
			continue
		}
		i, ok := pos[*it.ItemAjustadoID]
		if !ok {
			continue
		}
		out.Renglones[i].ImporteCentavos += it.ImporteCentavos
		if it.OfertaID != nil {
			out.Renglones[i].ConOferta = true
		} else {
			out.Renglones[i].ConDescuento = true
		}
	}
	return out, true, nil
}
