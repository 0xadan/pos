// Package transferencias conecta «Esperar transferencia» del cobro de cuenta con pagos (RF-08, ADR 0102).
package transferencias

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Adaptador implementa servicio.TransferenciasCC.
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

// Cuenta exige una cuenta MP con token que admita transferencia.
func (a *Adaptador) Cuenta(ctx context.Context, q db.Ejecutor, cuentaID int64) error {
	return traducir(a.svc.CuentaTransferencia(ctx, q, cuentaID))
}

// Buscar pasa solo lo que se muestra: nunca el pagador ni el código COELSA entero.
func (a *Adaptador) Buscar(ctx context.Context, cuentaID int64, monto dinero.Centavos, desde, hasta time.Time) ([]dominio.TransferenciaCC, error) {
	ps, err := a.svc.BuscarTransferencias(ctx, pagosdominio.IntentoCobro{CuentaCobroID: cuentaID, Monto: monto}, desde, hasta)
	if err != nil {
		return nil, traducir(err)
	}
	out := make([]dominio.TransferenciaCC, 0, len(ps))
	for _, p := range ps {
		out = append(out, dominio.TransferenciaCC{ID: p.ID, MontoCentavos: p.Monto, Creado: p.Creado.UTC(),
			E2EFin: pagosdominio.FinE2E(p.E2EID, 6), ComisionCentavos: p.ComisionCentavos})
	}
	return out, nil
}

// Usada dice si el pago externo ya está en el registro (RN-12).
func (a *Adaptador) Usada(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	return a.svc.PagoExternoUsado(ctx, q, idExterno)
}

// Parecidas lista los cobros por transferencia de esa cuenta y monto que pueden ser la misma plata (RN-03).
func (a *Adaptador) Parecidas(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde time.Time, sinUnir bool) ([]dominio.TransferenciaParecida, error) {
	ps, err := a.svc.TransferenciasParecidas(ctx, q, pagosdominio.BusquedaParecidas{CuentaCobroID: cuentaID, Monto: monto, Desde: desde, SinIDExterno: sinUnir})
	if err != nil {
		return nil, traducir(err)
	}
	out := make([]dominio.TransferenciaParecida, 0, len(ps))
	for _, p := range ps {
		out = append(out, dominio.TransferenciaParecida(p))
	}
	return out, nil
}

// EsperaEleccion dice si ese pago externo es candidato de un pago a mano que espera que elija el Dueño (RN-23).
func (a *Adaptador) EsperaEleccion(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	espera, err := a.svc.EsperaEleccion(ctx, q, idExterno)
	return espera, traducir(err)
}

// Anotar liga el pago con su cobro recibido (RN-23.3).
func (a *Adaptador) Anotar(ctx context.Context, tx db.Ejecutor, pagoID int64) error {
	_, err := a.svc.AnotarCobroRecibidoIntegrado(ctx, tx, pagoID)
	return err
}
