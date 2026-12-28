// Package pagos conecta pos/servicio.Pagos con pagos/servicio.Servicio sin
// acoplar pos/dominio ni pos/servicio con el módulo pagos (RNF-07, RNF-08).
package pagos

import (
	"context"
	"errors"

	pagosdominio "pos/backend/internal/pagos/dominio"
	pagosservicio "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

// Adaptador implementa pos/servicio.Pagos sobre *pagosservicio.Servicio.
type Adaptador struct {
	svc *pagosservicio.Servicio
}

var (
	_ servicio.Pagos      = (*Adaptador)(nil)
	_ servicio.PagosQR    = (*Adaptador)(nil)
	_ servicio.Comisiones = (*Adaptador)(nil)
)

// Nuevo arma el adaptador de pagos para pos.
func Nuevo(svc *pagosservicio.Servicio) *Adaptador {
	return &Adaptador{svc: svc}
}

func traducirError(err error) error {
	// El 429 conserva la espera que pidió Mercado Pago (la usa el poller).
	if l, ok := errors.AsType[*pagosdominio.LimiteMP](err); ok {
		return &servicio.EsperaMP{Espera: l.Espera}
	}
	if e, ok := errors.AsType[*pagosdominio.Error](err); ok {
		return &dominio.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}
	}
	return err
}

// ObtenerCuenta lee una cuenta de cobro por ID dentro del ejecutor indicado.
func (a *Adaptador) ObtenerCuenta(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobro, bool, error) {
	c, ok, err := a.svc.ObtenerCuenta(ctx, q, id)
	if err != nil {
		return dominio.CuentaCobro{}, false, traducirError(err)
	}
	if !ok {
		return dominio.CuentaCobro{}, false, nil
	}
	return dominio.CuentaCobro{
		ID:                  c.ID,
		CUIT:                c.CUIT,
		Tipo:                string(c.Tipo),
		Nombre:              c.Nombre,
		Activo:              c.Activo,
		AdmiteTransferencia: c.AdmiteTransferencia,
		AdmiteQR:            c.AdmiteQR,
		AdmiteTarjeta:       c.AdmiteTarjeta,
		SinTarjetaManual:    c.SinTarjetaManual,
		SinPoint:            c.SinPoint,
	}, true, nil
}

// CobrarTarjeta ejecuta el cobro en la terminal configurada fuera de toda transacción.
func (a *Adaptador) CobrarTarjeta(ctx context.Context, p servicio.PedidoTerminalTarjeta) (servicio.RespuestaTerminalTarjeta, error) {
	resp, err := a.svc.CobrarTerminal(ctx, pagosdominio.PedidoTerminalCobro{
		ClaveIdempotencia: p.ClaveIdempotencia,
		CuentaCobroID:     p.CuentaCobroID,
		TerminalID:        p.TerminalID,
		MontoCentavos:     p.MontoCentavos,
		MarcaTarjeta:      p.MarcaTarjeta,
		Ultimos4:          p.Ultimos4,
		Cuotas:            p.Cuotas,
		Lote:              p.Lote,
		Cupon:             p.Cupon,
	})
	if err != nil {
		return servicio.RespuestaTerminalTarjeta{}, traducirError(err)
	}
	return servicio.RespuestaTerminalTarjeta{
		Aprobado: resp.Estado == pagosdominio.TerminalAprobado,
		Mensaje:  resp.Mensaje,
	}, nil
}

// Tarifas devuelve todas las filas de comisión de cobro de todas las cuentas (RN-26).
func (a *Adaptador) Tarifas(ctx context.Context) ([]dominio.TarifaComision, error) {
	filas, err := a.svc.TodasLasComisiones(ctx)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]dominio.TarifaComision, 0, len(filas))
	for _, f := range filas {
		out = append(out, dominio.TarifaComision{ID: f.ID, CuentaCobroID: f.CuentaCobroID, Medio: dominio.MedioPago(f.Medio),
			Cuotas: f.Cuotas, PB: f.ComisionPB, VigenteDesde: f.VigenteDesde})
	}
	return out, nil
}
