package http

import (
	"encoding/json"
	"testing"

	"pos/backend/internal/pagos/dominio"
)

// RF-81, RN-23 (ADR 0084, ADR 0114), auditoría 2026-12-26 B-023: en «Elegir el cobro» la pantalla lee `factura_pedida`
// de cada candidato para decir «Factura pedida» en vez de «Todavía sin factura». Vale tanto si la pidió el Dueño a
// mano (FacturaPedida) como si la pidió el Cierre Z y el worker todavía no la procesó (FacturaEnCola).
func TestSalidaCobro_FacturaPedida_RF81_B023(t *testing.T) {
	casos := []struct {
		nombre string
		cobro  dominio.CobroRecibido
		quiere bool
	}{
		{"pedida a mano", dominio.CobroRecibido{ID: 1, Estado: dominio.CobroRecibidoARevisar, FacturaPedida: true}, true},
		{"pedida por el Cierre Z, en cola", dominio.CobroRecibido{ID: 2, Estado: dominio.CobroRecibidoRecibido, FacturaEnCola: true}, true},
		{"las dos", dominio.CobroRecibido{ID: 3, Estado: dominio.CobroRecibidoRecibido, FacturaPedida: true, FacturaEnCola: true}, true},
		{"sin pedir", dominio.CobroRecibido{ID: 4, Estado: dominio.CobroRecibidoRecibido}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			crudo, err := json.Marshal(salidaCobro(c.cobro))
			if err != nil {
				t.Fatal(err)
			}
			var campos map[string]any
			if err := json.Unmarshal(crudo, &campos); err != nil {
				t.Fatal(err)
			}
			valor, esta := campos["factura_pedida"]
			if !esta {
				t.Fatalf("falta factura_pedida en la salida: %s", crudo)
			}
			if valor != c.quiere {
				t.Fatalf("factura_pedida = %v, quiero %v", valor, c.quiere)
			}
		})
	}
}
