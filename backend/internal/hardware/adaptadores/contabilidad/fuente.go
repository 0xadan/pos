// Package contabilidad conecta hardware/servicio.FuenteCaja con
// contabilidad/servicio (ticket interno de un movimiento y Cierres X y Z) sin
// acoplar los dominios.
package contabilidad

import (
	"context"
	"time"

	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
)

// Fuente implementa servicio.FuenteCaja sobre *contservicio.Servicio.
type Fuente struct {
	svc *contservicio.Servicio
}

var _ servicio.FuenteCaja = (*Fuente)(nil)

// NuevaFuente arma la fuente de caja.
func NuevaFuente(svc *contservicio.Servicio) *Fuente {
	return &Fuente{svc: svc}
}

func texto(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// DatosMovimiento traduce un movimiento de caja al ticket interno (sin comercio).
func (f *Fuente) DatosMovimiento(ctx context.Context, movimientoID int64) (dominio.DatosMovimiento, error) {
	m, err := f.svc.Movimiento(ctx, movimientoID)
	if err != nil {
		return dominio.DatosMovimiento{}, err
	}
	return dominio.DatosMovimiento{
		Tipo:          string(m.Tipo),
		MontoCentavos: m.MontoCentavos,
		Concepto:      texto(m.Concepto),
		Proveedor:     texto(m.ProveedorNombre),
		Operador:      m.UsuarioNombre,
		FechaHora:     m.FechaHora,
	}, nil
}

// DatosCierre traduce el resumen del turno al Cierre X o Z (sin comercio, tipo
// ni marca de reimpresión). En un turno cerrado lleva los importes congelados
// y los tickets en espera del momento del cierre.
func (f *Fuente) DatosCierre(ctx context.Context, turnoID int64, hasta *time.Time) (dominio.DatosCierre, error) {
	imp, err := f.svc.ImpresionCierre(ctx, turnoID, hasta)
	if err != nil {
		return dominio.DatosCierre{}, err
	}
	r := imp.Resumen
	c := r.Componentes
	d := dominio.DatosCierre{
		TurnoID:                      r.TurnoID,
		Apertura:                     r.Apertura,
		Hasta:                        r.Hasta,
		Operador:                     r.Operador,
		FondoFijoCentavos:            c.FondoFijoCentavos,
		CantidadVentas:               r.CantidadVentas,
		CobrosCCEfectivoCentavos:     c.CobrosCCEfectivoCentavos,
		IngresosCentavos:             c.IngresosCentavos,
		RetirosCentavos:              c.RetirosCentavos,
		PagosProveedorCentavos:       c.PagosProveedorCentavos,
		GastosCentavos:               c.GastosCentavos,
		DevolucionesEfectivoCentavos: c.DevolucionesEfectivoCentavos,

		SinSistemaCantidad: r.SinSistema.Cantidad, SinSistemaCentavos: r.SinSistema.MontoCentavos,
		SinSistemaEfectivoYaContadoCent: r.SinSistema.EfectivoYaContado,
	}
	for _, v := range r.VentasPorMedio {
		d.VentasPorMedio = append(d.VentasPorMedio, dominio.TotalMedio{Medio: v.Medio, MontoCentavos: v.MontoCentavos})
	}
	for _, vc := range r.VentasPorCuenta {
		d.VentasPorCuenta = append(d.VentasPorCuenta, dominio.TotalCuenta{
			CuentaNombre:  vc.CuentaNombre,
			MontoCentavos: vc.MontoCentavos,
		})
	}
	for _, a := range r.CobrosAnulados { // un renglón para el efectivo y uno por cuenta
		if n := len(d.CobrosAnulados); n > 0 && d.CobrosAnulados[n-1].CuentaNombre == a.CuentaNombre {
			d.CobrosAnulados[n-1].MontoCentavos += a.MontoCentavos
			continue
		}
		d.CobrosAnulados = append(d.CobrosAnulados, dominio.TotalCuenta{CuentaNombre: a.CuentaNombre, MontoCentavos: a.MontoCentavos})
	}
	for _, m := range r.Movimientos {
		d.Movimientos = append(d.Movimientos, movimientoCierre(m))
	}
	if imp.Cierre != nil {
		d.EsperadoCentavos = imp.Cierre.EsperadoCentavos
		d.ContadoCentavos = imp.Cierre.ContadoCentavos
		d.DiferenciaCentavos = imp.Cierre.DiferenciaCentavos
		d.TicketsEnEspera, d.TicketsCancelados = imp.TicketsEnEspera, imp.TicketsCancelados
		d.Nota = imp.Cierre.Nota
		for _, cl := range imp.ConciliacionesLote {
			d.LotesTarjeta = append(d.LotesTarjeta, dominio.LoteCierre{
				CuentaNombre:       cl.CuentaNombre,
				Lote:               cl.Lote,
				EsperadoCentavos:   cl.EsperadoCentavos,
				DeclaradoCentavos:  cl.DeclaradoCentavos,
				DiferenciaCentavos: cl.DiferenciaCentavos,
				Conciliado:         cl.Conciliado,
			})
		}
	}
	return d, nil
}

func movimientoCierre(m contdominio.DetalleMovimiento) dominio.MovimientoCierre {
	return dominio.MovimientoCierre{
		Tipo:          string(m.Tipo),
		MontoCentavos: m.MontoCentavos,
		Concepto:      texto(m.Concepto),
		Proveedor:     texto(m.ProveedorNombre),
	}
}
