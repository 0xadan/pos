// RF-15, ADR 0077, migración 0146: los modelos de fábrica ocupan los 572 puntos del papel, sin marco, y siguen sin
// poder editarse.
package migrations_test

import (
	"strconv"
	"strings"
	"testing"
)

func TestModelosFabricaSinMarco(t *testing.T) {
	b := abrir(t)
	filas, err := b.Escritor().QueryContext(t.Context(), "SELECT fabrica, svg, alto_px FROM modelo_etiqueta WHERE fabrica IS NOT NULL")
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	n := 0
	for filas.Next() {
		var fabrica, svg string
		var alto int
		if err := filas.Scan(&fabrica, &svg, &alto); err != nil {
			t.Fatal(err)
		}
		n++
		if strings.Contains(svg, "stroke") {
			t.Errorf("%s: tiene marco", fabrica)
		}
		if !strings.Contains(svg, `data-ancho="572"`) {
			t.Errorf("%s: el nombre no usa todo el ancho", fabrica)
		}
		if !strings.Contains(svg, `viewBox="0 0 576 `+strconv.Itoa(alto)+`"`) {
			t.Errorf("%s: alto_px %d no coincide con el viewBox", fabrica, alto)
		}
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	if n != 4 {
		t.Fatalf("modelos de fábrica = %d, quiero 4", n)
	}
	debeFallarModelo(t, b, "UPDATE modelo_etiqueta SET alto_px = alto_px + 1 WHERE fabrica = 'chica'")
}
