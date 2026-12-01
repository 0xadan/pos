// RNF-04: validación de la clave del LLM antes de pedir el PIN o cifrarla
// (plan T-PC1-07, "Interfaces": 1 a 256 caracteres, ASCII imprimible, sin
// espacios; el formato de Google no está documentado, así que no se chequea
// el prefijo). T-PC1-07 (a).
package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// centinela es la clave de prueba (nunca una AIza… real).
const centinela = "CLAVE-CENTINELA-T07"

// RNF-04
func TestValidarClave(t *testing.T) {
	casos := []struct {
		nombre string
		clave  string
		ok     bool
	}{
		{"centinela", centinela, true},
		{"vacía", "", false},
		{"un carácter", "x", true},
		{"256 caracteres", strings.Repeat("k", 256), true},
		{"257 caracteres", strings.Repeat("k", 257), false},
		{"sin prefijo de Google", "abc123", true},
		{"con prefijo de Google", "AIzaSyFALSA-de-prueba_0123456789", true},
		{"signos imprimibles", "a-b_c.d~e!f@g#h$i%^&*()[]{}<>?/|=+:;,'\"`", true},
		{"espacio en el medio", "CLAVE CENTINELA", false},
		{"espacio al final", centinela + " ", false},
		{"espacio al principio", " " + centinela, false},
		{"tab", "CLAVE\tCENTINELA", false},
		{"salto de línea", centinela + "\n", false},
		{"retorno de carro", centinela + "\r", false},
		{"carácter de control", "CLAVE\x01CENTINELA", false},
		{"DEL", "CLAVE\x7fCENTINELA", false},
		{"no ASCII (ñ)", "CLAVE-CENTIÑELA", false},
		{"no ASCII (espacio duro)", "CLAVE CENTINELA", false},
		{"byte inválido", "CLAVE\xffCENTINELA", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := dominio.ValidarClave(registro.Secreto(c.clave))
			if c.ok && err != nil {
				t.Fatalf("ValidarClave(%q) = %v; quiero nil", c.nombre, err)
			}
			if !c.ok {
				if !errors.Is(err, dominio.ErrClaveInvalida) {
					t.Fatalf("ValidarClave(%s) = %v; quiero ErrClaveInvalida", c.nombre, err)
				}
				if strings.Contains(err.Error(), "CENTINELA") || (len(c.clave) > 3 && strings.Contains(err.Error(), c.clave)) {
					t.Errorf("el error repite la clave: %q", err)
				}
			}
		})
	}
}
