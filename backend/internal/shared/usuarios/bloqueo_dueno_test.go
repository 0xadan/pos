package usuarios_test

import (
	"errors"
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// RN-21: un Cajero no puede probar el PIN del Dueño sin fin entrando de nuevo con el suyo: entrar con el PIN propio no
// borra los fallos contra el PIN del Dueño. Los suyos propios sí se borran.
func TestBloqueo_EntrarConElPINPropioNoBorraLosFallosContraElDueno(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	c := e.cajero("Ana")
	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: c.ID, Rol: "CAJERO", DispositivoID: e.caja})
	entrar := func(pin string) error {
		_, err := e.svc.CambiarOperador(t.Context(), e.caja, c.ID, registro.Secreto(pin))
		return err
	}
	probar := func(pin registro.Secreto) error {
		_, err := e.svc.RequierePIN(ctx, usuarios.Solicitud{Accion: accionDePrueba, OperadorID: c.ID, DispositivoID: e.caja, PIN: pin})
		return err
	}

	// Solo errores propios: entrar bien los borra, como siempre.
	for range 4 {
		_ = entrar(pinCajeroMal)
	}
	if err := entrar(pinCajero); err != nil {
		t.Fatal(err)
	}
	if n, _ := e.intentos(c.ID); n != 0 {
		t.Fatalf("tras errores propios y entrar: intentos = %d; quiero 0", n)
	}

	// Contra el PIN del Dueño: entrar con el suyo no los borra.
	for range 4 {
		_ = probar(pinOtro)
	}
	for range 3 { // tampoco a la segunda o tercera vez
		if err := entrar(pinCajero); err != nil {
			t.Fatal(err)
		}
	}
	if n, _ := e.intentos(c.ID); n != 4 {
		t.Fatalf("intentos = %d; quiero 4", n)
	}
	_ = probar(pinOtro)
	var bloq usuarios.ErrPINBloqueado
	if err := entrar(pinCajero); !errors.As(err, &bloq) {
		t.Fatalf("al quinto = %v; quiero bloqueado", err)
	}
}
