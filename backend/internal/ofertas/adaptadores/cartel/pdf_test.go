// RF-16 T-PC5-03 (tanda 3) "PDF A4": maqueta del cartel sobre shared/pdf, con goldens y validación estructural.
//
// API que dev-backend tiene que crear en ofertas/adaptadores/cartel (pdf.go):
//
//	func Generar(c dominio.Cartel) ([]byte, error)   // PDF A4 vertical, una página
//
// Goldens en testdata/carteles/*.pdf. No se generan a mano: en implementación,
//
//	go test ./internal/ofertas/adaptadores/cartel -run TestCartel_Golden -args -actualizar
//
// (revisar los PDF con un visor antes de commitear). Sin los archivos, la prueba falla pidiendo -actualizar.
package cartel_test

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/ofertas/adaptadores/cartel"
	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/pdf"
	"pos/backend/internal/shared/pdf/pdfprueba"
)

var actualizar = flag.Bool("actualizar", false, "regenera testdata/carteles/*.pdf (revisar con un visor antes de commitear)")

const vig = "Del 20/12/2026 al 31/12/2026"

// RF-16 @PC-5 HU-02 "Cartel de cada tipo de oferta": un PDF por tipo.
func TestCartel_Golden(t *testing.T) {
	casos := []struct {
		archivo string
		cartel  dominio.Cartel
	}{
		{"precio", dominio.Cartel{Comercio: "El Molino", Titulo: "Yogur de oferta", Productos: []string{"Tregar Yogur Bebible 900ml"},
			Destacado: "$1.250,50", Vigencia: vig}},
		{"cantidad", dominio.Cartel{Comercio: "El Molino", Titulo: "2 Yogures a $3.500", Productos: []string{"Tregar Yogur Bebible 900ml"},
			Destacado: "2 x $3.500", Vigencia: vig}},
		{"combo", dominio.Cartel{Comercio: "El Molino", Titulo: "Combo merienda", Productos: []string{"Hamburguesa", "2 x Yogur"},
			Destacado: "$2.500", Vigencia: "Válida el 20/12/2026"}},
		{"cruzada", dominio.Cartel{Comercio: "Almacén Ñandú", Titulo: "Hamburguesa + queso", Productos: []string{"Hamburguesa", "100 g de Queso"},
			Destacado: "$420 menos", Detalle: "Llevando Hamburguesa: $420 menos en 100 g de Queso", Vigencia: vig}},
		{"sin_comercio", dominio.Cartel{Titulo: "Pan", Productos: []string{"Pan"}, Destacado: "$1.000", Vigencia: vig}},
	}
	for _, c := range casos {
		t.Run(c.archivo, func(t *testing.T) {
			got, err := cartel.Generar(c.cartel)
			if err != nil {
				t.Fatal(err)
			}
			if err := pdfprueba.Validar(got); err != nil {
				t.Fatalf("PDF inválido: %v", err)
			}
			contenido := textos(t, got)
			for _, quiero := range append([]string{c.cartel.Titulo, c.cartel.Destacado, c.cartel.Vigencia}, c.cartel.Productos...) {
				if !strings.Contains(contenido, quiero) {
					t.Errorf("el cartel no tiene %q; textos: %q", quiero, contenido)
				}
			}
			if c.cartel.Comercio != "" && !strings.Contains(contenido, c.cartel.Comercio) {
				t.Errorf("falta el comercio %q", c.cartel.Comercio)
			}
			for _, prohibido := range []string{"antes", "lista", "Precio normal"} { // sin precio de lista
				if strings.Contains(contenido, prohibido) {
					t.Errorf("el cartel no debe mostrar %q", prohibido)
				}
			}
			ruta := filepath.Join("testdata", "carteles", c.archivo+".pdf")
			if *actualizar {
				if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(ruta, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			quiero, err := os.ReadFile(ruta)
			if err != nil {
				t.Fatalf("falta el golden %s: corré con -args -actualizar y revisalo (%v)", ruta, err)
			}
			if !bytes.Equal(got, quiero) {
				t.Errorf("el PDF de %s cambió (%d bytes vs %d); si es a propósito, regenerá con -actualizar", c.archivo, len(got), len(quiero))
			}
		})
	}
}

func textos(t *testing.T, b []byte) string {
	t.Helper()
	ts, err := pdfprueba.Textos(b)
	if err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	for _, x := range ts {
		sb.WriteString(pdf.Decodificar(x.Cadena))
		sb.WriteString("\n")
	}
	return sb.String()
}

// RF-16: un texto que no entra se corta con «…»; nada se sale de los márgenes de 40 pt ni de la hoja.
func TestCartel_TextoLargo(t *testing.T) {
	titulo := strings.Repeat("Superoferta imperdible ", 9)[:200]
	var prods []string
	for i := range 12 {
		prods = append(prods, strings.Repeat("Producto de nombre larguísimo número ", 3)[:100]+string(rune('A'+i)))
	}
	casos := []struct {
		nombre string
		cartel dominio.Cartel
	}{
		{"título de 200 caracteres", dominio.Cartel{Comercio: "El Molino", Titulo: titulo, Productos: []string{"Pan"}, Destacado: "$1.000", Vigencia: vig}},
		{"combo de 12 productos largos", dominio.Cartel{Comercio: "El Molino", Titulo: "Combo gigante", Productos: prods, Destacado: "$99.999,99", Vigencia: vig}},
		{"destacado enorme", dominio.Cartel{Titulo: "Mayorista", Productos: []string{"Pan"}, Destacado: "$12.345.678,90", Vigencia: vig}},
		{"detalle larguísimo", dominio.Cartel{Titulo: "t", Productos: []string{"A"}, Destacado: "15 % menos",
			Detalle: "Llevando " + strings.Repeat("Hamburguesa especial, ", 10) + "15 % menos en Queso", Vigencia: vig}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := cartel.Generar(c.cartel)
			if err != nil {
				t.Fatal(err)
			}
			if err := pdfprueba.Validar(got); err != nil {
				t.Fatalf("PDF inválido: %v", err)
			}
			ts, err := pdfprueba.Textos(got)
			if err != nil {
				t.Fatal(err)
			}
			var cortados int
			for _, x := range ts {
				txt := pdf.Decodificar(x.Cadena)
				if strings.HasSuffix(txt, "…") {
					cortados++
				}
				ancho := pdf.Ancho(x.Fuente, x.Puntos, txt)
				if x.X < 40 || x.X*1000+ancho > 555*1000 {
					t.Errorf("%q se sale de los márgenes: x=%d ancho=%.1f pt", txt, x.X, float64(ancho)/1000)
				}
				if x.Y < 0 || x.Y > 842 {
					t.Errorf("%q fuera de la hoja: y=%d", txt, x.Y)
				}
			}
			if c.nombre == "título de 200 caracteres" || c.nombre == "combo de 12 productos largos" {
				if cortados == 0 {
					t.Error("esperaba algún texto cortado con «…»")
				}
			}
		})
	}
}
