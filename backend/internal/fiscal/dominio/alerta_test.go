package dominio

import (
	"testing"
	"time"
)

// RF-09 (vencimiento de certificado, alerta con 30 días o menos, días
// calendario de Buenos Aires).
func TestEstadoCertificado_RF09(t *testing.T) {
	ahora := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC) // 12:00 en Buenos Aires
	dia := func(n int, h, m int) time.Time {                // n días después, h:m UTC
		return time.Date(2026, 12, 11+n, h, m, 0, 0, time.UTC)
	}
	casos := []struct {
		nombre string
		vence  time.Time
		ahora  time.Time
		estado EstadoCert
		dias   int
	}{
		{"sin certificado", time.Time{}, ahora, SinCertificado, 0},
		{"31 días: sin alerta", dia(31, 15, 0), ahora, Vigente, 31},
		{"30 días: alerta", dia(30, 15, 0), ahora, PorVencer, 30},
		{"29 días: alerta", dia(29, 15, 0), ahora, PorVencer, 29},
		{"vence hoy más tarde", dia(0, 20, 0), ahora, PorVencer, 0},
		{"venció hoy hace un rato", dia(0, 14, 0), ahora, Vencido, 0},
		{"venció ayer", dia(-1, 15, 0), ahora, Vencido, -1},
		{
			// 23:30 del 10/12 en Buenos Aires = 02:30 UTC del 11/12; vence el
			// 10/01 a las 00:30 de Buenos Aires = 03:30 UTC. En UTC serían 30
			// días (alerta); en Buenos Aires son 31 (sin alerta).
			"borde de medianoche en Buenos Aires",
			time.Date(2027, 1, 10, 3, 30, 0, 0, time.UTC),
			time.Date(2026, 12, 11, 2, 30, 0, 0, time.UTC),
			Vigente, 31,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			estado, dias := EstadoCertificado(c.vence, c.ahora)
			if estado != c.estado || dias != c.dias {
				t.Fatalf("EstadoCertificado = (%q, %d); se esperaba (%q, %d)", estado, dias, c.estado, c.dias)
			}
		})
	}
}
