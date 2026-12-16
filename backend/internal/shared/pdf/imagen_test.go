// RF-16 CP-73 (T-PC6-18, tanda 3): imágenes de 1 bit en el PDF (XObject DeviceGray,
// FlateDecode) y armado de hojas de carteles. En el PDF bit 1 = blanco, al revés
// que el raster (bit 1 = negro).
//
// API: (*Pagina).Imagen(x, y, ancho, alto int, m *raster.Mapa, girar bool) error;
// pdf.TamanosCartel(porHoja) []raster.Tamano; pdf.HojasCarteles(mapas, porHoja) ([]byte, error);
// pdfprueba.Imagenes(b) ([]pdfprueba.Imagen, error).
package pdf_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"testing"

	"pos/backend/internal/shared/pdf"
	"pos/backend/internal/shared/pdf/pdfprueba"
	"pos/backend/internal/shared/raster"
)

// Sin imágenes la salida no cambió ni un byte respecto de antes de T-PC6-18.
func TestPDFImagen_SinImagenesIgualQueAntes(t *testing.T) {
	got := fmt.Sprintf("%x", sha256.Sum256(muestra().Bytes()))
	const want = "2b8aca0675835f4860e84dc5e4386ecba164c1d805667c4ace5dc180a162b280"
	if got != want {
		t.Errorf("sha256 = %s; quiero %s (el PDF sin imágenes tiene que quedar igual)", got, want)
	}
}

// patrón: negro (bit 1 del raster) según k, x e y.
func negroEn(k, x, y int) bool { return (x/37+y/53+k)%2 == 0 }

func mapaPatron(w, h, k int) *raster.Mapa {
	m := &raster.Mapa{Ancho: w, Alto: h}
	bpf := m.BytesPorFila()
	m.Datos = make([]byte, bpf*h)
	for y := range h {
		for x := range w {
			if negroEn(k, x, y) {
				m.Datos[y*bpf+x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	return m
}

func verificarBits(t *testing.T, im pdfprueba.Imagen, k, w, h int) {
	t.Helper()
	if im.Ancho != w || im.Alto != h {
		t.Fatalf("imagen %dx%d; quiero %dx%d", im.Ancho, im.Alto, w, h)
	}
	bpf := (w + 7) / 8
	for y := range h {
		for x := range w {
			blanco := im.Datos[y*bpf+x/8]&(0x80>>(x%8)) != 0
			if blanco == negroEn(k, x, y) {
				t.Fatalf("pixel (%d,%d) de la imagen %d: blanco=%v pero el raster dice negro=%v", x, y, k, blanco, negroEn(k, x, y))
			}
		}
	}
}

func TestPDFImagen_PorHoja(t *testing.T) {
	casos := []struct {
		nombre  string
		porHoja int
		w, h    int
		n       int // imágenes
		hojas   int
	}{
		{"1 vertical", 1, 2480, 3508, 1, 1},
		{"1 apaisada girada", 1, 3508, 2480, 1, 1},
		{"2 por hoja", 2, 2480, 1754, 2, 1},
		{"4 por hoja", 4, 1240, 1754, 4, 1},
		{"4 por hoja, 5 carteles", 4, 1240, 1754, 5, 2},
		{"2 por hoja, 3 carteles", 2, 2480, 1754, 3, 2},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var ms []*raster.Mapa
			for k := range c.n {
				ms = append(ms, mapaPatron(c.w, c.h, k))
			}
			b, err := pdf.HojasCarteles(ms, c.porHoja)
			if err != nil {
				t.Fatal(err)
			}
			if err := pdfprueba.Validar(b); err != nil {
				t.Fatalf("pdfprueba: %v", err)
			}
			if n := bytes.Count(b, []byte("/Type /Page ")); n != c.hojas {
				t.Errorf("hojas = %d; quiero %d", n, c.hojas)
			}
			ims, err := pdfprueba.Imagenes(b)
			if err != nil || len(ims) != c.n {
				t.Fatalf("imágenes = %d (%v); quiero %d", len(ims), err, c.n)
			}
			for k, im := range ims {
				verificarBits(t, im, k, c.w, c.h)
			}
			if c.w == 3508 && !bytes.Contains(b, []byte(" cm ")) {
				t.Errorf("falta la matriz de giro")
			}
		})
	}
}

func TestPDFImagen_TamanoIncorrecto(t *testing.T) {
	if _, err := pdf.HojasCarteles([]*raster.Mapa{mapaPatron(1240, 1754, 0), mapaPatron(2480, 1754, 0)}, 4); err == nil {
		t.Error("el segundo cartel no mide lo de 4 por hoja: quiero error")
	}
	if _, err := pdf.HojasCarteles(nil, 2); err == nil {
		t.Error("sin carteles: quiero error")
	}
	if _, err := pdf.HojasCarteles([]*raster.Mapa{mapaPatron(2480, 1754, 0)}, 3); err == nil {
		t.Error("3 por hoja no existe")
	}
	if got := pdf.TamanosCartel(1); len(got) != 2 {
		t.Errorf("1 por hoja admite 2 tamaños (vertical y apaisada): %v", got)
	}
	if pdf.TamanosCartel(2)[0] != (raster.Tamano{Ancho: 2480, Alto: 1754}) || pdf.TamanosCartel(4)[0] != (raster.Tamano{Ancho: 1240, Alto: 1754}) || pdf.TamanosCartel(3) != nil {
		t.Errorf("tamaños por hoja incorrectos")
	}
}

// Dos veces el mismo cartel = dos XObjects (uno por imagen) y salida determinista.
func TestPDFImagen_UnXObjectPorImagenYDeterminista(t *testing.T) {
	m := mapaPatron(2480, 1754, 0)
	a, _ := pdf.HojasCarteles([]*raster.Mapa{m, m}, 2)
	b, _ := pdf.HojasCarteles([]*raster.Mapa{m, m}, 2)
	if !bytes.Equal(a, b) {
		t.Error("no es determinista")
	}
	if n := bytes.Count(a, []byte("/Subtype /Image")); n != 2 {
		t.Errorf("XObjects = %d; quiero 2", n)
	}
}
