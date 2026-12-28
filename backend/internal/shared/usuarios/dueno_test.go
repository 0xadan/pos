// RN-21 (B-105): la consulta del Dueño con PIN es una sola para todos los módulos.
package usuarios_test

import (
	"errors"
	"testing"

	"pos/backend/internal/shared/usuarios"
)

func TestDuenoConPIN(t *testing.T) {
	e := nuevoEntorno(t)
	e.dueno()
	if _, err := usuarios.DuenoConPIN(t.Context(), e.base.Lector()); !errors.Is(err, usuarios.ErrPINSinConfigurar) {
		t.Fatalf("Dueño sin PIN: %v", err)
	}
	id := e.duenoConPIN()
	if got, err := usuarios.DuenoConPIN(t.Context(), e.base.Lector()); err != nil || got != id {
		t.Fatalf("DuenoConPIN = %d, %v; quiero %d", got, err, id)
	}
}
