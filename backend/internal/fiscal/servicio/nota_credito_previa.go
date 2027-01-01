package servicio

import (
	"context"

	"pos/backend/internal/shared/db"
)

// HayNCEnLectura dice si esa devolución saldría con Nota de Crédito, sin escribir. Hace las mismas comprobaciones que
// la devolución real (la previa de la caja, T-NUE-160).
func (s *Servicio) HayNCEnLectura(ctx context.Context, q db.Ejecutor, p PedidoNC) (bool, error) {
	planes, conError, err := s.evaluarNC(ctx, q, p)
	return err == nil && !conError && len(planes) > 0, err
}
