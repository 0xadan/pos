// RF-16 T-PC5-03 (tanda 1) "PDF A4": el escritor PDF 1.4 mínimo, validado con pdfprueba.
//
// API que dev-backend tiene que crear en shared/pdf (definida por qa-pruebas donde el plan no fija el detalle):
//
//	type Fuente int; const (Normal Fuente = iota; Negrita)           // Helvetica, Helvetica-Bold
//	func Nuevo() *Documento
//	func (d *Documento) Pagina() *Pagina                              // agrega una página A4 y la devuelve
//	func (p *Pagina) Texto(x, y int, f Fuente, puntos int, texto string) // x, y en puntos desde abajo a la izquierda; texto UTF-8
//	func (d *Documento) Bytes() []byte
//	func Ancho(f Fuente, puntos int, texto string) int                // milésimas de punto
//	func Codificar(s string) []byte                                   // UTF-8 -> WinAnsi ('?' lo que no existe)
//	func Decodificar(b []byte) string                                 // inversa, para pruebas
//	func Cadena(s string) string                                      // literal PDF "(…)" con \( \) \\ escapados y bytes WinAnsi
//
// El contenido de cada texto se escribe como una operación por línea:
//
//	BT /F<n> <puntos> Tf <x>.00 <y>.00 Td (<cadena>) Tj ET
//
// (pdfprueba.Textos la parsea). Sin fechas ni /ID: la salida es determinista.
package pdf_test

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"pos/backend/internal/shared/pdf"
	"pos/backend/internal/shared/pdf/pdfprueba"
)

func muestra() *pdf.Documento {
	d := pdf.Nuevo()
	p := d.Pagina()
	p.Texto(40, 780, pdf.Negrita, 54, "2 Yogures a $3.500")
	p.Texto(40, 700, pdf.Normal, 22, "Válida el 20/12/2026 (ñandú) \\ fin")
	return d
}

func TestCadena_Escapa(t *testing.T) {
	casos := []struct{ in, quiero string }{
		{"hola", "(hola)"},
		{"a(b)c", `(a\(b\)c)`},
		{`a\b`, `(a\\b)`},
		{`) Tj 0 0 Td (inyección`, "(\\) Tj 0 0 Td \\(inyecci\xf3n)"},
		{"ñ", "(\xf1)"},
	}
	for _, c := range casos {
		if got := pdf.Cadena(c.in); got != c.quiero {
			t.Errorf("Cadena(%q) = %q; quiero %q", c.in, got, c.quiero)
		}
	}
}

func TestDocumento_Estructura(t *testing.T) {
	b := muestra().Bytes()
	if err := pdfprueba.Validar(b); err != nil {
		t.Fatalf("Validar: %v", err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF-1.4")) {
		t.Errorf("no empieza con %%PDF-1.4: %q", b[:10])
	}
	if !bytes.HasSuffix(bytes.TrimRight(b, "\r\n "), []byte("%%EOF")) {
		t.Errorf("no termina con %%%%EOF")
	}
	for _, re := range []string{`/MediaBox \[0 0 595 842\]`, `/BaseFont /Helvetica-Bold`, `/BaseFont /Helvetica[^-\w]`, `/Encoding /WinAnsiEncoding`} {
		if !regexp.MustCompile(re).Match(b) {
			t.Errorf("falta %s", re)
		}
	}
	ts, err := pdfprueba.Textos(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(ts) != 2 {
		t.Fatalf("Textos = %d; quiero 2", len(ts))
	}
	if ts[0].X != 40 || ts[0].Y != 780 || ts[0].Puntos != 54 || ts[0].Fuente != pdf.Negrita || pdf.Decodificar(ts[0].Cadena) != "2 Yogures a $3.500" {
		t.Errorf("texto 0 = %+v", ts[0])
	}
	if ts[1].Fuente != pdf.Normal || pdf.Decodificar(ts[1].Cadena) != "Válida el 20/12/2026 (ñandú) \\ fin" {
		t.Errorf("texto 1 = %+v (%q)", ts[1], pdf.Decodificar(ts[1].Cadena))
	}
}

func TestDocumento_VariasPaginas(t *testing.T) {
	d := pdf.Nuevo()
	d.Pagina().Texto(40, 780, pdf.Normal, 12, "uno")
	d.Pagina().Texto(40, 780, pdf.Normal, 12, "dos")
	b := d.Bytes()
	if err := pdfprueba.Validar(b); err != nil {
		t.Fatalf("Validar: %v", err)
	}
	if !strings.Contains(string(b), "/Count 2") {
		t.Errorf("falta /Count 2")
	}
}

func TestDocumento_Determinista(t *testing.T) {
	if !bytes.Equal(muestra().Bytes(), muestra().Bytes()) {
		t.Fatal("dos documentos iguales dieron bytes distintos")
	}
}
