// RF-56 (quitar fondo con IA): validación de la salida del LLM (plan
// T-PC5-04, C4, C5).
//
// Firmas esperadas (paquete dominio de compras_ia):
//
//	type ImagenEntrada struct { MimeType string; Datos []byte }
//	type FotoSinFondo struct { PNG []byte; Ancho, Alto int }
//	func ValidarFotoSinFondo(b []byte) (FotoSinFondo, error) // error: ErrLLMRespuestaInvalida
//	LLM suma: QuitarFondo(ctx, clave registro.Secreto, img ImagenEntrada) ([]byte, error)
package dominio_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
)

func pngNRGBA(t *testing.T, w, h int, alfa func(x, y int) uint8) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.SetNRGBA(x, y, color.NRGBA{10, 200, 30, alfa(x, y)})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// RF-56
func TestValidarFotoSinFondo(t *testing.T) {
	opaco := func(int, int) uint8 { return 255 }
	conHueco := func(x, y int) uint8 {
		if x == 0 && y == 0 {
			return 0
		}
		return 255
	}
	var jpg bytes.Buffer
	_ = jpeg.Encode(&jpg, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil)

	t.Run("PNG con alfa: ok y recodificado", func(t *testing.T) {
		f, err := dominio.ValidarFotoSinFondo(pngNRGBA(t, 12, 9, conHueco))
		if err != nil {
			t.Fatalf("ValidarFotoSinFondo: %v", err)
		}
		if f.Ancho != 12 || f.Alto != 9 {
			t.Errorf("%dx%d; quiero 12x9", f.Ancho, f.Alto)
		}
		im, err := png.Decode(bytes.NewReader(f.PNG))
		if err != nil {
			t.Fatalf("PNG de salida no decodifica: %v", err)
		}
		if _, _, _, a := im.At(0, 0).RGBA(); a != 0 {
			t.Error("se perdió la transparencia al recodificar")
		}
	})
	t.Run("alfa parcial cuenta (< 255)", func(t *testing.T) {
		if _, err := dominio.ValidarFotoSinFondo(pngNRGBA(t, 4, 4, func(x, y int) uint8 {
			if x == 3 && y == 3 {
				return 254
			}
			return 255
		})); err != nil {
			t.Errorf("alfa 254 tenía que valer: %v", err)
		}
	})

	invalidos := map[string][]byte{
		"PNG opaco":       pngNRGBA(t, 12, 9, opaco),
		"JPEG":            jpg.Bytes(),
		"vacío":           nil,
		"basura":          bytes.Repeat([]byte{7}, 100),
		"4097 px":         pngNRGBA(t, 4097, 1, conHueco),
		"4097 px de alto": pngNRGBA(t, 1, 4097, conHueco),
	}
	for nombre, b := range invalidos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := dominio.ValidarFotoSinFondo(b); !errors.Is(err, dominio.ErrLLMRespuestaInvalida) {
				t.Errorf("err = %v; quiero ErrLLMRespuestaInvalida", err)
			}
		})
	}
}

// RF-56 C5: DecodeConfig antes de Decode (cabecera de 65535x65535 sin datos).
func TestValidarFotoSinFondo_CabeceraEnorme(t *testing.T) {
	var b bytes.Buffer
	b.Write([]byte("\x89PNG\r\n\x1a\n"))
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], 65535)
	binary.BigEndian.PutUint32(ihdr[4:], 65535)
	ihdr[8], ihdr[9] = 8, 6
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], 13)
	b.Write(n[:])
	b.WriteString("IHDR")
	b.Write(ihdr)
	b.Write([]byte{0, 0, 0, 0})
	if _, err := dominio.ValidarFotoSinFondo(b.Bytes()); !errors.Is(err, dominio.ErrLLMRespuestaInvalida) {
		t.Errorf("err = %v; quiero ErrLLMRespuestaInvalida", err)
	}
}
