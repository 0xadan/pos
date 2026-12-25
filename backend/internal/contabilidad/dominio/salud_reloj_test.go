package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
)

// RF-75 RNF-15 (auditoría M122): el texto dice el día y la hora de Buenos Aires, y el año solo si no es el de lo último registrado.
func TestAvisoReloj_Texto_M122(t *testing.T) {
	ahora := time.Date(2026, 12, 22, 11, 5, 0, 0, time.UTC)
	for _, c := range []struct {
		ultimo time.Time
		quiero string
	}{
		{time.Time{}, "La PC no pudo confirmar la hora. Dice martes 22/12, 08:05. ¿Está bien?"},
		{ahora.Add(time.Hour), "La PC no pudo confirmar la hora. Dice martes 22/12, 08:05. ¿Está bien?"},
		{ahora.AddDate(1, 0, 0), "La PC no pudo confirmar la hora. Dice martes 22/12/2026, 08:05. ¿Está bien?"},
	} {
		a := dominio.AvisoReloj(false, true, ahora, c.ultimo)
		if a == nil || a.Texto != c.quiero {
			t.Errorf("último %v: %+v; quiero %q", c.ultimo, a, c.quiero)
		}
	}
}
