// RF-16 (T-DIS-14, ADR 0078): los modelos de cartel son solo del Dueño, como los carteles (ADR 0068). El
// Cajero recibe 403 sin_permiso antes de que se lea el cuerpo.
package permisos_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

var rutasModelosCartel = []string{
	"GET /api/carteles/modelos",
	"GET /api/carteles/modelos/{id}",
	"POST /api/carteles/modelos/validar",
	"POST /api/carteles/modelos",
	"POST /api/carteles/modelos/{id}/baja",
	"POST /api/carteles/modelos/{id}/prueba",
	"POST /api/carteles/modelos/prueba",
}

func TestPermisos_ModelosCartel_SoloDueno(t *testing.T) {
	var leido string
	m := nuevoMux()
	for _, p := range rutasModelosCartel {
		m.mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			leido += string(b)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
	}
	for _, p := range rutasModelosCartel {
		if !permisosVedadas(p) {
			t.Errorf("%s tiene que estar vedada al Cajero (y no en Permitidas)", p)
		}
		metodo, ruta := concreta(p)
		leido = ""
		w := m.pedir(t, cajero, metodo, ruta, `{"svg":"<svg/>"}`, true)
		if w.Code != 403 || codigoError(w) != "sin_permiso" || !strings.Contains(w.Body.String(), "Esto lo puede hacer solo el Dueño.") {
			t.Errorf("Cajero %s: %d %s; quiero 403 sin_permiso", p, w.Code, w.Body.String())
		}
		if leido != "" {
			t.Errorf("Cajero %s: el manejador leyó el cuerpo %q", p, leido)
		}
		if w := m.pedir(t, dueno, metodo, ruta, `{"svg":"<svg/>"}`, true); w.Code != 200 {
			t.Errorf("Dueño %s: %d; quiero 200", p, w.Code)
		}
	}
}
