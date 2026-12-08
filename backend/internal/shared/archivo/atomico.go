// Package archivo escribe archivos enteros o nada (RNF-05).
package archivo

import (
	"fmt"
	"os"
	"path/filepath"
)

// Preparar deja datos en un temporal (0644, con fsync) en la carpeta de ruta.
// confirmar lo renombra sobre ruta; descartar lo borra si no se confirmó (se
// puede llamar siempre).
func Preparar(ruta string, datos []byte) (confirmar func() error, descartar func(), err error) {
	dir := filepath.Dir(ruta)
	f, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return nil, nil, fmt.Errorf("crear temporal: %w", err)
	}
	tmp := f.Name()
	descartar = func() { _ = os.Remove(tmp) }
	_, err = f.Write(datos)
	if err == nil {
		err = f.Chmod(0o644)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		descartar()
		return nil, nil, fmt.Errorf("escribir temporal: %w", err)
	}
	confirmar = func() error {
		if err := os.Rename(tmp, ruta); err != nil {
			return fmt.Errorf("reemplazar %s: %w", ruta, err)
		}
		// El fsync de la carpeta asegura el rename; si falla, ya está hecho.
		if d, err := os.Open(dir); err == nil {
			_ = d.Sync()
			_ = d.Close()
		}
		return nil
	}
	return confirmar, descartar, nil
}

// EscribirAtomico reemplaza ruta por datos con temporal, fsync y rename.
func EscribirAtomico(ruta string, datos []byte) error {
	confirmar, descartar, err := Preparar(ruta, datos)
	if err != nil {
		return err
	}
	defer descartar()
	return confirmar()
}
