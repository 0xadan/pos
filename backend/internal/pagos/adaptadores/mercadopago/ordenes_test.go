// RF-07, RF-08, RN-03, RNF-04 @PC-2: adaptador real de OrdenesMP contra
// httptest (nunca la API real). T-PC2-03, tanda 2.
package mercadopago_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/mercadopago"
	"pos/backend/internal/pagos/dominio"
)

var _ dominio.OrdenesMP = (*mercadopago.Cliente)(nil)

var pedidoQR = dominio.PedidoOrdenQR{
	ClaveIdempotencia: "11111111-2222-4333-8444-555555555555",
	ReferenciaExterna: "venta-7-1",
	ExternalPosID:     "CAJA1",
	Monto:             123450,
	Vencimiento:       10 * time.Minute,
}

const ordenPagada = `{"id":"ORD1","external_reference":"venta-7-1","status":"processed","total_amount":"1234.50",
	"transactions":{"payments":[{"id":"PAY1","amount":"1234.50","status":"processed"}]}}`

func ordenes(t *testing.T, h http.HandlerFunc) *mercadopago.Cliente {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+centinela || strings.Contains(r.URL.String(), centinela) {
			t.Error("el token tiene que viajar solo en Authorization")
		}
		h(w, r)
	}))
	t.Cleanup(s.Close)
	return mercadopago.Nuevo(s.URL, 0)
}

