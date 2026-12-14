// T-DIS-04, RF-15: cuándo la etiqueta muestra el precio anterior tachado.
package dominio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-15 T-DIS-04
func TestEtiqueta_SinPrecioAnteriorSiNoCorresponde(t *testing.T) {
	c := func(v int64) *dinero.Centavos { x := dinero.Centavos(v); return &x }
	casos := []struct {
		nombre   string
		motivo   dominio.MotivoEtiqueta
		precio   *dinero.Centavos
		anterior *dinero.Centavos
		queda    bool
	}{
		{"cambio manual", dominio.MotivoPrecioManual, c(480_000), c(450_000), true},
		{"aumento masivo", dominio.MotivoAumentoMasivo, c(495_000), c(450_000), true},
		{"agregada a mano", dominio.MotivoManual, c(480_000), c(450_000), false},
		{"sin historial", dominio.MotivoPrecioManual, c(480_000), nil, false},
		{"anterior igual al actual", dominio.MotivoPrecioManual, c(480_000), c(480_000), false},
	}
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			e := dominio.Etiqueta{Motivo: k.motivo, PrecioCentavos: k.precio, PrecioAnteriorCentavos: k.anterior}
			e.SinPrecioAnteriorSiNoCorresponde()
			if (e.PrecioAnteriorCentavos != nil) != k.queda {
				t.Errorf("anterior = %v, quiero que quede: %v", e.PrecioAnteriorCentavos, k.queda)
			}
		})
	}
}
