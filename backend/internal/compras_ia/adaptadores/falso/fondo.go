package falso

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"

	// Decodificadores de la entrada.
	_ "image/jpeg"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// LlamadaFondo es un pedido de QuitarFondo recibido por el falso.
type LlamadaFondo struct {
	Clave  registro.Secreto
	Imagen dominio.ImagenEntrada
}

// QuitarFondo anota la llamada y responde (RF-56). Sin ResponderFondo
// devuelve la misma imagen en PNG con el borde de un píxel transparente.
func (f *LLM) QuitarFondo(ctx context.Context, clave registro.Secreto, img dominio.ImagenEntrada) ([]byte, error) {
	f.mu.Lock()
	f.llamadasFondo = append(f.llamadasFondo, LlamadaFondo{
		Clave:  clave,
		Imagen: dominio.ImagenEntrada{MimeType: img.MimeType, Datos: append([]byte(nil), img.Datos...)},
	})
	responder := f.ResponderFondo
	f.mu.Unlock()

	if responder != nil {
		return responder(ctx, clave, img)
	}
	im, _, err := image.Decode(bytes.NewReader(img.Datos))
	if err != nil {
		return nil, dominio.ErrLLMRespuestaInvalida
	}
	r := im.Bounds()
	w, h := r.Dx(), r.Dy()
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x == 0 || y == 0 || x == w-1 || y == h-1 {
				continue
			}
			c := color.NRGBAModel.Convert(im.At(r.Min.X+x, r.Min.Y+y)).(color.NRGBA)
			c.A = 255
			out.SetNRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, out); err != nil {
		return nil, dominio.ErrLLMRespuestaInvalida
	}
	return b.Bytes(), nil
}

// LlamadasFondo devuelve una copia de los pedidos de QuitarFondo.
func (f *LLM) LlamadasFondo() []LlamadaFondo {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]LlamadaFondo, len(f.llamadasFondo))
	for i, l := range f.llamadasFondo {
		out[i] = LlamadaFondo{Clave: l.Clave, Imagen: dominio.ImagenEntrada{MimeType: l.Imagen.MimeType, Datos: append([]byte(nil), l.Imagen.Datos...)}}
	}
	return out
}
