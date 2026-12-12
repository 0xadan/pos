// Package fiscal conecta pos/servicio.CuitsFacturables con fiscal/servicio sin que pos importe fiscal (ADR 0040).
package fiscal

import (
	"context"

	fiscalservicio "pos/backend/internal/fiscal/servicio"
	posdominio "pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

// Adaptador implementa pos/servicio.CuitsFacturables sobre *fiscalservicio.Servicio.
type Adaptador struct{ svc *fiscalservicio.Servicio }

var (
	_ servicio.CuitsFacturables  = (*Adaptador)(nil)
	_ servicio.ComprobantesVenta = (*Adaptador)(nil)
)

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

// RubrosHabilitados delega en fiscal/servicio; vacío = el CUIT factura todo (RF-54, dec. 2).
func (a *Adaptador) RubrosHabilitados(ctx context.Context, q db.Ejecutor, cuit string) ([]int64, error) {
	return a.svc.RubrosHabilitados(ctx, q, cuit)
}

// CondicionesIVA devuelve los Id de la caché persistida o el respaldo {1, 4, 5, 6}. No consulta a ARCA (dec. 8).
func (a *Adaptador) CondicionesIVA(ctx context.Context, q db.Ejecutor) ([]int, error) {
	cs, err := a.svc.CondicionesIVA(ctx, q)
	if err != nil {
		return nil, err
	}
	out := make([]int, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.ID)
	}
	return out, nil
}

// ComprobanteImprimible verifica que el comprobante sea de la venta y tenga CAE (botón "Imprimir factura", RF-55).
// No es de esa venta o no existe: ErrNoExiste; sin CAE: ErrComprobanteSinCAE.
func (a *Adaptador) ComprobanteImprimible(ctx context.Context, q db.Ejecutor, ventaID, comprobanteID int64) error {
	c, ok, err := a.svc.ObtenerComprobante(ctx, q, comprobanteID)
	if err != nil {
		return err
	}
	if !ok || c.VentaID != ventaID {
		return posdominio.ErrNoExiste
	}
	if c.TipoCbte != 11 || c.CAE == "" {
		return posdominio.ErrComprobanteSinCAE
	}
	return nil
}
