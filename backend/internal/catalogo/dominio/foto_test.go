// RF-56 (fotos de productos): validación y recodificación de la foto de
// entrada (plan T-PC5-04, C4, C5, C9).
//
// Firmas esperadas (paquete dominio):
//
//	type Foto struct { Bytes []byte; Formato string /* "jpeg"|"png" */; Ancho, Alto int }
//	func ValidarFoto(b []byte) (Foto, error)          // error: *Error foto_invalida|foto_dimensiones|foto_muy_grande
//	func NombreFoto(id int64, b []byte, formato string) string // p<id>-<sha256(b)[:16] hex>.<jpg|png>
//	const CodigoFotoInvalida, CodigoFotoDimensiones, CodigoFotoMuyGrande
package dominio_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"regexp"
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

func imagenPlana(w, h int, c color.Color) *image.NRGBA {
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			im.Set(x, y, c)
		}
	}
	return im
}

func pngDe(t *testing.T, im image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, im); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func jpegDe(t *testing.T, im image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, im, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func codigoDe(t *testing.T, err error) string {
	t.Helper()
	var e *dominio.Error
	if !errors.As(err, &e) {
		t.Fatalf("quería *dominio.Error, vino %T (%v)", err, err)
	}
	return e.Codigo
}

// RF-56
func TestValidarFoto(t *testing.T) {
	rojo := color.NRGBA{200, 30, 30, 255}
	webcam := jpegDe(t, imagenPlana(640, 480, rojo)) // toBlob('image/jpeg') del canvas
	corrupto := append([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10}, bytes.Repeat([]byte{0x13, 0x37}, 200)...)
	muyGrande := append(append([]byte{}, pngDe(t, imagenPlana(2, 2, rojo))...), make([]byte, 5<<20)...)

	casos := []struct {
		nombre         string
		entrada        []byte
		formato        string
		ancho, alto    int
		codigoEsperado string
	}{
		{"PNG válido", pngDe(t, imagenPlana(30, 20, rojo)), "png", 30, 20, ""},
		{"JPEG válido", jpegDe(t, imagenPlana(30, 20, rojo)), "jpeg", 30, 20, ""},
		{"JPEG de canvas 640x480 (webcam)", webcam, "jpeg", 640, 480, ""},
		{"lado justo 4096", pngDe(t, imagenPlana(4096, 1, rojo)), "png", 4096, 1, ""},
		{"vacío", nil, "", 0, 0, "foto_invalida"},
		{"WebP", append([]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), make([]byte, 40)...), "", 0, 0, "foto_invalida"},
		{"GIF", append([]byte("GIF89a\x01\x00\x01\x00"), make([]byte, 20)...), "", 0, 0, "foto_invalida"},
		{"firma JPEG con cuerpo corrupto", corrupto, "", 0, 0, "foto_invalida"},
		{"4097 px de ancho", pngDe(t, imagenPlana(4097, 1, rojo)), "", 0, 0, "foto_dimensiones"},
		{"4097 px de alto", pngDe(t, imagenPlana(1, 4097, rojo)), "", 0, 0, "foto_dimensiones"},
		{"más de 5 MiB", muyGrande, "", 0, 0, "foto_muy_grande"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			f, err := dominio.ValidarFoto(c.entrada)
			if c.codigoEsperado != "" {
				if err == nil {
					t.Fatalf("quería error %s", c.codigoEsperado)
				}
				if got := codigoDe(t, err); got != c.codigoEsperado {
					t.Errorf("código = %s; quiero %s", got, c.codigoEsperado)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidarFoto: %v", err)
			}
			if f.Formato != c.formato || f.Ancho != c.ancho || f.Alto != c.alto {
				t.Errorf("Foto = %s %dx%d; quiero %s %dx%d", f.Formato, f.Ancho, f.Alto, c.formato, c.ancho, c.alto)
			}
			_, fmtReal, err := image.DecodeConfig(bytes.NewReader(f.Bytes))
			if err != nil || fmtReal != c.formato {
				t.Errorf("los Bytes recodificados no son %s válido: %q %v", c.formato, fmtReal, err)
			}
		})
	}
}

