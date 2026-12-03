// Package contabilidad conecta pos/servicio.VerificadorTurno con
// contabilidad/servicio.Servicio sin acoplar pos/dominio ni pos/servicio a
// contabilidad (RNF-07, RNF-08, ADR 0011).
package contabilidad

import (
	"context"
	"errors"

	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

// Adaptador implementa pos/servicio.VerificadorTurno sobre *contservicio.Servicio.
type Adaptador struct {
	svc *contservicio.Servicio
}

var _ servicio.VerificadorTurno = (*Adaptador)(nil)

// Nuevo arma el adaptador de turno para pos.
func Nuevo(svc *contservicio.Servicio) *Adaptador {
	return &Adaptador{svc: svc}
}

func traducirError(err error) error {
	if errors.Is(err, contdominio.ErrSinTurno) {
		return dominio.ErrSinTurno
	}
	if e, ok := errors.AsType[*contdominio.Error](err); ok {
		return &dominio.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}
	}
	return err
}

// ExigirTurnoAbierto delega en contabilidad y traduce ErrSinTurno al dominio de pos.
func (a *Adaptador) ExigirTurnoAbierto(ctx context.Context, q db.Ejecutor) (int64, error) {
	id, err := a.svc.ExigirTurnoAbierto(ctx, q)
	if err != nil {
		return 0, traducirError(err)
	}
	return id, nil
}

// MasUsadosDeTurno devuelve los Más usados fijados al abrir el turno dentro del ejecutor externo.
func (a *Adaptador) MasUsadosDeTurno(ctx context.Context, q db.Ejecutor, turnoID int64) ([]servicio.MasUsadoTurno, error) {
	lista, err := a.svc.MasUsadosDeTurno(ctx, q, turnoID)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]servicio.MasUsadoTurno, 0, len(lista))
	for _, p := range lista {
		out = append(out, servicio.MasUsadoTurno{
			Posicion:   p.Posicion,
			ProductoID: p.ProductoID,
			Activo:     p.Activo,
		})
	}
	return out, nil
}
