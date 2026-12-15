package servicio

import (
	"context"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// usuarioDeNota es el operador del momento o, sin operador en el contexto, el Dueño.
func (s *Servicio) usuarioDeNota(ctx context.Context, q db.Ejecutor) (int64, error) {
	if id := operador.ID(ctx, 0); id != 0 {
		return id, nil
	}
	return s.repo.DuenoConPIN(ctx, q)
}

// CrearNota deja una nota o pendiente para el turno siguiente (RF-91). La puede dejar cualquier operador, con
// o sin turno abierto, sin PIN; queda con su usuario y hora. Funciona sin internet.
func (s *Servicio) CrearNota(ctx context.Context, texto string) (dominio.NotaTurno, error) {
	texto, err := dominio.ValidarTextoNota(texto)
	if err != nil {
		return dominio.NotaTurno{}, err
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.NotaTurno{}, ErrSinDispositivo
	}
	var nota dominio.NotaTurno
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		usuario, err := s.usuarioDeNota(ctx, tx)
		if err != nil {
			return err
		}
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		var turno int64
		if t, err := s.repo.TurnoAbierto(ctx, tx); err != nil {
			return err
		} else if t != nil {
			turno = t.ID
		}
		id, err := s.repo.InsertarNota(ctx, tx, texto, usuario, disp.ID, turno, ahora)
		if err != nil {
			return err
		}
		nota, err = s.repo.ObtenerNota(ctx, tx, id)
		return err
	})
	return nota, err
}

// ListarNotas devuelve las notas según el filtro (pendientes por defecto). Solo lectura.
func (s *Servicio) ListarNotas(ctx context.Context, f dominio.FiltroNotas) ([]dominio.NotaTurno, error) {
	return s.repo.ListarNotas(ctx, s.base.Lector(), f)
}

// MarcarNotaHecha marca la nota como hecha por el operador del momento, con la hora de ahora (RF-91). Una nota
// ya hecha no se vuelve a marcar (ErrNotaYaHecha); nunca se borra.
func (s *Servicio) MarcarNotaHecha(ctx context.Context, id int64) (dominio.NotaTurno, error) {
	var nota dominio.NotaTurno
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		usuario, err := s.usuarioDeNota(ctx, tx)
		if err != nil {
			return err
		}
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		if err := s.repo.MarcarNotaHecha(ctx, tx, id, usuario, ahora); err != nil {
			return err
		}
		nota, err = s.repo.ObtenerNota(ctx, tx, id)
		return err
	})
	return nota, err
}
