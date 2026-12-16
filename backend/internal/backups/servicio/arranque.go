package servicio

import (
	"context"
	"errors"
	"fmt"
)

var errCorteZ = errors.New("backup: el proceso se corto entre el Cierre Z y su registro")

// AnotarZSinBackup (RN-07, RF-75): si el proceso murio entre el commit del Cierre Z y
// RegistrarBackup, el ultimo turno cerrado queda sin fila en backup. Lo anota FALLIDO
// (fallo_crear) para que salga el aviso. Solo mira el ultimo turno con Z (aunque haya un
// turno abierto despues); no rehace el backup ni toca los historicos. Idempotente.
func (s *Servicio) AnotarZSinBackup(ctx context.Context) error {
	turno, falta, err := s.d.Repo.UltimoZSinBackup(ctx, s.d.Base.Lector())
	if err != nil {
		return fmt.Errorf("buscar el ultimo Z sin backup: %w", err)
	}
	if !falta {
		return nil
	}
	s.d.Logger.Warn("backup: el Cierre Z quedó sin registro de backup (el proceso se cortó); se anota como fallido", "turno", turno)
	return s.RegistrarBackup(ctx, turno, "", errCorteZ, false)
}
