package dominio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-18 CP-87: lo anotado con «Se acabó» sugiere lo de siempre; si no hay nada, una unidad (o un kilo), que después
// va al pack entero.
func TestSugeridaAnotado(t *testing.T) {
	for _, c := range []struct {
		nombre         string
		sugerida, pack int64
		quiero         int64
	}{
		{"sin ventas y suelto", 0, 1, 1000},
		{"sin ventas y en pack", 0, 6, 6000},
		{"con ventas", 7000, 6, 12000},
		{"pesable con ventas", 250, 1, 250},
	} {
		got := dominio.SugeridaEnPacks(dominio.SugeridaAnotado(dinero.Milesimas(c.sugerida)), c.pack)
		if int64(got) != c.quiero {
			t.Errorf("%s: %d; quiero %d", c.nombre, got, c.quiero)
		}
	}
}
