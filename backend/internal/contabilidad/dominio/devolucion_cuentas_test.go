package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-33, RF-24 (auditoría 2026-12-22, M4): con el mismo medio en dos cuentas, el reintegro sale de la que corresponde.
func TestRepartirDevolucion(t *testing.T) {
	type P = dominio.PagoDevolvible
	type C = dominio.ParteCuenta
	dos := []P{{"QR", 1, 71, 600}, {"QR", 2, 72, 400}, {"TARJETA", 3, 73, 500}}
	mixto := []P{{"QR", 1, 71, 600}, {"QR", 2, 0, 400}}
	for _, k := range []struct {
		nombre   string
		tramo    dominio.TramoDevolucion
		pagos    []P
		devuelto map[int64]dinero.Centavos
		quiero   []C
	}{
		{"una sola cuenta", dominio.TramoDevolucion{Medio: "TARJETA", MontoCentavos: 200}, dos, nil, []C{{3, 200}}},
		{"dos cuentas, total", dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 1000}, dos, nil, []C{{1, 600}, {2, 400}}},
		{"parcial", dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 700}, dos, nil, []C{{1, 600}, {2, 100}}},
		{"con algo ya devuelto", dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 500}, dos, map[int64]dinero.Centavos{1: 500}, []C{{1, 100}, {2, 400}}},
		{"factura elegida", dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 300, ComprobanteID: 72}, dos, nil, []C{{2, 300}}},
		{"factura elegida, por más que su cuenta", dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 1000, ComprobanteID: 72}, dos, nil, []C{{2, 400}, {1, 600}}},
		{"sin nota de crédito", dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 300, SinNotaCredito: true}, mixto, nil, []C{{2, 300}}},
		{"dos pagos en la misma cuenta", dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 900}, []P{{"QR", 1, 0, 500}, {"QR", 1, 0, 400}}, nil, []C{{1, 900}}},
		{"devoluciones viejas mal anotadas", dominio.TramoDevolucion{Medio: "QR", MontoCentavos: 300}, dos, map[int64]dinero.Centavos{2: 700}, []C{{1, 300}}},
		{"sin pagos de ese medio", dominio.TramoDevolucion{Medio: "TRANSFERENCIA", MontoCentavos: 300}, dos, nil, nil},
	} {
		if got := dominio.RepartirDevolucion(k.tramo, k.pagos, k.devuelto); !slices.Equal(got, k.quiero) {
			t.Errorf("%s = %v; quiero %v", k.nombre, got, k.quiero)
		}
	}
}
