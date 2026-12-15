package main

import (
	"testing"

	posdom "pos/backend/internal/pos/dominio"
)

// RF-22 (T-PC5-06): config/rentabilidad.json, defectos y errores.
func TestConfigRentabilidad_DefectoEInvalida(t *testing.T) {
	c, err := cargarConfigRentabilidad(t.TempDir() + "/no-existe.json")
	if err != nil || c != posdom.ConfigRentabilidadPorDefecto() {
		t.Fatalf("%+v %v", c, err)
	}
	c, err = decodificarConfigRentabilidad([]byte(`{"margen_alto_pb": 3000}`))
	if err != nil || c.MargenAltoPB != 3000 || c.MargenBajoPB != 1000 {
		t.Fatalf("%+v %v", c, err)
	}
	for _, mal := range []string{`{`, `{"margen_bajo_pb": 9000}`, `{"frecuencia_corte_pb": 0}`, `{"otro": 1}`, `{} {}`} {
		if _, err := decodificarConfigRentabilidad([]byte(mal)); err == nil {
			t.Errorf("%s debería fallar", mal)
		}
	}
}