// RF-56 H5: el tope de bytes se mira antes que nada (exacto: 5 MiB + 1).
func TestValidarFoto_TopeExacto(t *testing.T) {
	_, err := dominio.ValidarFoto(bytes.Repeat([]byte{0xFF}, 5<<20+1))
	if got := codigoDe(t, err); got != "foto_muy_grande" {
		t.Errorf("código = %s; quiero foto_muy_grande", got)
	}
}

// RF-56 C5: DecodeConfig antes de Decode; un PNG que declara 65535x65535
// y no trae datos se rechaza por dimensiones, sin intentar decodificarlo.
func TestValidarFoto_CabeceraEnormeSinCuerpo(t *testing.T) {
	var b bytes.Buffer
	b.Write([]byte("\x89PNG\r\n\x1a\n"))
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], 65535)
	binary.BigEndian.PutUint32(ihdr[4:], 65535)
	ihdr[8], ihdr[9] = 8, 6
	escribirChunk(&b, "IHDR", ihdr)
	_, err := dominio.ValidarFoto(b.Bytes())
	if got := codigoDe(t, err); got != "foto_dimensiones" {
		t.Errorf("código = %s; quiero foto_dimensiones", got)
	}
}

func escribirChunk(b *bytes.Buffer, tipo string, datos []byte) {
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(datos)))
	b.Write(n[:])
	b.WriteString(tipo)
	b.Write(datos)
	b.Write([]byte{0, 0, 0, 0}) // CRC inválido a propósito: no debería llegar a leerse
}

// conEXIF inserta un APP1 Exif después del SOI. orient 0 = sin tag válido.
func conEXIF(t *testing.T, j []byte, cuerpoTIFF []byte) []byte {
	t.Helper()
	datos := append([]byte("Exif\x00\x00"), cuerpoTIFF...)
	seg := []byte{0xFF, 0xE1, byte((len(datos) + 2) >> 8), byte(len(datos) + 2)}
	seg = append(seg, datos...)
	out := append([]byte{}, j[:2]...)
	out = append(out, seg...)
	return append(out, j[2:]...)
}

// tiffOrientacion arma un TIFF mínimo (big-endian) con la etiqueta 0x0112.
func tiffOrientacion(o uint16) []byte {
	return []byte{'M', 'M', 0, 42, 0, 0, 0, 8, // cabecera, IFD0 en 8
		0, 1, // 1 entrada
		0x01, 0x12, 0, 3, 0, 0, 0, 1, byte(o >> 8), byte(o), 0, 0, // orientación (SHORT)
		0, 0, 0, 0} // sin siguiente IFD
}

// base: 64x32 blanca con un bloque rojo de 16x16 en la esquina superior izquierda.
func imagenMarcada() *image.NRGBA {
	im := imagenPlana(64, 32, color.NRGBA{255, 255, 255, 255})
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			im.Set(x, y, color.NRGBA{255, 0, 0, 255})
		}
	}
	return im
}

func esRojo(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	return r>>8 > 200 && g>>8 < 80 && b>>8 < 80
}

