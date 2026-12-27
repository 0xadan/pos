// RNF-08, ADR 0062 y 0084 (auditoría 2026-12-26, B-105): una sola regla para la clave de una solicitud.
package solicitud

import (
	"strings"
	"testing"
)

func TestClaveValida(t *testing.T) {
	casos := []struct {
		nombre, clave string
		quiero        bool
	}{
		{"un UUID", "3f2b6c1e-9d0a-4b8e-8a51-0c6f2d9e7b14", true},
		{"un carácter", "a", true},
		{"100 caracteres", strings.Repeat("a", 100), true},
		{"con dos puntos", "merma:3", true},
		{"vacía", "", false},
		{"101 caracteres", strings.Repeat("a", 101), false},
		{"solo un espacio", " ", false},
		{"con espacio en el medio", "a b", false},
		{"con salto de línea", "a\n", false},
		{"fuera de ASCII", "clavé", false},
		{"DEL", "a\x7f", false},
	}
	for _, c := range casos {
		if got := ClaveValida(c.clave); got != c.quiero {
			t.Errorf("%s: ClaveValida = %v", c.nombre, got)
		}
	}
}
