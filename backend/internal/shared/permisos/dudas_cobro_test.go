package permisos_test

import (
	"testing"

	"pos/backend/internal/shared/permisos"
)

// RF-81 RN-21 (propuesta 0161, punto 12; U-141): las dudas de «Facturar» las lee solo quien puede facturar. Traen el
// nombre del cliente de cada pago parecido.
func TestDudasDeCobro_SoloElDueno_U141(t *testing.T) {
	for _, r := range []string{"GET /api/cobros-recibidos/{id}/dudas", "POST /api/cobros-recibidos/{id}/facturar"} {
		if !permisos.Vedadas[r] || permisos.Permitidas[r] {
			t.Errorf("%s tiene que estar vedada al Cajero", r)
		}
	}
}
