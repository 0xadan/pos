package dominio

import (
	"errors"

	"pos/backend/internal/shared/raster"
)

// Medidas de la imagen del cartel en la Epson de 80 mm (ADR 0068).
const (
	// AnchoImagenPx son los puntos de ancho exactos (72 bytes por fila).
	AnchoImagenPx = 576
	// AltoImagenMax es el alto máximo en puntos.
	AltoImagenMax = 4000
	// FilasPorFranja son las filas de cada comando GS v 0.
	FilasPorFranja = 128
)

// ImpresoImagen arma un cartel como imagen: ESC @, GS v 0 (m = 0) por franjas
// de FilasPorFranja filas con 72 bytes por fila (bit 1 = negro, como el mapa),
// y GS V 66 0 (avance y corte). Una copia, sin pulso del cajón. Las copias
// las manda el servicio, una por Enviar. RF-16, ADR 0068.
func ImpresoImagen(r *raster.Mapa) ([]byte, error) {
	if r == nil {
		return nil, errors.New("imagen vacía")
	}
	if r.Ancho != AnchoImagenPx {
		return nil, errors.New("el cartel para la Epson tiene que medir 576 puntos de ancho")
	}
	if r.Alto < 1 || r.Alto > AltoImagenMax {
		return nil, errors.New("el alto del cartel no es válido")
	}
	bpf := r.BytesPorFila()
	if len(r.Datos) != bpf*r.Alto {
		return nil, errors.New("los datos de la imagen no coinciden con su tamaño")
	}
	out := make([]byte, 0, 2+len(r.Datos)+8*((r.Alto+FilasPorFranja-1)/FilasPorFranja)+4)
	out = append(out, esc, '@')
	for y := 0; y < r.Alto; y += FilasPorFranja {
		n := min(FilasPorFranja, r.Alto-y)
		out = append(out, gs, 'v', '0', 0, byte(bpf), byte(bpf>>8), byte(n), byte(n>>8))
		out = append(out, r.Datos[y*bpf:(y+n)*bpf]...)
	}
	return append(out, gs, 'V', 66, 0), nil
}
