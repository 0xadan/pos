// RN-09 dec. 12 @PC-3 (T-PC3-05, tanda 2b): el repartidor propaga tope_centavos de VentaConfirmada a
// VentaFacturacionPedida: valor, 0 (tope apagado, distinto de ausente) y ausente (evento viejo).
package servicio_test

import (
	"encoding/json"
	"testing"

	"pos/backend/internal/pos/servicio"
)

func TestRepartidor_PropagaTopeCentavos(t *testing.T) {
	casos := []struct {
		nombre   string
		extra    map[string]any
		presente bool
		valor    float64
	}{
		{"valor 1.000.000.000", map[string]any{"tope_centavos": 1_000_000_000}, true, 1_000_000_000},
		{"cero: tope apagado, no se omite", map[string]any{"tope_centavos": 0}, true, 0},
		{"ausente: evento viejo", nil, false, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoCobro(t)
			e.registrarRepartidor(nil)
			p := map[string]any{"venta_id": 77, "numero_ticket": 77, "turno_id": 1, "dispositivo_id": 1, "imprimir": false,
				"abrir_cajon": false, "facturar_manual": false, "politica": "digitales", "confirmada_en": e.reloj.Ahora()}
			for k, v := range c.extra {
				p[k] = v
			}
			e.publicarCrudo(servicio.EventoVentaConfirmada, p)
			if !e.procesar() {
				t.Fatal("no procesó VentaConfirmada")
			}
			fs := e.filasOutbox(servicio.EventoVentaFacturacionPedida)
			if len(fs) != 1 {
				t.Fatalf("VentaFacturacionPedida = %d; quiero 1", len(fs))
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(fs[0].Payload), &got); err != nil {
				t.Fatal(err)
			}
			v, ok := got["tope_centavos"]
			if ok != c.presente || (ok && v.(float64) != c.valor) {
				t.Fatalf("tope_centavos = %v (presente %v); quiero %v (presente %v)", v, ok, c.valor, c.presente)
			}
		})
	}
}
