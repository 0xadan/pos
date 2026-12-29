// RN-10, RN-19, RNF-15 (FIX-20261229-simulacion-3, M1): la fecha de un comprobante numerado solo se corrige hacia atrás,
// con el mismo número, en PendienteCAE y sin CAE.
package migrations_test

import "testing"

func TestComprobanteFiscal_FechaAdelantadaSeCorrige(t *testing.T) {
	f := nuevoFixtureCF(t)
	id := f.debeInsertar(m{"punto_venta": 5})
	f.debeActualizar(id, m{"numero": 7, "fecha_cbte": "2027-01-30"})
	for nombre, cols := range map[string]m{
		"hacia adelante":   {"fecha_cbte": "2027-02-01"},
		"a vacía":          {"fecha_cbte": nil},
		"con otro número":  {"fecha_cbte": "2026-12-31", "numero": 8},
		"junto con el CAE": {"fecha_cbte": "2026-12-31", "estado": "FacturadaCAE", "cae": "63288001286615", "cae_vto": "2027-01-10"},
		"con otro monto":   {"fecha_cbte": "2026-12-31", "monto_centavos": 999},
	} {
		if f.actualizar(id, cols) == nil {
			t.Errorf("cambió %s", nombre)
		}
	}
	f.debeActualizar(id, m{"fecha_cbte": "2026-12-31"})
	f.debeActualizar(id, m{"estado": "FacturadaCAE", "cae": "63288001286615", "cae_vto": "2027-01-10"})
	if f.actualizar(id, m{"fecha_cbte": "2026-12-30"}) == nil {
		t.Error("cambió la fecha con CAE")
	}
}
