// RF-53, RF-07, RN-03, RN-12, RN-14, RNF-04, RNF-13, CP-22 @PC-2: adaptador real
// de TerminalTarjeta para Mercado Pago Point (Orders API) contra httptest
// (nunca la API real). T-PC2-06, tanda 1.
package mercadopago_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/mercadopago"
	"pos/backend/internal/pagos/dominio"
)

var _ dominio.TerminalTarjeta = (*mercadopago.Cliente)(nil)

func strPtr(s string) *string { return &s }

func pedidoPointBase() dominio.PedidoTerminalCobro {
	return dominio.PedidoTerminalCobro{
		ClaveIdempotencia: "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		CuentaCobroID:     3,
		TerminalID:        strPtr("PAX_A910__SMARTPOS123"),
		MontoCentavos:     123_450,
		Token:             centinela,
		ReferenciaExterna: "venta-7-1",
		Descripcion:       "Venta #7",
		Vencimiento:       15 * time.Minute,
	}
}

// RF-53, RN-03, RNF-04, RNF-13: POST /v1/orders con type:"point",
// config.point.terminal_id, transactions.payments[0].amount y sin filtrar token.
func TestPoint_Cobrar_RF53_RNF13(t *testing.T) {
	logs := capturarLog(t)
	var cuerpoCrudo []byte
	c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/orders" {
			t.Errorf("pedido %s %s; quiero POST /v1/orders", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Idempotency-Key"); got != pedidoPointBase().ClaveIdempotencia {
			t.Errorf("X-Idempotency-Key = %q", got)
		}
		var err error
		cuerpoCrudo, err = io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(cuerpoCrudo, []byte(centinela)) {
			t.Error("el token viaja en el cuerpo")
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"ORD_PT_1","external_reference":"venta-7-1","status":"created","transactions":{"payments":[{"id":"PAY_PT_1","amount":"1234.50","status":"created"}]}}`))
	})

	resp, err := c.Cobrar(t.Context(), pedidoPointBase())
	if err != nil {
		t.Fatalf("Cobrar: %v", err)
	}
	if resp.Estado != dominio.TerminalPendiente || resp.OrdenID != "ORD_PT_1" || resp.StatusMP != "created" {
		t.Errorf("resp = %+v; quiero PENDIENTE, ORD_PT_1, created", resp)
	}
	if strings.Contains(logs.String(), centinela) {
		t.Error("el token quedó en los logs")
	}

	var body struct {
		Type              string `json:"type"`
		ExternalReference string `json:"external_reference"`
		ExpirationTime    string `json:"expiration_time"`
		Config            struct {
			Point struct {
				TerminalID string `json:"terminal_id"`
			} `json:"point"`
		} `json:"config"`
		Transactions struct {
			Payments []struct {
				Amount string `json:"amount"`
			} `json:"payments"`
		} `json:"transactions"`
	}
	if err := json.Unmarshal(cuerpoCrudo, &body); err != nil {
		t.Fatalf("body JSON: %v", err)
	}
	if body.Type != "point" || body.ExternalReference != "venta-7-1" {
		t.Errorf("type=%q ref=%q", body.Type, body.ExternalReference)
	}
	if body.ExpirationTime != "PT15M" && body.ExpirationTime != "PT900S" {
		t.Errorf("expiration_time = %q; quiero PT15M o PT900S", body.ExpirationTime)
	}
	if body.Config.Point.TerminalID != "PAX_A910__SMARTPOS123" {
		t.Errorf("terminal_id = %q", body.Config.Point.TerminalID)
	}
	if len(body.Transactions.Payments) != 1 || body.Transactions.Payments[0].Amount != "1234.50" {
		t.Errorf("payments = %+v", body.Transactions.Payments)
	}
}

// RF-53, RNF-13: errores tipados 409 already_queued_order_for_terminal -> ErrTerminalOcupada,
// 429 con Retry-After -> LimiteMP y falta de TerminalID sin llamada HTTP.
func TestPoint_CobrarErrores_409Y429(t *testing.T) {
	t.Run("sin terminal_id rechaza sin llamar HTTP", func(t *testing.T) {
		c := ordenes(t, func(http.ResponseWriter, *http.Request) {
			t.Fatal("no debía llamar HTTP sin TerminalID")
		})
		ped := pedidoPointBase()
		ped.TerminalID = nil
		if _, err := c.Cobrar(t.Context(), ped); err == nil {
			t.Error("err = nil; quiero error por falta de TerminalID")
		}
	})

	t.Run("409 already_queued_order_for_terminal -> ErrTerminalOcupada", func(t *testing.T) {
		c := ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"errors":[{"code":"already_queued_order_for_terminal","message":"Terminal ocupado"}]}`))
		})
		_, err := c.Cobrar(t.Context(), pedidoPointBase())
		if !errors.Is(err, dominio.ErrTerminalOcupada) {
			t.Fatalf("err = %v; quiero ErrTerminalOcupada", err)
		}
	})

	t.Run("429 con Retry-After -> LimiteMP", func(t *testing.T) {
		c := ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "5")
			w.WriteHeader(http.StatusTooManyRequests)
		})
		_, err := c.Cobrar(t.Context(), pedidoPointBase())
		if !errors.Is(err, dominio.ErrMPLimite) {
			t.Fatalf("err = %v; quiero ErrMPLimite", err)
		}
		l, ok := errors.AsType[*dominio.LimiteMP](err)
		if !ok || l.Espera != 5*time.Second {
			t.Errorf("LimiteMP = %+v, %v; quiero Espera 5s", l, ok)
		}
	})
}

