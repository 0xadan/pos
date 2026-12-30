// RF-26, RF-77, RN-21 (T-AND1-02, F4: T6): entrar con el PIN propio no borra los PIN del Dueño mal puestos.
package usuarios_test

import (
	"errors"
	"testing"

	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

func TestCelularPINAutoriza_EntrarConElPropioNoBorraLosFallos_RN21(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	ana := e.cajero("Ana")
	cel := e.celular("Celu")
	for i := range 4 {
		if err := e.autorizaEn(ana.ID, cel, sesion.TipoPWA, "0000"); !errors.Is(err, usuarios.ErrPINIncorrecto) || usuarios.EsBloqueo(err) {
			t.Fatalf("PIN malo %d = %v; quiero incorrecto", i+1, err)
		}
	}
	if err := e.entrarConPIN(cel, ana.ID, pinCajero); err != nil {
		t.Fatalf("Ana entrando con su PIN = %v", err)
	}
	if err := e.autorizaEn(ana.ID, cel, sesion.TipoPWA, "0000"); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("quinto PIN malo = %v", err)
	}
	// El quinto bloqueó: ni el PIN bueno del Dueño pasa.
	e.bloqueo("autorizar tras el quinto fallo", e.autorizaEn(ana.ID, cel, sesion.TipoPWA, pinCentinela), quince/3)
}
