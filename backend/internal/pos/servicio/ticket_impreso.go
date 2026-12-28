package servicio

import (
	"context"
	"fmt"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// TicketImpreso son los datos del ticket no fiscal de una venta confirmada
// (RF-04, 11.1). Sin formato: lo compone el módulo hardware.
type TicketImpreso struct {
	VentaID        int64
	NumeroTicket   int64
	FechaHora      time.Time // confirmación, UTC
	Operador       string
	Items          []ItemImpreso
	Ajustes        []AjusteImpreso
	TotalCentavos  dinero.Centavos
	Pagos          []PagoImpreso
	VueltoCentavos dinero.Centavos
	Cliente        *ClienteImpreso // solo si hubo un pago FIADO
	Nota           string          // nota del ticket; sale al pie
}

// ItemImpreso es una línea activa del ticket (los suprimidos no salen).
type ItemImpreso struct {
	Descripcion            string
	Pesable                bool
	CantidadMilesimas      dinero.Milesimas
	PrecioUnitarioCentavos dinero.Centavos
	ImporteCentavos        dinero.Centavos
	Ofertas                []AjusteImpreso // descuentos de oferta que van debajo
}

// AjusteImpreso es un ajuste (descuento o recargo) del ticket.
type AjusteImpreso struct {
	Descripcion     string
	ImporteCentavos dinero.Centavos
}

// PagoImpreso es un pago aprobado de la venta.
type PagoImpreso struct {
	Medio          dominio.MedioPago
	MontoCentavos  dinero.Centavos
	VueltoCentavos dinero.Centavos
}

// ClienteImpreso es el cliente del fiado con su saldo después de esa venta
// (una reimpresión muestra el mismo saldo, no el de hoy).
type ClienteImpreso struct {
	Nombre        string
	SaldoCentavos dinero.Centavos
}

// DatosTicket lee lo que imprime el ticket original de una venta Confirmada,
// DevueltaParcial o Anulada. No usa la sesión: lo llama el worker de la
// impresora. Error si la venta no existe o nunca se confirmó.
func (s *Servicio) DatosTicket(ctx context.Context, ventaID int64) (TicketImpreso, error) {
	var out TicketImpreso
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		vt, err := s.repo.VentaParaTicket(ctx, q, ventaID)
		if err != nil {
			return err
		}
		if vt == nil {
			return fmt.Errorf("pos: la venta %d no existe", ventaID)
		}
		v := vt.Venta
		if !tieneTicket(v.Estado) {
			return fmt.Errorf("pos: la venta %d no está confirmada (%s)", ventaID, v.Estado)
		}
		out = TicketImpreso{
			VentaID:       v.ID,
			NumeroTicket:  v.NumeroTicket,
			FechaHora:     v.FechaHora.UTC(),
			Operador:      vt.Operador,
			TotalCentavos: v.TotalFinalCentavos,
		}
		if v.Nota != nil {
			out.Nota = *v.Nota
		}
		renglones, ajustes := dominio.RenglonesConOfertas(v.Items)
		for _, a := range ajustes {
			out.Ajustes = append(out.Ajustes, AjusteImpreso{Descripcion: a.Descripcion, ImporteCentavos: a.ImporteCentavos})
		}
		for _, r := range renglones {
			it := r.Item
			var ofertas []AjusteImpreso
			for _, o := range r.Ofertas {
				ofertas = append(ofertas, AjusteImpreso(o))
			}
			out.Items = append(out.Items, ItemImpreso{
				Descripcion:            it.Descripcion,
				Pesable:                it.Tipo == dominio.ItemPesable,
				CantidadMilesimas:      it.CantidadMilesimas,
				PrecioUnitarioCentavos: it.PrecioUnitarioCentavos,
				ImporteCentavos:        it.ImporteCentavos,
				Ofertas:                ofertas,
			})
		}
		fiado := false
		for _, p := range vt.Pagos {
			out.Pagos = append(out.Pagos, PagoImpreso{Medio: p.Medio, MontoCentavos: p.MontoCentavos, VueltoCentavos: p.VueltoCentavos})
			out.VueltoCentavos += p.VueltoCentavos
			fiado = fiado || p.Medio == dominio.MedioFiado
		}
		if !fiado || v.ClienteID == nil || s.clientes == nil {
			return nil
		}
		cli, _, err := s.clientes.ObtenerCliente(ctx, q, *v.ClienteID)
		if err != nil {
			return err
		}
		saldo, ok, err := s.clientes.SaldoHastaVenta(ctx, q, *v.ClienteID, v.ID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("pos: la venta %d tiene fiado pero no tiene cargo en la cuenta del cliente %d", v.ID, *v.ClienteID)
		}
		out.Cliente = &ClienteImpreso{Nombre: cli.Nombre, SaldoCentavos: saldo}
		return nil
	})
	if err != nil {
		return TicketImpreso{}, err
	}
	return out, nil
}
