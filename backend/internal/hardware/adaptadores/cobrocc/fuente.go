// Package cobrocc conecta hardware/servicio (FuenteCobroCC) con contabilidad y con la fuente de facturas (T-NUE-43).
package cobrocc

import (
	"context"

	contservicio "pos/backend/internal/contabilidad/servicio"
	hwfiscal "pos/backend/internal/hardware/adaptadores/fiscal"
	hwdominio "pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
)

// Fuente implementa servicio.FuenteCobroCC.
type Fuente struct {
	cont     *contservicio.Servicio
	facturas *hwfiscal.Fuente
}

var _ servicio.FuenteCobroCC = (*Fuente)(nil)

// Nueva arma la fuente.
func Nueva(c *contservicio.Servicio, f *hwfiscal.Fuente) *Fuente {
	return &Fuente{cont: c, facturas: f}
}

// DatosCobroCC traduce el cobro guardado; los saldos son los de ese momento, también al reimprimir.
func (f *Fuente) DatosCobroCC(ctx context.Context, pagoID int64) (hwdominio.DatosCobroCC, error) {
	r, err := f.cont.DetallePagoCC(ctx, 0, pagoID)
	if err != nil {
		return hwdominio.DatosCobroCC{}, err
	}
	return hwdominio.DatosCobroCC{
		Cliente:          r.Cliente.Nombre,
		FechaHora:        r.Movimiento.FechaHora,
		Medio:            r.Pago.Medio,
		MontoCentavos:    r.Pago.MontoCentavos,
		RecibidoCentavos: r.EfectivoRecibidoCentavos,
		VueltoCentavos:   r.Pago.VueltoCentavos,
		SaldoAnterior:    r.SaldoAnteriorCentavos,
		SaldoActual:      r.SaldoActualCentavos,
	}, nil
}

// FacturasDeCobro devuelve la factura del pago.
func (f *Fuente) FacturasDeCobro(ctx context.Context, pagoID, eventoID int64) (servicio.FacturasVenta, error) {
	return f.facturas.FacturasDePago(ctx, pagoID, eventoID)
}
