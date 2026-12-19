package falso

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"sync"
)

// ErrFotoFalsa es la falla del descargador falso (dirección que no es del falso).
var ErrFotoFalsa = errors.New("falso: esa foto no existe")

// DescargadorFoto es el falso del puerto servicio.DescargadorFotoEAN: para
// las direcciones del falso arma un PNG chico; nunca sale a la red.
type DescargadorFoto struct {
	mu       sync.Mutex
	llamadas int
}

// NuevoDescargadorFoto arma el falso.
func NuevoDescargadorFoto() *DescargadorFoto { return &DescargadorFoto{} }

// Llamadas cuenta las descargas pedidas.
func (d *DescargadorFoto) Llamadas() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.llamadas
}

// Descargar devuelve un PNG de 64×64 para las direcciones del falso.
func (d *DescargadorFoto) Descargar(_ context.Context, direccion string) ([]byte, error) {
	d.mu.Lock()
	d.llamadas++
	d.mu.Unlock()
	if !strings.HasPrefix(direccion, "https://fotos.falso.invalid/") {
		return nil, ErrFotoFalsa
	}
	im := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			im.Set(x, y, color.NRGBA{R: 0xE8, G: 0xB0, B: 0x4A, A: 0xFF})
			if x > 16 && x < 48 && y > 16 && y < 48 {
				im.Set(x, y, color.NRGBA{R: 0x7A, G: 0x4A, B: 0x1E, A: 0xFF})
			}
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
