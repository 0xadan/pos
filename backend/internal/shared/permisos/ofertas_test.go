// RN-21 RN-25 RF-14 RF-84 @PC-5 T-PC5-01 (tanda 2a), T-PC4-02: permisos de las rutas de ofertas.
// El ABM, el simulador y las alertas son del Dueño (vedadas al Cajero); el aviso de la caja
// (venta cruzada) lo usa el Cajero. Esta prueba falla hasta que rutas.go las clasifique.
package permisos_test

import (
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/shared/permisos"
)

var rutasABMOfertas = []string{
	"GET /api/ofertas",
	"GET /api/ofertas/{id}",
	"POST /api/ofertas",
	"PUT /api/ofertas/{id}",
	"POST /api/ofertas/{id}/activar",
	"POST /api/ofertas/{id}/finalizar",
	"POST /api/ofertas/simular",
	"GET /api/ofertas/alertas",
	"GET /api/ofertas/{id}/cartel.pdf", // RF-16 T-PC5-03
}

var rutasAvisoCaja = []string{
	"GET /api/caja/ofertas/aviso",
	"POST /api/caja/ofertas/aviso/mostrado",
	"POST /api/caja/ofertas/aviso/aceptado",
}

// concreta reemplaza {id} por un número para pedir la ruta.
func concreta(patron string) (metodo, ruta string) {
	metodo, ruta, _ = strings.Cut(patron, " ")
	return metodo, strings.ReplaceAll(ruta, "{id}", "3")
}

// RN-21, RN-25: la clasificación exacta (listas escritas a mano: moverlas por error rompe la prueba).
func TestPermisos_RutasOfertas(t *testing.T) {
	m := nuevoMux()
	m.respuesta = `{"ok":true}`
	for _, p := range append(append([]string{}, rutasABMOfertas...), rutasAvisoCaja...) {
		m.mux.HandleFunc(p, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
	}
	for _, p := range rutasABMOfertas {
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
	for _, p := range rutasAvisoCaja {
		if permisosVedadas(p) || !permisosPermitidas(p) {
			t.Errorf("%s tiene que estar en Permitidas y no en Vedadas", p)
		}
		metodo, ruta := concreta(p)
		if w := m.pedir(t, cajero, metodo, ruta, "{}", true); w.Code != 200 {
			t.Errorf("Cajero %s: %d %s", p, w.Code, w.Body.String())
		}
	}
}

func permisosVedadas(p string) bool    { return permisos.Vedadas[p] && !permisos.Permitidas[p] }
func permisosPermitidas(p string) bool { return permisos.Permitidas[p] && !permisos.Vedadas[p] }
