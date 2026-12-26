package dominio

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"regexp"
	"strings"

	"pos/backend/internal/shared/imagen"
)

// Códigos y mensajes de la foto del producto (RF-56).
const (
	CodigoFotoInvalida    = "foto_invalida"
	CodigoFotoDimensiones = "foto_dimensiones"
	CodigoFotoMuyGrande   = "foto_muy_grande"

	MensajeFotoInvalida    = "La imagen no se pudo leer. Usá una foto JPG o PNG."
	MensajeFotoDimensiones = "La foto es muy grande: hasta 4096 píxeles por lado."
	MensajeFotoMuyGrande   = "La foto pesa más de 5 MB. Elegí una más liviana."

	// MaxBytesFoto es el tope de la foto de entrada (5 MiB).
	MaxBytesFoto = 5 << 20
	// MaxLadoFoto es el lado máximo en píxeles.
	MaxLadoFoto = 4096
)

// Foto es una foto ya validada y recodificada, sin metadatos (RF-56).
type Foto struct {
	Bytes       []byte
	Formato     string // "jpeg" | "png"
	Ancho, Alto int
}

func errFoto(codigo, mensaje string) error { return &Error{Codigo: codigo, Mensaje: mensaje} }

// ValidarFoto valida el tamaño, la firma y las dimensiones (DecodeConfig antes
// de Decode), aplica la orientación EXIF y recodifica sin metadatos (RF-56).
func ValidarFoto(b []byte) (Foto, error) {
	if len(b) > MaxBytesFoto {
		return Foto{}, errFoto(CodigoFotoMuyGrande, MensajeFotoMuyGrande)
	}
	esJPEG := bytes.HasPrefix(b, []byte{0xFF, 0xD8, 0xFF})
	esPNG := bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n"))
	if !esJPEG && !esPNG {
		return Foto{}, errFoto(CodigoFotoInvalida, MensajeFotoInvalida)
	}
	if esPNG && len(b) >= 24 && string(b[12:16]) == "IHDR" {
		// La cabecera declarada se mira antes: no hace falta que el resto sea legible.
		an, al := binary.BigEndian.Uint32(b[16:]), binary.BigEndian.Uint32(b[20:])
		if an < 1 || al < 1 || an > MaxLadoFoto || al > MaxLadoFoto {
			return Foto{}, errFoto(CodigoFotoDimensiones, MensajeFotoDimensiones)
		}
	}
	cfg, formato, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || (formato != "jpeg" && formato != "png") {
		return Foto{}, errFoto(CodigoFotoInvalida, MensajeFotoInvalida)
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > MaxLadoFoto || cfg.Height > MaxLadoFoto {
		return Foto{}, errFoto(CodigoFotoDimensiones, MensajeFotoDimensiones)
	}
	liberar, err := imagen.Adquirir(context.Background())
	if err != nil {
		return Foto{}, errFoto(CodigoFotoInvalida, MensajeFotoInvalida)
	}
	defer liberar()
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return Foto{}, errFoto(CodigoFotoInvalida, MensajeFotoInvalida)
	}
	var out bytes.Buffer
	if formato == "jpeg" {
		im = orientar(im, orientacionEXIF(b))
		if err := jpeg.Encode(&out, im, &jpeg.Options{Quality: 90}); err != nil {
			return Foto{}, errFoto(CodigoFotoInvalida, MensajeFotoInvalida)
		}
	} else if err := png.Encode(&out, im); err != nil {
		return Foto{}, errFoto(CodigoFotoInvalida, MensajeFotoInvalida)
	}
	r := im.Bounds()
	return Foto{Bytes: out.Bytes(), Formato: formato, Ancho: r.Dx(), Alto: r.Dy()}, nil
}

// NombreFoto es el nombre de archivo: p<id>-<sha256(b)[:16]>.<jpg|png>.
func NombreFoto(id int64, b []byte, formato string) string {
	suma := sha256.Sum256(b)
	ext := "jpg"
	if formato == "png" {
		ext = "png"
	}
	return fmt.Sprintf("p%d-%s.%s", id, hex.EncodeToString(suma[:])[:16], ext)
}

