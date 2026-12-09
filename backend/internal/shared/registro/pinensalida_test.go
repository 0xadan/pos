package registro

import "testing"

// RNF-04 / CLAUDE.md "secretos nunca en logs": el detector de PIN en salidas
// no puede dar falsos positivos con los dígitos de una marca de tiempo
// (nanosegundos de slog), porque volvía intermitente a las pruebas.
func TestPINEnSalida_NoConfundeMarcasDeTiempo(t *testing.T) {
	for _, c := range []struct {
		nombre, salida, pin string
		quiero              bool
	}{
		{"nanosegundos con 7391 adentro", `{"time":"2026-12-09T17:21:37.547391814Z","level":"INFO"}`, "7391", false},
		{"nanosegundos que terminan en 7391", `{"time":"2026-12-09T17:21:37.123457391Z"}`, "7391", false},
		{"nanosegundos que empiezan con 7391", `{"time":"2026-12-09T17:21:40.739177202Z"}`, "7391", false},
		{"PIN malo dentro de un número", `{"time":"2026-12-09T17:21:40.173915202Z"}`, "73915", false},
		{"PIN real en JSON", `{"msg":"x","pin":"7391"}`, "7391", true},
		{"PIN real suelto", "pin=7391\n", "7391", true},
		{"PIN real al principio y al final", "7391", "7391", true},
		{"PIN real entre letras", "abc7391def", "7391", true},
		{"PIN no numérico", "el pin es ab-cd", "ab-cd", true},
		{"sin PIN", "todo bien", "7391", false},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if got := PINEnSalida(c.salida, c.pin); got != c.quiero {
				t.Errorf("PINEnSalida(%q, %q) = %v; quiero %v", c.salida, c.pin, got, c.quiero)
			}
		})
	}
}
