package dominio

import (
	"bytes"
	"context"
	"image"
	"image/png"

	"pos/backend/internal/shared/imagen"
)

// maxLadoSinFondo es el lado máximo de la imagen que devuelve el LLM.
const maxLadoSinFondo = 4096

// ImagenEntrada es la foto que se le manda al LLM para quitarle el fondo.
type ImagenEntrada struct {
	Modelo   string // "" = el de ia.json
	MimeType string
	Datos    []byte
}

// FotoSinFondo es el PNG con transparencia ya validado y recodificado (RF-56).
type FotoSinFondo struct {
	PNG         []byte
	Ancho, Alto int
}

// ValidarFotoSinFondo valida la salida del LLM: PNG, DecodeConfig antes de
// Decode, lado de 1 a 4096 y al menos un píxel con alfa menor a 255. Todo
// fallo es ErrLLMRespuestaInvalida.
func ValidarFotoSinFondo(b []byte) (FotoSinFondo, error) {
	cfg, formato, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || formato != "png" ||
		cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxLadoSinFondo || cfg.Height > maxLadoSinFondo {
		return FotoSinFondo{}, ErrLLMRespuestaInvalida
	}
	liberar, err := imagen.Adquirir(context.Background())
	if err != nil {
		return FotoSinFondo{}, ErrLLMRespuestaInvalida
	}
	defer liberar()
	im, err := png.Decode(bytes.NewReader(b))
	if err != nil || !tieneTransparencia(im) {
		return FotoSinFondo{}, ErrLLMRespuestaInvalida
	}
	var out bytes.Buffer
	if err := png.Encode(&out, im); err != nil {
		return FotoSinFondo{}, ErrLLMRespuestaInvalida
	}
	r := im.Bounds()
	return FotoSinFondo{PNG: out.Bytes(), Ancho: r.Dx(), Alto: r.Dy()}, nil
}

func tieneTransparencia(im image.Image) bool {
	if o, ok := im.(interface{ Opaque() bool }); ok && o.Opaque() {
		return false
	}
	r := im.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if _, _, _, a := im.At(x, y).RGBA(); a < 0xffff {
				return true
			}
		}
	}
	return false
}
