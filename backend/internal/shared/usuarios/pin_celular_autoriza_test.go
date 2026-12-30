// RF-26, RF-77, RN-21 (T-AND1-02, tanda 1; riesgo R4, ADR 0143): los PIN del Dueño mal puestos para autorizar desde un
// celular se cuentan aparte y nunca bloquean la caja.
package usuarios_test

import (
	"context"
	"errors"
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// autorizaEn pide el PIN del Dueño a una persona operando en un dispositivo.
func (e *entorno) autorizaEn(cajero, disp int64, tipo, pin string) error {
	e.t.Helper()
	ctx := sesion.ConDispositivo(context.Context(e.t.Context()), sesion.Dispositivo{ID: disp, Tipo: tipo})
	ctx = operador.Con(ctx, operador.Operador{UsuarioID: cajero, Rol: operador.RolCajero, DispositivoID: disp})
	_, err := e.svc.RequierePIN(ctx, usuarios.Solicitud{Accion: accionDePrueba, OperadorID: cajero, DispositivoID: disp, PIN: registro.Secreto(pin)})
	return err
}

func TestCelularPINAutoriza_NoBloqueaLaCaja(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ana := e.cajero("Ana")
	uno, dos := e.celular("Uno"), e.celular("Dos")

	for i, disp := range []int64{uno, uno, uno, dos, dos} {
		err := e.autorizaEn(ana.ID, disp, sesion.TipoPWA, "0000")
		// Los primeros cuatro son «incorrecto»; el quinto puede avisar ya el bloqueo.
		if i < 4 && (!errors.Is(err, usuarios.ErrPINIncorrecto) || usuarios.EsBloqueo(err)) {
			t.Fatalf("PIN malo %d = %v; quiero incorrecto", i+1, err)
		}
	}
	calculos := e.contarCalculos(nil)
	for _, disp := range []int64{uno, dos} {
		e.bloqueo("autorizar en el celular", e.autorizaEn(ana.ID, disp, sesion.TipoPWA, pinCentinela), quince/3)
	}
	if n := calculos.Load(); n != 0 {
		t.Errorf("bloqueada, se verificó el PIN %d veces", n)
	}
	for quien, id := range map[string]int64{"Ana": ana.ID, "Dueño": dueno} {
		if n, h := e.intentos(id); n != 0 || h != "" {
			t.Errorf("la cuenta de la caja de %s quedó en %d %q", quien, n, h)
		}
	}
	if err := e.autorizaEn(ana.ID, e.caja, "CAJA", pinCentinela); err != nil {
		t.Errorf("autorizar en la caja = %v", err)
	}
	if _, err := e.svc.CambiarOperador(t.Context(), e.caja, ana.ID, pinCajero); err != nil {
		t.Errorf("Ana en la caja = %v", err)
	}
	// Propósito aparte: tampoco le traba entrar al celular con su propio PIN.
	if err := e.entrarConPIN(uno, ana.ID, pinCajero); err != nil {
		t.Errorf("Ana entrando al celular = %v", err)
	}
	var rechazos, bloqueos int
	for _, f := range e.auditoria() {
		if f.dispositivo != uno && f.dispositivo != dos {
			continue
		}
		switch f.accion {
		case usuarios.AccionPINRechazado:
			rechazos++
		case usuarios.AccionUsuarioBloqueado:
			bloqueos++
		}
	}
	if rechazos < 5 || bloqueos != 1 {
		t.Errorf("auditoría: %d rechazos y %d bloqueos; quiero al menos 5 y 1", rechazos, bloqueos)
	}
}

func TestCelularPINAutoriza_ElBuenoLimpiaLaCuenta(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	ana := e.cajero("Ana")
	cel := e.celular("Celu")
	for range 2 {
		for range 4 {
			if err := e.autorizaEn(ana.ID, cel, sesion.TipoPWA, "0000"); !errors.Is(err, usuarios.ErrPINIncorrecto) {
				t.Fatalf("PIN malo = %v", err)
			}
		}
		if err := e.autorizaEn(ana.ID, cel, sesion.TipoPWA, pinCentinela); err != nil {
			t.Fatalf("PIN bueno antes del quinto = %v", err)
		}
	}
}
