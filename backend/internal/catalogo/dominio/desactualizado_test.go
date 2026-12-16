// RF-45, HU-15 (parte de precio): un precio está desactualizado cuando pasaron
// MÁS de X días (X × 24 h) desde que se tocó por última vez. Funciones puras,
// sin reloj propio (T-PC6-05, plan «Diseño»).
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
)

// RF-45 HU-15 @PC-6: «Arroz 1kg» 45 días sin cambio con X = 30.
func TestDesactualizado_Limite(t *testing.T) {
	ahora := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)
	const dia = 24 * time.Hour

	// desactualizado = el precio se actualizó antes de «desde» (estricto).
	desactualizado := func(actualizado, desde time.Time) bool { return actualizado.Before(desde) }

	casos := []struct {
		nombre     string
		dias       int
		hace       time.Duration
		quiero     bool
		diasSinCmb int
	}{
		{"X=30 justo 30 días: no", 30, 30 * dia, false, 30},
		{"X=30 más 1 ms: sí", 30, 30*dia + time.Millisecond, true, 30},
		{"X=30 31 días: sí", 30, 31 * dia, true, 31},
		{"X=30 45 días (Arroz 1kg): sí", 30, 45 * dia, true, 45},
		{"X=30 hace 10 días: no", 30, 10 * dia, false, 10},
		{"X=30 menos 1 ms: no", 30, 30*dia - time.Millisecond, false, 29},
		{"X=1 justo 24 h: no", 1, dia, false, 1},
		{"X=1 24 h + 1 ms: sí", 1, dia + time.Millisecond, true, 1},
		{"X=365 justo: no", 365, 365 * dia, false, 365},
		{"X=365 más 1 ms: sí", 365, 365*dia + time.Millisecond, true, 365},
		{"recién tocado", 30, 0, false, 0},
		{"23 h 59 min: piso 0", 30, dia - time.Minute, false, 0},
		{"47 h: piso 1", 30, 47 * time.Hour, false, 1},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			actualizado := ahora.Add(-c.hace)
			desde := dominio.DesdeParaDesactualizado(ahora, c.dias)
			if want := ahora.Add(-time.Duration(c.dias) * dia); !desde.Equal(want) {
				t.Errorf("DesdeParaDesactualizado(ahora, %d) = %v; quiero %v", c.dias, desde, want)
			}
			if got := desactualizado(actualizado, desde); got != c.quiero {
				t.Errorf("desactualizado = %v; quiero %v", got, c.quiero)
			}
			if got := dominio.DiasSinCambio(actualizado, ahora); got != c.diasSinCmb {
				t.Errorf("DiasSinCambio = %d; quiero %d", got, c.diasSinCmb)
			}
		})
	}

	t.Run("fecha futura no da negativo", func(t *testing.T) {
		if got := dominio.DiasSinCambio(ahora.Add(dia), ahora); got != 0 {
			t.Errorf("DiasSinCambio(futuro) = %d; quiero 0", got)
		}
	})
}
