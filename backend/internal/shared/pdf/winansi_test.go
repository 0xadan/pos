// RF-16 T-PC5-03 (tanda 1): tabla UTF-8 -> WinAnsi del escritor PDF (acentos del cartel).
package pdf_test

import (
	"bytes"
	"testing"

	"pos/backend/internal/shared/pdf"
)

func TestWinAnsi_Codificar(t *testing.T) {
	casos := []struct {
		nombre, in string
		quiero     []byte
	}{
		{"ascii", "Yogur $3.500,50", []byte("Yogur $3.500,50")},
		{"minusculas con tilde", "áéíóú", []byte{0xE1, 0xE9, 0xED, 0xF3, 0xFA}},
		{"eñes y diéresis", "ñÑü", []byte{0xF1, 0xD1, 0xFC}},
		{"signos", "¡¿ºª°«»", []byte{0xA1, 0xBF, 0xBA, 0xAA, 0xB0, 0xAB, 0xBB}},
		{"zona 0x80-0x9F permitida", "…–—‘’“”•", []byte{0x85, 0x96, 0x97, 0x91, 0x92, 0x93, 0x94, 0x95}},
		{"euro no entra", "€", []byte("?")},
		{"borde alto latin-1", "ÿ", []byte{0xFF}},
		{"primer rune fuera de latin-1", "\u0100", []byte("?")},
		{"borde bajo latin-1 alto", "\u00a1", []byte{0xA1}},
		{"nbsp sale ?", "\u00a0", []byte("?")},
		{"tilde ascii y DEL", "~\x7f", []byte{0x7E, '?'}},
		{"emoji", "a😀b", []byte("a?b")},
		{"salto de línea", "a\nb", []byte("a?b")},
		{"utf8 inválido", "a\xffb", []byte("a?b")},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := pdf.Codificar(c.in); !bytes.Equal(got, c.quiero) {
				t.Errorf("Codificar(%q) = % x; quiero % x", c.in, got, c.quiero)
			}
		})
	}
}

// Decodificar es la inversa para las pruebas (pdfprueba devuelve bytes WinAnsi).
func TestWinAnsi_DecodificarVuelta(t *testing.T) {
	const s = "Día 5: ¿Ñandú? … ok"
	if got := pdf.Decodificar(pdf.Codificar(s)); got != s {
		t.Errorf("Decodificar(Codificar(%q)) = %q", s, got)
	}
}
