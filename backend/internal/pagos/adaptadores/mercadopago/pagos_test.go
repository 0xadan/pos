// ADR 0002, ADR 0031, RN-03, RNF-04 @PC-2: adaptador real de PagosMP
// (GET /v1/payments/search) contra httptest (nunca la API real). T-PC2-05, tanda 2.
package mercadopago_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/mercadopago"
	"pos/backend/internal/pagos/dominio"
)

var _ dominio.PagosMP = (*mercadopago.Cliente)(nil)

// Ventana del documento: abre a las 12:05 (hora de Buenos Aires, UTC-3) con
// 3 min antes y 5 después.
var filtroTransferencias = dominio.FiltroPagos{
	Desde: time.Date(2026, 12, 9, 15, 2, 0, 0, time.UTC),
	Hasta: time.Date(2026, 12, 9, 15, 10, 0, 0, time.UTC),
}

func pagosHTTP(t *testing.T, h http.HandlerFunc, espera time.Duration) *mercadopago.Cliente {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+centinela || strings.Contains(r.URL.String(), centinela) {
			t.Error("el token tiene que viajar solo en Authorization")
		}
		h(w, r)
	}))
	t.Cleanup(s.Close)
	return mercadopago.Nuevo(s.URL, espera)
}

func capturarLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logs bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	return &logs
}

// ADR 0002: parámetros de la búsqueda; las fechas salen en hora de Buenos Aires.
func TestBuscarPagos_Parametros_ADR0002(t *testing.T) {
	logs := capturarLog(t)
	llamadas := 0
	c := pagosHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		llamadas++
		if r.Method != http.MethodGet || r.URL.Path != "/v1/payments/search" {
			t.Errorf("pedido %s %s", r.Method, r.URL.Path)
		}
		q := r.URL.Query()
		quiero := map[string]string{
			"range": "date_created", "status": "approved", "sort": "date_created", "criteria": "desc",
			"limit": "30", "offset": "0",
			"begin_date": "2026-12-09T12:02:00.000-03:00", "end_date": "2026-12-09T12:10:00.000-03:00",
		}
		for k, v := range quiero {
			if q.Get(k) != v {
				t.Errorf("%s = %q; quiero %q", k, q.Get(k), v)
			}
		}
		if q.Has("MontoSimulado") || q.Has("monto") || q.Has("transaction_amount") {
			t.Errorf("el pedido real no envía el monto simulado: %v", q)
		}
		_, _ = w.Write([]byte(`{"paging":{"total":0,"limit":30,"offset":0},"results":[]}`))
	}, 0)
	f := filtroTransferencias
	f.MontoSimulado = 1_300_000
	pagos, err := c.BuscarPagos(t.Context(), centinela, f)
	if err != nil || len(pagos) != 0 || llamadas != 1 {
		t.Fatalf("pagos = %v, %v, llamadas = %d", pagos, err, llamadas)
	}
	if strings.Contains(logs.String(), centinela) {
		t.Error("el token quedó en los logs")
	}
}

const respuestaPagos = `{"paging":{"total":6,"limit":30,"offset":0},"results":[
 {"id":9007199254740993,"status":"approved","status_detail":"accredited","payment_type_id":"bank_transfer",
  "payment_method_id":"cvu","operation_type":"account_fund","transaction_amount":13000,
  "date_created":"2026-12-09T12:03:10.000-03:00","collector_id":100001,
  "payer":{"id":"100001","email":"dueno@ejemplo.test","first_name":"Dueño"},
  "point_of_interaction":{"transaction_data":{"e2e_id":"E1234567890123456789AB","bank_info":{"payer":{}}}}},
 {"id":1002,"status":"approved","status_detail":"accredited","payment_type_id":"bank_transfer",
  "payment_method_id":"cvu","operation_type":"account_fund","transaction_amount":13000.5,
  "date_created":"2026-12-09T12:04:00.000-03:00"},
 {"id":1.5,"status":"approved","transaction_amount":13000,"date_created":"2026-12-09T12:04:00.000-03:00"},
 {"id":"no-es-numero","status":"approved","transaction_amount":13000,"date_created":"2026-12-09T12:04:00.000-03:00"},
 {"id":1005,"status":"approved","transaction_amount":"abc","date_created":"2026-12-09T12:04:00.000-03:00"},
 {"id":1006,"status":"approved","transaction_amount":0.01,"date_created":"2026-12-09T12:06:59.000-03:00"}
]}`

