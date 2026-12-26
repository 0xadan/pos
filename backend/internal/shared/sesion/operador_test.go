// T-PC4-02 tanda 2: emparejar siempre pide PIN (aun con el Dueño verificado),
// deja verificado al Dueño que lo puso (propuesta 0142) y responde 429 con el bloqueo (RN-21, supuestos 4 y 10).
package sesion_test

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/usuarios"
)

func operadorDueno(e *entorno) context.Context {
	return operador.Con(e.t.Context(), operador.Operador{UsuarioID: e.dueno, Rol: "DUENO", DispositivoID: e.caja})
}

// verificar deja al Dueño verificado en «Caja PC».
func (e *entorno) verificar() {
	e.t.Helper()
	if _, err := e.usu.CambiarOperador(e.t.Context(), e.caja, e.dueno, pinBueno); err != nil {
		e.t.Fatal(err)
	}
}

func TestEmparejar_DuenoVerificadoIgualPidePIN(t *testing.T) {
	e := nuevoEntorno(t)
	e.verificar()
	if _, err := e.svc.Emparejar(t.Context(), ""); err == nil {
		t.Fatal("emparejar con el Dueño verificado y sin PIN no falló")
	}
	if _, err := e.svc.Emparejar(t.Context(), pinMalo); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("PIN malo = %v", err)
	}
	if !e.usu.Exento(operadorDueno(e)) {
		t.Fatal("un rechazo no debía sacar la verificación")
	}
}

func TestEmparejar_DejaVerificadoAlDueno(t *testing.T) {
	e := nuevoEntorno(t)
	e.emparejar()
	if !e.usu.Exento(operadorDueno(e)) {
		t.Error("tras emparejar con su PIN el Dueño no quedó verificado")
	}
}

func TestPostEmparejar_Bloqueo429(t *testing.T) {
	a := nuevaAPI(t, conPIN)
	for i := 0; i < 5; i++ {
		a.emparejarAPI(pinMalo)
	}
	r := a.emparejarAPI(pinBueno)
	if r.codigo != http.StatusTooManyRequests {
		t.Fatalf("= %d %s; quiero 429", r.codigo, r.cuerpo)
	}
	cuerpoIgual(t, r.cuerpo, `{"error":{"codigo":"pin_bloqueado","mensaje":"Demasiados intentos. Probá de nuevo en 5 min."}}`)
	if s, _ := strconv.Atoi(r.cab.Get("Retry-After")); s != 300 {
		t.Errorf("Retry-After = %q; quiero 300", r.cab.Get("Retry-After"))
	}
	if len(r.crudo) != 0 {
		t.Error("con 429 mandó Set-Cookie")
	}
}
