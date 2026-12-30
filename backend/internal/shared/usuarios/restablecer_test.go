// T-NUE-139 (propuesta 0126), RF-26 RNF-04 RN-21: PIN nuevo del Dueño cuando lo olvidó. La frase la comprueba
// quien llama (`pos-server dueno-pin restablecer`).
package usuarios_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// RF-26 HU-03: el nuevo autoriza y el anterior no, aunque el Dueño estuviera bloqueado; no cambia nada más.
func TestRestablecerPINDueno_RF26(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	if !slices.Contains(usuarios.Acciones(), "PIN_DUENO_RESTABLECIDO") {
		t.Fatalf("Acciones() = %v", usuarios.Acciones())
	}
	for range usuarios.MaxIntentos {
		_ = e.autoriza("0000")
	}
	if err := e.autoriza(pinCentinela); !usuarios.EsBloqueo(err) {
		t.Fatalf("el Dueño no quedó bloqueado: %v", err)
	}
	antes := e.usuarios()[0]
	e.reloj.Avanzar(time.Second)

	if err := e.svc.RestablecerPINDueno(t.Context(), pinNuevo, e.caja); err != nil {
		t.Fatalf("RestablecerPINDueno: %v", err)
	}
	if err := e.autoriza(pinNuevo); err != nil {
		t.Errorf("el PIN nuevo no autoriza: %v", err)
	}
	despues := e.usuarios()[0]
	if despues.intentos != 0 || despues.bloqueado.Valid {
		t.Errorf("quedó con intentos=%d bloqueado=%v", despues.intentos, despues.bloqueado)
	}
	despues.pinHash, despues.intentos, despues.bloqueado, despues.actualizado = antes.pinHash, antes.intentos, antes.bloqueado, antes.actualizado
	if despues != antes {
		t.Errorf("cambió otro dato del Dueño: %+v; antes %+v", despues, antes)
	}
	filas := e.auditoria()
	f := filas[len(filas)-1]
	if f.accion != usuarios.AccionPINDuenoRestablecido || f.usuario != id || f.dispositivo != e.caja ||
		f.entidad != "usuario" || f.entidadID.Int64 != id || f.autorizadoPor.Valid {
		t.Errorf("auditoría = %+v; quiero PIN_DUENO_RESTABLECIDO del Dueño, sin PIN que autorice", f)
	}
	if err := e.autoriza(pinCentinela); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Errorf("el PIN viejo: %v; quiero ErrPINIncorrecto", err)
	}
	for _, f := range e.auditoria() {
		if strings.Contains(f.detalle, pinNuevo) || strings.Contains(f.detalle, "argon2") {
			t.Errorf("RNF-04: detalle con secretos: %s", f.detalle)
		}
	}
}

// RF-26 RN-21: lo que no se puede no cambia el PIN ni deja PIN_DUENO_RESTABLECIDO.
func TestRestablecerPINDueno_Rechazos_RN21(t *testing.T) {
	casos := []struct {
		nombre, pin string
		preparar    func(e *entorno)
		quiero      error
	}{
		{"formato", "12a4", func(e *entorno) { e.duenoConPIN() }, usuarios.ErrFormatoPIN},
		{"sin PIN todavía", pinNuevo, func(e *entorno) { e.dueno() }, usuarios.ErrPINSinConfigurar},
		{"sin Dueño", pinNuevo, func(*entorno) {}, usuarios.ErrSinDueno},
		{"Dueño inactivo", pinNuevo, func(e *entorno) {
			e.duenoConPIN()
			e.ejecutar("UPDATE usuario SET activo = 0")
		}, usuarios.ErrSinDueno},
		{"el de un cajero", "2468", func(e *entorno) {
			id := e.duenoConPIN()
			if _, err := e.svc.CrearUsuario(t.Context(), "CAJERO", "Ana", "2468", usuarios.Autorizacion{AutorizadoPor: id}, id, e.caja); err != nil {
				t.Fatal(err)
			}
		}, usuarios.ErrPINRepetido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			c.preparar(e)
			antes := e.usuarios()
			if err := e.svc.RestablecerPINDueno(t.Context(), registro.Secreto(c.pin), e.caja); !errors.Is(err, c.quiero) {
				t.Errorf("err = %v; quiero %v", err, c.quiero)
			}
			if !slices.Equal(e.usuarios(), antes) {
				t.Error("cambió la tabla de usuarios")
			}
			if n := e.cuantas("PIN_DUENO_RESTABLECIDO"); n != 0 {
				t.Errorf("PIN_DUENO_RESTABLECIDO = %d; quiero 0", n)
			}
		})
	}
}

