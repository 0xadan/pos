package diagnostico_test

import (
	"testing"
	"time"

	"pos/backend/internal/shared/diagnostico"
	"pos/backend/internal/shared/reloj"
)

// B-063: el diagnóstico muestra las horas con la zona de shared/reloj; el borde de día se ve con horario de verano (2009).
func TestZonaDelDiagnostico(t *testing.T) {
	borde := time.Date(2009, 1, 16, 2, 30, 0, 0, time.UTC)
	if got, quiero := borde.In(diagnostico.BuenosAires).Format("02/01 15:04"), borde.In(reloj.ZonaAR()).Format("02/01 15:04"); got != quiero || got != "16/01 00:30" {
		t.Errorf("diagnóstico = %s; reloj = %s; quiero 16/01 00:30", got, quiero)
	}
}
