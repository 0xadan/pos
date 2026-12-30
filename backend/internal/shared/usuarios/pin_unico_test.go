package usuarios_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// RF-26 RN-21 (ADR 0107): el PIN de un usuario activo no se puede repetir, y probar muchos frena todo cambio.
func TestPINUnico_RF26(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	aut := usuarios.Autorizacion{AutorizadoPor: dueno}
	crear := func(nombre, pin string) (usuarios.Usuario, error) {
		return e.svc.CrearUsuario(t.Context(), "CAJERO", nombre, registro.Secreto(pin), aut, dueno, e.caja)
	}
	cambiar := func(id int64, pin string) error {
		return e.svc.CambiarPINCajero(t.Context(), id, registro.Secreto(pin), aut, dueno, e.caja)
	}
	ana, err := crear("Ana", "2468")
	if err != nil {
		t.Fatal(err)
	}
	beto, err := crear("Beto", "1357")
	if err != nil {
		t.Fatal(err)
	}
	if err := cambiar(ana.ID, "2468"); err != nil {
		t.Errorf("repetir el propio = %v; quiero nil", err)
	}
	if _, err := crear("Cata", pinCentinela); !errors.Is(err, usuarios.ErrPINRepetido) {
		t.Errorf("alta con el PIN del Dueño = %v; quiero ErrPINRepetido", err)
	}
	if _, err := crear("Cata", "2468"); !errors.Is(err, usuarios.ErrPINRepetido) {
		t.Errorf("alta repetida = %v", err)
	}
	if err := cambiar(beto.ID, "2468"); !errors.Is(err, usuarios.ErrPINRepetido) {
		t.Errorf("cambio repetido = %v", err)
	}
	if err := e.svc.CambiarPINDueno(t.Context(), registro.Secreto(pinCentinela), "1357", e.caja); !errors.Is(err, usuarios.ErrPINRepetido) {
		t.Errorf("PIN del Dueño igual al de un cajero = %v", err)
	}
	// El de un dado de baja queda libre.
	if err := e.svc.DarDeBajaCajero(t.Context(), beto.ID, aut, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	if err := cambiar(ana.ID, "1357"); err != nil {
		t.Errorf("PIN de un dado de baja = %v; quiero nil", err)
	}

	// Quinta coincidencia en la hora: se frena todo, también un PIN libre.
	if _, err := crear("Dani", "1357"); !errors.Is(err, usuarios.ErrPINRepetido) {
		t.Fatalf("quinta = %v", err)
	}
	var bloq usuarios.ErrPINBloqueado
	if _, err := crear("Dani", "9753"); !errors.As(err, &bloq) || bloq.Espera <= 0 {
		t.Fatalf("con el tope = %v; quiero bloqueo", err)
	}
	e.reloj.Avanzar(time.Hour)
	if _, err := crear("Dani", "9753"); err != nil {
		t.Errorf("pasada la hora = %v", err)
	}
}