// RN-21: si falla la auditoría, el PIN no cambia (misma transacción).
func TestRestablecerPINDueno_MismaTransaccion_RN21(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	e.ejecutar(`CREATE TRIGGER falla_restablecer BEFORE INSERT ON log_auditoria
		WHEN NEW.accion = 'PIN_DUENO_RESTABLECIDO' BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`)
	if err := e.svc.RestablecerPINDueno(t.Context(), pinNuevo, e.caja); err == nil || !strings.Contains(err.Error(), "falla de prueba") {
		t.Fatalf("err = %v; quiero la falla de la auditoría", err)
	}
	if err := e.autoriza(pinCentinela); err != nil {
		t.Errorf("el PIN de antes dejó de servir: %v", err)
	}
}

// RF-26: si otro cambió el PIN mientras tanto, no lo pisa.
func TestRestablecerPINDueno_CambioSimultaneo_RF26(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	otro, err := e.hash.Hashear("5555")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := e.base.Escritor().BeginTx(t.Context(), nil) // tiene la única conexión de escritura
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	fin := make(chan error, 1)
	esperas := e.base.Escritor().Stats().WaitCount
	go func() { fin <- e.svc.RestablecerPINDueno(t.Context(), pinNuevo, e.caja) }()
	for limite := time.Now().Add(20 * time.Second); e.base.Escritor().Stats().WaitCount == esperas; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(limite) {
			t.Fatal("RestablecerPINDueno no llegó a la transacción")
		}
	}
	if _, err := tx.ExecContext(t.Context(), "UPDATE usuario SET pin_hash = ? WHERE id = ?", otro, id); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-fin; !errors.Is(err, usuarios.ErrPINCambiado) {
		t.Errorf("err = %v; quiero ErrPINCambiado", err)
	}
	if err := e.autoriza("5555"); err != nil {
		t.Errorf("pisó el cambio de otro: %v", err)
	}
}

// RN-21: cada frase equivocada queda como PIN_RECHAZADO y no cuenta para el bloqueo por 5 PIN fallidos.
func TestRegistrarFraseRechazada_RN21(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	for range usuarios.MaxIntentos + 1 {
		if err := e.svc.RegistrarFraseRechazada(t.Context(), e.caja); err != nil {
			t.Fatal(err)
		}
	}
	if n := e.cuantas(usuarios.AccionPINRechazado); n != usuarios.MaxIntentos+1 {
		t.Errorf("PIN_RECHAZADO = %d; quiero %d", n, usuarios.MaxIntentos+1)
	}
	filas := e.auditoria()
	f := filas[len(filas)-1]
	if f.usuario != id || f.dispositivo != e.caja || f.entidadID.Int64 != id ||
		f.detalle != `{"accion_solicitada":"PIN_DUENO_RESTABLECIDO","motivo":"frase_incorrecta"}` {
		t.Errorf("auditoría = %+v", f)
	}
	if err := e.autoriza(pinCentinela); err != nil {
		t.Errorf("las frases equivocadas bloquearon al Dueño: %v", err)
	}
}

func (e *entorno) ejecutar(q string) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), q); err != nil {
		e.t.Fatal(err)
	}
}
