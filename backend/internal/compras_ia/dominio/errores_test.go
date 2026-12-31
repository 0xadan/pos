// RNF-04: los errores del puerto LLM y de la clave son sentinelas fijas:
// nunca llevan la clave ni el cuerpo de una respuesta del proveedor (plan
// T-PC1-07, "Reglas de diseño", Gemini). T-PC1-07 (a).
package dominio_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
)

// RNF-04
func TestErrores_SinClaveNiCuerpo(t *testing.T) {
	errs := map[string]error{
		"ErrLLMClaveRechazada":    dominio.ErrLLMClaveRechazada,
		"ErrLLMNoDisponible":      dominio.ErrLLMNoDisponible,
		"ErrLLMRespuestaInvalida": dominio.ErrLLMRespuestaInvalida,
		"ErrClaveInvalida":        dominio.ErrClaveInvalida,
		"ErrSinClave":             dominio.ErrSinClave,
		"ErrModeloNoExiste":       dominio.ErrModeloNoExiste,
		"ErrModeloNoSirve":        dominio.ErrModeloNoSirve,
	}
	vistos := map[string]string{}
	for nombre, e := range errs {
		t.Run(nombre, func(t *testing.T) {
			if e == nil {
				t.Fatal("es nil")
			}
			msj := e.Error()
			if strings.TrimSpace(msj) == "" {
				t.Error("mensaje vacío")
			}
			for _, prohibido := range []string{centinela, "x-goog-api-key", "{", "http"} {
				if strings.Contains(msj, prohibido) {
					t.Errorf("el mensaje %q contiene %q", msj, prohibido)
				}
			}
			if otro, ok := vistos[msj]; ok {
				t.Errorf("mismo mensaje que %s: %q", otro, msj)
			}
			vistos[msj] = nombre
			// Envuelto se sigue reconociendo y solo con su propia sentinela.
			envuelto := fmt.Errorf("sugerir: %w", e)
			for otroNombre, otro := range errs {
				if got := errors.Is(envuelto, otro); got != (otroNombre == nombre) {
					t.Errorf("errors.Is(%s envuelto, %s) = %v", nombre, otroNombre, got)
				}
			}
		})
	}
}
