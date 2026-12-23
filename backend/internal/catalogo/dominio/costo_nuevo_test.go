package dominio

import (
	"testing"
	"time"

	"pos/backend/internal/shared/dinero"
)

// RF-40 RF-93: la suba se mide solo con los cambios de costo de compras y boletas con costo anterior.
func TestSubaPendiente_SoloCompras(t *testing.T) {
	dia := func(d int) time.Time { return time.Date(2026, 12, d, 12, 0, 0, 0, time.UTC) }
	costo := func(d int, origen OrigenPrecio, anterior, nuevo dinero.Centavos) HistorialPrecio {
		return HistorialPrecio{Campo: CampoCosto, Origen: origen, ValorAnteriorCentavos: &anterior, ValorNuevoCentavos: &nuevo, FechaHora: dia(d)}
	}
	casos := []struct {
		nombre          string
		historial       []HistorialPrecio
		anterior, nuevo dinero.Centavos
		ok              bool
	}{
		{"cambio a mano después de la compra", []HistorialPrecio{
			costo(1, OrigenCompra, 80_000, 100_000), costo(2, OrigenManual, 100_000, 120_000)}, 80_000, 100_000, true},
		{"cambio a mano antes de la compra", []HistorialPrecio{
			costo(1, OrigenManual, 50_000, 80_000), costo(2, OrigenBoletaIA, 80_000, 100_000)}, 80_000, 100_000, true},
		{"primera compra sin costo previo", []HistorialPrecio{
			costo(1, OrigenCompra, 0, 80_000), costo(2, OrigenCompra, 80_000, 100_000)}, 80_000, 100_000, true},
		{"solo la compra sin costo previo", []HistorialPrecio{costo(1, OrigenCompra, 0, 80_000)}, 0, 0, false},
	}
	for _, c := range casos {
		s, ok := SubaPendiente(c.historial)
		if ok != c.ok || (ok && (s.Anterior != c.anterior || s.Nuevo != c.nuevo)) {
			t.Errorf("%s: %d → %d (%v)", c.nombre, s.Anterior, s.Nuevo, ok)
		}
	}
}
