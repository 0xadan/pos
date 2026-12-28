package dominio_test

import (
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-20, RN-22 (propuesta 0135): avisa desde el monto justo; un centavo menos no; en 0 no avisa nunca.
func TestConvieneRetirar(t *testing.T) {
	casos := []struct {
		nombre          string
		esperado, aviso dinero.Centavos
		quiero          bool
	}{
		{"justo", 20_000_000, 20_000_000, true},
		{"un centavo menos", 19_999_999, 20_000_000, false},
		{"de más", 25_000_000, 20_000_000, true},
		{"apagado", 99_000_000, 0, false},
		{"apagado con el cajón vacío", 0, 0, false},
		{"apagado con el cajón en negativo", -100, 0, false},
	}
	for _, c := range casos {
		if got := dominio.ConvieneRetirar(c.esperado, c.aviso); got != c.quiero {
			t.Errorf("%s: ConvieneRetirar(%d, %d) = %v; quiero %v", c.nombre, c.esperado, c.aviso, got, c.quiero)
		}
	}
}
