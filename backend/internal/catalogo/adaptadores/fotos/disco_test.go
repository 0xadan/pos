// RF-56 (fotos de productos), plan T-PC5-04 (C1, C8): adaptador de disco de
// las fotos. Escritura atómica (temporal + fsync + rename), archivo 0600 en
// carpeta 0700, nombres solo del patrón p<id>-<hash>.jpg|png, leer y borrar
// nada. Siempre en t.TempDir().
//
// Firmas que fija esta prueba (paquete fotos):
//
//	func Nuevo(dir string) *Disco
//	func (d *Disco) Escribir(ctx context.Context, nombre string, datos []byte) error // crea la carpeta (0700) si falta
//	func (d *Disco) Leer(ctx context.Context, nombre string) ([]byte, error)         // inexistente: errors.Is(err, fs.ErrNotExist)
//	var ErrNombreInvalido error                                                       // nombre fuera del patrón (Escribir y Leer)
package fotos_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/fotos"
)

const (
	nombreJPG = "p12-0123456789abcdef.jpg"
	nombrePNG = "p12-fedcba9876543210.png"
)

func listar(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var ns []string
	for _, e := range es {
		ns = append(ns, e.Name())
	}
	sort.Strings(ns)
	return ns
}

// RF-56 C8: escribe en una carpeta que no existe (0700), el archivo queda
// 0600 con el contenido exacto y no sobra ningún temporal.
func TestDiscoEscrituraAtomica(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fotos")
	d := fotos.Nuevo(dir)
	datos := bytes.Repeat([]byte{0xFF, 0xD8, 0x01, 0x02}, 1000)

	if err := d.Escribir(t.Context(), nombreJPG, datos); err != nil {
		t.Fatalf("Escribir: %v", err)
	}
	if got := listar(t, dir); len(got) != 1 || got[0] != nombreJPG {
		t.Fatalf("carpeta = %v; quiero solo %s (sin temporales)", got, nombreJPG)
	}
	if fi, err := os.Stat(dir); err != nil || fi.Mode().Perm() != 0o700 {
		t.Errorf("carpeta: %v %v; quiero 0700", fi, err)
	}
	fi, err := os.Stat(filepath.Join(dir, nombreJPG))
	if err != nil || fi.Mode().Perm() != 0o600 || !fi.Mode().IsRegular() {
		t.Errorf("archivo: %v %v; quiero regular 0600", fi, err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, nombreJPG)); err != nil || !bytes.Equal(got, datos) {
		t.Errorf("contenido distinto (err %v)", err)
	}

	// Reescribir el mismo nombre (re-subida idéntica): sigue habiendo un solo archivo y con los mismos bytes.
	if err := d.Escribir(t.Context(), nombreJPG, datos); err != nil {
		t.Fatalf("Escribir de nuevo: %v", err)
	}
	if got := listar(t, dir); len(got) != 1 {
		t.Errorf("carpeta = %v; quiero 1 archivo", got)
	}
	if got, _ := d.Leer(t.Context(), nombreJPG); !bytes.Equal(got, datos) {
		t.Error("después de reescribir, Leer devuelve otra cosa")
	}

	// Un segundo nombre convive con el primero (C1: nada se borra).
	if err := d.Escribir(t.Context(), nombrePNG, []byte("png")); err != nil {
		t.Fatal(err)
	}
	if got := listar(t, dir); len(got) != 2 {
		t.Errorf("carpeta = %v; quiero los 2 archivos", got)
	}
}

// RF-56 C8: si no se puede escribir, error y ningún temporal ni archivo a medias.
func TestDiscoEscrituraFallida(t *testing.T) {
	base := t.TempDir()
	// La «carpeta» es un archivo: no se puede crear nada adentro.
	ruta := filepath.Join(base, "fotos")
	if err := os.WriteFile(ruta, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := fotos.Nuevo(ruta).Escribir(t.Context(), nombreJPG, []byte("datos")); err == nil {
		t.Fatal("Escribir en una ruta que es un archivo = nil; quiero error")
	}
	if got := listar(t, base); len(got) != 1 || got[0] != "fotos" {
		t.Errorf("quedó basura: %v", got)
	}
}

// RF-56: Leer devuelve los bytes; un nombre válido que no está da fs.ErrNotExist.
func TestDiscoLeer(t *testing.T) {
	d := fotos.Nuevo(filepath.Join(t.TempDir(), "fotos"))
	if _, err := d.Leer(t.Context(), nombrePNG); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Leer sin carpeta ni archivo = %v; quiero fs.ErrNotExist", err)
	}
	if err := d.Escribir(t.Context(), nombrePNG, []byte("PNG-bytes")); err != nil {
		t.Fatal(err)
	}
	got, err := d.Leer(t.Context(), nombrePNG)
	if err != nil || string(got) != "PNG-bytes" {
		t.Errorf("Leer = %q, %v", got, err)
	}
	if _, err := d.Leer(t.Context(), nombreJPG); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Leer inexistente = %v; quiero fs.ErrNotExist", err)
	}
}

// RF-56 (seguridad): el nombre tiene que ser del patrón; nada sale de la carpeta.
func TestDiscoRechazaNombres(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "fotos")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "x.jpg"), []byte("secreto"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := fotos.Nuevo(dir)
	malos := []string{
		"", "..", ".", "../x.jpg", "../fotos/" + nombreJPG, "p1-a/b.png", "p1-a\\b.png",
		"/etc/passwd", filepath.Join(base, "x.jpg"),
		"p1-0123456789abcdef.gif", "p1-0123456789abcdef.jpeg", "p1-0123456789abcdef",
		"P12-0123456789abcdef.jpg", "p12-0123456789ABCDEF.jpg", "p12-0123456789abcdef.JPG",
		"p-0123456789abcdef.jpg", "pxx-0123456789abcdef.jpg", "p12 0123456789abcdef.jpg",
		"p12-0123456789abcdef.jpg\x00.png", nombreJPG + "\n",
	}
	for _, n := range malos {
		if err := d.Escribir(t.Context(), n, []byte("datos")); !errors.Is(err, fotos.ErrNombreInvalido) {
			t.Errorf("Escribir(%q) = %v; quiero ErrNombreInvalido", n, err)
		}
		if _, err := d.Leer(t.Context(), n); !errors.Is(err, fotos.ErrNombreInvalido) {
			t.Errorf("Leer(%q) = %v; quiero ErrNombreInvalido", n, err)
		}
	}
	if got := listar(t, dir); len(got) != 0 {
		t.Errorf("se escribió algo en la carpeta con nombres inválidos: %v", got)
	}
	if got := listar(t, base); len(got) != 2 {
		t.Errorf("se escribió algo fuera de la carpeta: %v", got)
	}
	if b, _ := os.ReadFile(filepath.Join(base, "x.jpg")); string(b) != "secreto" {
		t.Error("se pisó un archivo fuera de la carpeta")
	}
}
