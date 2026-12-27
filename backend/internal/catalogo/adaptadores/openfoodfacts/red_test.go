// B-057 (ADR 0049): ninguna prueba de este paquete sale a internet.
package openfoodfacts_test

import (
	"os"
	"testing"

	"pos/backend/internal/shared/redpruebas"
)

func TestMain(m *testing.M) {
	redpruebas.SoloLoopback()
	os.Exit(m.Run())
}

// B-057
func TestRed_SoloLoopback(t *testing.T) { redpruebas.Comprobar(t) }