// RF-53, RN-12, RN-14, CP-22: Consultar mapea todos los estados de MP Orders y
// ante falta de OrdenID reintenta POST /v1/orders con igual X-Idempotency-Key y body.
func TestPoint_Consultar_EstadosYReintentoIdempotente_CP22(t *testing.T) {
	casos := []struct {
		nombre        string
		cuerpo        string
		wantEstado    dominio.EstadoTerminal
		wantNoPendApr bool
		wantStatusMP  string
		wantPagoID    string
		wantAccion    bool
		wantMarca     string
		wantCuotas    int
		wantMonto     int64
	}{
		{
			nombre:       "created",
			cuerpo:       `{"id":"ORD_PT_1","status":"created"}`,
			wantEstado:   dominio.TerminalPendiente,
			wantStatusMP: "created",
		},
		{
			nombre:       "at_terminal",
			cuerpo:       `{"id":"ORD_PT_1","status":"at_terminal"}`,
			wantEstado:   dominio.TerminalPendiente,
			wantStatusMP: "at_terminal",
		},
		{
			nombre:       "processed con pago y tarjeta",
			cuerpo:       `{"id":"ORD_PT_1","status":"processed","transactions":{"payments":[{"id":"PAY_PT_1","amount":"1234.50","status":"processed","payment_method":{"id":"visa","type":"credit_card","installments":3}}]}}`,
			wantEstado:   dominio.TerminalAprobado,
			wantStatusMP: "processed",
			wantPagoID:   "PAY_PT_1",
			wantMarca:    "visa",
			wantCuotas:   3,
			wantMonto:    123_450,
		},
		{
			nombre:       "failed",
			cuerpo:       `{"id":"ORD_PT_1","status":"failed"}`,
			wantEstado:   dominio.TerminalRechazado,
			wantStatusMP: "failed",
		},
		{
			nombre:       "canceled",
			cuerpo:       `{"id":"ORD_PT_1","status":"canceled"}`,
			wantEstado:   dominio.TerminalCancelado,
			wantStatusMP: "canceled",
		},
		{
			nombre:        "expired",
			cuerpo:        `{"id":"ORD_PT_1","status":"expired"}`,
			wantNoPendApr: true,
			wantStatusMP:  "expired",
		},
		{
			nombre:       "action_required",
			cuerpo:       `{"id":"ORD_PT_1","status":"action_required"}`,
			wantEstado:   dominio.TerminalPendiente,
			wantStatusMP: "action_required",
			wantAccion:   true,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.Path != "/v1/orders/ORD_PT_1" {
					t.Errorf("pedido %s %s; quiero GET /v1/orders/ORD_PT_1", r.Method, r.URL.Path)
				}
				_, _ = w.Write([]byte(tc.cuerpo))
			})
			resp, err := c.Consultar(t.Context(), dominio.PedidoTerminalEstado{
				CuentaCobroID:     3,
				OrdenID:           "ORD_PT_1",
				ClaveIdempotencia: pedidoPointBase().ClaveIdempotencia,
				Token:             centinela,
			})
			if err != nil {
				t.Fatalf("Consultar: %v", err)
			}
			if tc.wantNoPendApr {
				if resp.Estado == dominio.TerminalAprobado || resp.Estado == dominio.TerminalPendiente {
					t.Errorf("estado = %s; expired no puede ser APROBADO ni PENDIENTE", resp.Estado)
				}
			} else if resp.Estado != tc.wantEstado {
				t.Errorf("Estado = %s; quiero %s", resp.Estado, tc.wantEstado)
			}
			if resp.StatusMP != tc.wantStatusMP || resp.PagoID != tc.wantPagoID || resp.RequiereAccion != tc.wantAccion {
				t.Errorf("resp = %+v; quiero status=%q pago=%q accion=%v", resp, tc.wantStatusMP, tc.wantPagoID, tc.wantAccion)
			}
			if tc.wantMarca != "" && resp.MarcaTarjeta != tc.wantMarca {
				t.Errorf("MarcaTarjeta = %q; quiero %q", resp.MarcaTarjeta, tc.wantMarca)
			}
			if tc.wantCuotas != 0 && resp.Cuotas != tc.wantCuotas {
				t.Errorf("Cuotas = %d; quiero %d", resp.Cuotas, tc.wantCuotas)
			}
			if tc.wantMonto != 0 && int64(resp.MontoCentavos) != tc.wantMonto {
				t.Errorf("MontoCentavos = %d; quiero %d", resp.MontoCentavos, tc.wantMonto)
			}
		})
	}

	t.Run("CP-22 sin OrdenID reintenta POST idempotente y recupera aprobación", func(t *testing.T) {
		ped := pedidoPointBase()
		c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/v1/orders" {
				t.Errorf("pedido %s %s; quiero POST /v1/orders", r.Method, r.URL.Path)
			}
			if r.Header.Get("X-Idempotency-Key") != ped.ClaveIdempotencia {
				t.Errorf("X-Idempotency-Key = %q", r.Header.Get("X-Idempotency-Key"))
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"ORD_PT_1","status":"processed","transactions":{"payments":[{"id":"PAY_PT_1","amount":"1234.50","status":"processed"}]}}`))
		})
		resp, err := c.Consultar(t.Context(), dominio.PedidoTerminalEstado{
			CuentaCobroID:     3,
			OrdenID:           "",
			ClaveIdempotencia: ped.ClaveIdempotencia,
			Token:             centinela,
			PedidoOriginal:    &ped,
		})
		if err != nil {
			t.Fatalf("Consultar(sin OrdenID): %v", err)
		}
		if resp.Estado != dominio.TerminalAprobado || resp.OrdenID != "ORD_PT_1" || resp.PagoID != "PAY_PT_1" || resp.MontoCentavos != 123_450 {
			t.Errorf("resp = %+v; quiero APROBADO con ORD_PT_1, PAY_PT_1 y 123450", resp)
		}
	})

	t.Run("processed sin amount deja MontoCentavos en 0 y con amount inválido falla", func(t *testing.T) {
		cSinMonto := ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"id":"ORD_PT_1","status":"processed","transactions":{"payments":[{"id":"PAY_PT_1","status":"processed"}]}}`))
		})
		resp, err := cSinMonto.Consultar(t.Context(), dominio.PedidoTerminalEstado{
			CuentaCobroID: 3, OrdenID: "ORD_PT_1", ClaveIdempotencia: "c1", Token: centinela,
		})
		if err != nil || resp.MontoCentavos != 0 {
			t.Fatalf("sin amount = %+v, %v; quiero MontoCentavos=0", resp, err)
		}

		cIlegible := ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"id":"ORD_PT_1","status":"processed","transactions":{"payments":[{"id":"PAY_PT_1","amount":"no-valido","status":"processed"}]}}`))
		})
		if _, err := cIlegible.Consultar(t.Context(), dominio.PedidoTerminalEstado{
			CuentaCobroID: 3, OrdenID: "ORD_PT_1", ClaveIdempotencia: "c2", Token: centinela,
		}); !errors.Is(err, dominio.ErrMPSinConexion) {
			t.Fatalf("amount inválido: err = %v; quiero ErrMPSinConexion", err)
		}
	})

	t.Run("sin OrdenID con 423 resource_locked devuelve ErrOrdenMPBloqueada", func(t *testing.T) {
		ped := pedidoPointBase()
		c := ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusLocked)
			_, _ = w.Write([]byte(`{"errors":[{"code":"resource_locked"}]}`))
		})
		_, err := c.Consultar(t.Context(), dominio.PedidoTerminalEstado{
			CuentaCobroID:     3,
			ClaveIdempotencia: ped.ClaveIdempotencia,
			Token:             centinela,
			PedidoOriginal:    &ped,
		})
		if !errors.Is(err, dominio.ErrOrdenMPBloqueada) {
			t.Errorf("err = %v; quiero ErrOrdenMPBloqueada", err)
		}
	})
}

// RF-53, RN-03: Cancelar envía POST /v1/orders/{id}/cancel con X-Idempotency-Key
// y x-allow-cancelable-status: at_terminal; soporta 200 y 202 Accepted.
func TestPoint_Cancelar_200Y202_RF53(t *testing.T) {
	t.Run("200 OK cancelado", func(t *testing.T) {
		c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/v1/orders/ORD_PT_1/cancel" {
				t.Errorf("pedido %s %s", r.Method, r.URL.Path)
			}
			if r.Header.Get("X-Idempotency-Key") != "clave-cancel-1" {
				t.Errorf("X-Idempotency-Key = %q", r.Header.Get("X-Idempotency-Key"))
			}
			if r.Header.Get("X-Allow-Cancelable-Status") != "at_terminal" {
				t.Errorf("x-allow-cancelable-status = %q; quiero at_terminal", r.Header.Get("X-Allow-Cancelable-Status"))
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"ORD_PT_1","status":"canceled"}`))
		})
		resp, err := c.Cancelar(t.Context(), dominio.PedidoTerminalEstado{
			CuentaCobroID:     3,
			OrdenID:           "ORD_PT_1",
			ClaveIdempotencia: "clave-cancel-1",
			Token:             centinela,
		})
		if err != nil {
			t.Fatalf("Cancelar: %v", err)
		}
		if resp.Estado != dominio.TerminalCancelado || resp.CancelacionPendiente || resp.StatusMP != "canceled" {
			t.Errorf("resp = %+v", resp)
		}
	})

	t.Run("202 Accepted cancelación pendiente", func(t *testing.T) {
		c := ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"id":"ORD_PT_1","status":"at_terminal","status_detail":"cancellation_requested"}`))
		})
		resp, err := c.Cancelar(t.Context(), dominio.PedidoTerminalEstado{
			CuentaCobroID:     3,
			OrdenID:           "ORD_PT_1",
			ClaveIdempotencia: "clave-cancel-2",
			Token:             centinela,
		})
		if err != nil {
			t.Fatalf("Cancelar 202: %v", err)
		}
		if resp.Estado != dominio.TerminalPendiente || !resp.CancelacionPendiente {
			t.Errorf("resp = %+v; quiero PENDIENTE con CancelacionPendiente=true", resp)
		}
	})

	t.Run("409 cannot_cancel_order devuelve error", func(t *testing.T) {
		c := ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"errors":[{"code":"cannot_cancel_order"}]}`))
		})
		_, err := c.Cancelar(t.Context(), dominio.PedidoTerminalEstado{
			CuentaCobroID:     3,
			OrdenID:           "ORD_PT_1",
			ClaveIdempotencia: "clave-cancel-3",
			Token:             centinela,
		})
		if err == nil {
			t.Error("err = nil; quiero error ante cannot_cancel_order")
		}
	})
}

