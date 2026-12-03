// Errores del turno de caja con código de API y mensaje para el cajero
// (sección 11; CLAUDE.md: mensajes en rioplatense, cortos y sin jerga). Plan
// T-PC1-09, "API": 400 datos_invalidos, 409 turno_abierto, 409 falta_dueno,
// 409 sin_turno. RF-20 RF-63. T-PC1-09.
package dominio_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
)

// RF-20 RF-63 A1
func TestErrores_Mensajes(t *testing.T) {
	casos := []struct {
		err     *dominio.Error
		codigo  string
		mensaje string
	}{
		{dominio.ErrFondoInvalido, "datos_invalidos", "El fondo fijo tiene que ser un importe entre $0 y $100.000.000."},
		{dominio.ErrTurnoAbierto, "turno_abierto", "La caja ya está abierta."},
		{dominio.ErrSinTurno, "sin_turno", "Abrí la caja con F antes de vender."},
		{dominio.ErrFaltaDueno, "falta_dueno", "Primero configurá el PIN del Dueño."},
	}
	jerga := []string{"sql", "constraint", "unique", "null", "tx", "check", "error:"}
	for _, c := range casos {
		t.Run(c.codigo, func(t *testing.T) {
			if c.err == nil {
				t.Fatal("error nil")
			}
			if c.err.Codigo != c.codigo || c.err.Mensaje != c.mensaje {
				t.Errorf("error = {%q, %q}; quiero {%q, %q}", c.err.Codigo, c.err.Mensaje, c.codigo, c.mensaje)
			}
			for _, p := range jerga {
				if strings.Contains(strings.ToLower(c.err.Mensaje), p) {
					t.Errorf("mensaje %q con jerga (%q)", c.err.Mensaje, p)
				}
			}
			if c.err.Error() == "" {
				t.Error("Error() vacío")
			}
			envuelto := fmt.Errorf("abrir turno: %w", c.err)
			if !errors.Is(envuelto, c.err) || !esError(envuelto, c.err) {
				t.Error("envuelto con %w no se reconoce")
			}
		})
	}
	// Distintos entre sí (errors.Is por identidad).
	for i, a := range casos {
		for j, b := range casos {
			if i != j && errors.Is(a.err, b.err) {
				t.Errorf("%s se confunde con %s", a.codigo, b.codigo)
			}
		}
	}
}