// ADR 0002, RNF-12: número exacto (UseNumber), RFC3339 a UTC; un pago ilegible
// se descarta y no tira la respuesta; en account_fund payer es la propia cuenta y no se toma.
func TestBuscarPagos_Parseo(t *testing.T) {
	c := pagosHTTP(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(respuestaPagos)) }, 0)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil {
		t.Fatal(err)
	}
	quiero := []dominio.PagoMP{
		{ID: 9007199254740993, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu",
			Operacion: "account_fund", Monto: 1_300_000, Creado: time.Date(2026, 12, 9, 15, 3, 10, 0, time.UTC),
			E2EID: "E1234567890123456789AB", CollectorID: 100001},
		{ID: 1002, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu",
			Operacion: "account_fund", Monto: 1_300_050, Creado: time.Date(2026, 12, 9, 15, 4, 0, 0, time.UTC)},
		{ID: 1006, Estado: "approved", Monto: 1, Creado: time.Date(2026, 12, 9, 15, 6, 59, 0, time.UTC)},
	}
	if !reflect.DeepEqual(pagos, quiero) {
		t.Fatalf("pagos = %+v\nquiero  %+v", pagos, quiero)
	}
	if pagos[0].Creado.Location() != time.UTC {
		t.Errorf("Creado en %v; quiero UTC", pagos[0].Creado.Location())
	}
	for i := range reflect.TypeFor[dominio.PagoMP]().NumField() {
		if n := reflect.TypeFor[dominio.PagoMP]().Field(i).Name; strings.Contains(strings.ToLower(n), "payer") {
			t.Errorf("PagoMP expone %s: el pagador no se muestra", n)
		}
	}
}

// RNF-12 (F4 #1): el monto se lee exacto; con más de 2 decimales, exponente o
// signo se descarta ese pago, no la respuesta.
func TestBuscarPagos_MontoExacto_RNF12(t *testing.T) {
	cuerpo := `{"paging":{"total":4,"limit":30,"offset":0},"results":[`
	for i, m := range []string{"13000.005", "1.3E+4", "-5", "13000.50"} {
		if i > 0 {
			cuerpo += ","
		}
		cuerpo += `{"id":` + strconv.Itoa(2001+i) + `,"status":"approved","transaction_amount":` + m + `,"date_created":"2026-12-09T12:04:00.000-03:00"}`
	}
	cuerpo += `]}`
	c := pagosHTTP(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(cuerpo)) }, 0)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil || len(pagos) != 1 || pagos[0].ID != 2004 || pagos[0].Monto != 1_300_050 {
		t.Fatalf("pagos = %+v, %v; quiero solo el 2004 por 1300050", pagos, err)
	}
}

func paginaPagos(total, offset int, ids ...int) string {
	s := `{"paging":{"total":` + strconv.Itoa(total) + `,"limit":30,"offset":` + strconv.Itoa(offset) + `},"results":[`
	for i, id := range ids {
		if i > 0 {
			s += ","
		}
		s += `{"id":` + strconv.Itoa(id) + `,"status":"approved","transaction_amount":13000,"date_created":"2026-12-09T12:04:00.000-03:00"}`
	}
	return s + `]}`
}

// F4 #2: con más resultados que el límite se sigue con offset; una transferencia
// de la 2.ª página aparece.
func TestBuscarPagos_Pagina_F4(t *testing.T) {
	var offsets []string
	c := pagosHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		o := r.URL.Query().Get("offset")
		offsets = append(offsets, o)
		if o == "0" {
			ids := make([]int, 30)
			for i := range ids {
				ids[i] = 100 + i
			}
			_, _ = w.Write([]byte(paginaPagos(31, 0, ids...)))
			return
		}
		_, _ = w.Write([]byte(paginaPagos(31, 30, 5000)))
	}, 0)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil || len(pagos) != 31 || pagos[30].ID != 5000 || !reflect.DeepEqual(offsets, []string{"0", "30"}) {
		t.Fatalf("pagos = %d, %v, offsets %v", len(pagos), err, offsets)
	}
}

