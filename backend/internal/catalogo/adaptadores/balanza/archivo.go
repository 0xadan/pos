// Package balanza es el adaptador real del destino del archivo de PLU (10.4):
// escribe en disco de forma atómica.
package balanza

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Archivo escribe el archivo de PLU en una carpeta local o compartida.
type Archivo struct{}

// NuevoArchivo arma el adaptador.
func NuevoArchivo() *Archivo { return &Archivo{} }

// maxArchivoPLU acota lo que se lee para informar el estado.
const maxArchivoPLU = 5 << 20

// Leer devuelve el archivo actual y cuándo cambió. Solo lee un archivo común.
func (*Archivo) Leer(ctx context.Context, ruta string) ([]byte, time.Time, error) {
	if err := ctx.Err(); err != nil {
		return nil, time.Time{}, err
	}
	info, err := os.Stat(ruta)
	if err != nil {
		return nil, time.Time{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxArchivoPLU {
		return nil, time.Time{}, fmt.Errorf("%s no es un archivo de la balanza", ruta)
	}
	contenido, err := os.ReadFile(ruta)
	if err != nil {
		return nil, time.Time{}, err
	}
	return contenido, info.ModTime(), nil
}

// Escribir deja contenido en ruta. Si ya tiene ese contenido no escribe. Si
// no: crea la carpeta, escribe un temporal en la misma carpeta, lo sincroniza,
// lo renombra sobre el destino y sincroniza la carpeta. Ante cualquier falla
// borra el temporal y deja el archivo anterior intacto.
func (*Archivo) Escribir(ctx context.Context, ruta string, contenido []byte) (cambiado bool, err error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if actual, err := os.ReadFile(ruta); err == nil && bytes.Equal(actual, contenido) {
		return false, nil
	}
	dir := filepath.Dir(ruta)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, fmt.Errorf("crear carpeta de la balanza: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".plu-*.tmp")
	if err != nil {
		return false, fmt.Errorf("crear temporal de la balanza: %w", err)
	}
	nombre := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = tmp.Close()
			_ = os.Remove(nombre)
		}
	}()
	if _, err := tmp.Write(contenido); err != nil {
		return false, fmt.Errorf("escribir temporal de la balanza: %w", err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		return false, fmt.Errorf("permisos del temporal: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return false, fmt.Errorf("sincronizar temporal: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return false, fmt.Errorf("cerrar temporal: %w", err)
	}
	if err := os.Rename(nombre, ruta); err != nil {
		return false, fmt.Errorf("renombrar archivo de la balanza: %w", err)
	}
	ok = true
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return true, nil
}
