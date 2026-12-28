// Pruebas del redondeo del precio de venta calculado: RF-40 (al múltiplo más
// cercano, la mitad hacia arriba, 0 = sin redondeo), CP-43, HU-06. ADR 0110 y
// propuesta 0115. El múltiplo va en centavos (5000 = $50). Los cobros no se
// redondean: no hay función de redondeo de efectivo.
package dinero_test

import (
	"errors"
	"math"
	"math/rand/v2"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RF-40 CP-43 @PC-1 HU-06 "Precio redondeado al múltiplo más cercano"
func TestRedondearPrecio_RF40_CP43(t *testing.T) {
	const maxMultiplo50 = math.MaxInt64 - math.MaxInt64%5_000 // mayor múltiplo de $50 en int64
	casos := []struct {
		nombre   string
		precio   dinero.Centavos
		multiplo dinero.Centavos
		quiero   dinero.Centavos
		err      error
	}{
		{"$110 con múltiplo $50 → $100", 11_000, 5_000, 10_000, nil},
		{"$165 con múltiplo $50 → $150", 16_500, 5_000, 15_000, nil},
		{"$125 es la mitad → $150", 12_500, 5_000, 15_000, nil},
		{"$175 es la mitad → $200", 17_500, 5_000, 20_000, nil},
		{"un centavo antes de la mitad baja", 12_499, 5_000, 10_000, nil},
		{"$149 con múltiplo $100 → $100", 14_900, 10_000, 10_000, nil},
		{"$150 con múltiplo $100 → $200", 15_000, 10_000, 20_000, nil},
		{"$1.130 con múltiplo $50 → $1.150 (HU-06, CP-43)", 113_000, 5_000, 115_000, nil},
		{"$1.120 con múltiplo $50 → $1.100 (HU-06, CP-43)", 112_000, 5_000, 110_000, nil},
		{"$1.150 ya es múltiplo: no cambia (CP-43)", 115_000, 5_000, 115_000, nil},
		{"múltiplo 0: sin redondeo (CP-43)", 113_000, 0, 113_000, nil},
		{"múltiplo 0 con centavos: sin redondeo", 113_099, 0, 113_099, nil},
		{"múltiplo impar: menos de la mitad baja", 4, 9, 9, nil},
		{"múltiplo impar: sobre un múltiplo, baja", 13, 9, 9, nil},
		{"múltiplo impar: sobre un múltiplo, sube", 14, 9, 18, nil},
		{"$20 con múltiplo $50: mínimo un múltiplo", 2_000, 5_000, 5_000, nil},
		{"precio 1 ¢ → $50", 1, 5_000, 5_000, nil},
		{"precio 0", 0, 5_000, 0, nil},
		{"precio 0 y múltiplo 0", 0, 0, 0, nil},
		{"precio igual al múltiplo", 5_000, 5_000, 5_000, nil},
		{"sobre el mayor múltiplo baja sin desbordar", maxMultiplo50 + 1, 5_000, maxMultiplo50, nil},
		{"mayor múltiplo en int64: no cambia", maxMultiplo50, 5_000, maxMultiplo50, nil},
		{"MaxInt64 con múltiplo 0: no cambia", math.MaxInt64, 0, math.MaxInt64, nil},
		{"MaxInt64 con múltiplo 1 ¢: no cambia", math.MaxInt64, 1, math.MaxInt64, nil},
		{"no entra en int64: MaxInt64 sube a otro múltiplo", math.MaxInt64, 10_000, 0, dinero.ErrDesborde},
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

// RF-40: propiedades. Con múltiplo 0 no cambia; si no, el resultado es un
// múltiplo a no más de medio múltiplo (salvo el mínimo), la mitad sube.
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
		if m == 0 || precio == 0 {
			if got != precio {
				t.Fatalf("RedondearPrecio(%d, %d) = %d: no cambia", precio, m, got)
			}
			continue
		}
		if got%m != 0 || got <= 0 {
			t.Fatalf("RedondearPrecio(%d, %d) = %d: no es un múltiplo positivo", precio, m, got)
		}
		if dif := got - precio; precio >= m && (2*dif > m || 2*dif <= -m) {
			t.Fatalf("RedondearPrecio(%d, %d) = %d: no es el más cercano", precio, m, got)
		}
		if precio < m && got != m {
			t.Fatalf("RedondearPrecio(%d, %d) = %d: el mínimo es un múltiplo", precio, m, got)
		}
	}
}

// RF-40: una suba nunca deja el precio igual ni más bajo que el anterior.
func TestRedondearPrecioDeSuba_RF40(t *testing.T) {
	casos := []struct {
		nombre                         string
		precio, anterior, multiplo, ok dinero.Centavos
		err                            error
	}{
		{"el más cercano ya sube", 110_000, 100_000, 5_000, 110_000, nil},
		{"volvía al anterior: va el siguiente", 102_000, 100_000, 5_000, 105_000, nil},
		{"quedaba más bajo: va el siguiente", 107_000, 106_000, 5_000, 110_000, nil},
		{"anterior no múltiplo y el más cercano lo supera", 104_030, 103_000, 5_000, 105_000, nil},
		{"sin redondeo", 102_000, 100_000, 0, 102_000, nil},
		{"no entra en int64", math.MaxInt64 - math.MaxInt64%5_000, math.MaxInt64 - math.MaxInt64%5_000, 5_000, 0, dinero.ErrDesborde},
		{"múltiplo negativo", 100, 100, -1, 0, dinero.ErrMultiploInvalido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.RedondearPrecioDeSuba(c.precio, c.anterior, c.multiplo)
			if !errors.Is(err, c.err) || got != c.ok {
				t.Errorf("RedondearPrecioDeSuba(%d, %d, %d) = %d, %v; want %d, %v",
					c.precio, c.anterior, c.multiplo, got, err, c.ok, c.err)
			}
		})
	}
}

// RF-40 CP-43: el redondeo nunca deja el precio por debajo del costo (ADR 0110).
func TestRespetarCosto_RF40_CP43(t *testing.T) {
	casos := []struct {
		nombre                                string
		sinRedondear, costo, multiplo, quiero dinero.Centavos
	}{
		{"costo $110 sin margen, de a $50 → $150", 11_000, 11_000, 5_000, 15_000},
		{"costo $100 → $100", 11_000, 10_000, 5_000, 10_000},
		{"sin costo cargado → $100", 11_000, 0, 5_000, 10_000},
		{"$165 con costo $150 → $150", 16_500, 15_000, 5_000, 15_000},
		{"$165 con costo $160 → $200", 16_500, 16_000, 5_000, 20_000},
		{"sin redondear ya estaba bajo el costo: no hay piso", 11_000, 12_000, 5_000, 10_000},
		{"sin redondeo", 11_000, 11_000, 0, 11_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			redondeado, err := dinero.RedondearPrecio(c.sinRedondear, c.multiplo)
			if err != nil {
				t.Fatal(err)
			}
			got, err := dinero.RespetarCosto(redondeado, c.sinRedondear, c.costo, c.multiplo)
			if err != nil || got != c.quiero {
				t.Errorf("= %d, %v; want %d", got, err, c.quiero)
			}
		})
	}
	if _, err := dinero.RespetarCosto(0, math.MaxInt64, math.MaxInt64, 10_000); !errors.Is(err, dinero.ErrDesborde) {
		t.Errorf("desborde: err = %v", err)
	}
}
