package auditoria

import (
	"testing"

	"pos/backend/internal/shared/reloj"
)

// B-063: la auditoría usa la zona de shared/reloj, no una copia.
func TestZonaDeLaAuditoria(t *testing.T) {
	if zonaAR != reloj.ZonaAR() {
		t.Error("la auditoría tiene su propia copia de la zona")
	}
}
