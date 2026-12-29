// T-AND1-01 tanda 1: la entrada de celulares identifica solo tokens PWA y solo
// con su cookie (RNF-04). No rechaza: el 401 lo decide permisos.AplicarCelular,
// que sabe qué rutas son públicas.
//
// Contrato:
//
//	const NombreCookieCelular = "__Host-pos_celular"
//	func NombreCookieDe(origen string) string // http://127.0.0.1 (desarrollo y e2e): "pos_celular"
//	func IdentificarCelular(v Verificador, cookie string, h http.Handler, logger *slog.Logger) http.Handler
package sesion_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"pos/backend/internal/shared/sesion"
)

func TestNombreCookieDe(t *testing.T) {
	if got := sesion.NombreCookieDe("https://pc.prueba.ts.net"); got != sesion.NombreCookieCelular || sesion.NombreCookieCelular != "__Host-pos_celular" {
		t.Errorf("https: %q", got)
	}
	if got := sesion.NombreCookieDe("http://127.0.0.1:7081"); got != "pos_celular" {
		t.Errorf("loopback: %q", got)
	}
}

func TestIdentificarCelular(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.dispositivoCon("Celu", "PWA", "token-celular")
	e.dispositivoCon("Visor", "VISOR", "token-visor")
	caja := e.emparejar()
	casos := []struct {
		nombre, cookie, valor string
		enc                   http.Header
		entra                 bool
	}{
		{"PWA con su cookie", sesion.NombreCookieCelular, "token-celular", nil, true},
		{"CAJA", sesion.NombreCookieCelular, string(caja.Token), nil, false},
		{"VISOR", sesion.NombreCookieCelular, "token-visor", nil, false},
		{"PWA bajo la cookie de la caja", sesion.NombreCookie, "token-celular", nil, false},
		{"CAJA bajo la cookie de la caja", sesion.NombreCookie, string(caja.Token), nil, false},
		{"token inventado", sesion.NombreCookieCelular, "nada", nil, false},
		{"sin cookie, con usuario de Tailscale", "", "", http.Header{"Tailscale-User-Login": {"dueno@ejemplo"}}, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var d sesion.Dispositivo
			llamado, hay := false, false
			h := sesion.IdentificarCelular(e.svc, sesion.NombreCookieCelular, http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				llamado = true
				d, hay = sesion.DispositivoDe(r.Context())
			}), nil)
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/x", nil)
			for k, v := range c.enc {
				r.Header[k] = v
			}
			if c.cookie != "" {
				r.AddCookie(&http.Cookie{Name: c.cookie, Value: c.valor})
			}
			h.ServeHTTP(httptest.NewRecorder(), r)
			if !llamado || hay != c.entra {
				t.Fatalf("llamado %v, con dispositivo %v; quiero %v", llamado, hay, c.entra)
			}
			if c.entra && (d.ID != id || d.Tipo != sesion.TipoPWA) {
				t.Errorf("dispositivo = %+v", d)
			}
		})
	}
}
