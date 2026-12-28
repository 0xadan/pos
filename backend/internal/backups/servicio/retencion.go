package servicio

import (
	"cmp"
	"context"
	"math"
	"os"
	"path/filepath"
	"slices"

	"pos/backend/internal/backups/dominio"
)

// recortarCopias borra los archivos de las copias que quedaron fuera de las últimas CopiasLocalesAConservar (D13). Las
// filas de backup quedan (son de solo agregado) y un archivo que la base no conoce no se toca. Corre después de anotar
// la copia nueva, fuera de toda transacción; no devuelve error: lo que falle queda en el registro.
func (s *Servicio) recortarCopias(ctx context.Context) {
	copias, err := s.d.Repo.ListarBackups(ctx, s.d.Base.Lector(), math.MaxInt32)
	if err != nil {
		s.d.Logger.Warn("backup: no se pudieron revisar las copias viejas", "error", err)
		return
	}
	// Por id y no por fecha: un reloj atrasado no puede hacer pasar por vieja a la copia recién hecha.
	slices.SortFunc(copias, func(a, b dominio.Backup) int { return cmp.Compare(b.ID, a.ID) })
	quedan := 0
	for _, b := range copias {
		if b.Estado != BackupCreado || b.Archivo == "" {
			continue
		}
		ruta := filepath.Join(s.d.DirBackups, filepath.Base(b.Archivo))
		if _, err := os.Lstat(ruta); err != nil {
			continue // ya no está: no ocupa lugar
		}
		quedan++
		if quedan <= dominio.CopiasLocalesAConservar || !dominio.SePuedeBorrarLocal(b) {
			continue
		}
		if err := os.Remove(ruta); err != nil {
			s.d.Logger.Warn("backup: no se pudo borrar una copia vieja", "archivo", b.Archivo, "error", err)
		}
	}
}
