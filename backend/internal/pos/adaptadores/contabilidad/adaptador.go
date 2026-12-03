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

// ExigirTurnoAbierto delega en contabilidad y traduce ErrSinTurno al dominio de pos.
func (a *Adaptador) ExigirTurnoAbierto(ctx context.Context, q db.Ejecutor) (int64, error) {
	id, err := a.svc.ExigirTurnoAbierto(ctx, q)
	if err == nil {
		return id, nil
	}
	if errors.Is(err, contdominio.ErrSinTurno) {
		return 0, dominio.ErrSinTurno
	}
	if e, ok := errors.AsType[*contdominio.Error](err); ok {
		return 0, &dominio.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}
	}
	return 0, err
}
