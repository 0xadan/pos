package flags_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"pos/backend/internal/shared/flags"
)

// T-PC2-03 RF-08: la caja necesita saber si el QR integrado está prendido.
func TestFeatures_ExponeIntegracionMP_RF08(t *testing.T) {
	for _, prendido := range []bool{false, true} {
		mux := http.NewServeMux()
		flags.Rutas(flags.NuevoVigente(flags.Features{MPIntegracionEnabled: prendido}), nil)(mux)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/caja/features", nil))
		var cuerpo map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &cuerpo); err != nil {
			t.Fatal(err)
		}
		if got, ok := cuerpo["mp_integracion_enabled"].(bool); !ok || got != prendido {
			t.Errorf("mp_integracion_enabled = %v, quiero %v", cuerpo["mp_integracion_enabled"], prendido)
		}
	}
}
