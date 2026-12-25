package dominio_test

import (
	"slices"
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-14: los días de la semana se guardan como máscara y se miran en hora local.
func TestDiasDeOferta(t *testing.T) {
	zona := time.FixedZone("ART", -3*3600)
	martes := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		nombre string
		dias   []int
		cuando time.Time
		rige   bool
		lista  []int
	}{
		{"todos", nil, martes, true, []int{}},
		{"los siete es todos", []int{1, 2, 3, 4, 5, 6, 7}, martes, true, []int{}},
		{"martes", []int{2, 6}, martes, true, []int{2, 6}},
		{"otro día", []int{3}, martes, false, []int{3}},
		{"madrugada UTC todavía es lunes acá", []int{1}, time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC), true, []int{1}},
	} {
		m, err := dominio.MascaraDias(c.dias)
		if err != nil {
			t.Fatal(err)
		}
		o := dominio.Oferta{DiasSemana: m}
		if o.RigeEn(c.cuando, zona) != c.rige || !slices.Equal(dominio.ListaDias(m), c.lista) {
			t.Errorf("%s: rige %v, lista %v", c.nombre, o.RigeEn(c.cuando, zona), dominio.ListaDias(m))
		}
	}
	for _, malo := range [][]int{{0}, {8}} {
		if _, err := dominio.MascaraDias(malo); err == nil {
			t.Errorf("MascaraDias(%v) tenía que fallar", malo)
		}
	}
}

// RF-85 b: cuánto hay que vender por día para ganar lo mismo, hacia arriba a la unidad.
func TestNecesitaPorDia(t *testing.T) {
	for _, c := range []struct {
		vendia   dinero.Milesimas
		sin, con dinero.Centavos
		quiero   dinero.Milesimas
		ok       bool
	}{
		{4700, 94920, 49920, 9000, true}, // 4,7 × 949,20 / 499,20 = 8,94 → 9
		{2000, 100, 100, 2000, true},
		{0, 100, 50, 0, false},
		{1000, 100, 0, 0, false},
		{1000, 0, 50, 0, false},
	} {
		n, ok := dominio.NecesitaPorDia(c.vendia, c.sin, c.con, 1000)
		if n != c.quiero || ok != c.ok {
			t.Errorf("NecesitaPorDia(%d, %d, %d) = %d, %v", c.vendia, c.sin, c.con, n, ok)
		}
	}
}
