// RF-93 RN-21 (T-DIS-23, tanda 2, ADR 0081): los grupos de precio son solo del Dueño. Las 7 rutas de
// /api/grupos-precio* están en Vedadas (y no en Permitidas) y el Cajero recibe 403 sin_permiso antes de que se
// lea el cuerpo. La ficha de producto, que el Cajero sí ve, trae solo {id, nombre, cantidad_productos} del grupo
// (sin importes: lo prueba catalogo/adaptadores/http/grupos_precio_test.go).
package permisos_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

var rutasGruposPrecio = []string{
	"GET /api/grupos-precio",
	"POST /api/grupos-precio",
	"GET /api/grupos-precio/{id}",
	"PUT /api/grupos-precio/{id}",
	"DELETE /api/grupos-precio/{id}",
	"POST /api/grupos-precio/{id}/productos",
	"DELETE /api/grupos-precio/{id}/productos/{producto_id}",
}

func TestPermisos_GruposPrecio_SoloDueno(t *testing.T) {
	var leido string
	m := nuevoMux()
	for _, p := range rutasGruposPrecio {
		m.mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			leido += string(b)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
	}
	for _, p := range rutasGruposPrecio {
		if !permisosVedadas(p) {
			t.Errorf("%s tiene que estar vedada al Cajero (y no en Permitidas)", p)
		}
		metodo, ruta := concreta(p)
		ruta = strings.ReplaceAll(ruta, "{producto_id}", "5")
		leido = ""
		w := m.pedir(t, cajero, metodo, ruta, `{"nombre":"Coca-Cola 1,5 L"}`, true)
		if w.Code != 403 || codigoError(w) != "sin_permiso" || !strings.Contains(w.Body.String(), "Esto lo puede hacer solo el Dueño.") {
			t.Errorf("Cajero %s: %d %s; quiero 403 sin_permiso", p, w.Code, w.Body.String())
		}
		if leido != "" {
			t.Errorf("Cajero %s: el manejador leyó el cuerpo %q", p, leido)
		}
		if w := m.pedir(t, dueno, metodo, ruta, `{"nombre":"Coca-Cola 1,5 L"}`, true); w.Code != 200 {
			t.Errorf("Dueño %s: %d; quiero 200", p, w.Code)
		}
	}
}
