package servicio

import (
	"context"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
)

// AlCambiarComisiones se entera, dentro de la transacción, de que cambió una comisión o el estado de una cuenta (RN-31).
type AlCambiarComisiones interface {
	ComisionesCambiadas(ctx context.Context, tx db.Ejecutor) error
}

// ConAlCambiarComisiones configura a quién avisar.
func (s *Servicio) ConAlCambiarComisiones(a AlCambiarComisiones) *Servicio {
	s.alCambiarComisiones = a
	return s
}

func (s *Servicio) avisarComisiones(ctx context.Context, tx db.Ejecutor) error {
	if s.alCambiarComisiones == nil {
		return nil
	}
	return s.alCambiarComisiones.ComisionesCambiadas(ctx, tx)
}

// ComisionMasAlta es la comisión más alta cargada hoy, leída con q (la transacción de quien llama).
func (s *Servicio) ComisionMasAlta(ctx context.Context, q db.Ejecutor) (dominio.ComisionAlta, error) {
	cuentas, err := s.repo.ListarCuentas(ctx, q, false, "")
	if err != nil {
		return dominio.ComisionAlta{}, err
	}
	filas, err := s.repo.ListarComisiones(ctx, q, 0)
	if err != nil {
		return dominio.ComisionAlta{}, err
	}
	return dominio.ComisionMasAlta(cuentas, filas, s.ahora()), nil
}
