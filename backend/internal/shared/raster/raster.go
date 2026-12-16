// Package raster convierte un PNG en un mapa de 1 bit (bit 1 = negro) para la
// Epson (GS v 0) y para el PDF de carteles. Solo biblioteca estándar. RF-16.
//
// Los límites (ancho, alto, peso) se validan con image.DecodeConfig ANTES de
// decodificar, así un PNG hostil no reserva memoria. Después se compone el
// alfa sobre blanco y se umbraliza.
package raster

import (
	"bytes"
	"errors"
	"image"
	"image/png"
)

// Errores tipados (errors.Is).
var (
	ErrNoEsPNG          = errors.New("la imagen no es un PNG válido")
	ErrAnchoIncorrecto  = errors.New("el ancho de la imagen no es el pedido")
	ErrMuyLargo         = errors.New("la imagen es demasiado larga")
	ErrMuyPesado        = errors.New("la imagen pesa demasiado")
	ErrTamanoIncorrecto = errors.New("la imagen no mide lo que pide la hoja")
)

// Tamano es un ancho y un alto exactos, en puntos.
type Tamano struct{ Ancho, Alto int }

// Limites de lo que se acepta. Si Tamanos no está vacío, la imagen tiene que
// medir exactamente uno de ellos (ErrTamanoIncorrecto) y se ignoran Ancho y
// AltoMax. Si no, el ancho tiene que ser Ancho (0 = cualquiera) y el alto va
// de 1 a AltoMax (0 = sin tope). MaxBytes es el peso del PNG (0 = sin tope).
type Limites struct {
	Ancho    int
	AltoMax  int
	Tamanos  []Tamano
	MaxBytes int
}

// Mapa es una imagen de 1 bit: filas de (Ancho+7)/8 bytes, bit más alto
// primero, 1 = negro. Los bits de relleno de cada fila valen 0 (blanco).
type Mapa struct {
	Ancho, Alto int
	Datos       []byte
}

// BytesPorFila es el largo de cada fila en Datos.
func (m *Mapa) BytesPorFila() int { return (m.Ancho + 7) / 8 }

// Negro dice si el punto (x, y) es negro.
func (m *Mapa) Negro(x, y int) bool {
	return m.Datos[y*m.BytesPorFila()+x/8]&(0x80>>(x%8)) != 0
}

// Decodificar valida los límites con DecodeConfig y recién después decodifica.
func Decodificar(datos []byte, l Limites) (*Mapa, error) {
	if l.MaxBytes > 0 && len(datos) > l.MaxBytes {
		return nil, ErrMuyPesado
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(datos))
	if err != nil {
		return nil, ErrNoEsPNG
	}
	if len(l.Tamanos) > 0 {
		ok := false
		for _, t := range l.Tamanos {
			if t.Ancho == cfg.Width && t.Alto == cfg.Height {
				ok = true
			}
		}
		if !ok {
			return nil, ErrTamanoIncorrecto
		}
	} else {
		if l.Ancho > 0 && cfg.Width != l.Ancho {
			return nil, ErrAnchoIncorrecto
		}
		if cfg.Width < 1 || cfg.Height < 1 {
			return nil, ErrNoEsPNG
		}
		if l.AltoMax > 0 && cfg.Height > l.AltoMax {
			return nil, ErrMuyLargo
		}
	}
	img, err := png.Decode(bytes.NewReader(datos))
	if err != nil {
		return nil, ErrNoEsPNG
	}
	return aMapa(img), nil
}

// aMapa compone el alfa sobre blanco y pasa a negro lo que queda por debajo
// de la mitad de luminancia.
func aMapa(img image.Image) *Mapa {
	b := img.Bounds()
	m := &Mapa{Ancho: b.Dx(), Alto: b.Dy()}
	bpf := m.BytesPorFila()
	m.Datos = make([]byte, bpf*m.Alto)
	for y := 0; y < m.Alto; y++ {
		fila := m.Datos[y*bpf : (y+1)*bpf]
		for x := 0; x < m.Ancho; x++ {
			// RGBA() es premultiplicado de 16 bits: sobre blanco, c + (a' - a).
			r, g, bl, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			fondo := 0xffff - a
			r, g, bl = r+fondo, g+fondo, bl+fondo
			luz := (299*r + 587*g + 114*bl) / 1000
			if luz < 0x8000 {
				fila[x/8] |= 0x80 >> (x % 8)
			}
		}
	}
	return m
}
