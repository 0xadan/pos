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

var patronBoleta = regexp.MustCompile(`^[0-9a-f]{64}\.(jpg|png)$`)

// Boletas guarda las fotos de boletas que manda quien compra (RF-78), igual que Disco pero con el nombre <sha256>.jpg|png.
type Boletas struct{ disco Disco }

// NuevoBoletas arma el adaptador sobre la carpeta dir (se crea al escribir).
func NuevoBoletas(dir string) *Boletas { return &Boletas{Disco{dir: dir}} }

// Escribir guarda la foto entera o no la guarda.
func (b *Boletas) Escribir(ctx context.Context, nombre string, datos []byte) error {
	if !patronBoleta.MatchString(nombre) {
		return ErrNombreInvalido
	}
	return b.disco.escribir(ctx, nombre, datos)
}

// Leer devuelve los bytes; un archivo que no está da un error con fs.ErrNotExist.
func (b *Boletas) Leer(ctx context.Context, nombre string) ([]byte, error) {
	if !patronBoleta.MatchString(nombre) {
		return nil, ErrNombreInvalido
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(b.disco.dir, nombre))
}

// Nuevo arma el adaptador sobre la carpeta dir (se crea al escribir).
func Nuevo(dir string) *Disco { return &Disco{dir: dir} }

// sufijoAtribucion es el del archivo de atribución que va al lado de una foto
// que vino de una fuente de códigos (RF-12, ADR 0080).
const sufijoAtribucion = ".atribucion.json"

// maxAtribucion es el tope del archivo de atribución.
const maxAtribucion = 4096

// Escribir guarda datos de forma atómica: temporal, fsync, rename y fsync de
// la carpeta. Nunca borra otros archivos; solo su propio temporal si falla.
func (d *Disco) Escribir(ctx context.Context, nombre string, datos []byte) (err error) {
	if !patron.MatchString(nombre) {
		return ErrNombreInvalido
	}
	return d.escribir(ctx, nombre, datos)
}

// EscribirAtribucion guarda la atribución de la foto nombreFoto en
// <nombreFoto>.atribucion.json, igual de atómica que la foto.
func (d *Disco) EscribirAtribucion(ctx context.Context, nombreFoto string, datos []byte) error {
	if !patron.MatchString(nombreFoto) || len(datos) > maxAtribucion {
		return ErrNombreInvalido
	}
	return d.escribir(ctx, nombreFoto+sufijoAtribucion, datos)
}

// BorrarAtribucion quita la atribución de la foto, si tiene: una foto propia con los mismos bytes que una
// sugerida comparte el nombre y no debe heredar la atribución ajena.
func (d *Disco) BorrarAtribucion(ctx context.Context, nombreFoto string) error {
	if !patron.MatchString(nombreFoto) {
		return ErrNombreInvalido
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(d.dir, nombreFoto+sufijoAtribucion)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// LeerAtribucion devuelve la atribución de la foto; si no tiene, un error con fs.ErrNotExist.
func (d *Disco) LeerAtribucion(ctx context.Context, nombreFoto string) ([]byte, error) {
	if !patron.MatchString(nombreFoto) {
		return nil, ErrNombreInvalido
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(d.dir, nombreFoto+sufijoAtribucion))
}

func (d *Disco) escribir(ctx context.Context, nombre string, datos []byte) (err error) {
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
