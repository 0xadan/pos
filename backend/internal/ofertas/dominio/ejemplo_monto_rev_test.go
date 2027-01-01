// T-NUE-160 (F4): el ticket de ejemplo trunca como la caja. RF-14, RN-31.
package dominio_test

import (
	"testing"

	"pos/backend/internal/ofertas/dominio"
)

// RN-31: pesable, sobre el importe: el 5 % de $3.333,10 es $166,65 (no $166,66 ni $83,32 × 2).
func TestMontoRev_EjemploPesableTruncaSobreElImporte_RN31(t *testing.T) {
	e, err := dominio.ArmarEjemplo([]dominio.LineaEjemplo{{Descripcion: "Queso", Pesable: true, CantidadMilesimas: 2000,
		PrecioCentavos: 166_655, ImporteCentavos: 333_310, CostoCentavos: 200_000}}, 500, 0)
	if err != nil {
		t.Fatal(err)
	}
	if e.DescuentoCentavos != 16_665 || e.Lineas[0].DescuentoCentavos != 16_665 || e.PagaCentavos != 316_645 ||
		e.GanaCentavos != 116_645 {
		t.Errorf("ejemplo = %+v", e)
	}
}
