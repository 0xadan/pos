// Package ofertas avisa a ofertas, en la transacción de pagos, que cambió una comisión o una cuenta (RN-31).
package ofertas

import (
	"context"

	ofservicio "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
)

// Adaptador implementa servicio.AlCambiarComisiones.
type Adaptador struct{ svc *ofservicio.Servicio }

var _ servicio.AlCambiarComisiones = (*Adaptador)(nil)

// Nuevo arma el adaptador.
func Nuevo(svc *ofservicio.Servicio) *Adaptador { return &Adaptador{svc: svc} }

// ComisionesCambiadas revisa las ofertas por categoría.
func (a *Adaptador) ComisionesCambiadas(ctx context.Context, tx db.Ejecutor) error {
	return a.svc.ComisionesCambiadas(ctx, tx)
}
