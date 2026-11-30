// Pruebas del redondeo de efectivo: RF-40 (siempre hacia abajo, 0 = sin
// redondeo), CP-43, HU-18. T-PC1-02. El múltiplo va en centavos (5000 = $50).
package dinero_test

import (
	"errors"
	"math/rand/v2"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RF-40 CP-43 @PC-1 HU-18 "Redondeo de efectivo a favor del cliente"
func TestRedondearEfectivo_RF40_CP43(t *testing.T) {
	casos := []struct {
		nombre     string
		importe    dinero.Centavos
		multiplo   dinero.Centavos
		redondeado dinero.Centavos
		diferencia dinero.Centavos
		err        error
	}{
		{"$4.980 con múltiplo $50 → $4.950, −$30 (CP-43)", 498_000, 5_000, 495_000, -3_000, nil},
		{"$4.980 con múltiplo $100 → $4.900, −$80", 498_000, 10_000, 490_000, -8_000, nil},
		{"múltiplo 0: sin redondeo", 498_000, 0, 498_000, 0, nil},
		{"ya es múltiplo: diferencia 0", 495_000, 5_000, 495_000, 0, nil},
		{"siempre hacia abajo, aunque falte 1 ¢", 999_999, 5_000, 995_000, -4_999, nil},
		{"con centavos: $4.999,99 → $4.950", 499_999, 5_000, 495_000, -4_999, nil},
		{"importe igual al múltiplo", 5_000, 5_000, 5_000, 0, nil},
		{"importe menor que el múltiplo: no redondea", 3_000, 5_000, 3_000, 0, nil},
		{"importe 1 ¢ menor que el múltiplo: no redondea", 4_999, 5_000, 4_999, 0, nil},
		{"importe 0", 0, 5_000, 0, 0, nil},
		{"importe 0 y múltiplo 0", 0, 0, 0, 0, nil},
		{"múltiplo negativo", 498_000, -5_000, 0, 0, dinero.ErrMultiploInvalido},
		{"importe negativo", -498_000, 5_000, 0, 0, dinero.ErrImporteNegativo},
		{"importe negativo y múltiplo 0", -1, 0, 0, 0, dinero.ErrImporteNegativo},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			red, dif, err := dinero.RedondearEfectivo(c.importe, c.multiplo)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("RedondearEfectivo(%d, %d): err = %v, want %v", c.importe, c.multiplo, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("RedondearEfectivo(%d, %d): err inesperado %v", c.importe, c.multiplo, err)
			}
			if red != c.redondeado || dif != c.diferencia {
				t.Errorf("RedondearEfectivo(%d, %d) = (%d, %d), want (%d, %d)",
					c.importe, c.multiplo, red, dif, c.redondeado, c.diferencia)
			}
		})
	}
}

// RF-40: propiedades. diferencia = redondeado − importe, nunca positiva,
// menor que un múltiplo; si importe >= múltiplo, el resultado es múltiplo.
func TestRedondearEfectivo_Propiedades_RF40(t *testing.T) {
	r := rand.New(rand.NewPCG(4980, 50))
	multiplos := []dinero.Centavos{0, 1, 100, 1_000, 5_000, 10_000}
	for range 5000 {
		importe := dinero.Centavos(r.Int64N(100_000_000))
		m := multiplos[r.IntN(len(multiplos))]
		red, dif, err := dinero.RedondearEfectivo(importe, m)
		if err != nil {
			t.Fatalf("RedondearEfectivo(%d, %d): err inesperado %v", importe, m, err)
		}
		if dif != red-importe {
			t.Fatalf("RedondearEfectivo(%d, %d): diferencia %d != %d − %d", importe, m, dif, red, importe)
		}
		if dif > 0 {
			t.Fatalf("RedondearEfectivo(%d, %d): redondeó hacia arriba (%d)", importe, m, dif)
		}
		switch {
		case m == 0 || importe < m:
			if dif != 0 {
				t.Fatalf("RedondearEfectivo(%d, %d): no tenía que redondear, diferencia %d", importe, m, dif)
			}
		default:
			if red%m != 0 || -dif >= m {
				t.Fatalf("RedondearEfectivo(%d, %d) = %d: no es el múltiplo de abajo", importe, m, red)
			}
		}
	}
}
