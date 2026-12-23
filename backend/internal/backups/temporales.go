package backups

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

// edadTemporal es cuánto tiene que llevar quieto un temporal para darlo por abandonado: ningún backup ni restauración en
// curso tarda tanto.
const edadTemporal = time.Hour

// LimpiarTemporales borra lo que dejó un backup o una restauración cortados por un apagón: tienen la base sin cifrar y,
// los de restauración, también la clave de datos. Devuelve cuántos borró.
func LimpiarTemporales(dirDatos, dirBackups string, ahora time.Time) (int, error) {
	n := 0
	var errs error
	for _, patron := range []string{
		filepath.Join(dirBackups, ".backup-*.tmp*"),
		filepath.Join(dirDatos, ".restauracion-*"),
		filepath.Join(dirDatos, ".instalacion-*"),
	} {
		rutas, err := filepath.Glob(patron)
		if err != nil {
			errs = errors.Join(errs, err)
			continue
		}
		for _, r := range rutas {
			info, err := os.Lstat(r)
			if err != nil || ahora.Sub(info.ModTime()) < edadTemporal {
				continue
			}
			if err := os.RemoveAll(r); err != nil {
				errs = errors.Join(errs, err)
				continue
			}
			n++
		}
	}
	return n, errs
}
