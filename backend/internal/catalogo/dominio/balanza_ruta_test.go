// RF-03 10.4 RN-21 ADR 0025 (T-PC4-01, revisión I1): forma de la ruta de
// archivo_plu. Las carpetas de secretos y de config las prohíbe cmd/server
// (ver cmd/server/balanza_revision_test.go).
package dominio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
)

func TestConfigBalanza_Validar_RutaSegura_I1(t *testing.T) {
	cfg := func(ruta string) dominio.ConfigBalanza {
		return dominio.ConfigBalanza{ArchivoPLU: ruta, FormatoPLU: dominio.FormatoPLUGenerico1}
	}
	for _, ok := range []string{"", "/mnt/balanza/plu.csv", "/mnt/balanza/plu.txt", "/mnt/balanza/plu.csv"} {
		if err := cfg(ok).Validar(); err != nil {
			t.Errorf("Validar(%q) = %v; quiero nil", ok, err)
		}
	}
	for _, mala := range []string{
		"/mnt/balanza/../secretos/plu.csv", // con ..
		"/mnt/balanza/./plu.csv",           // no limpia
		"/mnt//balanza/plu.csv",            // no limpia
		"/mnt/balanza/",                    // directorio
		"/mnt/balanza/plu.xlsx",            // extensión
		"/mnt/balanza/plu",                 // sin extensión
		"/var/lib/pos/pos.db",              // la base guardarrailes:permitir literal de una ruta prohibida: la validación no escribe a disco
	} {
		if err := cfg(mala).Validar(); err == nil {
			t.Errorf("Validar(%q) = nil; quiero datos_invalidos", mala)
		}
	}
}
