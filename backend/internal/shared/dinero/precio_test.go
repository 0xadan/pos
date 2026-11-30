// Pruebas del redondeo del precio de venta calculado: RF-40 (siempre hacia
// arriba al múltiplo, 0 = sin redondeo), CP-43, HU-06. T-PC1-02, corrección
// por la propuesta 0002. El múltiplo va en centavos (5000 = $50). Los cobros
// no se redondean: no hay función de redondeo de efectivo.
package dinero_test

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RF-40 CP-43 @PC-1 HU-06 "Precio redondeado hacia arriba al múltiplo"
func TestRedondearPrecio_RF40_CP43(t *testing.T) {
	const maxMultiplo50 = math.MaxInt64 - math.MaxInt64%5_000 // mayor múltiplo de $50 en int64
	casos := []struct {
		nombre   string
		precio   dinero.Centavos
		multiplo dinero.Centavos
		quiero   dinero.Centavos
		err      error
	}{
		{"$1.130 con múltiplo $50 → $1.150 (HU-06, CP-43)", 113_000, 5_000, 115_000, nil},
		{"$1.180 con múltiplo $50 → $1.200 (HU-06, CP-43)", 118_000, 5_000, 120_000, nil},
		{"$1.150 ya es múltiplo: no cambia (CP-43)", 115_000, 5_000, 115_000, nil},
		{"múltiplo 0: sin redondeo (CP-43)", 113_000, 0, 113_000, nil},
		{"múltiplo 0 con centavos: sin redondeo", 113_099, 0, 113_099, nil},
		{"$1.130 con múltiplo $100 → $1.200", 113_000, 10_000, 120_000, nil},
		{"$1.180 con múltiplo $100 → $1.200", 118_000, 10_000, 120_000, nil},
		{"$1.200 con múltiplo $100: no cambia", 120_000, 10_000, 120_000, nil},
		{"siempre hacia arriba, aunque pase 1 ¢", 110_001, 5_000, 115_000, nil},
		{"con centavos: $1.149,99 → $1.150", 114_999, 5_000, 115_000, nil},
		{"precio 0", 0, 5_000, 0, nil},
		{"precio 0 y múltiplo 0", 0, 0, 0, nil},
		{"precio menor que el múltiplo: $30 → $50", 3_000, 5_000, 5_000, nil},
		{"precio 1 ¢ → $50", 1, 5_000, 5_000, nil},
		{"precio igual al múltiplo", 5_000, 5_000, 5_000, nil},
		{"mayor múltiplo en int64: no cambia", maxMultiplo50, 5_000, maxMultiplo50, nil},
		{"MaxInt64 con múltiplo 0: no cambia", math.MaxInt64, 0, math.MaxInt64, nil},
		{"MaxInt64 con múltiplo 1 ¢: no cambia", math.MaxInt64, 1, math.MaxInt64, nil},
		{"no entra en int64: 1 ¢ sobre el mayor múltiplo", maxMultiplo50 + 1, 5_000, 0, dinero.ErrDesborde},
		{"no entra en int64: MaxInt64 con múltiplo $50", math.MaxInt64, 5_000, 0, dinero.ErrDesborde},
		{"precio negativo", -113_000, 5_000, 0, dinero.ErrImporteNegativo},
		{"precio negativo y múltiplo 0", -1, 0, 0, dinero.ErrImporteNegativo},
		{"múltiplo negativo", 113_000, -5_000, 0, dinero.ErrMultiploInvalido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.RedondearPrecio(c.precio, c.multiplo)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("RedondearPrecio(%d, %d): err = %v, want %v", c.precio, c.multiplo, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("RedondearPrecio(%d, %d): err inesperado %v", c.precio, c.multiplo, err)
			}
			if got != c.quiero {
				t.Errorf("RedondearPrecio(%d, %d) = %d, want %d", c.precio, c.multiplo, got, c.quiero)
			}
		})
	}
}

// RF-40: propiedades. Con múltiplo 0 no cambia; si no, el resultado es el
// menor múltiplo >= precio (nunca baja, sube menos que un múltiplo).
func TestRedondearPrecio_Propiedades_RF40(t *testing.T) {
	r := rand.New(rand.NewPCG(1130, 50))
	multiplos := []dinero.Centavos{0, 1, 100, 1_000, 5_000, 10_000}
	for range 5000 {
		precio := dinero.Centavos(r.Int64N(100_000_000))
		m := multiplos[r.IntN(len(multiplos))]
		got, err := dinero.RedondearPrecio(precio, m)
		if err != nil {
			t.Fatalf("RedondearPrecio(%d, %d): err inesperado %v", precio, m, err)
		}
		if m == 0 {
			if got != precio {
				t.Fatalf("RedondearPrecio(%d, 0) = %d: con múltiplo 0 no se redondea", precio, got)
			}
			continue
		}
		if got < precio {
			t.Fatalf("RedondearPrecio(%d, %d) = %d: redondeó hacia abajo", precio, m, got)
		}
		if got%m != 0 || got-precio >= m {
			t.Fatalf("RedondearPrecio(%d, %d) = %d: no es el múltiplo de arriba", precio, m, got)
		}
		if precio%m == 0 && got != precio {
			t.Fatalf("RedondearPrecio(%d, %d) = %d: un múltiplo no cambia", precio, m, got)
		}
	}
}
