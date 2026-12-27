package servidor_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"pos/backend/internal/shared/servidor"
)

// RNF-04 (auditoría 2026-12-26, B-040): para el navegador, otro puerto de 127.0.0.1 es «el mismo sitio» y le manda la
// cookie de sesión. Un pedido a la API o al WebSocket que el navegador marca como venido de otra página (Sec-Fetch-Site
// distinto de same-origin y de none) se rechaza, aunque no traiga Origin (un <img> o un enlace no lo traen). Sin ese
// encabezado (programas que no son un navegador) sigue como antes, y las páginas y archivos no se tocan.
func TestProtegerOrigen_PedidoDeOtraPagina_B040(t *testing.T) {
	casos := []struct {
		nombre, ruta, sitio string
		pasa                bool
	}{
		{"la propia página", "/api/caja/ticket", "same-origin", true},
		{"escrito en la barra o abierto por la aplicación", "/api/sesion", "none", true},
		{"sin el encabezado", "/api/caja/ticket", "", true},
		{"página de otro puerto de la misma PC", "/api/caja/ticket", "same-site", false},
		{"página de otro sitio", "/api/caja/ticket", "cross-site", false},
		{"valor desconocido", "/api/caja/ticket", "otra-cosa", false},
		{"el WebSocket desde otra página", "/ws", "same-site", false},
		{"la API sola", "/api", "same-site", false},
		{"ruta con barras de más", "//api/caja/ticket", "same-site", false},
		{"ruta que vuelve a la API", "/assets/../api/caja/ticket", "same-site", false},
		{"un archivo de la pantalla", "/assets/app.js", "same-site", true},
		{"la página", "/", "cross-site", true},
		{"algo que empieza parecido", "/apio", "same-site", true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			llego := false
			h := servidor.ProtegerOrigen(addrPrueba, http.HandlerFunc(func(http.ResponseWriter, *http.Request) { llego = true }), nil)
			r := httptest.NewRequest(http.MethodGet, "http://"+addrPrueba+"/", nil)
			r.URL.Path = c.ruta
			r.Host = addrPrueba
			if c.sitio != "" {
				r.Header.Set("Sec-Fetch-Site", c.sitio)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if llego != c.pasa {
				t.Fatalf("pasa = %v; quiero %v (código %d)", llego, c.pasa, w.Code)
			}
			if !c.pasa && (w.Code != http.StatusForbidden || w.Body.String() != `{"error":{"codigo":"origen_no_permitido","mensaje":"Pedido rechazado."}}`) {
				t.Errorf("rechazo = %d %s", w.Code, w.Body.String())
			}
		})
	}
}
