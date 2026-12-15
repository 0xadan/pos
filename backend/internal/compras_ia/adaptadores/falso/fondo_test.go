// RF-56 y RNF-08: QuitarFondo del LLM falso, determinista, y ResponderFondo
// programable (plan T-PC5-04).
//
// Firmas esperadas (paquete falso):
//
//	func (f *LLM) QuitarFondo(ctx, clave registro.Secreto, img dominio.ImagenEntrada) ([]byte, error)
//	campo  ResponderFondo func(context.Context, registro.Secreto, dominio.ImagenEntrada) ([]byte, error)
//	func (f *LLM) LlamadasFondo() []LlamadaFondo   // type LlamadaFondo struct{ Clave registro.Secreto; Imagen dominio.ImagenEntrada }
package falso_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

func entradaOpaca(t *testing.T, w, h int, comoJPEG bool) dominio.ImagenEntrada {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.SetNRGBA(x, y, color.NRGBA{200, 100, 50, 255})
		}
	}
	var b bytes.Buffer
	mime := "image/png"
	if comoJPEG {
		mime = "image/jpeg"
		_ = jpeg.Encode(&b, im, nil)
	} else {
		_ = png.Encode(&b, im)
	}
	return dominio.ImagenEntrada{MimeType: mime, Datos: b.Bytes()}
}

// RF-56
func TestFalsoQuitarFondo(t *testing.T) {
	for _, jpg := range []bool{false, true} {
		entrada := entradaOpaca(t, 6, 5, jpg)
		f := falso.Nuevo()
		out, err := f.QuitarFondo(context.Background(), centinela, entrada)
		if err != nil {
			t.Fatalf("QuitarFondo(jpeg=%v): %v", jpg, err)
		}
		im, err := png.Decode(bytes.NewReader(out))
		if err != nil {
			t.Fatalf("la salida no es PNG: %v", err)
		}
		if b := im.Bounds(); b.Dx() != 6 || b.Dy() != 5 {
			t.Fatalf("tamaño %v; quiero 6x5", b)
		}
		for y := 0; y < 5; y++ {
			for x := 0; x < 6; x++ {
				_, _, _, a := im.At(x, y).RGBA()
				borde := x == 0 || y == 0 || x == 5 || y == 4
				if borde && a != 0 {
					t.Errorf("(%d,%d) es borde y tiene alfa %d", x, y, a)
				}
				if !borde && a != 0xffff {
					t.Errorf("(%d,%d) es interior y no es opaco", x, y)
				}
			}
		}
		// determinista y válido para el servicio
		out2, _ := falso.Nuevo().QuitarFondo(context.Background(), centinela, entrada)
		if !bytes.Equal(out, out2) {
			t.Error("no es determinista")
		}
		if _, err := dominio.ValidarFotoSinFondo(out); err != nil {
			t.Errorf("la salida del falso no pasa ValidarFotoSinFondo: %v", err)
		}
		if ll := f.LlamadasFondo(); len(ll) != 1 || ll[0].Clave != centinela || ll[0].Imagen.MimeType != entrada.MimeType {
			t.Errorf("LlamadasFondo = %+v", ll)
		}
	}
}

// RF-56
func TestFalsoQuitarFondo_EntradaIlegible(t *testing.T) {
	_, err := falso.Nuevo().QuitarFondo(context.Background(), centinela, dominio.ImagenEntrada{MimeType: "image/png", Datos: []byte("no")})
	if !errors.Is(err, dominio.ErrLLMRespuestaInvalida) {
		t.Errorf("err = %v; quiero ErrLLMRespuestaInvalida", err)
	}
}

// RF-56
func TestFalsoResponderFondo(t *testing.T) {
	f := falso.Nuevo()
	programada := errors.New("programado")
	f.ResponderFondo = func(_ context.Context, clave registro.Secreto, _ dominio.ImagenEntrada) ([]byte, error) {
		return []byte("tal cual"), programada
	}
	out, err := f.QuitarFondo(context.Background(), centinela, entradaOpaca(t, 3, 3, false))
	if !errors.Is(err, programada) || string(out) != "tal cual" {
		t.Errorf("out=%q err=%v; quiero lo programado", out, err)
	}
	if len(f.LlamadasFondo()) != 1 {
		t.Error("no anotó la llamada")
	}
}
