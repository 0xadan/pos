package dominio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

// RF-43 (T-NUE-07): el mes siguiente en el mismo día; en un mes más corto, el último.
func TestSiguienteMensual_RF43(t *testing.T) {
	for _, c := range []struct {
		vence  string
		dia    int
		quiero string
		ok     bool
	}{
		{"2026-12-05", 5, "2027-01-05", true},
		{"2027-01-31", 31, "2027-02-28", true},
		{"2027-02-28", 31, "2027-03-31", true},
		{"2028-01-30", 30, "2028-02-29", true},
		{"2027-03-31", 31, "2027-04-30", true},
		{"2027-02-28", 28, "2027-03-28", true},
		{"2026-12-05", 0, "", false},
		{"05/12/2026", 5, "", false},
	} {
		if got, ok := dominio.SiguienteMensual(c.vence, c.dia); got != c.quiero || ok != c.ok {
			t.Errorf("SiguienteMensual(%s, %d) = %q, %v; quiero %q, %v", c.vence, c.dia, got, ok, c.quiero, c.ok)
		}
	}
}
