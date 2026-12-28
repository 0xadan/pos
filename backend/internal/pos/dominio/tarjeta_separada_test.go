package dominio

import (
	"strings"
	"testing"
)

// T-NUE-73, RF-53: la cuenta sin tarjeta a mano no cobra a mano y la cuenta sin Point no cobra por Point.
func TestTarjetaManualYPointSeparadas_RF53(t *testing.T) {
	id := int64(1)
	v := &Venta{Estado: VentaEnCurso, TotalFinalCentavos: 1000, Items: []ItemVenta{{CantidadMilesimas: 1000}}}
	tramo := TramoCobro{Medio: MedioTarjeta, MontoCentavos: 1000, CuentaCobroID: &id}
	cuenta := func(sinManual, sinPoint bool) map[int64]CuentaCobro {
		return map[int64]CuentaCobro{id: {ID: id, Tipo: "MP", Activo: true, AdmiteTarjeta: true,
			SinTarjetaManual: sinManual, SinPoint: sinPoint}}
	}
	if err := ValidarTramoIntegrado(v, nil, tramo, cuenta(false, true)); err == nil || !strings.Contains(err.Error(), "Point") {
		t.Errorf("Point en cuenta sin Point = %v", err)
	}
	if err := ValidarTramoIntegrado(v, nil, tramo, cuenta(true, false)); err != nil {
		t.Errorf("Point en cuenta con Point = %v", err)
	}
}
