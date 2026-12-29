package tiemporeal

import (
	"maps"
	"slices"
	"testing"
)

// RF-23 (T-AND1-01, H5): cada aviso que hoy se publica tiene su destino decidido (lo lee el generador de documentación).
func TestAvisosSoloCaja(t *testing.T) {
	quiero := []string{
		"cobro_cc_cambio", "cobro_point_cuotas", "cobro_qr", "cobro_qr_pagado", "cobro_qr_sin_venta", "cobro_visor",
		"cobros_recibidos_estado", "cobros_recibidos_nuevos", "configuracion_cambiada", "dispositivos_cambio",
		"esperas_cuenta_cambio", "impresora", "ticket_visor", "venta_visor",
	}
	if got := slices.Sorted(maps.Keys(AvisosSoloCaja)); !slices.Equal(got, quiero) {
		t.Errorf("AvisosSoloCaja = %v\nquiero %v", got, quiero)
	}
	for aviso := range AvisosSoloCaja {
		if _, hay := avisosCelular[aviso]; hay {
			t.Errorf("%q está en los dos destinos", aviso)
		}
	}
}
