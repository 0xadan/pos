package pdf

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"

	"pos/backend/internal/shared/raster"
)

// imagenPDF es un XObject de imagen ya comprimido.
type imagenPDF struct {
	ancho, alto int
	datos       []byte
}

// Imagen dibuja un mapa de 1 bit dentro de la caja (x, y, ancho, alto) en
// puntos, con el origen abajo a la izquierda. Es un XObject DeviceGray de
// 1 bit con FlateDecode (compress/zlib); en PDF el bit 1 es blanco, así que
// se invierte el mapa (bit 1 = negro). Con girar la imagen se rota 90° en
// sentido antihorario para llenar la caja (el ancho de la imagen queda en
// vertical). Guarda solo los bytes comprimidos, no el mapa. RF-16.
func (p *Pagina) Imagen(x, y, ancho, alto int, m *raster.Mapa, girar bool) error {
	if m == nil || m.Ancho < 1 || m.Alto < 1 || len(m.Datos) != m.BytesPorFila()*m.Alto {
		return errors.New("imagen vacía o inconsistente")
	}
	if ancho < 1 || alto < 1 {
		return errors.New("caja de imagen inválida")
	}
	var z bytes.Buffer
	w, err := zlib.NewWriterLevel(&z, zlib.BestCompression)
	if err != nil {
		return err
	}
	bpf := m.BytesPorFila()
	fila := make([]byte, bpf)
	for f := 0; f < m.Alto; f++ {
		for i, v := range m.Datos[f*bpf : (f+1)*bpf] {
			fila[i] = ^v
		}
		if _, err := w.Write(fila); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	p.imagenes = append(p.imagenes, imagenPDF{ancho: m.Ancho, alto: m.Alto, datos: z.Bytes()})
	k := len(p.imagenes)
	if girar {
		// (u, v) → (x+ancho − ancho·v, y + alto·u): giro de 90° antihorario.
		fmt.Fprintf(&p.contenido, "q 0 %d %d 0 %d %d cm /Im%d Do Q\n", alto, -ancho, x+ancho, y, k)
	} else {
		fmt.Fprintf(&p.contenido, "q %d 0 0 %d %d %d cm /Im%d Do Q\n", ancho, alto, x, y, k)
	}
	return nil
}

// Tamaños de los carteles a 300 dpi para una hoja A4.
var (
	a4Vertical = raster.Tamano{Ancho: 2480, Alto: 3508}
	a4Apaisada = raster.Tamano{Ancho: 3508, Alto: 2480}
	mediaHoja  = raster.Tamano{Ancho: 2480, Alto: 1754}
	cuartoHoja = raster.Tamano{Ancho: 1240, Alto: 1754}
)

// TamanosCartel devuelve los tamaños exactos (en puntos a 300 dpi) que
// admite cada cartel según los que van por hoja: 1 → vertical o apaisada
// (esta se gira), 2 → 2480×1754, 4 → 1240×1754. Otro valor devuelve nil.
func TamanosCartel(porHoja int) []raster.Tamano {
	switch porHoja {
	case 1:
		return []raster.Tamano{a4Vertical, a4Apaisada}
	case 2:
		return []raster.Tamano{mediaHoja}
	case 4:
		return []raster.Tamano{cuartoHoja}
	}
	return nil
}

// HojasCarteles arma el PDF: hojas A4 verticales con 1, 2 (una arriba de la
// otra) o 4 (2 × 2) carteles por hoja, en el orden dado. Cada mapa tiene que
// medir uno de TamanosCartel(porHoja). Con 1 por hoja, el apaisado se gira.
// RF-16, ADR 0068.
func HojasCarteles(mapas []*raster.Mapa, porHoja int) ([]byte, error) {
	validos := TamanosCartel(porHoja)
	if validos == nil {
		return nil, errors.New("elegí 1, 2 o 4 carteles por hoja")
	}
	if len(mapas) == 0 {
		return nil, errors.New("no hay carteles")
	}
	for i, m := range mapas {
		if m == nil {
			return nil, fmt.Errorf("el cartel %d está vacío", i+1)
		}
		ok := false
		for _, t := range validos {
			ok = ok || (m.Ancho == t.Ancho && m.Alto == t.Alto)
		}
		if !ok {
			return nil, fmt.Errorf("el cartel %d no mide lo que pide la hoja (%d × %d)", i+1, validos[0].Ancho, validos[0].Alto)
		}
	}
	d := Nuevo()
	var pag *Pagina
	for i, m := range mapas {
		if i%porHoja == 0 {
			pag = d.Pagina()
		}
		var err error
		switch porHoja {
		case 1:
			err = pag.Imagen(0, 0, AnchoA4, AltoA4, m, m.Ancho > m.Alto)
		case 2:
			// Mitad de arriba primero.
			err = pag.Imagen(0, AltoA4/2*(1-i%2), AnchoA4, AltoA4/2, m, false)
		case 4:
			c := i % 4
			x, w := 0, AnchoA4/2
			if c%2 == 1 {
				x, w = AnchoA4/2, AnchoA4-AnchoA4/2
			}
			err = pag.Imagen(x, AltoA4/2*(1-c/2), w, AltoA4/2, m, false)
		}
		if err != nil {
			return nil, err
		}
	}
	return d.Bytes(), nil
}
