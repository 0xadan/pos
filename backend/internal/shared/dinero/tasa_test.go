package dinero

import "testing"

// RN-26, CP-92 (T-NUE-132): la tasa promedio va al punto básico, mitad lejos de cero.
func TestTasaPromedioPB(t *testing.T) {
	for _, c := range []struct {
		parte, total Centavos
		quiero       PuntosBasicos
	}{
		{276_000, 23_000_000, 120}, // $2.760 de $230.000
		{0, 100_000, 0},
		{89_499, 10_000_000, 89},
		{89_500, 10_000_000, 90},
		{MaxImporteCentavos, MaxImporteCentavos, 10_000},
	} {
		if got, err := TasaPromedioPB(c.parte, c.total); err != nil || got != c.quiero {
			t.Errorf("TasaPromedioPB(%d, %d) = %d, %v; quiero %d", c.parte, c.total, got, err, c.quiero)
		}
	}
	if _, err := TasaPromedioPB(1, 0); err == nil {
		t.Error("con total 0 debía fallar")
	}
}
