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
	var nota dominio.NotaTurno
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) (err error) {
		nota, err = s.CrearNotaTx(ctx, tx, texto, s.reloj.Ahora())
		return err
	})
	return nota, err
}

// CrearNotaTx es CrearNota dentro de una transacción, con la hora en que se escribió (RN-29: pudo ser sin conexión). El
// turno de origen es el abierto, si ya lo estaba a esa hora.
func (s *Servicio) CrearNotaTx(ctx context.Context, tx db.Ejecutor, texto string, cuando time.Time) (dominio.NotaTurno, error) {
	var nota dominio.NotaTurno
	texto, err := dominio.ValidarTextoNota(texto)
	if err != nil {
		return nota, err
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return nota, ErrSinDispositivo
	}
	usuario, err := s.usuarioDeNota(ctx, tx)
	if err != nil {
		return nota, err
	}
	cuando = cuando.UTC().Truncate(time.Millisecond)
	t, err := s.repo.TurnoAbierto(ctx, tx)
	if err != nil {
		return nota, err
	}
	var turno int64
	if t != nil && !t.Apertura.After(cuando) {
		turno = t.ID
	}
	id, err := s.repo.InsertarNota(ctx, tx, texto, usuario, disp.ID, turno, cuando)
	if err != nil {
		return nota, err
	}
	return s.repo.ObtenerNota(ctx, tx, id)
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