// F4 ronda 1 #14: si entra un pago nuevo entre páginas, el offset repite el último
// de la 1.ª al inicio de la 2.ª; se devuelve una sola vez (RN-12, CP-06).
func TestBuscarPagos_SinRepetidosEntrePaginas_F4(t *testing.T) {
	c := pagosHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("offset") == "0" {
			ids := make([]int, 30)
			for i := range ids {
				ids[i] = 100 + i
			}
			_, _ = w.Write([]byte(paginaPagos(32, 0, ids...)))
			return
		}
		_, _ = w.Write([]byte(paginaPagos(32, 30, 129, 5000)))
	}, 0)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil || len(pagos) != 31 {
		t.Fatalf("pagos = %d, %v; quiero 31 sin repetir", len(pagos), err)
	}
	vistos := map[int64]bool{}
	for _, p := range pagos {
		if vistos[p.ID] {
			t.Fatalf("id %d repetido", p.ID)
		}
		vistos[p.ID] = true
	}
}

// F4 #2: tope de 5 páginas con aviso en el log (sin datos sensibles).
func TestBuscarPagos_TopeDePaginas_F4(t *testing.T) {
	logs := capturarLog(t)
	llamadas := 0
	c := pagosHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		llamadas++
		o, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		ids := make([]int, 30)
		for i := range ids {
			ids[i] = o + i + 1
		}
		_, _ = w.Write([]byte(paginaPagos(500, o, ids...)))
	}, 0)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil || llamadas != 5 || len(pagos) != 150 {
		t.Fatalf("pagos = %d, %v, llamadas %d", len(pagos), err, llamadas)
	}
	if !strings.Contains(logs.String(), "más pagos de los que se leen") || strings.Contains(logs.String(), centinela) {
		t.Errorf("log = %s", logs)
	}
	// Auditoría 2026-12-22, M2: quien necesita todo se entera de que la lectura quedó corta.
	completa := filtroTransferencias
	completa.Completa = true
	if pagos, err := c.BuscarPagos(t.Context(), centinela, completa); !errors.Is(err, dominio.ErrMPLecturaCortada) || pagos != nil {
		t.Errorf("con Completa = %d pagos, %v; quiero ErrMPLecturaCortada", len(pagos), err)
	}
}

// F4 #2: un error en una página posterior descarta todo: no se confirma con
// una lectura parcial.
func TestBuscarPagos_ErrorEnPaginaPosterior_F4(t *testing.T) {
	c := pagosHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("offset") != "0" {
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		ids := make([]int, 30)
		for i := range ids {
			ids[i] = 100 + i
		}
		_, _ = w.Write([]byte(paginaPagos(40, 0, ids...)))
	}, 0)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if pagos != nil {
		t.Errorf("devolvió %d pagos con una página fallida", len(pagos))
	}
	if _, ok := errors.AsType[*dominio.LimiteMP](err); !ok {
		t.Errorf("err = %v; quiero LimiteMP", err)
	}
}

// ADR 0031, ADR 0002: 429 con Retry-After, token rechazado, y todo lo demás
// (5xx, timeout, JSON inválido, 400 código 2001) como sin conexión; los logs
// llevan estado y código, nunca el cuerpo ni el token.
func TestBuscarPagos_Errores_429_400(t *testing.T) {
	const cuerpoSecreto = "CUERPO-NO-LOGUEAR-7731"
	logs := capturarLog(t)
	casos := []struct {
		nombre  string
		estado  int
		cuerpo  string
		retry   string
		espera  time.Duration
		esLimit bool
		quiero  error
	}{
		{nombre: "429 con Retry-After", estado: 429, retry: "7", espera: 7 * time.Second, esLimit: true},
		{nombre: "429 sin encabezado", estado: 429, esLimit: true},
		{nombre: "401", estado: 401, quiero: dominio.ErrMPTokenRechazado},
		{nombre: "403", estado: 403, quiero: dominio.ErrMPTokenRechazado},
		{nombre: "500", estado: 500, cuerpo: cuerpoSecreto, quiero: dominio.ErrMPSinConexion},
		{nombre: "503", estado: 503, quiero: dominio.ErrMPSinConexion},
		{nombre: "JSON inválido", estado: 200, cuerpo: `{"results": ` + cuerpoSecreto, quiero: dominio.ErrMPSinConexion},
		{nombre: "400 código 2001", estado: 400, quiero: dominio.ErrMPSinConexion,
			cuerpo: `{"message":"` + cuerpoSecreto + `","status":400,"cause":[{"code":2001,"description":"` + cuerpoSecreto + `"}]}`},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			c := pagosHTTP(t, func(w http.ResponseWriter, _ *http.Request) {
				if k.retry != "" {
					w.Header().Set("Retry-After", k.retry)
				}
				w.WriteHeader(k.estado)
				_, _ = w.Write([]byte(k.cuerpo))
			}, 0)
			pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
			if len(pagos) != 0 || err == nil {
				t.Fatalf("pagos = %v, err = %v; quiero error", pagos, err)
			}
			if k.esLimit {
				l, ok := errors.AsType[*dominio.LimiteMP](err)
				if !ok || l.Espera != k.espera || !errors.Is(err, dominio.ErrMPLimite) || errors.Is(err, dominio.ErrMPSinConexion) {
					t.Fatalf("err = %v; quiero LimiteMP{%v}", err, k.espera)
				}
			} else if !errors.Is(err, k.quiero) {
				t.Fatalf("err = %v; quiero %v", err, k.quiero)
			}
		})
	}
	t.Run("timeout", func(t *testing.T) {
		c := pagosHTTP(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }, 50*time.Millisecond)
		if _, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias); !errors.Is(err, dominio.ErrMPSinConexion) {
			t.Fatalf("err = %v; quiero sin conexión", err)
		}
	})
	if l := logs.String(); strings.Contains(l, cuerpoSecreto) || strings.Contains(l, centinela) {
		t.Errorf("el log lleva el cuerpo o el token: %s", l)
	} else if !strings.Contains(l, "2001") || !strings.Contains(l, "400") {
		t.Errorf("el log del 400 tiene que llevar estado y código: %s", l)
	}
}