// RF-56 C4 C9
func TestRecodificaSinEXIFYOrientacion(t *testing.T) {
	// esquina donde debe quedar el bloque rojo: 0=TL 1=TR 2=BR 3=BL
	casos := []struct {
		orient   uint16
		esquina  int
		girada   bool // ancho/alto intercambiados
		describe string
	}{
		{1, 0, false, "normal"}, {2, 1, false, "espejo horizontal"}, {3, 2, false, "180"},
		{4, 3, false, "espejo vertical"}, {5, 0, true, "transpuesta"}, {6, 1, true, "90 horario"},
		{7, 2, true, "transversa"}, {8, 3, true, "90 antihorario"},
	}
	base := jpegDe(t, imagenMarcada())
	for _, c := range casos {
		t.Run(c.describe, func(t *testing.T) {
			f, err := dominio.ValidarFoto(conEXIF(t, base, tiffOrientacion(c.orient)))
			if err != nil {
				t.Fatalf("ValidarFoto: %v", err)
			}
			w, h := 64, 32
			if c.girada {
				w, h = 32, 64
			}
			if f.Ancho != w || f.Alto != h || f.Formato != "jpeg" {
				t.Fatalf("Foto = %s %dx%d; quiero jpeg %dx%d", f.Formato, f.Ancho, f.Alto, w, h)
			}
			if bytes.Contains(f.Bytes, []byte("Exif")) || bytes.Contains(f.Bytes, []byte{0xFF, 0xE1}) {
				t.Error("el resultado conserva el APP1 (EXIF)")
			}
			im, _, err := image.Decode(bytes.NewReader(f.Bytes))
			if err != nil {
				t.Fatal(err)
			}
			centros := [4][2]int{{8, 8}, {w - 9, 8}, {w - 9, h - 9}, {8, h - 9}}
			for i, p := range centros {
				if got := esRojo(im.At(p[0], p[1])); got != (i == c.esquina) {
					t.Errorf("esquina %d: rojo=%v; la marca tenía que quedar en la %d", i, got, c.esquina)
				}
			}
		})
	}
}

// RF-56 C9: EXIF ilegible = orientación 1 (no falla, no gira).
func TestEXIFIlegibleEsOrientacion1(t *testing.T) {
	base := jpegDe(t, imagenMarcada())
	malos := map[string][]byte{
		"basura":        bytes.Repeat([]byte{0xAB}, 30),
		"IFD fuera":     {'M', 'M', 0, 42, 0xFF, 0xFF, 0xFF, 0xF0},
		"truncado":      {'I', 'I', 42, 0, 8, 0, 0, 0, 1},
		"valor 9":       tiffOrientacion(9),
		"valor 0":       tiffOrientacion(0),
		"sin etiquetas": {'M', 'M', 0, 42, 0, 0, 0, 8, 0, 0, 0, 0, 0, 0},
	}
	for nombre, tiff := range malos {
		t.Run(nombre, func(t *testing.T) {
			f, err := dominio.ValidarFoto(conEXIF(t, base, tiff))
			if err != nil {
				t.Fatalf("ValidarFoto: %v", err)
			}
			if f.Ancho != 64 || f.Alto != 32 {
				t.Errorf("dimensiones %dx%d; quiero 64x32", f.Ancho, f.Alto)
			}
			if bytes.Contains(f.Bytes, []byte("Exif")) {
				t.Error("conserva EXIF")
			}
		})
	}
}

// RF-56
func TestNombreFoto(t *testing.T) {
	b := []byte("contenido de la foto")
	suma := sha256.Sum256(b)
	h := hex.EncodeToString(suma[:])[:16]

	if got, quiero := dominio.NombreFoto(12, b, "jpeg"), "p12-"+h+".jpg"; got != quiero {
		t.Errorf("jpeg: %q; quiero %q", got, quiero)
	}
	if got, quiero := dominio.NombreFoto(7, b, "png"), "p7-"+h+".png"; got != quiero {
		t.Errorf("png: %q; quiero %q", got, quiero)
	}
	// Compatible con el CHECK de la migración 0038: largo 8–48, p<dígito>…-…, solo [a-z0-9.-].
	re := regexp.MustCompile(`^p[0-9]+-[0-9a-f]{16}\.(jpg|png)$`)
	n := dominio.NombreFoto(9223372036854775807, b, "png")
	if !re.MatchString(n) || len(n) > 48 || len(n) < 8 {
		t.Errorf("nombre fuera del patrón del CHECK: %q", n)
	}
	if dominio.NombreFoto(12, []byte("otra"), "jpeg") == dominio.NombreFoto(12, b, "jpeg") {
		t.Error("contenidos distintos dieron el mismo nombre")
	}
}
