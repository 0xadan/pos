// Package integrados conecta el cobro de cuenta con QR o Point con las órdenes de Mercado Pago de pagos
// (RF-08, RF-53, RN-03, propuesta 0131).
package integrados

import (
	"context"
	"errors"
	"strings"

	"pos/backend/internal/contabilidad/dominio"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
)

// Adaptador implementa servicio.CobrosIntegrados.
type Adaptador struct{ svc *pagos.Servicio }

// Nuevo arma el adaptador sobre el servicio de pagos.
func Nuevo(svc *pagos.Servicio) *Adaptador { return &Adaptador{svc: svc} }

func traducir(err error) error {
	if l, ok := errors.AsType[*pagosdominio.LimiteMP](err); ok {
		return &dominio.EsperaMP{Espera: l.Espera}
	}
	if e, ok := errors.AsType[*pagosdominio.Error](err); ok {
		return &dominio.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}
	}
	return err
}

// Cuenta exige que la cuenta tenga la caja de Mercado Pago, o la terminal, que usa ese medio.
func (a *Adaptador) Cuenta(ctx context.Context, q db.Ejecutor, medio string, cuentaID int64) error {
	if medio == dominio.CobroCCPoint {
		_, err := a.svc.CuentaPoint(ctx, q, cuentaID)
		return traducir(err)
	}
	_, err := a.svc.CajaQR(ctx, q, cuentaID)
	return traducir(err)
}

// Ocupada dice si la cuenta tiene un cobro sin resolver, de una venta o de una deuda.
func (a *Adaptador) Ocupada(ctx context.Context, q db.Ejecutor, cuentaID int64) (bool, error) {
	return a.svc.CuentaConCobroAbierto(ctx, q, cuentaID)
}

// NuevaClave es la X-Idempotency-Key de un intento.
func (a *Adaptador) NuevaClave() string { return pagos.NuevaClaveIdempotencia() }

// CambioValido aplica la máquina de 7.4.
func (a *Adaptador) CambioValido(desde, hacia string) error {
	_, err := pagosdominio.EstadoIntento(desde).CambiarA(pagosdominio.EstadoIntento(hacia))
	return err
}

// Usado dice si el pago externo ya está en el registro (RN-12).
func (a *Adaptador) Usado(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	return a.svc.PagoExternoUsado(ctx, q, idExterno)
}

func intento(i dominio.IntentoCobroCC) pagosdominio.IntentoCobro {
	return pagosdominio.IntentoCobro{ID: i.ID, CuentaCobroID: i.CuentaCobroID, Monto: i.MontoCentavos, Medio: i.Medio,
		ClaveIdempotencia: i.ClaveIdempotencia, ReferenciaExterna: i.ReferenciaExterna, OrdenID: i.OrdenID,
		Estado: pagosdominio.EstadoIntento(i.Estado), VenceEn: i.VenceEn, CreadoEn: i.CreatedAt}
}

func orden(o pagosdominio.OrdenMP, err error) (dominio.OrdenCobroCC, error) {
	if err != nil {
		return dominio.OrdenCobroCC{}, traducir(err)
	}
	r, _ := pagosdominio.ResultadoOrdenMP(o.Status)
	return dominio.OrdenCobroCC{ID: o.ID, Resultado: string(r), PagoID: o.PagoID, MontoCentavos: o.Monto}, nil
}

// ordenPoint traduce lo que contesta la terminal. Si no informa el monto, vale el pedido, como en una venta.
func ordenPoint(i dominio.IntentoCobroCC, r pagosdominio.RespuestaTerminal, err error) (dominio.OrdenCobroCC, error) {
	if err != nil {
		return dominio.OrdenCobroCC{}, traducir(err)
	}
	res, ok := pagosdominio.ResultadoOrdenMP(r.StatusMP)
	if !ok && r.Estado == pagosdominio.TerminalRechazado {
		res = pagosdominio.IntentoRechazado
	}
	o := dominio.OrdenCobroCC{ID: r.OrdenID, Resultado: string(res), PagoID: r.PagoID, MontoCentavos: r.MontoCentavos,
		RequiereAccion: r.RequiereAccion, CancelacionPendiente: r.CancelacionPendiente, Marca: strings.TrimSpace(r.MarcaTarjeta), Cuotas: r.Cuotas}
	if o.MontoCentavos <= 0 {
		o.MontoCentavos = i.MontoCentavos
	}
	return o, nil
}

// Enviar carga la orden. Repetirlo manda la misma clave y el mismo cuerpo (CP-22).
func (a *Adaptador) Enviar(ctx context.Context, i dominio.IntentoCobroCC) (dominio.OrdenCobroCC, error) {
	if i.Medio == dominio.CobroCCPoint {
		r, err := a.svc.CobrarPoint(ctx, intento(i), dominio.CuotasPointCC)
		return ordenPoint(i, r, err)
	}
	return orden(a.svc.CrearOrden(ctx, intento(i)))
}

// Consultar lee la orden.
func (a *Adaptador) Consultar(ctx context.Context, i dominio.IntentoCobroCC) (dominio.OrdenCobroCC, error) {
	if i.Medio == dominio.CobroCCPoint {
		r, err := a.svc.ConsultarPoint(ctx, intento(i), dominio.CuotasPointCC)
		return ordenPoint(i, r, err)
	}
	return orden(a.svc.ConsultarOrden(ctx, intento(i)))
}

// Cancelar pide cancelar la orden; el resultado se sabe consultando. true: la terminal la está cancelando.
func (a *Adaptador) Cancelar(ctx context.Context, i dominio.IntentoCobroCC) (bool, error) {
	if i.Medio == dominio.CobroCCPoint {
		r, err := a.svc.CancelarPoint(ctx, intento(i))
		return r.CancelacionPendiente, traducir(err)
	}
	return false, traducir(a.svc.CancelarOrden(ctx, intento(i)))
}
