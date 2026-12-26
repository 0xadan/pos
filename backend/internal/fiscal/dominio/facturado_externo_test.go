package dominio_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
)

// RF-11 RN-02 (T-NUE-102): meses que cuentan en la ventana de 12 meses.
func TestMesesDelTope_RN02(t *testing.T) {
	for _, c := range []struct{ desde, hasta, desdeMes, hastaMes string }{
		{"2025-12-24", "2026-12-24", "2025-12", "2026-12"},
		{"2025-12-31", "2026-12-31", "2026-01", "2026-12"},
		{"2025-12-01", "2026-12-01", "2025-12", "2026-12"},
		{"2027-02-28", "2028-02-29", "2027-03", "2028-02"},
	} {
		d, h, err := dominio.MesesDelTope(c.desde, c.hasta)
		if err != nil || d != c.desdeMes || h != c.hastaMes {
			t.Errorf("(%s, %s] = %s..%s, %v; quiero %s..%s", c.desde, c.hasta, d, h, err, c.desdeMes, c.hastaMes)
		}
	}
}
