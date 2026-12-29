// T-AND1-01 tanda 1: la entrada remota exige Host y Origin exactos, rechaza
// Funnel y deja el origen en el contexto (plan, «Entrada remota»; RNF-04).
//
// Contrato:
//
//	ProtegerOrigenDe(host, origen string, h http.Handler, logger *slog.Logger) http.Handler
//	OrigenDe(ctx context.Context) (string, bool) // solo tras ProtegerOrigenDe
package servidor_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"pos/backend/internal/shared/servidor"
)

const (
	hostRemoto   = "pc.prueba.ts.net"
	origenRemoto = "https://pc.prueba.ts.net"
)

func TestProtegerOrigenDe_Casos(t *testing.T) {
	casos := []struct {
		nombre, ruta, host string
		enc                http.Header
		pasa               bool
	}{
		{"sin Origin", "/api/x", hostRemoto, nil, true},
		{"Origin exacto", "/api/x", hostRemoto, http.Header{"Origin": {origenRemoto}}, true},
		{"raíz", "/", hostRemoto, nil, true},
		{"same-origin", "/api/x", hostRemoto, http.Header{"Sec-Fetch-Site": {"same-origin"}}, true},
		{"Origin http", "/api/x", hostRemoto, http.Header{"Origin": {"http://" + hostRemoto}}, false},
		{"Origin con sufijo", "/api/x", hostRemoto, http.Header{"Origin": {origenRemoto + ".malo"}}, false},
		{"Origin con barra", "/api/x", hostRemoto, http.Header{"Origin": {origenRemoto + "/"}}, false},
		{"Origin null", "/api/x", hostRemoto, http.Header{"Origin": {"null"}}, false},
		{"Origin doble", "/api/x", hostRemoto, http.Header{"Origin": {origenRemoto, origenRemoto}}, false},
		{"Origin de la caja", "/api/x", hostRemoto, http.Header{"Origin": {"http://127.0.0.1:7070"}}, false},
		{"Host con sufijo", "/api/x", hostRemoto + ".malo", nil, false},
		{"Host local", "/api/x", "127.0.0.1:7071", nil, false},
		{"Host vacío", "/api/x", "", nil, false},
		{"cross-site", "/api/x", hostRemoto, http.Header{"Sec-Fetch-Site": {"cross-site"}}, false},
		{"same-site en ws", "/ws", hostRemoto, http.Header{"Sec-Fetch-Site": {"same-site"}}, false},
		{"Funnel en api", "/api/x", hostRemoto, http.Header{"Tailscale-Funnel-Request": {"?1"}}, false},
		{"Funnel en la raíz", "/", hostRemoto, http.Header{"Tailscale-Funnel-Request": {"?1"}}, false},
		{"Funnel vacío", "/", hostRemoto, http.Header{"Tailscale-Funnel-Request": {""}}, false},
		{"Funnel en un asset", "/assets/a.js", hostRemoto, http.Header{"Tailscale-Funnel-Request": {"0"}}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			llamado := false
			var visto string
			var hayOrigen bool
			h := servidor.ProtegerOrigenDe(hostRemoto, origenRemoto, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				llamado = true
				visto, hayOrigen = servidor.OrigenDe(r.Context())
			}), nil)
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			r.URL.Path = c.ruta
			r.Host = c.host
			for k, v := range c.enc {
				r.Header[k] = v
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if llamado != c.pasa || (!c.pasa && w.Code != http.StatusForbidden) {
				t.Fatalf("código %d, llamado %v; quiero pasa=%v", w.Code, llamado, c.pasa)
			}
			if c.pasa && (!hayOrigen || visto != origenRemoto) {
				t.Errorf("OrigenDe = %q, %v; quiero %q", visto, hayOrigen, origenRemoto)
			}
		})
	}
}

// La caja no cambia: ProtegerOrigen no deja origen en el contexto (con esto /ws sabe que es local).
func TestProtegerOrigen_LocalSinOrigenEnElContexto(t *testing.T) {
	llamado, hay := false, true
	h := servidor.ProtegerOrigen(addrPrueba, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		llamado = true
		_, hay = servidor.OrigenDe(r.Context())
	}), nil)
	r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/x", nil)
	r.Host = addrPrueba
	// La entrada local no mira Funnel: se comporta como hoy.
	r.Header.Set("Tailscale-Funnel-Request", "?1")
	h.ServeHTTP(httptest.NewRecorder(), r)
	if !llamado || hay {
		t.Errorf("llamado %v, con origen %v; quiero true y false", llamado, hay)
	}
}
