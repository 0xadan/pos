// Package pdf es un escritor PDF 1.4 mínimo y determinista: páginas A4 con texto en
// Helvetica y Helvetica-Bold (fuentes base-14, sin incrustar), codificación WinAnsi propia
// y anchos de las AFM estándar para medir y centrar (RF-16, ADR 0061). Sin dependencias.
package pdf

import (
	"strings"
	"unicode/utf8"
)

// zona 0x80-0x9F de WinAnsi que se admite.
var winAnsiAlto = map[rune]byte{
	'…': 0x85, '‘': 0x91, '’': 0x92, '“': 0x93, '”': 0x94, '•': 0x95, '–': 0x96, '—': 0x97,
}

// Codificar pasa UTF-8 a WinAnsi; lo que no existe (o no es imprimible) sale '?'.
func Codificar(s string) []byte {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		i += n
		out = append(out, codigo(r, n))
	}
	return out
}

func codigo(r rune, n int) byte {
	switch {
	case r == utf8.RuneError && n <= 1:
		return '?'
	case r >= 0x20 && r < 0x7F:
		return byte(r)
	case r >= 0xA1 && r <= 0xFF:
		return byte(r)
	}
	if b, ok := winAnsiAlto[r]; ok {
		return b
	}
	return '?'
}

// Decodificar es la inversa de Codificar (para las pruebas).
func Decodificar(b []byte) string {
	var sb strings.Builder
	for _, c := range b {
		if c >= 0x80 && c <= 0x9F {
			r := '?'
			for k, v := range winAnsiAlto {
				if v == c {
					r = k
				}
			}
			sb.WriteRune(r)
			continue
		}
		sb.WriteRune(rune(c))
	}
	return sb.String()
}
