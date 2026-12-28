// RF-53, RN-14, CP-85, CP-22 (propuesta 0127, T-NUE-131): las cuotas elegidas viajan en la orden Point.
package mercadopago_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/pagos/dominio"
)

func cuerpoPoint(t *testing.T, enviar func(dominio.TerminalTarjeta, dominio.PedidoTerminalCobro) error, cuotas int) string {
	t.Helper()
	var cuerpo string
	c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		cuerpo = string(b)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"ORD_PT_1","status":"created"}`))
	})
	p := pedidoPointBase()
	p.Cuotas = cuotas
	if err := enviar(c, p); err != nil {
		t.Fatal(err)
	}
	return cuerpo
}

func TestPoint_CobrarConCuotas_CP85(t *testing.T) {
	cobrar := func(tt dominio.TerminalTarjeta, p dominio.PedidoTerminalCobro) error {
		_, err := tt.Cobrar(t.Context(), p)
		return err
	}
	var body struct {
		Config struct {
			PaymentMethod map[string]any `json:"payment_method"`
		} `json:"config"`
	}
	tres := cuerpoPoint(t, cobrar, 3)
	if err := json.Unmarshal([]byte(tres), &body); err != nil {
		t.Fatal(err)
	}
	pm := body.Config.PaymentMethod
	if len(pm) != 3 || pm["default_type"] != "credit_card" || pm["default_installments"] != float64(3) || pm["installments_cost"] != "seller" {
		t.Errorf("payment_method = %v; quiero credit_card, 3 cuotas y costo del local", pm)
	}
	// Con 1 cuota (o sin dato) no se fija nada, así sigue entrando el débito.
	for _, n := range []int{0, 1} {
		if c := cuerpoPoint(t, cobrar, n); strings.Contains(c, "payment_method") {
			t.Errorf("con %d cuotas el pedido fija el medio: %s", n, c)
		}
	}
	// CP-22, RN-14: recuperar la orden repite el pedido entero, igual byte a byte.
	recuperar := func(tt dominio.TerminalTarjeta, p dominio.PedidoTerminalCobro) error {
		_, err := tt.Consultar(t.Context(), dominio.PedidoTerminalEstado{Token: centinela, PedidoOriginal: &p})
		return err
	}
	if otra := cuerpoPoint(t, recuperar, 3); otra != tres {
		t.Errorf("el pedido repetido cambió:\n%s\n%s", tres, otra)
	}
}

func TestPoint_CuotasInformadas_CP85(t *testing.T) {
	for _, tc := range []struct {
		nombre, medio string
		quiero        int
	}{
		{"credito en 6", `{"id":"visa","type":"credit_card","installments":6}`, 6},
		{"credito sin informar", `{"id":"visa","type":"credit_card"}`, 0},
		{"debito sin informar", `{"id":"debvisa","type":"debit_card"}`, 1},
		{"debito en 1", `{"id":"debvisa","type":"debit_card","installments":1}`, 1},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			c := ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(`{"id":"O1","status":"processed","transactions":{"payments":[{"id":"P1","amount":"10.00","status":"processed","payment_method":` + tc.medio + `}]}}`))
			})
			r, err := c.Consultar(t.Context(), dominio.PedidoTerminalEstado{OrdenID: "O1", Token: centinela})
			if err != nil || r.Cuotas != tc.quiero {
				t.Fatalf("cuotas = %d, %v; quiero %d", r.Cuotas, err, tc.quiero)
			}
		})
	}
}