// RF-53, RNF-13: Devolver envía POST /v1/orders/{id}/refund total (sin body)
// y parcial (con transactions).
func TestPoint_Devolver_TotalYParcial_RF53(t *testing.T) {
	t.Run("devolución total sin body", func(t *testing.T) {
		c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/v1/orders/ORD_PT_1/refund" {
				t.Errorf("pedido %s %s", r.Method, r.URL.Path)
			}
			if r.Header.Get("X-Idempotency-Key") != "dev-total-1" {
				t.Errorf("X-Idempotency-Key = %q", r.Header.Get("X-Idempotency-Key"))
			}
			b, _ := io.ReadAll(r.Body)
			if len(bytes.TrimSpace(b)) != 0 {
				t.Errorf("devolución total debe ir sin body; llegó %q", string(b))
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"ORD_PT_1","status":"refunded"}`))
		})
		resp, err := c.Devolver(t.Context(), dominio.PedidoTerminalDevolucion{
			ClaveIdempotencia: "dev-total-1",
			CuentaCobroID:     3,
			OrdenID:           "ORD_PT_1",
			Token:             centinela,
		})
		if err != nil || resp.Estado != dominio.TerminalDevuelto {
			t.Fatalf("Devolver total = %+v, %v", resp, err)
		}
	})

	t.Run("devolución parcial con transactions", func(t *testing.T) {
		var body struct {
			Transactions []struct {
				ID     string `json:"id"`
				Amount string `json:"amount"`
			} `json:"transactions"`
		}
		c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/v1/orders/ORD_PT_1/refund" {
				t.Errorf("pedido %s %s", r.Method, r.URL.Path)
			}
			if r.Header.Get("X-Idempotency-Key") != "dev-parcial-1" {
				t.Errorf("X-Idempotency-Key = %q", r.Header.Get("X-Idempotency-Key"))
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"ORD_PT_1","status":"processed"}`))
		})
		resp, err := c.Devolver(t.Context(), dominio.PedidoTerminalDevolucion{
			ClaveIdempotencia: "dev-parcial-1",
			CuentaCobroID:     3,
			OrdenID:           "ORD_PT_1",
			Token:             centinela,
			MontoCentavos:     50_000,
			IDExternoOriginal: strPtr("PAY_PT_1"),
		})
		if err != nil || resp.Estado != dominio.TerminalDevuelto {
			t.Fatalf("Devolver parcial = %+v, %v", resp, err)
		}
		if len(body.Transactions) != 1 || body.Transactions[0].ID != "PAY_PT_1" || body.Transactions[0].Amount != "500.00" {
			t.Errorf("transactions = %+v", body.Transactions)
		}
	})
}

// RF-33: un 202 del refund es un pedido aceptado; sin «refunded» no está devuelta.
func TestPoint_Devolver_202NoEsDevuelta(t *testing.T) {
	for _, c := range []struct {
		status string
		quiero dominio.EstadoTerminal
	}{{"processed", dominio.TerminalPendiente}, {"refunded", dominio.TerminalDevuelto}} {
		cli := ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(`{"id":"ORD_PT_1","status":"` + c.status + `"}`))
		})
		r, err := cli.Devolver(t.Context(), dominio.PedidoTerminalDevolucion{ClaveIdempotencia: "d", OrdenID: "ORD_PT_1", Token: centinela})
		if err != nil || r.Estado != c.quiero {
			t.Fatalf("202 %s = %+v, %v; quiero %v", c.status, r, err, c.quiero)
		}
	}
}
