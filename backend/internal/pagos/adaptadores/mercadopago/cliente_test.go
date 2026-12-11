// RF-07, RNF-04, RNF-08 @PC-2: adaptador real de CuentasMP contra httptest
// (nunca la API real). T-PC2-02, tanda 2.
//
// Contrato:
//
//	const URLProduccion = "https://api.mercadopago.com"
//	const TiempoMaximo = 5 * time.Second
//	func Nuevo(urlBase string, tiempoMaximo time.Duration) *Cliente // 0 = TiempoMaximo
package mercadopago_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/pagos/adaptadores/mercadopago"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
)

const centinela = "TEST-centinela-cliente"

var _ dominio.CuentasMP = (*mercadopago.Cliente)(nil)

// servir responde siempre lo mismo y controla método, ruta y Authorization.
func servir(t *testing.T, ruta string, codigo int, cuerpo string) *mercadopago.Cliente {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != ruta {
			t.Errorf("pedido %s %s; quiero GET %s", r.Method, r.URL.Path, ruta)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+centinela {
			t.Error("Authorization no es Bearer con el token")
		}
		if strings.Contains(r.URL.String(), centinela) {
			t.Error("el token viaja en la URL")
		}
		w.WriteHeader(codigo)
		_, _ = w.Write([]byte(cuerpo))
	}))
	t.Cleanup(s.Close)
	return mercadopago.Nuevo(s.URL, 0)
}

func TestConstantes(t *testing.T) {
	if mercadopago.URLProduccion != "https://api.mercadopago.com" || mercadopago.TiempoMaximo != 5*time.Second {
		t.Errorf("URL %q, tiempo %v", mercadopago.URLProduccion, mercadopago.TiempoMaximo)
	}
}

func TestVerificarToken_RF07(t *testing.T) {
	casos := []struct {
		nombre, cuerpo string
		quiero         dominio.UsuarioMP
	}{
		{"con CUIT", `{"id":100001,"identification":{"type":"CUIT","number":"20123456786"}}`, dominio.UsuarioMP{ID: "100001", CUIT: "20123456786"}},
		{"con DNI no informa CUIT", `{"id":100001,"identification":{"type":"DNI","number":"12345678"}}`, dominio.UsuarioMP{ID: "100001"}},
		{"sin identificación, id grande sin perder dígitos", `{"id":9007199254740993}`, dominio.UsuarioMP{ID: "9007199254740993"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			u, err := servir(t, "/users/me", 200, c.cuerpo).VerificarToken(t.Context(), centinela)
			if err != nil || u != c.quiero {
				t.Errorf("= %+v, %v; quiero %+v", u, err, c.quiero)
			}
		})
	}
}

func TestListarSucursales_RF07(t *testing.T) {
	cl := servir(t, "/users/100001/stores/search", 200,
		`{"paging":{"total":2},"results":[{"id":"111","name":"Almacén"},{"id":222,"name":"Depósito"}]}`)
	got, err := cl.ListarSucursales(t.Context(), centinela, "100001")
	quiero := []dominio.SucursalMP{{ID: "111", Nombre: "Almacén"}, {ID: "222", Nombre: "Depósito"}}
	if err != nil || !reflect.DeepEqual(got, quiero) {
		t.Errorf("= %+v, %v; quiero %+v", got, err, quiero)
	}
}

func TestListarCajas_RF07(t *testing.T) {
	cl := servir(t, "/v2/pos", 200, `{"paging":{"total":2},"data":[
		{"id":1,"external_id":"CAJA1","name":"Caja 1","store_id":"111","user_id":100001,"config":{"qr":{"operating_mode":"pdv"}}},
		{"id":"2","external_id":"CAJA2","name":"Caja 2","store_id":222,"user_id":"100001"}]}`)
	got, err := cl.ListarCajas(t.Context(), centinela)
	quiero := []dominio.CajaMP{
		{ExternalID: "CAJA1", Nombre: "Caja 1", SucursalID: "111", UsuarioID: "100001", Modo: "pdv"},
		{ExternalID: "CAJA2", Nombre: "Caja 2", SucursalID: "222", UsuarioID: "100001"},
	}
	if err != nil || !reflect.DeepEqual(got, quiero) {
		t.Errorf("= %+v, %v; quiero %+v", got, err, quiero)
	}
}

func TestListarCajas_Paginado_RF07(t *testing.T) {
	var pedidos atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidos.Add(1)
		q := r.URL.Query()
		if q.Get("limit") != "30" {
			t.Errorf("limit = %q", q.Get("limit"))
		}
		desde, err := strconv.Atoi(q.Get("offset"))
		if err != nil {
			t.Errorf("offset = %q", q.Get("offset"))
		}
		var cajas []string
		for i := desde; i < min(desde+30, 31); i++ {
			cajas = append(cajas, fmt.Sprintf(`{"external_id":"C%d"}`, i))
		}
		fmt.Fprintf(w, `{"paging":{"total":31},"data":[%s]}`, strings.Join(cajas, ","))
	}))
	t.Cleanup(s.Close)
	got, err := mercadopago.Nuevo(s.URL, 0).ListarCajas(t.Context(), centinela)
	if err != nil || len(got) != 31 || got[30].ExternalID != "C30" || pedidos.Load() != 2 {
		t.Errorf("= %d cajas en %d pedidos, %v", len(got), pedidos.Load(), err)
	}
}

