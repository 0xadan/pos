// T-PC3-06 (RF-55, RN-13, 11.1 "QR de ARCA"): Linea.QR manda el QR nativo de
// la TM-T20II con GS ( k: modelo 2, módulo 5, corrección M, guardar y
// imprimir; centrada si la línea lo pide; sin texto ni LF (la impresora
// avanza sola, como Barras). Un dato vacío es una línea de texto normal; un
// dato con bytes no ASCII, de control, o más largo que el máximo (700 bytes)
// no emite nada.
//
// Contrato que asumen estas pruebas (package dominio):
//
//	type Linea struct { ...; QR string }
//	const MaxQR = 700
package dominio_test

import (
	"bytes"
	"strings"
	"testing"

	"pos/backend/internal/hardware/dominio"
)

var (
	cmdQRModelo  = []byte{0x1D, 0x28, 0x6B, 0x04, 0x00, 0x31, 0x41, 0x32, 0x00} // modelo 2
	cmdQRModulo  = []byte{0x1D, 0x28, 0x6B, 0x03, 0x00, 0x31, 0x43, 0x05}       // módulo 5
	cmdQRNivel   = []byte{0x1D, 0x28, 0x6B, 0x03, 0x00, 0x31, 0x45, 0x31}       // corrección M
	cmdQRImprimi = []byte{0x1D, 0x28, 0x6B, 0x03, 0x00, 0x31, 0x51, 0x30}       // imprimir lo guardado
)

func cmdQRGuardar(data string) []byte {
	n := len(data) + 3
	return concatenar([]byte{0x1D, 0x28, 0x6B, byte(n & 0xFF), byte(n >> 8), 0x31, 0x50, 0x30}, []byte(data))
}

func qrCompleto(data string) []byte {
	return concatenar(cmdQRModelo, cmdQRModulo, cmdQRNivel, cmdQRGuardar(data), cmdQRImprimi)
}

// RF-55 11.1: bytes exactos de GS ( k.
func TestCodificarQR(t *testing.T) {
	const url = "https://www.arca.gob.ar/fe/qr/?p=eyJ2ZXIiOjF9"
	largo := "https://www.arca.gob.ar/fe/qr/?p=" + strings.Repeat("A", 267) // 300 bytes: pL pH cruzan 255

	casos := []struct {
		nombre string
		lineas []dominio.Linea
		want   []byte
	}{
		{
			nombre: "QR centrado",
			lineas: []dominio.Linea{{QR: url, Alineacion: dominio.AlinearCentro}},
			want:   concatenar(cmdInit, cmdPC858, []byte{0x1B, 0x61, 1}, qrCompleto(url), cmdCorte),
		},
		{
			nombre: "QR a la izquierda no manda ESC a",
			lineas: []dominio.Linea{{QR: url}},
			want:   concatenar(cmdInit, cmdPC858, qrCompleto(url), cmdCorte),
		},
		{
			nombre: "largo de 300 bytes: pL=0x2F pH=0x01 (303)",
			lineas: []dominio.Linea{{QR: largo, Alineacion: dominio.AlinearCentro}},
			want:   concatenar(cmdInit, cmdPC858, []byte{0x1B, 0x61, 1}, qrCompleto(largo), cmdCorte),
		},
		{
			nombre: "texto antes y después: el QR no lleva LF propio",
			lineas: []dominio.Linea{{Texto: "CAE: 1"}, {QR: url, Alineacion: dominio.AlinearCentro}, {Texto: "fin", Alineacion: dominio.AlinearCentro}},
			want: concatenar(cmdInit, cmdPC858, []byte("CAE: 1\n"), []byte{0x1B, 0x61, 1},
				qrCompleto(url), []byte("fin\n"), cmdCorte),
		},
		{
			nombre: "QR vacío con texto: es una línea de texto",
			lineas: []dominio.Linea{{Texto: "hola", QR: ""}},
			want:   concatenar(cmdInit, cmdPC858, []byte("hola\n"), cmdCorte),
		},
		{
			nombre: "dato con tilde: no emite nada",
			lineas: []dominio.Linea{{QR: "https://x.ar/ñ"}, {Texto: "a"}},
			want:   concatenar(cmdInit, cmdPC858, []byte("a\n"), cmdCorte),
		},
		{
			nombre: "dato con byte de control: no emite nada (no inyecta comandos)",
			lineas: []dominio.Linea{{QR: "https://x.ar/\x1b@"}},
			want:   concatenar(cmdInit, cmdPC858, cmdCorte),
		},
		{
			nombre: "dato más largo que MaxQR: no emite nada",
			lineas: []dominio.Linea{{QR: strings.Repeat("A", dominio.MaxQR+1)}},
			want:   concatenar(cmdInit, cmdPC858, cmdCorte),
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.CodificarLineas(c.lineas)
			if !bytes.Equal(got, c.want) {
				t.Errorf("CodificarLineas:\n%s\nquiero:\n%s", volcar(got), volcar(c.want))
			}
		})
	}
}
