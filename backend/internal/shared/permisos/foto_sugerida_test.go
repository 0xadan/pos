// RF-12 (T-DIS-22, ADR 0080): la foto que sugiere una fuente de códigos la baja el servidor y solo la pide el
// Dueño. El Cajero recibe 403 sin_permiso en la miniatura y en «Usar esta foto» antes de que se lea el cuerpo;
// la consulta del código sigue permitida (el alta rápida de la caja).
package permisos_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

var rutasFotoSugerida = []string{
	"GET /api/catalogo/ean/{codigo}/foto-sugerida",
	"POST /api/productos/{id}/foto/sugerida",
}

func TestPermisos_FotoSugerida_SoloDueno(t *testing.T) {
	var leido string
	llamadas := 0
	m := nuevoMux()
	for _, p := range rutasFotoSugerida {
		m.mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			leido += string(b)
			llamadas++
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
	}
	for _, p := range rutasFotoSugerida {
		if !permisosVedadas(p) {
			t.Errorf("%s tiene que estar vedada al Cajero (y no en Permitidas)", p)
		}
		metodo, ruta := concreta(strings.ReplaceAll(p, "{codigo}", "7790000000010"))
		leido, llamadas = "", 0
		w := m.pedir(t, cajero, metodo, ruta, `{"codigo":"7790000000010"}`, true)
		if w.Code != 403 || codigoError(w) != "sin_permiso" || !strings.Contains(w.Body.String(), "Esto lo puede hacer solo el Dueño.") {
			t.Errorf("Cajero %s: %d %s; quiero 403 sin_permiso", p, w.Code, w.Body.String())
		}
		if leido != "" || llamadas != 0 {
			t.Errorf("Cajero %s: el manejador corrió (%d llamadas, cuerpo %q)", p, llamadas, leido)
		}
		if w := m.pedir(t, dueno, metodo, ruta, `{"codigo":"7790000000010"}`, true); w.Code != 200 || llamadas != 1 {
			t.Errorf("Dueño %s: %d con %d llamadas; quiero 200", p, w.Code, llamadas)
		}
	}
	if !permisosPermitidas("GET /api/catalogo/ean/{codigo}") {
		t.Error("la consulta del código sigue permitida al Cajero")
	}
}