// RF-80, RN-23, RNF-04, RNF-12 @PC-2: parseo de external_reference y order.id
// (string o número) para excluir pagos de órdenes de caja, monto exacto en
// centavos; del pagador solo sale el nombre corto, y nada a los logs.
func TestBuscarPagos_ExternalReferenceYOrderID_RF80(t *testing.T) {
	logs := capturarLog(t)
	const cuerpo = `{"paging":{"total":3,"limit":30,"offset":0},"results":[
		{"id":7001,"status":"approved","status_detail":"accredited","payment_type_id":"account_money",
		 "operation_type":"regular_payment","transaction_amount":4950.25,
		 "date_created":"2026-12-09T12:05:10.000-03:00","collector_id":100001,
		 "external_reference":"venta-42-1","order":{"id":"9876543210","type":"mercadopago"},
		 "payer":{"id":"555","email":"secreto-pagador@ejemplo.test","first_name":"Juan"}},
		{"id":7002,"status":"approved","status_detail":"accredited","payment_type_id":"account_money",
		 "operation_type":"money_transfer","transaction_amount":1200.5,
		 "date_created":"2026-12-09T12:06:00.000-03:00","collector_id":100001,
		 "order":{"id":9876543211,"type":"mercadopago"},
		 "payer":{"id":"556","email":"otro-pagador@ejemplo.test"}},
		{"id":7003,"status":"approved","status_detail":"accredited","payment_type_id":"bank_transfer",
		 "payment_method_id":"cvu","operation_type":"account_fund","transaction_amount":100,
		 "date_created":"2026-12-09T12:07:00.000-03:00","collector_id":100001}
	]}`
	c := pagosHTTP(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(cuerpo)) }, 0)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil {
		t.Fatal(err)
	}
	if len(pagos) != 3 {
		t.Fatalf("len(pagos) = %d; quiero 3", len(pagos))
	}
	if pagos[0].ExternalReference != "venta-42-1" || pagos[0].OrderID != "9876543210" || pagos[0].Monto != 495_025 {
		t.Errorf("pago[0] = %+v; quiero ref=venta-42-1, order=9876543210, monto=495025", pagos[0])
	}
	if pagos[1].ExternalReference != "" || pagos[1].OrderID != "9876543211" || pagos[1].Monto != 120_050 {
		t.Errorf("pago[1] = %+v; quiero ref='', order=9876543211, monto=120050", pagos[1])
	}
	if pagos[2].ExternalReference != "" || pagos[2].OrderID != "" || pagos[2].Monto != 10_000 {
		t.Errorf("pago[2] = %+v; quiero ref='', order='', monto=10000", pagos[2])
	}
	// ADR 0115: el envío entre cuentas se reconoce con la forma real de la respuesta.
	if !dominio.EsEnvioMP(pagos[1], 100001) || dominio.EsEnvioMP(pagos[0], 100001) || dominio.EsEnvioMP(pagos[2], 100001) {
		t.Error("solo el pago 7002 es un envío entre cuentas de Mercado Pago")
	}
	for i := range reflect.TypeFor[dominio.PagoMP]().NumField() {
		if n := reflect.TypeFor[dominio.PagoMP]().Field(i).Name; strings.Contains(strings.ToLower(n), "payer") {
			t.Errorf("PagoMP expone %s: el pagador no se lee ni se expone", n)
		}
	}
	if strings.Contains(logs.String(), "secreto-pagador") || strings.Contains(logs.String(), "otro-pagador") {
		t.Errorf("los logs expusieron datos del pagador: %s", logs.String())
	}
}

