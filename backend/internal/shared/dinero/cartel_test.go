// Pruebas de las cuentas de los carteles de ofertas: RF-16, CP-73 (T-PC6-18).
package dinero_test

import (
	"errors"
	"math"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RF-16 CP-73: el porcentaje de ahorro siempre se redondea para abajo (33,99 % → 33).
func TestPorcentajeHaciaAbajo(t *testing.T) {
	casos := []struct {
		nombre        string
		ahorro, antes dinero.Centavos
		quiero        int64
		err           error
	}{
		{"33,99 baja a 33", 3399, 10000, 33, nil},
		{"exacto 50", 5000, 10000, 50, nil},
		{"16,66 baja a 16", 50000, 300000, 16, nil},
		{"menos de 1 da 0", 99, 10000, 0, nil},
		{"ahorro cero", 0, 10000, 0, nil},
		{"ahorro negativo trunca hacia cero", -150, 10000, -1, nil},
		{"antes cero", 10, 0, 0, dinero.ErrDivisorInvalido},
		{"antes negativo", 10, -5, 0, dinero.ErrDivisorInvalido},
		{"desborde", dinero.Centavos(math.MaxInt64), 1, 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.PorcentajeHaciaAbajo(c.ahorro, c.antes)
			if !errors.Is(err, c.err) || got != c.quiero {
				t.Fatalf("got %d, %v; quiero %d, %v", got, err, c.quiero, c.err)
			}
		})
	}
}

// RF-16: el precio de cada unidad de una oferta por cantidad, mitad lejos de cero.
func TestPrecioCadaUna(t *testing.T) {
	casos := []struct {
		nombre string
		precio dinero.Centavos
		n      int64
		quiero dinero.Centavos
		err    error
	}{
		{"exacto", 250000, 2, 125000, nil},
		{"un tercio redondea abajo", 100000, 3, 33333, nil},
		{"dos tercios redondea arriba", 200000, 3, 66667, nil},
		{"mitad exacta va hacia arriba", 5, 2, 3, nil},
		{"n uno", 777, 1, 777, nil},
		{"precio cero", 0, 3, 0, nil},
		{"n cero", 100, 0, 0, dinero.ErrDivisorInvalido},
		{"n negativo", 100, -2, 0, dinero.ErrDivisorInvalido},
		{"precio negativo", -100, 2, 0, dinero.ErrPrecioInvalido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.PrecioCadaUna(c.precio, c.n)
			if !errors.Is(err, c.err) || got != c.quiero {
				t.Fatalf("got %d, %v; quiero %d, %v", got, err, c.quiero, c.err)
			}
		})
	}
}

// RF-16: precio por kilo o litro y por 100 g o ml, una sola división cada uno.
func TestPrecioPorMedida(t *testing.T) {
	casos := []struct {
		nombre          string
		precio          dinero.Centavos
		medida          int64
		porMil, porCien dinero.Centavos
		err             error
	}{
		{"3 por $2.500 de 500 g", 250000, 1500, 166667, 16667, nil},
		{"1 L a $1.200", 120000, 1000, 120000, 12000, nil},
		{"pesable: medida 1000 da el mismo precio por kg", 800000, 1000, 800000, 80000, nil},
		{"250 g a $1.000", 100000, 250, 400000, 40000, nil},
		{"mitad lejos de cero", 1, 4000, 0, 0, nil},
		{"medida cero", 100, 0, 0, 0, dinero.ErrDivisorInvalido},
		{"medida negativa", 100, -1, 0, 0, dinero.ErrDivisorInvalido},
		{"precio negativo", -100, 1000, 0, 0, dinero.ErrPrecioInvalido},
		{"desborde", dinero.Centavos(math.MaxInt64), 1, 0, 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.PrecioPorMedida(c.precio, c.medida)
			if !errors.Is(err, c.err) || got.PorMil != c.porMil || got.PorCien != c.porCien {
				t.Fatalf("got %+v, %v; quiero %d y %d, %v", got, err, c.porMil, c.porCien, c.err)
			}
		})
	}
}
