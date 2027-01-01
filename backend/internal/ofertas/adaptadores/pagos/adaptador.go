// Package pagos le da a ofertas la comisión más alta cargada sin que lea las tablas de pagos (RN-31).
package pagos

import (
	"context"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	pagservicio "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
)

// Adaptador implementa servicio.Comisiones.
type Adaptador struct{ svc *pagservicio.Servicio }

var _ servicio.Comisiones = (*Adaptador)(nil)

// Nuevo arma el adaptador.
func Nuevo(svc *pagservicio.Servicio) *Adaptador { return &Adaptador{svc: svc} }

// ComisionMasAlta convierte el resultado de pagos al del dominio de ofertas.
func (a *Adaptador) ComisionMasAlta(ctx context.Context, q db.Ejecutor) (dominio.ComisionAlta, error) {
	c, err := a.svc.ComisionMasAlta(ctx, q)
	return dominio.ComisionAlta{PB: c.PB, Medio: c.Medio, CuotasPB: c.CuotasPB}, err
}
