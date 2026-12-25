// RF-16, ADR 0068 (T-PC6-18, tanda 1): las rutas de partes de cartel son del Dueño (sin PIN ni auditoría).
package permisos_test

import (
	"net/http"
	"strings"
	"testing"
)

var rutasCartelesPartes = []string{
	"GET /api/ofertas/{id}/cartel",
	"GET /api/ofertas/carteles",
}

func TestRutasCarteles_PartesVedadasAlCajero(t *testing.T) {
	m := nuevoMux()
	m.respuesta = `{"ok":true}`
	for _, p := range rutasCartelesPartes {
		m.mux.HandleFunc(p, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
	}
	for _, p := range rutasCartelesPartes {
		if !permisosVedadas(p) {
			t.Errorf("%s tiene que estar vedada al Cajero", p)
		}
		metodo, ruta := concreta(p)
		w := m.pedir(t, cajero, metodo, ruta, "", true)
		if w.Code != 403 || codigoError(w) != "sin_permiso" || !strings.Contains(w.Body.String(), "Esto lo puede hacer solo el Dueño.") {
			t.Errorf("Cajero %s: %d %s; quiero 403 sin_permiso", p, w.Code, w.Body.String())
		}
		if w := m.pedir(t, dueno, metodo, ruta, "", true); w.Code != 200 {
			t.Errorf("Dueño %s: %d", p, w.Code)
		}
	}
}

var rutasCartelesCola = []string{
	"POST /api/carteles/imprimir",
	"GET /api/carteles",
	"POST /api/carteles/pdf",
	"POST /api/carteles/{id}/imprimir",
	"POST /api/carteles/{id}/descartar",
	"GET /api/ofertas/carteles/colgados", // propuesta 0134, CP-95
	"POST /api/ofertas/carteles/sacados",
}

// RF-16, ADR 0068 (T-PC6-18, tanda 2): la cola de carteles y el PDF son del Dueño, sin PIN ni auditoría.
func TestRutasCarteles_ColaVedadaAlCajero(t *testing.T) {
	m := nuevoMux()
	m.respuesta = `{"ok":true}`
	for _, p := range rutasCartelesCola {
		m.mux.HandleFunc(p, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
	}
	for _, p := range rutasCartelesCola {
		if !permisosVedadas(p) {
			t.Errorf("%s tiene que estar vedada al Cajero", p)
		}
		metodo, ruta := concreta(p)
		w := m.pedir(t, cajero, metodo, ruta, "", true)
		if w.Code != 403 || codigoError(w) != "sin_permiso" || !strings.Contains(w.Body.String(), "Esto lo puede hacer solo el Dueño.") {
			t.Errorf("Cajero %s: %d %s; quiero 403 sin_permiso", p, w.Code, w.Body.String())
		}
		if w := m.pedir(t, dueno, metodo, ruta, "", true); w.Code != 200 {
			t.Errorf("Dueño %s: %d", p, w.Code)
		}
	}
}
