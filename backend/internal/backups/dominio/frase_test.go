// RNF-04 (T-PC6-14): una frase que no se puede volver a escribir en la terminal es un backup perdido.
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/registro"
)

func TestValidarFrase(t *testing.T) {
	casos := []struct {
		nombre, frase, confirmacion string
		quiero                      error
	}{
		{"buena", "el molino 2026", "el molino 2026", nil},
		{"con ñ y tildes", "ñandú ágil", "ñandú ágil", nil},
		{"200 caracteres de 2 bytes", strings.Repeat("ñ", 200), strings.Repeat("ñ", 200), nil},
		{"201 caracteres", strings.Repeat("a", 201), strings.Repeat("a", 201), dominio.ErrFraseInvalida},
		{"vacía", "", "", dominio.ErrFraseVacia},
		{"vacía con confirmación", "", "algo", dominio.ErrFraseVacia},
		{"distintas", "el molino", "El molino", dominio.ErrFrasesDistintas},
		{"sin confirmar", "el molino", "", dominio.ErrFrasesDistintas},
		{"espacio al final", "el molino ", "el molino ", dominio.ErrFraseInvalida},
		{"espacio adelante", " el molino", " el molino", dominio.ErrFraseInvalida},
		{"solo espacios", "   ", "   ", dominio.ErrFraseInvalida},
		{"espacio duro al final", "el molino ", "el molino ", dominio.ErrFraseInvalida},
		{"salto de línea", "el\nmolino", "el\nmolino", dominio.ErrFraseInvalida},
		{"tabulación", "el\tmolino", "el\tmolino", dominio.ErrFraseInvalida},
		{"UTF-8 inválido", "el\xffmolino", "el\xffmolino", dominio.ErrFraseInvalida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if err := dominio.ValidarFrase(registro.Secreto(c.frase), registro.Secreto(c.confirmacion)); !errors.Is(err, c.quiero) {
				t.Errorf("ValidarFrase = %v; quiero %v", err, c.quiero)
			}
		})
	}
}
