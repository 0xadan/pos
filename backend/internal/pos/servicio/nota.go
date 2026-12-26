package servicio

import (
	"context"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

// FijarNota guarda la nota del ticket abierto del dispositivo (vacía la borra). Sale impresa al pie (11.1).
func (s *Servicio) FijarNota(ctx context.Context, ventaID int64, nota string) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	limpia, err := dominio.NormalizarNota(nota)
	if err != nil {
		return dominio.Venta{}, err
	}
	var out dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		v, err := s.ticketEditable(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil || v.ID != ventaID {
			otra, err := s.repo.LeerPorID(ctx, tx, disp.ID, ventaID)
			if err != nil {
				return err
			}
			if otra == nil {
				return dominio.ErrNoExiste
			}
			return dominio.ErrTransicionInvalida
		}
		if err := v.FijarNota(limpia); err != nil {
			return err
		}
		if err := s.repo.ActualizarNotaVenta(ctx, tx, v.ID, v.Nota); err != nil {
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
