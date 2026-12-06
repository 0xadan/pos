// RNF-05 RF-04 11.1: el ticket sale con acentos y ñ en la página de códigos
// PC858 (ESC t 19) con una tabla propia; lo que no está sale "?". Los
// caracteres de control nunca llegan a la impresora (una descripción no puede
// inyectar comandos ESC/POS, por ejemplo el pulso del cajón). T-PC1-17.
package dominio_test

import (
	"bytes"
	"testing"

	"pos/backend/internal/hardware/dominio"
)

// RNF-05 11.1
func TestPC858_Tabla(t *testing.T) {
	casos := []struct {
		nombre string
		texto  string
		quiero []byte
	}{
		{"vacío", "", []byte{}},
		{"ASCII imprimible tal cual", "Ticket $1.000,00 x3 #A-z~", []byte("Ticket $1.000,00 x3 #A-z~")},
		{"minúsculas acentuadas", "áéíóú", []byte{0xA0, 0x82, 0xA1, 0xA2, 0xA3}},
		{"mayúsculas acentuadas", "ÁÉÍÓÚ", []byte{0xB5, 0x90, 0xD6, 0xE0, 0xE9}},
		{"diéresis", "üÜ", []byte{0x81, 0x9A}},
		{"eñe", "ñÑ", []byte{0xA4, 0xA5}},
		{"signos de apertura y ordinales", "¿¡ºª", []byte{0xA8, 0xAD, 0xA7, 0xA6}},
		{"prueba de impresora", "áéíóúüñÑ¿¡º$", []byte{0xA0, 0x82, 0xA1, 0xA2, 0xA3, 0x81, 0xA4, 0xA5, 0xA8, 0xAD, 0xA7, '$'}},
		{"euro en 0xD5 (PC858, no CP850)", "€", []byte{0xD5}},
		{"grado, medio y por", "°½×", []byte{0xF8, 0xAB, 0x9E}},
		{"palabra", "Peñaflor", []byte{'P', 'e', 0xA4, 'a', 'f', 'l', 'o', 'r'}},
		{"menos tipográfico U+2212 no está", "−$30", []byte("?$30")},
		{"guion largo U+2013 no está", "a–b", []byte("a?b")},
		{"i sin punto (0xD5 en CP850) no está", "ı", []byte("?")},
		{"emoji: un ? por carácter", "ok😀", []byte("ok?")},
		{"acento combinado: un ? por marca", "á", []byte("a?")},
		{"UTF-8 inválido", "a\xffb", []byte("a?b")},
		{"salto de línea no pasa", "a\nb", []byte("a?b")},
		{"retorno de carro no pasa", "a\rb", []byte("a?b")},
		{"tabulación no pasa", "a\tb", []byte("a?b")},
		{"ESC no pasa (no inyecta el pulso)", "\x1bp\x00\x19\xfa", []byte("?p???")},
		{"GS no pasa (no inyecta el corte)", "\x1dV\x42\x00", []byte("?VB?")},
		{"NUL y DEL no pasan", "\x00\x7f", []byte("??")},
		{"controles C1 no pasan", "\u0085\u009b", []byte("??")},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.CodificarPC858(c.texto)
			if !bytes.Equal(got, c.quiero) {
				t.Errorf("CodificarPC858(%q) = % x; quiero % x", c.texto, got, c.quiero)
			}
		})
	}
}

// RNF-05: la tabla propia coincide con PC858 en los 128 valores altos.
func TestPC858_TablaCompleta(t *testing.T) {
	for i, r := range pc858Alto {
		got := dominio.CodificarPC858(string(r))
		if want := []byte{byte(0x80 + i)}; !bytes.Equal(got, want) {
			t.Errorf("CodificarPC858(%q U+%04X) = % x; quiero % x", r, r, got, want)
		}
	}
	for b := 0x20; b < 0x7F; b++ {
		if got := dominio.CodificarPC858(string(rune(b))); !bytes.Equal(got, []byte{byte(b)}) {
			t.Errorf("CodificarPC858(%q) = % x; quiero %02x", rune(b), got, b)
		}
	}
}

// RNF-05: un carácter = un byte, así el ancho en columnas que calcula el
// ticket (en runas) es el ancho impreso.
func TestPC858_UnBytePorCaracter(t *testing.T) {
	textos := []string{"Almacén La Esquina", "Té verde – 20 saquitos", "ok😀\x1b", "Ñandú ½ kg €"}
	for _, s := range textos {
		got := dominio.CodificarPC858(s)
		if n := len([]rune(s)); len(got) != n {
			t.Errorf("CodificarPC858(%q): %d bytes; quiero %d (uno por carácter)", s, len(got), n)
		}
	}
}
