// RF-10 RN-21 @PC-3 (auditoría 2026-12-26, F-010; decisión D3 del Dueño; enmienda del ADR 0045): ver el documento del
// cliente de una factura rechazada, para corregirla y reenviarla, es solo del Dueño. El Cajero recibe 403 antes de que
// el manejador lea el PIN. El reenvío de una nota de crédito sigue en la misma ruta de siempre (lo filtra el servicio).
package permisos_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestPermisos_ReceptorDeFacturaRechazada_SoloDueno(t *testing.T) {
	const p = "POST /api/fiscal/comprobantes/{id}/receptor"
	leido, llamadas := "", 0
	m := nuevoMux()
	m.mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		leido += string(b)
		llamadas++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"doc_tipo":96,"doc_nro":"30123456","condicion_iva":5}`))
	})
	if !permisosVedadas(p) || permisosPermitidas(p) {
		t.Fatalf("%s tiene que estar vedada al Cajero y no en Permitidas", p)
	}
	metodo, ruta := concreta(p)
	w := m.pedir(t, cajero, metodo, ruta, `{"pin":"1234"}`, true)
	if w.Code != 403 || codigoError(w) != "sin_permiso" || strings.Contains(w.Body.String(), "30123456") {
		t.Errorf("Cajero: %d %s; quiero 403 sin_permiso y sin el documento", w.Code, w.Body.String())
	}
	if leido != "" || llamadas != 0 {
		t.Errorf("Cajero: el manejador corrió (%d llamadas, cuerpo %q)", llamadas, leido)
	}
	if w := m.pedir(t, dueno, metodo, ruta, `{"pin":"1234"}`, true); w.Code != 200 || llamadas != 1 {
		t.Errorf("Dueño: %d con %d llamadas; quiero 200", w.Code, llamadas)
	}
	if !permisosPermitidas("POST /api/fiscal/comprobantes/{id}/reenviar") {
		t.Error("la ruta de reenviar sigue abierta: por ella el Cajero reenvía una nota de crédito con el PIN")
	}
}
