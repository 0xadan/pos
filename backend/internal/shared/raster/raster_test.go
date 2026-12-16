package raster_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"pos/backend/internal/shared/raster"
)

func codificar(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func epson() raster.Limites {
	return raster.Limites{Ancho: 576, AltoMax: 4000, MaxBytes: 1 << 20}
}

// RF-16: ancho exacto, alto y peso se validan; no-PNG tiene su propio error.
func TestRaster_Limites(t *testing.T) {
	casos := []struct {
		nombre string
		datos  func() []byte
		lim    raster.Limites
		want   error
	}{
		{"ok", func() []byte { return codificar(t, image.NewNRGBA(image.Rect(0, 0, 576, 10))) }, epson(), nil},
		{"alto máximo", func() []byte { return codificar(t, image.NewGray(image.Rect(0, 0, 576, 4000))) }, epson(), nil},
		{"ancho 575", func() []byte { return codificar(t, image.NewNRGBA(image.Rect(0, 0, 575, 10))) }, epson(), raster.ErrAnchoIncorrecto},
		{"ancho 577", func() []byte { return codificar(t, image.NewNRGBA(image.Rect(0, 0, 577, 10))) }, epson(), raster.ErrAnchoIncorrecto},
		{"muy largo", func() []byte { return codificar(t, image.NewGray(image.Rect(0, 0, 576, 4001))) }, epson(), raster.ErrMuyLargo},
		{"no es PNG", func() []byte { return []byte("GIF89a....") }, epson(), raster.ErrNoEsPNG},
		{"vacío", func() []byte { return nil }, epson(), raster.ErrNoEsPNG},
		{"PNG truncado", func() []byte { return codificar(t, image.NewNRGBA(image.Rect(0, 0, 576, 50)))[:100] }, epson(), raster.ErrNoEsPNG},
		{"muy pesado", func() []byte { return codificar(t, image.NewNRGBA(image.Rect(0, 0, 576, 10))) }, raster.Limites{Ancho: 576, AltoMax: 4000, MaxBytes: 20}, raster.ErrMuyPesado},
		{"tamaño exacto A4", func() []byte { return codificar(t, image.NewGray(image.Rect(0, 0, 1240, 1754))) },
			raster.Limites{Tamanos: []raster.Tamano{{1240, 1754}}, MaxBytes: 1 << 20}, nil},
		{"tamaño exacto distinto", func() []byte { return codificar(t, image.NewGray(image.Rect(0, 0, 1240, 1753))) },
			raster.Limites{Tamanos: []raster.Tamano{{1240, 1754}, {2480, 1754}}, MaxBytes: 1 << 20}, raster.ErrTamanoIncorrecto},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := raster.Decodificar(c.datos(), c.lim)
			if !errors.Is(err, c.want) || (c.want == nil && err != nil) {
				t.Errorf("err = %v; quiero %v", err, c.want)
			}
		})
	}
}

// RF-16: se mira DecodeConfig antes de decodificar: un PNG con cabecera enorme
// y datos truncados da «muy largo», no «no es PNG» (no llegó a decodificar).
func TestRaster_ConfigAntesDeDecodificar(t *testing.T) {
	b := codificar(t, image.NewGray(image.Rect(0, 0, 576, 5000)))
	_, err := raster.Decodificar(b[:60], epson()) // solo cabecera (IHDR): decodificar fallaría
	if !errors.Is(err, raster.ErrMuyLargo) {
		t.Errorf("err = %v; quiero ErrMuyLargo (límites antes de decodificar)", err)
	}
}

// RF-16: umbral a negro y bit 1 = negro, MSB primero.
func TestRaster_UmbralYBits(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 576, 2))
	for y := range 2 {
		for x := range 576 {
			img.SetGray(x, y, color.Gray{255})
		}
	}
	img.SetGray(0, 0, color.Gray{0})   // negro
	img.SetGray(1, 0, color.Gray{127}) // negro (< mitad)
	img.SetGray(2, 0, color.Gray{128}) // blanco
	img.SetGray(8, 1, color.Gray{0})
	m, err := raster.Decodificar(codificar(t, img), epson())
	if err != nil {
		t.Fatal(err)
	}
	if m.Ancho != 576 || m.Alto != 2 || m.BytesPorFila() != 72 || len(m.Datos) != 144 {
		t.Fatalf("mapa = %dx%d, %d bytes/fila, %d datos", m.Ancho, m.Alto, m.BytesPorFila(), len(m.Datos))
	}
	if m.Datos[0] != 0b11000000 {
		t.Errorf("primer byte = %08b; quiero 11000000", m.Datos[0])
	}
	if m.Datos[72+1] != 0b10000000 {
		t.Errorf("fila 1, byte 1 = %08b; quiero 10000000", m.Datos[72+1])
	}
	if !m.Negro(0, 0) || !m.Negro(1, 0) || m.Negro(2, 0) || !m.Negro(8, 1) || m.Negro(8, 0) {
		t.Errorf("Negro() no coincide con los bits")
	}
}

// RF-16 (9): alfa compuesto sobre blanco; un píxel RGB 0 transparente es blanco.
func TestRaster_AlfaSobreBlanco(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 576, 1))
	for x := range 576 {
		img.SetNRGBA(x, 0, color.NRGBA{0, 0, 0, 0}) // transparente con RGB 0
	}
	img.SetNRGBA(1, 0, color.NRGBA{0, 0, 0, 255})       // negro opaco
	img.SetNRGBA(2, 0, color.NRGBA{0, 0, 0, 40})        // casi transparente: blanco
	img.SetNRGBA(3, 0, color.NRGBA{0, 0, 0, 220})       // casi opaco: negro
	img.SetNRGBA(4, 0, color.NRGBA{255, 255, 255, 255}) // blanco opaco
	m, err := raster.Decodificar(codificar(t, img), epson())
	if err != nil {
		t.Fatal(err)
	}
	for x, want := range map[int]bool{0: false, 1: true, 2: false, 3: true, 4: false, 575: false} {
		if m.Negro(x, 0) != want {
			t.Errorf("Negro(%d) = %v; quiero %v", x, !want, want)
		}
	}
}
