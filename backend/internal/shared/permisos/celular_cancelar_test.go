// RN-21 (T-AND1-02, tanda 1; ajuste 13): cancelar desde la PC la venta de un celular lo puede un Cajero, como F11.
package permisos_test

import (
	"testing"

	"pos/backend/internal/shared/permisos"
)

func TestCajeroPuedeCancelarLaVentaDeUnCelular(t *testing.T) {
	const ruta = "POST /api/caja/tickets-celular/{venta_id}/cancelar"
	if !permisos.Permitidas[ruta] || permisos.Vedadas[ruta] {
		t.Errorf("%q: permitida=%v vedada=%v; quiero permitida al Cajero", ruta, permisos.Permitidas[ruta], permisos.Vedadas[ruta])
	}
	if _, abierta := permisos.Celular[ruta]; abierta {
		t.Errorf("%q está abierta al celular: es solo de la PC", ruta)
	}
}
