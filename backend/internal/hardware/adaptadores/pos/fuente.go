// Package pos conecta hardware/servicio.FuenteTicket con pos/servicio
// (los datos del ticket de una venta confirmada) sin acoplar los dominios.
package pos

import (
	"context"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	posdominio "pos/backend/internal/pos/dominio"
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

// nombresMedio son los medios como se imprimen.
var nombresMedio = map[posdominio.MedioPago]string{
	posdominio.MedioEfectivo: "Efectivo",
	posdominio.MedioFiado:    "Fiado",
}

func nombreMedio(m posdominio.MedioPago) string {
	if n, ok := nombresMedio[m]; ok {
		return n
	}
	return string(m)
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
	}
	for _, it := range t.Items {
		d.Items = append(d.Items, dominio.ItemTicket{
			Descripcion:            it.Descripcion,
			Pesable:                it.Pesable,
			CantidadMilesimas:      it.CantidadMilesimas,
			PrecioUnitarioCentavos: it.PrecioUnitarioCentavos,
			ImporteCentavos:        it.ImporteCentavos,
		})
	}
	for _, a := range t.Ajustes {
		d.Ajustes = append(d.Ajustes, dominio.AjusteTicket{Descripcion: a.Descripcion, ImporteCentavos: a.ImporteCentavos})
	}
	for _, p := range t.Pagos {
		d.Pagos = append(d.Pagos, dominio.PagoTicket{
			Medio:            nombreMedio(p.Medio),
			MontoCentavos:    p.MontoCentavos,
			RecibidoCentavos: p.MontoCentavos + p.VueltoCentavos,
		})
	}
	if t.Cliente != nil {
		d.Cliente = &dominio.ClienteTicket{Nombre: t.Cliente.Nombre, SaldoCentavos: t.Cliente.SaldoCentavos}
	}
	return d, nil
}
