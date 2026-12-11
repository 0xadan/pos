// Package fiscal conecta pos/servicio.CuitsFacturables con fiscal/servicio sin que pos importe fiscal (ADR 0040).
package fiscal

import (
	"context"

	fiscalservicio "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

// Adaptador implementa pos/servicio.CuitsFacturables sobre *fiscalservicio.Servicio.
type Adaptador struct{ svc *fiscalservicio.Servicio }

var _ servicio.CuitsFacturables = (*Adaptador)(nil)

// Nuevo arma el adaptador.
func Nuevo(svc *fiscalservicio.Servicio) *Adaptador { return &Adaptador{svc: svc} }

// CuitsParaFacturar lista los CUIT con certificado y punto de venta.
func (a *Adaptador) CuitsParaFacturar(ctx context.Context, q db.Ejecutor) ([]servicio.CuitFacturable, error) {
	cs, err := a.svc.CuitsParaFacturar(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]servicio.CuitFacturable, 0, len(cs))
	for _, c := range cs {
		out = append(out, servicio.CuitFacturable{CUIT: c.CUIT, RazonSocial: c.RazonSocial})
	}
	return out, nil
}
