package servicio

import (
	"context"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

// FijarSena guarda la seña (vacía la borra) del ticket abierto del dispositivo o de uno suyo en espera, que sigue
// en espera (RF-02). Es solo para reconocerlo en la lista: no sale impresa.
func (s *Servicio) FijarSena(ctx context.Context, ventaID int64, sena string) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	limpia, err := dominio.NormalizarSena(sena)
	if err != nil {
		return dominio.Venta{}, err
	}
	var out dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		v, err := s.repo.LeerPorID(ctx, tx, disp.ID, ventaID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		if v.Estado != dominio.VentaPausada {
			// Con un cobro abierto o un pago sin cerrar contesta lo mismo que F3.
			abierto, err := s.ticketEditable(ctx, tx, disp.ID)
			if err != nil {
				return err
			}
			if abierto == nil || abierto.ID != ventaID {
				return dominio.ErrTransicionInvalida
			}
			v = abierto
		}
		if err := v.FijarSena(limpia); err != nil {
			return err
		}
		if err := s.repo.ActualizarSenaVenta(ctx, tx, v.ID, v.Sena); err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		out = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	return out, nil
}
