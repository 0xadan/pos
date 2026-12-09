// RF-08, 10.5, RN-21 @PC-2: flag y vencimiento del QR editables con PIN,
// mínimo 30 s y efecto al instante. T-PC2-03, tanda 2.
package configuracion_test

import (
	"errors"
	"testing"

	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/flags"
)

func TestGuardar_CobroQR_RF08_RN21(t *testing.T) {
	e := normal(t)
	for _, v := range []string{"PT29S", "PT0S", "10m", ""} {
		_, err := e.guardar("flags", e.flagsCon(func(f *flags.Features) { f.MPQRVencimiento = v }), pin)
		if !errors.Is(err, configuracion.ErrDatosInvalidos) {
			t.Errorf("%q: err = %v; quiero ErrDatosInvalidos", v, err)
		}
	}
	cambio := e.flagsCon(func(f *flags.Features) { f.MPIntegracionEnabled, f.MPQRVencimiento = true, "PT30S" })
	if _, err := e.guardar("flags", cambio, ""); err == nil {
		t.Error("guardó sin PIN")
	}
	if _, err := e.guardar("flags", cambio, pin); err != nil {
		t.Fatalf("PT30S: %v", err)
	}
	if e.leer("flags").PendienteReinicio {
		t.Error("se aplica al instante, sin reinicio")
	}
}