// orientacionEXIF lee la orientación (1 a 8) del APP1 Exif de un JPEG con un
// parser mínimo. Cualquier cosa ilegible da 1.
func orientacionEXIF(b []byte) int {
	i := 2
	for i+4 <= len(b) && b[i] == 0xFF {
		marcador := b[i+1]
		if marcador == 0xDA || marcador == 0xD9 {
			break
		}
		largo := int(binary.BigEndian.Uint16(b[i+2:]))
		fin := i + 2 + largo
		if largo < 2 || fin > len(b) {
			break
		}
		seg := b[i+4 : fin]
		if marcador == 0xE1 && bytes.HasPrefix(seg, []byte("Exif\x00\x00")) {
			return orientacionTIFF(seg[6:])
		}
		i = fin
	}
	return 1
}

func orientacionTIFF(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var o binary.ByteOrder
	switch string(t[:2]) {
	case "MM":
		o = binary.BigEndian
	case "II":
		o = binary.LittleEndian
	default:
		return 1
	}
	if o.Uint16(t[2:]) != 42 {
		return 1
	}
	ifd := int(o.Uint32(t[4:]))
	if ifd < 8 || ifd > len(t)-2 {
		return 1
	}
	n := int(o.Uint16(t[ifd:]))
	for k := 0; k < n; k++ {
		e := ifd + 2 + k*12
		if e+12 > len(t) {
			return 1
		}
		if o.Uint16(t[e:]) == 0x0112 {
			if o.Uint16(t[e+2:]) != 3 || o.Uint32(t[e+4:]) != 1 {
				return 1
			}
			v := int(o.Uint16(t[e+8:]))
			if v < 1 || v > 8 {
				return 1
			}
			return v
		}
	}
	return 1
}

// orientar devuelve la imagen con la orientación EXIF aplicada.
func orientar(im image.Image, o int) image.Image {
	if o <= 1 || o > 8 {
		return im
	}
	r := im.Bounds()
	w, h := r.Dx(), r.Dy()
	ow, oh := w, h
	if o >= 5 {
		ow, oh = h, w
	}
	dst := image.NewNRGBA(image.Rect(0, 0, ow, oh))
	for y := 0; y < oh; y++ {
		for x := 0; x < ow; x++ {
			var sx, sy int
			switch o {
			case 2:
				sx, sy = w-1-x, y
			case 3:
				sx, sy = w-1-x, h-1-y
			case 4:
				sx, sy = x, h-1-y
			case 5:
				sx, sy = y, x
			case 6:
				sx, sy = y, h-1-x
			case 7:
				sx, sy = w-1-y, h-1-x
			case 8:
				sx, sy = w-1-y, x
			}
			dst.Set(x, y, im.At(r.Min.X+sx, r.Min.Y+sy))
		}
	}
	return dst
}

// HashFoto devuelve el hash (16 hex) de un nombre de foto p<id>-<hash>.<ext>.
func HashFoto(nombre string) string {
	i := strings.IndexByte(nombre, '-')
	j := strings.LastIndexByte(nombre, '.')
	if i < 0 || j < i {
		return ""
	}
	return nombre[i+1 : j]
}

var reHashFoto = regexp.MustCompile(`^[0-9a-f]{16}$`)

// NombresDeFoto son los nombres de archivo que puede tener la foto de un
// producto con ese hash (el ?v= de URLFoto); nil si el hash no es válido.
func NombresDeFoto(id int64, hash string) []string {
	if !reHashFoto.MatchString(hash) {
		return nil
	}
	return []string{fmt.Sprintf("p%d-%s.jpg", id, hash), fmt.Sprintf("p%d-%s.png", id, hash)}
}

// FormatoDeNombreFoto es "jpeg" o "png" según la extensión del nombre.
func FormatoDeNombreFoto(nombre string) string {
	if strings.HasSuffix(nombre, ".png") {
		return "png"
	}
	return "jpeg"
}

// URLFoto es la dirección de la foto de un producto (con el hash para
// refrescar la caché); nil si no tiene foto.
func URLFoto(productoID int64, fotoPath *string) *string {
	if fotoPath == nil {
		return nil
	}
	u := fmt.Sprintf("/api/productos/%d/foto?v=%s", productoID, HashFoto(*fotoPath))
	return &u
}
