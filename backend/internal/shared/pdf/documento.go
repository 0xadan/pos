package pdf

import (
	"bytes"
	"fmt"
	"strconv"
)

// Fuente es una de las dos fuentes base-14 que se usan.
type Fuente int

// Fuentes disponibles.
const (
	Normal  Fuente = iota // Helvetica
	Negrita               // Helvetica-Bold
)

// Medidas de la hoja A4 en puntos.
const (
	AnchoA4 = 595
	AltoA4  = 842
)

// Documento acumula páginas; Bytes lo serializa.
type Documento struct {
	paginas []*Pagina
}

// Pagina es una hoja A4 con su contenido.
type Pagina struct {
	contenido bytes.Buffer
	imagenes  []imagenPDF
}

// Nuevo crea un documento vacío.
func Nuevo() *Documento { return &Documento{} }

// Pagina agrega una hoja A4 y la devuelve.
func (d *Documento) Pagina() *Pagina {
	p := &Pagina{}
	d.paginas = append(d.paginas, p)
	return p
}

// Texto escribe texto en (x, y) puntos desde abajo a la izquierda.
func (p *Pagina) Texto(x, y int, f Fuente, puntos int, texto string) {
	fmt.Fprintf(&p.contenido, "BT /F%d %d Tf %d.00 %d.00 Td %s Tj ET\n", int(f)+1, puntos, x, y, Cadena(texto))
}

// Cadena devuelve el literal PDF "(…)" con los bytes WinAnsi y \ ( ) escapados.
func Cadena(s string) string {
	var b bytes.Buffer
	b.WriteByte('(')
	for _, c := range Codificar(s) {
		if c == '(' || c == ')' || c == '\\' {
			b.WriteByte('\\')
		}
		b.WriteByte(c)
	}
	b.WriteByte(')')
	return b.String()
}

// Bytes serializa el documento: PDF 1.4, sin compresión, sin fechas ni /ID.
func (d *Documento) Bytes() []byte {
	n := len(d.paginas)
	var objs []string // cuerpo de cada objeto, número = índice + 1
	kids := ""
	for i := range n {
		kids += strconv.Itoa(6+2*i) + " 0 R "
	}
	objs = append(objs,
		"<< /Type /Catalog /Pages 2 0 R >>",
		fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, n),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>",
		"<< /Producer (POS) >>",
	)
	// Los XObject de imagen van después de todas las páginas, así sin imágenes
	// la numeración y los bytes son los de siempre.
	var imgs []imagenPDF
	for i, p := range d.paginas {
		recursos := "/Font << /F1 3 0 R /F2 4 0 R >>"
		if len(p.imagenes) > 0 {
			recursos += " /XObject <<"
			for k := range p.imagenes {
				recursos += fmt.Sprintf(" /Im%d %d 0 R", k+1, 6+2*n+len(imgs)+k)
			}
			recursos += " >>"
			imgs = append(imgs, p.imagenes...)
		}
		objs = append(objs,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Resources << %s >> /Contents %d 0 R >>",
				AnchoA4, AltoA4, recursos, 7+2*i),
			fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", p.contenido.Len(), p.contenido.String()),
		)
	}
	for _, im := range imgs {
		objs = append(objs, fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 1 /Filter /FlateDecode /Length %d >>\nstream\n%sendstream",
			im.ancho, im.alto, len(im.datos), im.datos))
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offs := make([]int, len(objs))
	for i, o := range objs {
		offs[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objs)+1)
	for _, o := range offs {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Info 5 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objs)+1, xref)
	return b.Bytes()
}
