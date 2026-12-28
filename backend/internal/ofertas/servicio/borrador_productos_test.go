package servicio

import (
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RF-40 RN-25: el precio del borrador va al múltiplo más cercano sin pasar el descuento seguro.
func TestPrecioBorrador_RF40_RN25(t *testing.T) {
	casos := []struct {
		nombre                                   string
		normal, descuento, seguro, multiplo, out dinero.Centavos
	}{
		{"baja al más cercano dentro del piso", 100_000, 9_000, 18_000, 5_000, 90_000},
		{"el más cercano pasaba el piso: sube un múltiplo", 100_000, 9_000, 9_500, 5_000, 95_000},
		{"justo en el piso", 100_000, 9_000, 10_000, 5_000, 90_000},
		{"sin redondeo", 100_000, 9_000, 9_000, 0, 91_000},
	}
	for _, c := range casos {
		got, err := precioBorrador(c.normal, c.descuento, c.seguro, c.multiplo)
		if err != nil || got != c.out {
			t.Errorf("%s: precioBorrador = %d, %v; want %d", c.nombre, got, err, c.out)
		}
	}
}
