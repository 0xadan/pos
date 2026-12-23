// RF-66, RF-43, RF-65: ritmo de compra de un producto, concepto del pago de una compra y pedido mínimo.
package dominio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestCadaDias_RF66(t *testing.T) {
	casos := []struct {
		nombre string
		fechas []string
		quiero *int
	}{
		{"sin compras", nil, nil},
		{"una sola", []string{"2026-11-01"}, nil},
		{"la misma fecha dos veces", []string{"2026-11-01", "2026-11-01"}, nil},
		{"dos", []string{"2026-11-01", "2026-11-21"}, ptr(20)},
		{"tres desordenadas", []string{"2026-11-21", "2026-11-01", "2026-11-11"}, ptr(10)},
		{"redondea al más cercano (5/2 = 2,5 → 3)", []string{"2026-11-01", "2026-11-03", "2026-11-06"}, ptr(3)},
		{"fecha mala", []string{"2026-11-01", "ayer"}, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := dominio.CadaDias(c.fechas)
			if (got == nil) != (c.quiero == nil) || (got != nil && *got != *c.quiero) {
				t.Errorf("CadaDias(%v) = %v; quiero %v", c.fechas, got, c.quiero)
			}
		})
	}
}

func TestPorTerminar_RF66(t *testing.T) {
	m := func(n int64) *dinero.Milesimas { v := dinero.Milesimas(n); return &v }
	casos := []struct {
		nombre  string
		stock   *dinero.Milesimas
		vendido dinero.Milesimas
		quiero  bool
	}{
		{"sin control de stock", nil, 9000, false},
		{"queda más de lo vendido", m(8000), 4000, false},
		{"queda justo lo vendido", m(4000), 4000, true},
		{"queda menos", m(1000), 4000, true},
		{"sin stock y sin ventas", m(0), 0, true},
		{"stock negativo", m(-1000), 0, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.PorTerminar(c.stock, c.vendido); got != c.quiero {
				t.Errorf("PorTerminar = %v; quiero %v", got, c.quiero)
			}
		})
	}
}

func TestConceptoPagoCompra_RF43(t *testing.T) {
	n := func(s string) *string { return &s }
	largo := strings.Repeat("9", 300)
	casos := []struct {
		nombre, fecha string
		numero        *string
		quiero        string
	}{
		{"con número", "2026-12-20", n("0001-123"), "Compra del 20/12 · factura 0001-123"},
		{"sin número", "2026-12-20", nil, "Compra del 20/12"},
		{"número en blanco", "2026-01-05", n("  "), "Compra del 05/01"},
		{"número con espacios", "2026-01-05", n(" A-1 "), "Compra del 05/01 · factura A-1"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.ConceptoPagoCompra(c.fecha, c.numero); got != c.quiero {
				t.Errorf("concepto = %q; quiero %q", got, c.quiero)
			}
		})
	}
	if got := dominio.ConceptoPagoCompra("2026-12-20", &largo); len([]rune(got)) != 120 {
		t.Errorf("un número larguísimo da %d letras; quiero 120", len([]rune(got)))
	}
}

func TestValidarPedidoMinimo_RF66(t *testing.T) {
	for _, c := range []struct {
		v  dinero.Centavos
		ok bool
	}{{0, false}, {-1, false}, {1, true}, {8_000_000, true}, {dinero.MaxImporteCentavos, true}, {dinero.MaxImporteCentavos + 1, false}} {
		if err := dominio.ValidarPedidoMinimo(c.v); (err == nil) != c.ok {
			t.Errorf("ValidarPedidoMinimo(%d) = %v; ok=%v", c.v, err, c.ok)
		}
	}
}