// RN-26: la comisión real sale de fee_details (solo fee_payer collector), en
// centavos exactos; ausente, vacía o ilegible = nil y el pago se conserva.
func TestBuscarPagos_FeeDetails(t *testing.T) {
	pago := func(id int, fee string) string {
		return `{"id":` + strconv.Itoa(id) + `,"status":"approved","transaction_amount":13000.00,"date_created":"2026-12-09T12:03:10.000-03:00"` + fee + `}`
	}
	cuerpo := `{"paging":{"total":7,"limit":30,"offset":0},"results":[` + strings.Join([]string{
		pago(1, `,"fee_details":[{"type":"mercadopago_fee","amount":128.7,"fee_payer":"collector"},{"type":"financing_fee","amount":0.31,"fee_payer":"collector"},{"type":"x","amount":50,"fee_payer":"payer"}]`),
		pago(2, `,"fee_details":[{"type":"x","amount":50,"fee_payer":"payer"}]`),
		pago(3, `,"fee_details":[]`),
		pago(4, ``),
		pago(5, `,"fee_details":[{"type":"mercadopago_fee","amount":"abc","fee_payer":"collector"}]`),
		pago(6, `,"fee_details":[{"type":"mercadopago_fee","amount":1.005,"fee_payer":"collector"}]`),
		pago(7, `,"fee_details":"roto"`),
	}, ",") + `]}`
	c := pagosHTTP(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(cuerpo)) }, 0)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil {
		t.Fatal(err)
	}
	if len(pagos) != 7 {
		t.Fatalf("pagos = %d; quiero 7 (ninguno se descarta por su fee_details)", len(pagos))
	}
	if p := pagos[0].ComisionCentavos; p == nil || *p != 12_901 {
		t.Errorf("pago 1 = %v; quiero 12901 (128,70 + 0,31 del collector)", p)
	}
	for i := 1; i < 7; i++ {
		if pagos[i].ComisionCentavos != nil {
			t.Errorf("pago %d = %d; quiero nil", i+1, *pagos[i].ComisionCentavos)
		}
	}
}

// RF-80, ADR 0100: nombre corto y medio; en account_fund el payer es la propia cuenta y no sirve.
func TestBuscarPagos_NombreYMedio(t *testing.T) {
	logs := capturarLog(t)
	const base = `"status":"approved","transaction_amount":10,"date_created":"2026-12-09T12:05:10.000-03:00","collector_id":100001`
	cuerpo := `{"paging":{"total":5,"limit":30,"offset":0},"results":[
		{"id":1,` + base + `,"operation_type":"regular_payment","payer":{"id":"555","first_name":"Laura","last_name":"Marítima"},"point_of_interaction":{"type":"INSTORE"}},
		{"id":2,` + base + `,"operation_type":"pos_payment","payer":{"id":555,"first_name":null}},
		{"id":3,` + base + `,"operation_type":"account_fund","payer":{"id":"100001","first_name":"Dueño","last_name":"Propio"},"point_of_interaction":{"transaction_data":{"bank_info":{"payer":{}}}}},
		{"id":4,` + base + `,"operation_type":"account_fund","point_of_interaction":{"transaction_data":{"bank_info":{"payer":{"long_name":"Juan Paredes"}}}}},
		{"id":5,` + base + `,"operation_type":"regular_payment","payer":"ilegible"}
	]}`
	c := pagosHTTP(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(cuerpo)) }, 0)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil || len(pagos) != 5 {
		t.Fatalf("pagos = (%d, %v); quiero 5", len(pagos), err)
	}
	for i, q := range [][2]string{{"Laura M.", "qr"}, {"", "point"}, {"", ""}, {"J. P.", ""}, {"", ""}} {
		if p := pagos[i]; p.NombrePagador != q[0] || p.Medio != q[1] {
			t.Errorf("pago %d = (%q, %q); quiero (%q, %q)", i+1, p.NombrePagador, p.Medio, q[0], q[1])
		}
	}
	if strings.Contains(logs.String(), "Laura") || strings.Contains(logs.String(), "Paredes") {
		t.Errorf("los logs expusieron el nombre: %s", logs.String())
	}
}

