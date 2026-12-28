package dominio_test

import (
	"testing"

	"pos/backend/internal/pagos/dominio"
)

// RF-80, ADR 0100: se guarda solo el nombre y la inicial.
func TestNombreCorto(t *testing.T) {
	for _, c := range []struct{ nombre, apellido, quiero string }{
		{"Juan", "Pérez", "Juan P."},
		{"Juan Carlos", "ñandú", "Juan Ñ."},
		{"Marta Gómez", "", "M. G."},
		{"PÉREZ JUAN", "", "P. J."},
		{"Pérez, Juan", "", "Juan P."},
		{"", "Sosa", "S."},
		{"Pérez Juan", "Pérez", "Juan P."},
		{"Laura", "", "Laura"},
		{"", "", ""},
		{"juan@ejemplo.test", "", ""},
		{"Juan", "20111222", ""},
	} {
		if got := dominio.NombreCorto(c.nombre, c.apellido); got != c.quiero {
			t.Errorf("NombreCorto(%q, %q) = %q; quiero %q", c.nombre, c.apellido, got, c.quiero)
		}
	}
}
