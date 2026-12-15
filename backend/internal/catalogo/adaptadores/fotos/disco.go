// Package fotos es el adaptador de disco de las fotos de productos (RF-56).
package fotos

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
)

// ErrNombreInvalido: el nombre no es p<id>-<16 hex>.jpg|png.
var ErrNombreInvalido = errors.New("nombre de foto inválido")

var patron = regexp.MustCompile(`^p[0-9]{1,18}-[0-9a-f]{16}\.(jpg|png)$`)

// Disco guarda las fotos en una carpeta (0700, archivos 0600).
type Disco struct{ dir string }

// Nuevo arma el adaptador sobre la carpeta dir (se crea al escribir).
func Nuevo(dir string) *Disco { return &Disco{dir: dir} }

// Escribir guarda datos de forma atómica: temporal, fsync, rename y fsync de
// la carpeta. Nunca borra otros archivos; solo su propio temporal si falla.
func (d *Disco) Escribir(ctx context.Context, nombre string, datos []byte) (err error) {
	if !patron.MatchString(nombre) {
		return ErrNombreInvalido
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(d.dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(d.dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()
	if err = tmp.Chmod(0o600); err != nil {
		return err
	}
	if _, err = tmp.Write(datos); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmp.Name(), filepath.Join(d.dir, nombre)); err != nil {
		return err
	}
	dir, err := os.Open(d.dir)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

// Leer devuelve los bytes; un archivo que no está da un error con fs.ErrNotExist.
func (d *Disco) Leer(ctx context.Context, nombre string) ([]byte, error) {
	if !patron.MatchString(nombre) {
		return nil, ErrNombreInvalido
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(d.dir, nombre))
}
