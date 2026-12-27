package registro_test

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"pos/backend/internal/shared/registro"
)

// B-056, RNF-04: el pánico se registra sin el secreto que traiga, aun con un logger sin filtro.
func TestAtajarPanico_SinSecretos(t *testing.T) {
	for _, c := range []struct {
		panico  any
		secreto string
	}{
		{"token=abc123", "abc123"},
		{errors.New("el servidor rechazó Bearer xyz"), "xyz"},
	} {
		var b bytes.Buffer
		func() {
			defer registro.AtajarPanico(slog.New(slog.NewTextHandler(&b, nil)), "prueba")
			panic(c.panico)
		}()
		// La pila lleva rutas y direcciones: el secreto se busca antes de ella.
		antes, _, _ := strings.Cut(b.String(), "pila=")
		if !strings.Contains(antes, "tarea=prueba") || strings.Contains(antes, c.secreto) {
			t.Errorf("registro = %q", antes)
		}
	}
}
