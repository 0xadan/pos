package servicio

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"pos/backend/internal/shared/outbox"
)

// Auditoría 2026-12-26 (B-106, MOD-03): un pedido de factura ilegible se cierra sin facturar, pero deja un renglón
// con el id y el tipo del evento, sin datos personales ni importes.
func TestFacturacion_PedidoIlegibleQuedaEnElRegistro(t *testing.T) {
	casos := []struct{ nombre, tipo, payload string }{
		{"venta: no es JSON", EventoVentaFacturacionPedida, `{`},
		{"venta: sin venta_id", EventoVentaFacturacionPedida, `{"venta":7,"politica":"DIGITALES","cuit_factura":"20111111112"}`},
		{"venta: sin política", EventoVentaFacturacionPedida, `{"venta_id":7,"tope_centavos":123456}`},
		{"cuenta: sin pago_id", EventoCobroCCFacturacionPedida, `{"pago":7,"tope_centavos":123456}`},
		{"cuenta: tipo equivocado", EventoCobroCCFacturacionPedida, `{"pago_id":"30999888"}`},
		{"cobro recibido: sin id", EventoCobroRecibidoFacturacionPedida, `{"cobro":7,"tope_centavos":123456}`},
		{"cobro recibido: no es JSON", EventoCobroRecibidoFacturacionPedida, `30999888`},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var reg bytes.Buffer
			antes := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&reg, nil)))
			t.Cleanup(func() { slog.SetDefault(antes) })

			res, err := (&ManejadorFacturacion{}).Manejar(context.Background(),
				outbox.Evento{ID: 4321, Tipo: c.tipo, Payload: []byte(c.payload)})
			if err != nil || res.Aplicar != nil || res.SeguirEn != 0 || res.Cierre != "" {
				t.Fatalf("el evento se cierra igual que antes: %+v, %v", res, err)
			}
			got := reg.String()
			for _, quiero := range []string{"level=WARN", "evento_id=4321", "evento=" + c.tipo} {
				if !strings.Contains(got, quiero) {
					t.Errorf("falta %q en el registro: %q", quiero, got)
				}
			}
			for _, no := range []string{"123456", "30999888", "20111111112"} {
				if strings.Contains(got, no) {
					t.Errorf("el registro lleva %q: %q", no, got)
				}
			}
		})
	}
}
