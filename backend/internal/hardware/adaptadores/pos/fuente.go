// Package pos conecta hardware/servicio.FuenteTicket con pos/servicio
// (los datos del ticket de una venta confirmada) sin acoplar los dominios.
package pos

import (
	"context"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	posservicio "pos/backend/internal/pos/servicio"
)

// Fuente implementa servicio.FuenteTicket sobre *posservicio.Servicio.
type Fuente struct {
	svc *posservicio.Servicio
}

var _ servicio.FuenteTicket = (*Fuente)(nil)

// NuevaFuente arma la fuente de tickets.
func NuevaFuente(svc *posservicio.Servicio) *Fuente {
	return &Fuente{svc: svc}
}

func nombreMedio(m string) string {
	return dominio.NombreMedioTicket(m)
}

// DatosTicket traduce el ticket de pos al de hardware (recibido = monto + vuelto).
func (f *Fuente) DatosTicket(ctx context.Context, ventaID int64) (dominio.DatosTicket, error) {
	t, err := f.svc.DatosTicket(ctx, ventaID)
	if err != nil {
		return dominio.DatosTicket{}, err
	}
	d := dominio.DatosTicket{
		NumeroTicket:   t.NumeroTicket,
		FechaHora:      t.FechaHora,
		Operador:       t.Operador,
		TotalCentavos:  t.TotalCentavos,
		VueltoCentavos: t.VueltoCentavos,
		Nota:           t.Nota,
	}
	for _, it := range t.Items {
		var ofertas []dominio.AjusteTicket
		for _, o := range it.Ofertas {
			ofertas = append(ofertas, dominio.AjusteTicket{Descripcion: o.Descripcion, ImporteCentavos: o.ImporteCentavos})
		}
		d.Items = append(d.Items, dominio.ItemTicket{
			Descripcion:            it.Descripcion,
			Pesable:                it.Pesable,
			CantidadMilesimas:      it.CantidadMilesimas,
			PrecioUnitarioCentavos: it.PrecioUnitarioCentavos,
			ImporteCentavos:        it.ImporteCentavos,
			Ofertas:                ofertas,
		})
	}
	for _, a := range t.Ajustes {
		d.Ajustes = append(d.Ajustes, dominio.AjusteTicket{Descripcion: a.Descripcion, ImporteCentavos: a.ImporteCentavos})
	}
	for _, p := range t.Pagos {
		d.Pagos = append(d.Pagos, dominio.PagoTicket{
			Medio:            nombreMedio(string(p.Medio)),
			MontoCentavos:    p.MontoCentavos,
			RecibidoCentavos: p.MontoCentavos + p.VueltoCentavos,
		})
	}
	if t.Cliente != nil {
		d.Cliente = &dominio.ClienteTicket{Nombre: t.Cliente.Nombre, SaldoCentavos: t.Cliente.SaldoCentavos}
	}
	return d, nil
}
