// PC-4 H7c, H8 (RN-21): traducción común de errores de PIN y nombre del operador por el servicio.
package usuarios_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/usuarios"
)

func TestTraducirErrorPIN(t *testing.T) {
	casos := []struct {
		err    error
		quiero usuarios.ErrorPIN
		ok     bool
	}{
		{usuarios.ErrFormatoPIN, usuarios.ErrorPIN{Codigo: "pin_formato", Mensaje: usuarios.ErrFormatoPIN.Error(), Estado: http.StatusBadRequest}, true},
		{fmt.Errorf("x: %w", usuarios.ErrPINIncorrecto), usuarios.ErrorPIN{Codigo: "pin_incorrecto", Mensaje: usuarios.ErrPINIncorrecto.Error(), Estado: http.StatusForbidden}, true},
		{usuarios.ErrSinDueno, usuarios.ErrorPIN{}, false},
		{nil, usuarios.ErrorPIN{}, false},
		{usuarios.ErrPINBloqueado{Hasta: time.Now(), Espera: time.Minute}, usuarios.ErrorPIN{}, false}, // el bloqueo se resuelve aparte
	}
	for i, c := range casos {
		got, ok := usuarios.TraducirErrorPIN(c.err)
		if ok != c.ok || got != c.quiero {
			t.Errorf("caso %d: %+v, %v; quiero %+v, %v", i, got, ok, c.quiero, c.ok)
		}
	}
}

func TestNombreDe(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	c := e.cajero("Ana")
	if n, err := e.svc.NombreDe(t.Context(), c.ID); err != nil || n != "Ana" {
		t.Errorf("NombreDe(cajero) = %q, %v; quiero Ana", n, err)
	}
	if n, err := e.svc.NombreDe(t.Context(), 9999); err != nil || n != "" {
		t.Errorf("NombreDe(inexistente) = %q, %v; quiero vacío sin error", n, err)
	}
}
