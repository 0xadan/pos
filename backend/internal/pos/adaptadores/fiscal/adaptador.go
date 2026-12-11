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

// RubrosHabilitados lee cuit_rubro (0021); sin filas, vacío = el CUIT factura todo (RF-54, dec. 2).
// Provisorio de la tanda 2a: la tanda 2b lo pasa a fiscal/servicio.
func (a *Adaptador) RubrosHabilitados(ctx context.Context, q db.Ejecutor, cuit string) ([]int64, error) {
	filas, err := q.QueryContext(ctx, `SELECT rubro_id FROM cuit_rubro WHERE cuit = ? ORDER BY rubro_id`, cuit)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var out []int64
	for filas.Next() {
		var id int64
		if err := filas.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, filas.Err()
}

// CondicionesIVA lee la caché persistida arca_condicion_iva (0021); vacía = respaldo (dec. 8). No consulta a ARCA.
// Provisorio de la tanda 2a: la tanda 2b lo pasa a fiscal/servicio.
func (a *Adaptador) CondicionesIVA(ctx context.Context, q db.Ejecutor) ([]int, error) {
	filas, err := q.QueryContext(ctx, `SELECT id FROM arca_condicion_iva ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var out []int
	for filas.Next() {
		var id int
		if err := filas.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, filas.Err()
}
