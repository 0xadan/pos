package dominio

import (
	"math"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RN-02: con topes cercanos al máximo de int64 el nivel sigue siendo exacto (tope·pct no desborda ni da un nivel falso).
func TestNivelDe_TopeEnormeExacto(t *testing.T) {
	tope := dinero.Centavos(math.MaxInt64)
	casos := []struct {
		a    dinero.Centavos
		want NivelTope
	}{
		{1, NivelNormal},
		{tope/100*80 + 100, NivelAmarilla},
		{tope/100*96 + 100, NivelRoja},
		{tope, NivelSuperado},
	}
	for _, c := range casos {
		if n := nivelDe(c.a, tope); n != c.want {
			t.Errorf("a=%d: nivel %v; quiero %v", c.a, n, c.want)
		}
	}
}