// RF-07, RF-53: listado de terminales Point vía GET /terminals/v1/list.
func TestListarTerminales_RF07(t *testing.T) {
	cl := servir(t, "/terminals/v1/list", 200, `{"paging":{"total":2,"limit":30,"offset":0},"data":{"terminals":[
		{"id":"PAX_A910__SMARTPOS1","pos_id":101,"store_id":"111","external_pos_id":"CAJA1","operating_mode":"PDV"},
		{"id":"PAX_A910__SMARTPOS2","pos_id":102,"store_id":222,"external_pos_id":"CAJA2","operating_mode":"STANDALONE"}]}}`)
	got, err := cl.ListarTerminales(t.Context(), centinela)
	if err != nil {
		t.Fatalf("ListarTerminales: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d; quiero 2 (%+v)", len(got), got)
	}
	if got[0].ID != "PAX_A910__SMARTPOS1" || got[0].SucursalID != "111" || got[0].Modo != "PDV" {
		t.Errorf("terminal[0] = %+v", got[0])
	}
	if got[1].ID != "PAX_A910__SMARTPOS2" || got[1].SucursalID != "222" || got[1].Modo != "STANDALONE" {
		t.Errorf("terminal[1] = %+v", got[1])
	}
}

func llamadas(cl *mercadopago.Cliente, ctx context.Context) map[string]func() error {
	tok := registro.Secreto(centinela)
	return map[string]func() error{
		"verificar":  func() error { _, err := cl.VerificarToken(ctx, tok); return err },
		"sucursales": func() error { _, err := cl.ListarSucursales(ctx, tok, "100001"); return err },
		"cajas":      func() error { _, err := cl.ListarCajas(ctx, tok); return err },
		"terminales": func() error { _, err := cl.ListarTerminales(ctx, tok); return err },
	}
}

func controlar(t *testing.T, err, quiero error) {
	t.Helper()
	if !errors.Is(err, quiero) {
		t.Errorf("error = %v; quiero %v", err, quiero)
	}
	if err != nil && (strings.Contains(err.Error(), centinela) || strings.Contains(err.Error(), "cuerpo-de-mp")) {
		t.Errorf("el error filtra el token o la respuesta: %v", err)
	}
}

func TestErrores_RNF04_RNF08(t *testing.T) {
	eco := `{"message":"cuerpo-de-mp ` + centinela + `"}`
	casos := []struct {
		nombre string
		codigo int
		cuerpo string
		quiero error
	}{
		{"401", 401, eco, dominio.ErrMPTokenRechazado},
		{"403", 403, eco, dominio.ErrMPTokenRechazado},
		{"404", 404, eco, dominio.ErrMPSinConexion},
		{"429", 429, eco, dominio.ErrMPSinConexion},
		{"500", 500, eco, dominio.ErrMPSinConexion},
		{"503", 503, eco, dominio.ErrMPSinConexion},
		{"JSON roto", 200, `{"cuerpo-de-mp ` + centinela, dominio.ErrMPSinConexion},
		{"200 con otra forma", 200, eco, dominio.ErrMPSinConexion},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(c.codigo)
				_, _ = w.Write([]byte(c.cuerpo))
			}))
			t.Cleanup(s.Close)
			for nombre, llamar := range llamadas(mercadopago.Nuevo(s.URL, 0), t.Context()) {
				t.Run(nombre, func(t *testing.T) { controlar(t, llamar(), c.quiero) })
			}
		})
	}
}

func TestSinRedYTimeout_RNF08(t *testing.T) {
	caido := httptest.NewServer(http.NotFoundHandler())
	caido.Close()
	for _, llamar := range llamadas(mercadopago.Nuevo(caido.URL, 0), t.Context()) {
		controlar(t, llamar(), dominio.ErrMPSinConexion)
	}

	soltar := make(chan struct{})
	lento := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-soltar:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(lento.Close)
	t.Cleanup(func() { close(soltar) }) // corre antes que lento.Close
	// El contexto de la prueba corta a los 10 s si el cliente ignora su tiempo máximo.
	ctx, cancelar := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancelar()
	_, err := mercadopago.Nuevo(lento.URL, 50*time.Millisecond).VerificarToken(ctx, centinela)
	controlar(t, err, dominio.ErrMPSinConexion)
	if ctx.Err() != nil {
		t.Error("el cliente no respetó su tiempo máximo")
	}
}

func TestNoSigueRedirecciones_RNF04(t *testing.T) {
	var recibidos atomic.Int32
	otro := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		recibidos.Add(1)
		_, _ = w.Write([]byte(`{"id":1,"results":[]}`))
	}))
	t.Cleanup(otro.Close)
	for _, codigo := range []int{301, 302, 307} {
		s := httptest.NewServer(http.RedirectHandler(otro.URL, codigo))
		for _, llamar := range llamadas(mercadopago.Nuevo(s.URL, 0), t.Context()) {
			controlar(t, llamar(), dominio.ErrMPSinConexion)
		}
		s.Close()
	}
	if n := recibidos.Load(); n != 0 {
		t.Errorf("siguió %d redirecciones", n)
	}
}