// RN-23 (T-NUE-104): se lee lo devuelto del pago; uno ilegible cuenta como todo devuelto.
func TestBuscarPagos_Devuelto(t *testing.T) {
	const fila = `{"id":%d,"status":"approved","status_detail":"accredited","transaction_amount":13000,%s"date_created":"2026-12-09T12:04:00.000-03:00"}`
	filas := []string{}
	for i, campo := range []string{"", `"transaction_amount_refunded":0,`, `"transaction_amount_refunded":150.5,`, `"transaction_amount_refunded":1e3,`} {
		filas = append(filas, fmt.Sprintf(fila, i+1, campo))
	}
	cuerpo := `{"paging":{"total":4},"results":[` + strings.Join(filas, ",") + `]}`
	c := pagosHTTP(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(cuerpo)) }, time.Second)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil || len(pagos) != 4 {
		t.Fatalf("pagos = %+v, %v", pagos, err)
	}
	for i, quiero := range []int64{0, 0, 15_050, 1_300_000} {
		if int64(pagos[i].Devuelto) != quiero {
			t.Errorf("pago %d: devuelto = %d; quiero %d", pagos[i].ID, pagos[i].Devuelto, quiero)
		}
	}
}

// RN-26 (T-NUE-132): las cuotas salen de la misma respuesta; ausentes o ilegibles = 0 y el pago se conserva.
func TestBuscarPagos_Cuotas(t *testing.T) {
	const fila = `{"id":%d,"status":"approved","status_detail":"accredited","transaction_amount":13000,%s"date_created":"2026-12-09T12:04:00.000-03:00"}`
	filas := []string{}
	for i, campo := range []string{"", `"installments":1,`, `"installments":6,`, `"installments":"3",`, `"installments":"x",`, `"installments":-2,`, `"installments":{},`} {
		filas = append(filas, fmt.Sprintf(fila, i+1, campo))
	}
	cuerpo := `{"paging":{"total":7},"results":[` + strings.Join(filas, ",") + `]}`
	c := pagosHTTP(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(cuerpo)) }, time.Second)
	pagos, err := c.BuscarPagos(t.Context(), centinela, filtroTransferencias)
	if err != nil || len(pagos) != 7 {
		t.Fatalf("pagos = %+v, %v", pagos, err)
	}
	for i, quiero := range []int{0, 1, 6, 3, 0, 0, 0} {
		if pagos[i].Cuotas != quiero {
			t.Errorf("pago %d: cuotas = %d; quiero %d", pagos[i].ID, pagos[i].Cuotas, quiero)
		}
	}
}

// RF-81 RN-23 (auditoría 2026-12-26, B-007; ADR 0114, enmienda): para saber si un cobro se devolvió entero la búsqueda va
// sin filtro de estado, porque un pago devuelto deja de ser «approved». El resto del pedido no cambia.
func TestBuscarPagos_CualquierEstado_B007(t *testing.T) {
	c := pagosHTTP(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Has("status") {
			t.Errorf("status = %q; quiero el pedido sin filtro de estado", q.Get("status"))
		}
		if q.Get("range") != "date_created" || q.Get("begin_date") == "" || q.Get("end_date") == "" {
			t.Errorf("faltan los filtros de fecha: %v", q)
		}
		_, _ = w.Write([]byte(`{"paging":{"total":2},"results":[
 {"id":1,"status":"refunded","status_detail":"refunded","transaction_amount":13000,"transaction_amount_refunded":13000,"date_created":"2026-12-09T12:04:00.000-03:00"},
 {"id":2,"status":"approved","status_detail":"accredited","transaction_amount":13000,"date_created":"2026-12-09T12:04:00.000-03:00"}]}`))
	}, time.Second)
	f := filtroTransferencias
	f.CualquierEstado = true
	pagos, err := c.BuscarPagos(t.Context(), centinela, f)
	if err != nil || len(pagos) != 2 {
		t.Fatalf("pagos = %+v, %v", pagos, err)
	}
	if p := pagos[0]; p.Estado != "refunded" || p.Devuelto != 1_300_000 {
		t.Errorf("pago devuelto = %+v; quiero refunded con 1.300.000 devueltos", p)
	}
	if p := pagos[1]; p.Estado != "approved" || p.Devuelto != 0 {
		t.Errorf("pago aprobado = %+v", p)
	}
}
