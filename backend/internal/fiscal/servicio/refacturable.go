package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// RefacturableDeVenta es cuánto de la venta se puede volver a facturar hoy (B-060): la «C» anulada y cada pago digital
// anulado, con las mismas reglas que «Facturar de nuevo» (ADR 0109 y 0124). 0 = nada.
func (s *Servicio) RefacturableDeVenta(ctx context.Context, ventaID int64) (dinero.Centavos, error) {
	var total dinero.Centavos
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		total = 0
		sumar := func(r Refacturable, err error) error {
			if _, rechazo := errors.AsType[*dominio.Error](err); rechazo {
				return nil
			}
			if err == nil && r.MontoCentavos > 0 {
				total += r.MontoCentavos
			}
			return err
		}
		if err := sumar(s.leerRefacturable(ctx, q, ventaID)); err != nil {
			return err
		}
		pagos, err := s.repo.PagosConFactura(ctx, q, ventaID)
		if err != nil {
			return err
		}
		for _, p := range pagos {
			if err := sumar(s.leerPagoRefacturable(ctx, q, ventaID, p.Ultima.PagoID)); err != nil {
				return err
			}
		}
		return nil
	})
	return total, err
}
