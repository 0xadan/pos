// RF-16 T-PC5-03 (tanda 1): anchos de las AFM estándar de Helvetica y Helvetica-Bold.
// Ancho devuelve milésimas de punto (entero): ancho AFM (por mil de em) x puntos.
package pdf_test

import (
	"testing"

	"pos/backend/internal/shared/pdf"
)

func TestAncho_Helvetica(t *testing.T) {
	casos := []struct {
		nombre string
		fuente pdf.Fuente
		texto  string
		puntos int
		quiero int
	}{
		{"vacío", pdf.Normal, "", 12, 0},
		{"espacio normal", pdf.Normal, " ", 10, 2780},
		{"A normal", pdf.Normal, "A", 12, 667 * 12},
		{"Hola normal", pdf.Normal, "Hola", 10, (722 + 556 + 222 + 556) * 10},
		{"Hola negrita", pdf.Negrita, "Hola", 10, (722 + 611 + 278 + 556) * 10},
		{"á ñ como a n", pdf.Normal, "áñ", 20, (556 + 556) * 20},
		{"dígito", pdf.Normal, "0", 150, 556 * 150},
		{"signo de pesos negrita", pdf.Negrita, "$", 100, 556 * 100},
		{"carácter fuera de WinAnsi mide como ?", pdf.Normal, "€", 10, 556 * 10},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := pdf.Ancho(c.fuente, c.puntos, c.texto); got != c.quiero {
				t.Errorf("Ancho(%q, %d pt) = %d; quiero %d", c.texto, c.puntos, got, c.quiero)
			}
		})
	}
}
