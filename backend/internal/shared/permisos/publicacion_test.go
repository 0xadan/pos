// RF-57 RF-73 RN-21 @PC-5 T-PC5-02: las dos rutas de publicación de una oferta son del Dueño.
// Falla hasta que rutas.go las ponga en Vedadas.
package permisos_test

import (
	"net/http"
	"strings"
	"testing"
)

var rutasPublicacion = []string{
	"GET /api/ofertas/{id}/publicacion",
	"POST /api/ofertas/{id}/publicada",
}

func TestPermisos_RutasPublicacion(t *testing.T) {
	m := nuevoMux()
	m.respuesta = `{"ok":true}`
	for _, p := range rutasPublicacion {
		m.mux.HandleFunc(p, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
	}
	for _, p := range rutasPublicacion {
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
