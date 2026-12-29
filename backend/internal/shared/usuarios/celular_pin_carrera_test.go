// T-AND1-01, ronda 2 de F4: lo que pasa mientras se calcula el PIN de un celular (RF-26, RN-21).
package usuarios_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

func (e *entorno) escribir(q string, args ...any) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...); err != nil {
		e.t.Fatal(err)
	}
}

// durante corre hacer mientras se calcula el primer Argon2.
func (e *entorno) durante(hacer func()) {
	e.contarCalculos(func(n int32) {
		if n == 1 {
			hacer()
		}
	})
}

// La caja bloquea a la persona a mitad del cálculo: el PIN bueno no entra.
func TestCelularPIN_BloqueoDeLaCajaDuranteElCalculo(t *testing.T) {
	for _, rol := range []string{"DUENO", "CAJERO"} {
		t.Run(rol, func(t *testing.T) {
			e := nuevoEntorno(t)
			id, pin := e.duenoConPIN(), pinCentinela
			if rol == "CAJERO" {
				id, pin = e.cajero("Ana").ID, pinCajero
			}
			cel := e.celular("Celu")
			e.durante(func() {
				e.escribir("UPDATE usuario SET intentos_fallidos = 5, bloqueado_hasta = ? WHERE id = ?",
					db.Fecha(e.reloj.Ahora().Add(5*time.Minute)), id)
			})
			op, llave, err := e.svc.EntrarCelular(t.Context(), cel, id, registro.Secreto(pin))
			e.bloqueo("entrar", err, 5*time.Minute)
			if llave != "" || op.UsuarioID != 0 {
				t.Errorf("entró: operador %+v, con llave %v", op, llave != "")
			}
			if c := e.columnaOperador(cel); c.Valid {
				t.Errorf("quedó guardado el operador %d", c.Int64)
			}
		})
	}
}

// Cortar la conexión a mitad del cálculo no ahorra el intento.
func TestCelularPIN_CortarLaConexionCuentaIgual(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	ctx, cancelar := context.WithCancel(t.Context())
	defer cancelar()
	e.durante(cancelar)
	if _, _, err := e.svc.EntrarCelular(ctx, cel, dueno, "0000"); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Errorf("PIN malo con la conexión cortada = %v; quiero incorrecto", err)
	}
	if n := e.cuentaAud(usuarios.AccionPINRechazado, ""); n != 1 {
		t.Errorf("rechazos auditados = %d; quiero 1", n)
	}
	e.fallarCelular(cel, dueno, usuarios.MaxIntentos-1)
	e.bloqueo("después de cinco", e.entrarConPIN(cel, dueno, pinCentinela), 5*time.Minute)
}

// El PIN cambia mientras entra: el que se comprobó ya no vale.
func TestCelularPIN_CambiaElPINDuranteElCalculo(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ana := e.cajero("Ana")
	cel := e.celular("Celu")
	e.durante(func() {
		e.escribir("UPDATE usuario SET pin_hash = (SELECT pin_hash FROM usuario WHERE id = ?) WHERE id = ?", dueno, ana.ID)
	})
	if err := e.entrarConPIN(cel, ana.ID, pinCajero); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Errorf("entrar con el PIN viejo = %v; quiero incorrecto", err)
	}
	if c := e.columnaOperador(cel); c.Valid {
		t.Errorf("quedó guardado el operador %d", c.Int64)
	}
}

// Con los dos bloqueos a la vez vale el que termina más tarde.
func TestCelularPIN_ValeElBloqueoMasLargo(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	e.fallarCelular(cel, dueno, usuarios.MaxIntentos)
	e.reloj.Avanzar(5 * time.Minute)
	e.fallarCelular(cel, dueno, usuarios.MaxIntentos)
	for _, c := range []struct {
		caso         string
		caja, quiero time.Duration
	}{
		{"la caja, más corto", 5 * time.Minute, 15 * time.Minute},
		{"la caja, más largo", time.Hour, time.Hour},
	} {
		e.escribir("UPDATE usuario SET bloqueado_hasta = ? WHERE id = ?", db.Fecha(e.reloj.Ahora().Add(c.caja)), dueno)
		e.bloqueo(c.caso, e.entrarConPIN(cel, dueno, pinCentinela), c.quiero)
	}
}

// Si el tic no puede leer la base, saca a los Dueños de los celulares.
func TestCelularCorte_SinBaseSacaAlDueno(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	e.entrarDueno(cel, dueno)
	cortes := conCortes(e)
	e.svc.VencerCelulares()
	cortes.quiere(t, "con la base bien")
	if err := e.base.Cerrar(); err != nil {
		t.Fatal(err)
	}
	e.svc.VencerCelulares()
	cortes.quiere(t, "sin base", cel)
}
