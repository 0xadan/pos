// Package pdfprueba valida la estructura de los PDF que genera shared/pdf. Lo usan solo las pruebas.
package pdfprueba

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strconv"

	"pos/backend/internal/shared/pdf"
)

var (
	reStartxref = regexp.MustCompile(`startxref\n(\d+)\n%%EOF\s*$`)
	reLength    = regexp.MustCompile(`/Length (\d+) >>\nstream\n`)
	reSize      = regexp.MustCompile(`/Size (\d+)`)
	reTexto     = regexp.MustCompile(`^BT /F(\d) (\d+) Tf (\d+)\.00 (\d+)\.00 Td \(`)
)

// Validar revisa encabezado, xref, startxref, /Size, /Length, %%EOF y MediaBox A4.
func Validar(b []byte) error {
	if !bytes.HasPrefix(b, []byte("%PDF-1.4\n")) {
		return errors.New("no empieza con %PDF-1.4")
	}
	m := reStartxref.FindSubmatch(b)
	if m == nil {
		return errors.New("falta startxref o %%EOF")
	}
	sx, _ := strconv.Atoi(string(m[1]))
	if sx <= 0 || sx >= len(b) || !bytes.HasPrefix(b[sx:], []byte("xref\n")) {
		return fmt.Errorf("startxref %d no apunta a xref", sx)
	}
	resto := b[sx+5:]
	nl := bytes.IndexByte(resto, '\n')
	if nl < 0 || !bytes.HasPrefix(resto, []byte("0 ")) {
		return errors.New("xref ilegible")
	}
	n, err := strconv.Atoi(string(resto[2:nl]))
	if err != nil || n < 1 {
		return errors.New("xref ilegible")
	}
	consumido := nl + 1
	entradas := resto[consumido:]
	if len(entradas) < 20*n {
		return errors.New("xref truncado")
	}
	for i := 1; i < n; i++ {
		e := entradas[20*i : 20*i+20]
		if e[10] != ' ' || !bytes.HasSuffix(e, []byte(" n \n")) {
			return fmt.Errorf("entrada %d de xref mal formada", i)
		}
		off, err := strconv.Atoi(string(e[:10]))
		if err != nil || off <= 0 || off >= len(b) {
			return fmt.Errorf("offset %d inválido en xref", i)
		}
		if !bytes.HasPrefix(b[off:], []byte(strconv.Itoa(i)+" 0 obj\n")) {
			return fmt.Errorf("el offset de xref del objeto %d no apunta a «%d 0 obj»", i, i)
		}
	}
	tr := b[sx:]
	s := reSize.FindSubmatch(tr)
	if s == nil || string(s[1]) != strconv.Itoa(n) {
		return fmt.Errorf("/Size no coincide con las %d entradas de xref", n)
	}
	for _, loc := range reLength.FindAllSubmatchIndex(b, -1) {
		largo, _ := strconv.Atoi(string(b[loc[2]:loc[3]]))
		ini := loc[1]
		fin := bytes.Index(b[ini:], []byte("endstream"))
		if fin < 0 || fin != largo {
			return fmt.Errorf("/Length %d no coincide con el contenido real (%d)", largo, fin)
		}
	}
	if bytes.Count(b, []byte("/Type /Page ")) != bytes.Count(b, []byte("/MediaBox [0 0 595 842]")) {
		return errors.New("alguna página no es A4")
	}
	return nil
}

// Texto es una operación de texto del contenido.
type Texto struct {
	Fuente       pdf.Fuente
	Puntos, X, Y int
	Cadena       []byte
}

// Textos devuelve los textos en orden de aparición, con la cadena ya sin escapes.
func Textos(b []byte) ([]Texto, error) {
	var out []Texto
	for _, linea := range bytes.Split(b, []byte("\n")) {
		m := reTexto.FindSubmatch(linea)
		if m == nil {
			continue
		}
		fin := []byte(") Tj ET")
		if !bytes.HasSuffix(linea, fin) {
			return nil, errors.New("texto sin cierre")
		}
		cuerpo := linea[len(m[0]) : len(linea)-len(fin)]
		var cad []byte
		for i := 0; i < len(cuerpo); i++ {
			if cuerpo[i] == '\\' && i+1 < len(cuerpo) {
				i++
			}
			cad = append(cad, cuerpo[i])
		}
		f, _ := strconv.Atoi(string(m[1]))
		pt, _ := strconv.Atoi(string(m[2]))
		x, _ := strconv.Atoi(string(m[3]))
		y, _ := strconv.Atoi(string(m[4]))
		out = append(out, Texto{Fuente: pdf.Fuente(f - 1), Puntos: pt, X: x, Y: y, Cadena: cad})
	}
	return out, nil
}