func TestCrearOrdenQR_EstaticoYRepetible_RN03(t *testing.T) {
	var cuerpos []string
	c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/orders" {
			t.Errorf("pedido %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("X-Idempotency-Key") != pedidoQR.ClaveIdempotencia {
			t.Errorf("X-Idempotency-Key = %q", r.Header.Get("X-Idempotency-Key"))
		}
		b, _ := io.ReadAll(r.Body)
		if bytes.Contains(b, []byte(centinela)) {
			t.Error("el token viaja en el cuerpo")
		}
		cuerpos = append(cuerpos, string(b))
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"ORD1","external_reference":"venta-7-1","status":"created","total_amount":"1234.50"}`))
	})
	for range 2 {
		o, err := c.CrearOrdenQR(t.Context(), centinela, pedidoQR)
		quiero := dominio.OrdenMP{ID: "ORD1", ReferenciaExterna: "venta-7-1", Status: "created", Monto: 123450}
		if err != nil || o != quiero {
			t.Fatalf("orden = %+v, %v; quiero %+v", o, err, quiero)
		}
	}
	if len(cuerpos) != 2 || cuerpos[0] != cuerpos[1] {
		t.Fatalf("misma clave, mismo cuerpo: %q", cuerpos)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(cuerpos[0]), &got); err != nil {
		t.Fatal(err)
	}
	var quiero map[string]any
	_ = json.Unmarshal([]byte(`{"type":"qr","external_reference":"venta-7-1","total_amount":"1234.50",
		"expiration_time":"PT600S","config":{"qr":{"external_pos_id":"CAJA1","mode":"static"}},
		"transactions":{"payments":[{"amount":"1234.50"}]}}`), &quiero)
	for k, v := range quiero {
		if !reflect.DeepEqual(got[k], v) {
			t.Errorf("%s = %v; quiero %v", k, got[k], v)
		}
	}
}

func TestConsultarYCancelarOrden_RF08(t *testing.T) {
	c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/orders/ORD1":
		case "POST /v1/orders/ORD1/cancel":
			if r.Header.Get("X-Idempotency-Key") != "clave-cancel" {
				t.Errorf("X-Idempotency-Key = %q", r.Header.Get("X-Idempotency-Key"))
			}
		default:
			t.Errorf("pedido %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(ordenPagada))
	})
	o, err := c.ConsultarOrden(t.Context(), centinela, "ORD1")
	quiero := dominio.OrdenMP{ID: "ORD1", ReferenciaExterna: "venta-7-1", Status: "processed", PagoID: "PAY1", Monto: 123450}
	if err != nil || o != quiero {
		t.Fatalf("orden = %+v, %v; quiero %+v", o, err, quiero)
	}
	if err := c.CancelarOrden(t.Context(), centinela, "ORD1", "clave-cancel"); err != nil {
		t.Fatal(err)
	}
}

func TestOrdenes_ErroresTipadosSinFiltrarElToken_RNF04(t *testing.T) {
	var logs bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	crear := func(c *mercadopago.Cliente) error {
		_, err := c.CrearOrdenQR(context.Background(), centinela, pedidoQR)
		return err
	}
	cancelar := func(c *mercadopago.Cliente) error {
		return c.CancelarOrden(context.Background(), centinela, "ORD1", "k")
	}
	consultar := func(c *mercadopago.Cliente) error {
		_, err := c.ConsultarOrden(context.Background(), centinela, "ORD1")
		return err
	}
	casos := []struct {
		nombre string
		codigo int
		cuerpo string
		llamar func(*mercadopago.Cliente) error
		quiero error
	}{
		{"401", 401, "{}", crear, dominio.ErrMPTokenRechazado},
		{"403", 403, "{}", consultar, dominio.ErrMPTokenRechazado},
		{"429", 429, "{}", consultar, dominio.ErrMPSinConexion},
		{"500", 500, "{}", crear, dominio.ErrMPSinConexion},
		{"respuesta ilegible", 200, "<html>", consultar, dominio.ErrMPSinConexion},
		{"importe con tres decimales", 200, `{"id":"ORD1","status":"created","total_amount":"1.005"}`, consultar, dominio.ErrMPSinConexion},
		{"400 al crear", 400, `{"errors":[{"code":"invalid_properties"}]}`, crear, dominio.ErrOrdenMPRechazada},
		{"clave usada", 409, `{"errors":[{"code":"idempotency_key_already_used"}]}`, crear, dominio.ErrOrdenMPClaveUsada},
		{"ya cancelada", 409, `{"errors":[{"code":"order_already_canceled"}]}`, cancelar, dominio.ErrOrdenMPYaCancelada},
		{"bloqueada", 409, `{"errors":[{"code":"instore_order_locked_error"}]}`, cancelar, dominio.ErrOrdenMPBloqueada},
		{"bloqueada 423", 423, `{}`, cancelar, dominio.ErrOrdenMPBloqueada},
		// H3: un 409 que no se reconoce no dice que la orden no exista.
		{"409 genérico", 409, `{}`, crear, dominio.ErrMPSinConexion},
	}
	for _, c := range casos {
		err := c.llamar(ordenes(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(c.codigo)
			_, _ = w.Write([]byte(c.cuerpo))
		}))
		if !errors.Is(err, c.quiero) {
			t.Errorf("%s: err = %v; quiero %v", c.nombre, err, c.quiero)
		}
		if err != nil && strings.Contains(err.Error(), centinela) {
			t.Errorf("%s: el error lleva el token", c.nombre)
		}
	}
	if strings.Contains(logs.String(), centinela) {
		t.Error("el token quedó en los logs")
	}
}

func TestOrdenes_SinRedireccionesYConTiempoMaximo_RNF04(t *testing.T) {
	var seguidas atomic.Int32
	destino := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { seguidas.Add(1) }))
	t.Cleanup(destino.Close)
	c := ordenes(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, destino.URL, http.StatusTemporaryRedirect)
	})
	if _, err := c.CrearOrdenQR(t.Context(), centinela, pedidoQR); !errors.Is(err, dominio.ErrMPSinConexion) || seguidas.Load() != 0 {
		t.Errorf("redirección: err = %v, seguidas = %d", err, seguidas.Load())
	}

	soltar := make(chan struct{})
	lento := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-soltar }))
	t.Cleanup(func() { close(soltar); lento.Close() })
	if _, err := mercadopago.Nuevo(lento.URL, 50*time.Millisecond).ConsultarOrden(t.Context(), centinela, "ORD1"); !errors.Is(err, dominio.ErrMPSinConexion) {
		t.Errorf("timeout: err = %v", err)
	}
}
