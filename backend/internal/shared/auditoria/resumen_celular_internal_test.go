package auditoria

import (
	"encoding/json"
	"testing"
)

// RN-21 T-AND1-01: vincular y dar de baja un celular se resumen con su nombre, sin ningún otro dato del detalle.
func TestFrase_Celulares(t *testing.T) {
	for _, accion := range []string{"DISPOSITIVO_VINCULADO", "DISPOSITIVO_REVOCADO"} {
		d := detalleResumen{}
		if err := json.Unmarshal([]byte(`{"nombre":"Celu de Ana"}`), &d); err != nil {
			t.Fatal(err)
		}
		if got := frase(accion, d, "Celu de Ana", 0); got != "Celu de Ana" {
			t.Errorf("%s = %q", accion, got)
		}
	}
}
