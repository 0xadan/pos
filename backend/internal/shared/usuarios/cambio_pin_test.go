// T-PC1-24, RF-26, RN-21, RNF-04: cambio del PIN del Dueño.
//
// Contrato:
//
//	const AccionPINDuenoCambiado = "PIN_DUENO_CAMBIADO" // en Acciones()
//	func (*Servicio) CambiarPINDueno(ctx, actual, nuevo registro.Secreto, dispositivoID int64) error
package usuarios_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const pinNuevo = "86420"

func (e *entorno) autoriza(pin string) error {
	_, err := e.svc.RequierePIN(e.t.Context(), usuarios.Solicitud{
		Accion: "PRUEBA", OperadorID: 1, DispositivoID: e.caja, PIN: registro.Secreto(pin)})
	return err
}

func (e *entorno) cuantas(accion string) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = ?", accion).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return n
}

// RF-26: con el PIN actual correcto, el nuevo reemplaza al viejo y se audita.
func TestCambiarPINDueno_RF26(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	if !slices.Contains(usuarios.Acciones(), "PIN_DUENO_CAMBIADO") {
		t.Fatalf("Acciones() = %v", usuarios.Acciones())
	}
	if err := e.svc.CambiarPINDueno(t.Context(), registro.Secreto(pinCentinela), pinNuevo, e.caja); err != nil {
		t.Fatalf("CambiarPINDueno: %v", err)
	}
	if err := e.autoriza(pinNuevo); err != nil {
		t.Errorf("el PIN nuevo no autoriza: %v", err)
	}
	if err := e.autoriza(pinCentinela); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Errorf("el PIN viejo: %v; quiero ErrPINIncorrecto", err)
	}
	var usuario, disp int64
	var entidadID int64
	var detalle string
	if err := e.base.Lector().QueryRowContext(t.Context(),
		`SELECT usuario_id, dispositivo_id, entidad_id, detalle_json FROM log_auditoria
		WHERE accion = ?`, usuarios.AccionPINDuenoCambiado).Scan(&usuario, &disp, &entidadID, &detalle); err != nil {
		t.Fatal(err)
	}
	if usuario != id || disp != e.caja || entidadID != id {
		t.Errorf("auditoría usuario=%d disp=%d entidad=%d", usuario, disp, entidadID)
	}
	if strings.Contains(detalle, pinNuevo) || strings.Contains(detalle, pinCentinela) || strings.Contains(detalle, "argon2") {
		t.Errorf("RNF-04: detalle con secretos: %s", detalle)
	}
}

// RF-26 RN-21: sin autorización o con formato inválido no cambia nada.
func TestCambiarPINDueno_Rechazos_RN21(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	antes := e.usuarios()[0].pinHash.String

	casos := []struct {
		nombre, actual, nuevo string
		quiero                error
		rechazos              int
	}{
		{"actual incorrecto", "0000", pinNuevo, usuarios.ErrPINIncorrecto, 1},
		{"actual con formato malo", "ab", pinNuevo, usuarios.ErrFormatoPIN, 2},
		{"nuevo corto", pinCentinela, "12", usuarios.ErrFormatoPIN, 2},
		{"nuevo con letras", pinCentinela, "12a4", usuarios.ErrFormatoPIN, 2},
	}
	for _, c := range casos {
		err := e.svc.CambiarPINDueno(t.Context(), registro.Secreto(c.actual), registro.Secreto(c.nuevo), e.caja)
		if !errors.Is(err, c.quiero) {
			t.Errorf("%s: err = %v; quiero %v", c.nombre, err, c.quiero)
		}
		if got := e.cuantas(usuarios.AccionPINRechazado); got != c.rechazos {
			t.Errorf("%s: PIN_RECHAZADO = %d; quiero %d", c.nombre, got, c.rechazos)
		}
	}
	if got := e.usuarios()[0].pinHash.String; got != antes {
		t.Error("el hash cambió con un rechazo")
	}
	if n := e.cuantas("PIN_DUENO_CAMBIADO"); n != 0 {
		t.Errorf("PIN_DUENO_CAMBIADO = %d; quiero 0", n)
	}
}

// RF-26: sin PIN configurado no hay cambio (el primero es FijarPINDueno).
func TestCambiarPINDueno_SinPIN_RF26(t *testing.T) {
	e := nuevoEntorno(t)
	e.dueno()
	err := e.svc.CambiarPINDueno(t.Context(), "1234", pinNuevo, e.caja)
	if !errors.Is(err, usuarios.ErrPINSinConfigurar) {
		t.Errorf("err = %v; quiero ErrPINSinConfigurar", err)
	}
}

// RN-21: si falla la auditoría, el PIN no cambia (misma transacción).
func TestCambiarPINDueno_MismaTransaccion_RN21(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	if _, err := e.base.Escritor().ExecContext(t.Context(), `CREATE TRIGGER falla_cambio BEFORE INSERT ON log_auditoria
		WHEN NEW.accion = 'PIN_DUENO_CAMBIADO' BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.CambiarPINDueno(t.Context(), registro.Secreto(pinCentinela), pinNuevo, e.caja); err == nil {
		t.Fatal("err = nil")
	}
	if err := e.autoriza(pinCentinela); err != nil {
		t.Errorf("el PIN viejo tiene que seguir valiendo: %v", err)
	}
}
