package usuarios_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/usuarios"
)

// bloquearYEsperar hace los 5 fallos, comprueba cuánto dura el bloqueo y lo deja vencer.
func (e *entorno) bloquearYEsperar(id int64, quiero time.Duration) {
	e.t.Helper()
	antes := e.reloj.Ahora()
	e.fallarN(e.t.Context(), usuarios.MaxIntentos)
	if _, h := e.intentos(id); h != db.Fecha(antes.Add(quiero)) {
		e.t.Fatalf("bloqueado hasta %q; quiero %q (%v)", h, db.Fecha(antes.Add(quiero)), quiero)
	}
	e.reloj.Avanzar(quiero)
}

// RN-21 RF-26 (auditoría 2026-12-26, B-022): el bloqueo crece si se repite en el mismo día: 5 minutos, 15 y una hora.
// No pasa de una hora, y a las 24 horas del primero vuelve a empezar.
func TestBloqueo_CreceSiSeRepite_B022(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	e.bloquearYEsperar(id, 5*time.Minute)
	e.bloquearYEsperar(id, 15*time.Minute)
	e.bloquearYEsperar(id, time.Hour)
	e.bloquearYEsperar(id, time.Hour) // el tope
	if got := e.cuentaAud(usuarios.AccionUsuarioBloqueado, ""); got != 4 {
		t.Errorf("USUARIO_BLOQUEADO = %d; quiero 4", got)
	}
	e.reloj.Avanzar(24 * time.Hour)
	e.bloquearYEsperar(id, 5*time.Minute)
}

// RN-21 (B-022): poner bien el PIN entre un bloqueo y otro no achica el siguiente. Si no, quien prueba el PIN del Dueño
// espera a que el Dueño lo use y vuelve a empezar de 5 minutos.
func TestBloqueo_ElPINBuenoNoAchicaElSiguiente_B022(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	e.bloquearYEsperar(id, 5*time.Minute)
	if err := e.pedirDueno(t.Context(), e.caja, pinCentinela); err != nil {
		t.Fatal(err)
	}
	if n, h := e.intentos(id); n != 0 || h != "" {
		t.Fatalf("tras el acierto intentos=%d bloqueado=%q; quiero 0 y sin bloqueo", n, h)
	}
	e.bloquearYEsperar(id, 15*time.Minute)
}

// RN-21 (B-022, ADR 0052): cada uno tiene su cuenta. Los bloqueos de un Cajero no alargan el del Dueño.
func TestBloqueo_CreceParaCadaUno_B022(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: c.ID, Rol: "CAJERO", DispositivoID: e.caja})
	for _, quiero := range []time.Duration{5 * time.Minute, 15 * time.Minute} {
		antes := e.reloj.Ahora()
		for i := range usuarios.MaxIntentos {
			_, err := e.svc.RequierePIN(ctx, usuarios.Solicitud{Accion: accionDePrueba, OperadorID: c.ID, DispositivoID: e.caja, PIN: pinOtro})
			if !errors.Is(err, usuarios.ErrPINIncorrecto) {
				t.Fatalf("fallo %d: %v", i+1, err)
			}
		}
		if _, h := e.intentos(c.ID); h != db.Fecha(antes.Add(quiero)) {
			t.Fatalf("Cajero bloqueado hasta %q; quiero %v", h, quiero)
		}
		e.reloj.Avanzar(quiero)
	}
	e.bloquearYEsperar(dueno, 5*time.Minute)
}

// RN-21 (B-022): la escala es 5, 15 y 60 minutos.
func TestDuracionDelBloqueo_B022(t *testing.T) {
	for previos, quiero := range map[int]time.Duration{-1: 5 * time.Minute, 0: 5 * time.Minute, 1: 15 * time.Minute, 2: time.Hour, 3: time.Hour, 50: time.Hour} {
		if got := usuarios.DuracionDelBloqueo(previos); got != quiero {
			t.Errorf("DuracionDelBloqueo(%d) = %v; quiero %v", previos, got, quiero)
		}
	}
}
