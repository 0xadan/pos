// RF-16 T-PC5-03 (tanda 1): autoprueba del validador estructural. Si Validar no detecta estas roturas,
// los goldens del cartel no prueban nada.
//
// API de pdfprueba (la usan solo las pruebas):
//
//	func Validar(b []byte) error
//	type Texto struct { Fuente pdf.Fuente; Puntos, X, Y int; Cadena []byte }  // Cadena: bytes WinAnsi sin escapes
//	func Textos(b []byte) ([]Texto, error)                                   // en orden de aparición, todas las páginas
package pdfprueba_test

import (
	"bytes"
	"regexp"
	"testing"

	"pos/backend/internal/shared/pdf"
	"pos/backend/internal/shared/pdf/pdfprueba"
)

func base(t *testing.T) []byte {
	t.Helper()
	d := pdf.Nuevo()
	d.Pagina().Texto(40, 780, pdf.Negrita, 54, "Cartel")
	b := d.Bytes()
	if err := pdfprueba.Validar(b); err != nil {
		t.Fatalf("el PDF base tiene que ser válido: %v", err)
	}
	return b
}

// cambiar suma 1 al último dígito del primer grupo que coincide con el patrón (mismo ancho: no corre offsets).
func cambiar(t *testing.T, b []byte, re string) []byte {
	t.Helper()
	r := regexp.MustCompile(re)
	loc := r.FindSubmatchIndex(b)
	if loc == nil {
		t.Fatalf("no encontré %q", re)
	}
	out := bytes.Clone(b)
	i := loc[3] - 1 // último dígito del grupo 1
	if out[i] == '9' {
		out[i] = '0'
	} else {
		out[i]++
	}
	return out
}

func TestValidar_DetectaRoturas(t *testing.T) {
	b := base(t)
	casos := []struct {
		nombre string
		pdf    []byte
	}{
		{"offset de xref corrido", cambiar(t, b, `(?m)^(\d{10}) 00000 n`)},
		{"startxref corrido", cambiar(t, b, `startxref\s+(\d+)`)},
		{"/Length mal", cambiar(t, b, `/Length (\d+)`)},
		{"sin %%EOF", bytes.TrimSuffix(bytes.TrimRight(b, "\r\n "), []byte("%%EOF"))},
		{"sin encabezado", bytes.TrimPrefix(b, []byte("%PDF-1.4"))},
		{"vacío", nil},
		{"truncado", b[:len(b)/2]},
		{"MediaBox que no es A4", bytes.Replace(b, []byte("/MediaBox [0 0 595 842]"), []byte("/MediaBox [0 0 595 841]"), 1)},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if err := pdfprueba.Validar(c.pdf); err == nil {
				t.Error("Validar no detectó la rotura")
			}
		})
	}
}
