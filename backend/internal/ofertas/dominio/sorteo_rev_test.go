// T-NUE-161: el límite del tope de números por compra. RN-32, RF-100.
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/ofertas/dominio"
)

func TestSorteoRev_TopeHasta100_RN32(t *testing.T) {
	for tope, quiero := range map[int][]dominio.ErrorSorteo{
		100: nil,
		101: {{Campo: "tope", Mensaje: "Poné hasta 100."}},
	} {
		d := soValido()
		d.Tope = tope
		if e := dominio.ValidarSorteo(d, true, soAhora); !slices.Equal(e, quiero) {
			t.Errorf("tope %d: %+v; quiero %+v", tope, e, quiero)
		}
	}
}
