package dominio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-45 (T-NUE-10): variación del costo en puntos básicos; sin compras o sin costo, nada.
func TestVariacionDeCosto_RF45(t *testing.T) {
	pb := func(v dinero.PuntosBasicos) *dinero.PuntosBasicos { return &v }
	for _, c := range []struct {
		entonces, ahora dinero.Centavos
		compras         bool
		quiero          *dinero.PuntosBasicos
	}{
		{10_000, 11_200, true, pb(1200)},
		{10_000, 10_000, true, pb(0)},
		{10_000, 9_000, true, pb(-1000)},
		{3, 4, true, pb(3333)},
		{10_000, 11_200, false, nil},
		{0, 11_200, true, nil},
		{10_000, 0, true, nil},
	} {
		got := dominio.VariacionDeCosto(c.entonces, c.ahora, c.compras)
		if (got == nil) != (c.quiero == nil) || (got != nil && *got != *c.quiero) {
			t.Errorf("VariacionDeCosto(%d, %d, %v) = %v; quiero %v", c.entonces, c.ahora, c.compras, got, c.quiero)
		}
	}
}
