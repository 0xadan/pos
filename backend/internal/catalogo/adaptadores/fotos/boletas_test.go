package fotos_test

import (
	"bytes"
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/fotos"
)

// RF-78: las boletas van en su carpeta y solo con nombre <sha256>.jpg|png.
func TestBoletas(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "boletas")
	b, h := fotos.NuevoBoletas(dir), strings.Repeat("0a", 32)
	if err := b.Escribir(t.Context(), h+".png", []byte("foto")); err != nil {
		t.Fatal(err)
	}
	if got, err := b.Leer(t.Context(), h+".png"); err != nil || !bytes.Equal(got, []byte("foto")) {
		t.Errorf("Leer = %q, %v", got, err)
	}
	if _, err := b.Leer(t.Context(), h+".jpg"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("la que no está = %v", err)
	}
	for _, n := range []string{"", h, "../" + h + ".png", h + ".gif", strings.ToUpper(h) + ".png", h + ".png\n", h[1:] + ".png"} {
		if err := b.Escribir(t.Context(), n, []byte("x")); !errors.Is(err, fotos.ErrNombreInvalido) {
			t.Errorf("Escribir(%q) = %v", n, err)
		}
		if _, err := b.Leer(t.Context(), n); !errors.Is(err, fotos.ErrNombreInvalido) {
			t.Errorf("Leer(%q) = %v", n, err)
		}
	}
	if got := listar(t, dir); len(got) != 1 {
		t.Errorf("archivos = %v; quiero uno", got)
	}
}
