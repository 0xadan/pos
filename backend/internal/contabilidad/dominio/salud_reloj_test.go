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

// RF-20 RNF-15 (auditoría 2026-12-26, B-008; decisión D7 a): si en el turno abierto hay algo anotado con una hora
// posterior a la de ahora, la hora de la PC retrocedió. El Cierre Z avisa y no frena. Un minuto de diferencia no avisa.
func TestAvisoHoraPosterior_B008(t *testing.T) {
	ahora := time.Date(2026, 12, 22, 11, 5, 0, 0, time.UTC)
	for _, ultimo := range []time.Time{{}, ahora.Add(-time.Hour), ahora, ahora.Add(time.Minute)} {
		if a := dominio.AvisoHoraPosterior(ahora, ultimo); a != nil {
			t.Errorf("último %v: %+v; quiero sin aviso", ultimo, a)
		}
	}
	a := dominio.AvisoHoraPosterior(ahora, ahora.Add(time.Minute+time.Second))
	if a == nil || a.Codigo != dominio.CodigoHoraPosteriorEnTurno || a.Nivel != dominio.NivelAdvertencia ||
		a.Texto != "La hora de la PC se atrasó: hay ventas de este turno anotadas más tarde que ahora." {
		t.Errorf("aviso = %+v", a)
	}
}
