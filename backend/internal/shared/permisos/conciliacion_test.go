// RF-26 RN-21 @PC-5 T-PC5-08 (H1 de AUDITORIA-PC-5, ADR 0056): la conciliación y la
// exportación del mes son del Dueño; el CSV y el ZIP traen documentos de clientes.
package permisos_test

import (
	"net/http"
	"strings"
	"testing"
)

var rutasConciliacion = []string{
	"GET /api/fiscal/conciliacion",
	"GET /api/fiscal/exportacion/comprobantes",
	"GET /api/fiscal/exportacion/paquete",
}

func TestPermisos_RutasConciliacionVedadasAlCajero(t *testing.T) {
	m := nuevoMux()
	for _, p := range rutasConciliacion {
		m.mux.HandleFunc(p, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/csv")
			_, _ = w.Write([]byte("receptor_documento\n20123456789\n"))
		})
	}
	for _, p := range rutasConciliacion {
		if !permisosVedadas(p) {
			t.Errorf("%s tiene que estar vedada al Cajero", p)
		}
		metodo, ruta := concreta(p)
		w := m.pedir(t, cajero, metodo, ruta, "", true)
		if w.Code != 403 || codigoError(w) != "sin_permiso" || strings.Contains(w.Body.String(), "20123456789") {
			t.Errorf("Cajero %s: %d %s; quiero 403 sin_permiso", p, w.Code, w.Body.String())
		}
		if w := m.pedir(t, dueno, metodo, ruta, "", true); w.Code != 200 || !strings.Contains(w.Body.String(), "20123456789") {
			t.Errorf("Dueño %s: %d", p, w.Code)
		}
	}
}
