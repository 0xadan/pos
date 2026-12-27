// T-PC4-02 tanda 1: cambio de operador por dispositivo, exención del Dueño
// verificado y marca en memoria (RF-32, RN-21, HU-03 @PC-4, CP-20; supuestos
// 8 a 12 del plan).
package usuarios_test

import (
	"database/sql"
	"errors"
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// columnaOperador lee dispositivo.operador_usuario_id.
func (e *entorno) columnaOperador(disp int64) sql.NullInt64 {
	e.t.Helper()
	var v sql.NullInt64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT operador_usuario_id FROM dispositivo WHERE id = ?", disp).Scan(&v); err != nil {
		e.t.Fatal(err)
	}
	return v
}

// RF-32 supuesto 9: por defecto opera el Dueño sin verificar y la columna es NULL.
func TestOperadorDe_PorDefectoDuenoSinVerificar(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	op, err := e.svc.OperadorDe(t.Context(), e.caja)
	if err != nil {
		t.Fatal(err)
	}
	quiero := operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: e.caja, DuenoVerificado: false}
	if op != quiero {
		t.Errorf("OperadorDe = %+v; quiero %+v", op, quiero)
	}
}

// HU-03 @PC-4 RF-32: PIN válido de Cajero lo deja de operador, guardado en la columna, sin auditar el éxito.
func TestCambiarOperador_CajeroConPIN(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	c := e.cajero("Ana")
	auditoriaAntes := len(e.auditoria())
	op, err := e.svc.CambiarOperador(t.Context(), e.caja, c.ID, registro.Secreto(pinCajero))
	if err != nil {
		t.Fatal(err)
	}
	quiero := operador.Operador{UsuarioID: c.ID, Rol: "CAJERO", DispositivoID: e.caja}
	if op != quiero {
		t.Errorf("operador = %+v; quiero %+v", op, quiero)
	}
	if col := e.columnaOperador(e.caja); !col.Valid || col.Int64 != c.ID {
		t.Errorf("operador_usuario_id = %v; quiero %d", col, c.ID)
	}
	if got, _ := e.svc.OperadorDe(t.Context(), e.caja); got != quiero {
		t.Errorf("OperadorDe = %+v; quiero %+v", got, quiero)
	}
	if got := len(e.auditoria()); got != auditoriaAntes {
		t.Errorf("el cambio de operador auditó %d filas; no se audita (supuesto 12)", got-auditoriaAntes)
	}
	if n, _ := e.intentos(c.ID); n != 0 {
		t.Errorf("intentos = %d; quiero 0", n)
	}
}

// RF-32 RN-21: volver al Dueño exige su PIN, deja la columna en NULL y lo marca verificado; Cajero lo desmarca.
func TestCambiarOperador_DuenoVerificadoYVuelta(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	ctx := t.Context()
	op, err := e.svc.CambiarOperador(ctx, e.caja, dueno, registro.Secreto(pinCentinela))
	if err != nil || op.UsuarioID != dueno || !op.DuenoVerificado || op.Rol != "DUENO" {
		t.Fatalf("operador = %+v, %v; quiero Dueño verificado", op, err)
	}
	if e.columnaOperador(e.caja).Valid {
		t.Error("para el Dueño la columna tiene que ser NULL")
	}
	if got, _ := e.svc.OperadorDe(ctx, e.caja); !got.DuenoVerificado {
		t.Errorf("OperadorDe = %+v; quiero verificado", got)
	}
	if _, err := e.svc.CambiarOperador(ctx, e.caja, c.ID, registro.Secreto(pinCajero)); err != nil {
		t.Fatal(err)
	}
	// De Cajero a Dueño, siempre con PIN: sin él, falla y sigue el Cajero.
	if _, err := e.svc.CambiarOperador(ctx, e.caja, dueno, registro.Secreto(pinOtro)); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("PIN malo del Dueño: err = %v", err)
	}
	if got, _ := e.svc.OperadorDe(ctx, e.caja); got.UsuarioID != c.ID || got.DuenoVerificado {
		t.Errorf("tras el fallo opera %+v; quiero Ana sin verificar", got)
	}
}

// RF-32: los errores del cambio de operador. Inexistente, inactivo o sin PIN dan lo mismo que un PIN malo.
func TestCambiarOperador_ErroresIndistinguibles(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	// Cajero sin PIN: se simula borrando el hash a mano (es una columna nullable).
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = NULL WHERE id = ?", c.ID); err != nil {
		t.Fatal(err)
	}
	for nombre, id := range map[string]int64{"inexistente": 9999, "sin PIN": c.ID} {
		if _, err := e.svc.CambiarOperador(t.Context(), e.caja, id, registro.Secreto(pinCajero)); err == nil ||
			err.Error() != usuarios.ErrPINIncorrecto.Error() || errors.As(err, new(usuarios.ErrPINBloqueado)) {
			t.Errorf("%s: err = %v; quiero PIN incorrecto", nombre, err)
		}
	}
	if _, err := e.svc.CambiarOperador(t.Context(), e.caja, dueno, registro.Secreto(pinFormatoMalo)); !errors.Is(err, usuarios.ErrFormatoPIN) {
		t.Errorf("formato: err = %v; quiero ErrFormatoPIN", err)
	}
}

// RN-21 supuesto 11: los intentos del cambio de operador cuentan contra el usuario elegido; 5 bloquean 5 min.
func TestCambiarOperador_BloqueaAlElegido(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	for i := 0; i < 5; i++ {
		if _, err := e.svc.CambiarOperador(t.Context(), e.caja, c.ID, registro.Secreto(pinCajeroMal)); !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("intento %d: %v", i+1, err)
		}
	}
	_, err := e.svc.CambiarOperador(t.Context(), e.caja, c.ID, registro.Secreto(pinCajero))
	var bl usuarios.ErrPINBloqueado
	if !errors.As(err, &bl) || !bl.Hasta.Equal(inicio.Add(usuarios.DuracionBloqueo)) {
		t.Fatalf("err = %v; quiero ErrPINBloqueado hasta +5 min", err)
	}
	if n, h := e.intentos(dueno); n != 0 || h != "" {
		t.Errorf("el Dueño no cuenta: intentos=%d bloqueado=%q", n, h)
	}
	if e.cuentaAud(usuarios.AccionUsuarioBloqueado, "") != 1 {
		t.Error("USUARIO_BLOQUEADO tiene que auditarse una vez")
	}
	if e.cuentaAud(usuarios.AccionPINRechazado, "incorrecto") != 5 {
		t.Error("cada PIN incorrecto se audita PIN_RECHAZADO")
	}
}

// RN-21 supuesto 10: con el Dueño verificado en este dispositivo, RequierePIN no pide PIN ni calcula Argon2.
func TestExento_DuenoVerificadoNoPidePIN(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ctx := t.Context()
	op, err := e.svc.CambiarOperador(ctx, e.caja, dueno, registro.Secreto(pinCentinela))
	if err != nil {
		t.Fatal(err)
	}
	cx := operador.Con(ctx, op)
	if !e.svc.Exento(cx) {
		t.Fatal("Exento = false con el Dueño verificado")
	}
	antes := len(e.auditoria())
	aut, err := e.svc.RequierePIN(cx, usuarios.Solicitud{Accion: accionDePrueba, OperadorID: dueno, DispositivoID: e.caja})
	if err != nil || aut.AutorizadoPor != dueno {
		t.Fatalf("RequierePIN sin PIN = %+v, %v; quiero autorización del Dueño", aut, err)
	}
	if len(e.auditoria()) != antes {
		t.Error("la exención no escribe auditoría propia")
	}
}

// RN-21 supuesto 10: SiemprePIN (emparejar, cambiar PIN del Dueño) ignora la exención.
func TestExento_SiemprePINNoSeExime(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	op, _ := e.svc.CambiarOperador(t.Context(), e.caja, dueno, registro.Secreto(pinCentinela))
	cx := operador.Con(t.Context(), op)
	sol := usuarios.Solicitud{Accion: accionDePrueba, OperadorID: dueno, DispositivoID: e.caja, SiemprePIN: true}
	if _, err := e.svc.RequierePIN(cx, sol); !errors.Is(err, usuarios.ErrFormatoPIN) {
		t.Errorf("SiemprePIN sin PIN: err = %v; quiero ErrFormatoPIN", err)
	}
	sol.PIN = registro.Secreto(pinOtro)
	if _, err := e.svc.RequierePIN(cx, sol); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Errorf("SiemprePIN con PIN malo: err = %v", err)
	}
	sol.PIN = registro.Secreto(pinCentinela)
	if aut, err := e.svc.RequierePIN(cx, sol); err != nil || aut.AutorizadoPor != dueno {
		t.Errorf("SiemprePIN con PIN bueno = %+v, %v", aut, err)
	}
}

// RN-21: no hay exención con el Dueño sin verificar, con un Cajero operando, ni sin operador en el contexto.
func TestExento_CasosNegativos(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	ctx := t.Context()
	sinVerificar, _ := e.svc.OperadorDe(ctx, e.caja)
	if e.svc.Exento(operador.Con(ctx, sinVerificar)) {
		t.Error("Dueño sin verificar es exento")
	}
	if e.svc.Exento(ctx) {
		t.Error("sin operador es exento")
	}
	// El contexto dice «verificado» pero el mapa no lo confirma: no es exento (la marca vive en el servicio).
	if e.svc.Exento(operador.Con(ctx, operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: e.caja, DuenoVerificado: true})) {
		t.Error("el contexto solo no alcanza: tiene que confirmarlo el mapa")
	}
	op, _ := e.svc.CambiarOperador(ctx, e.caja, c.ID, registro.Secreto(pinCajero))
	cx := operador.Con(ctx, op)
	if e.svc.Exento(cx) {
		t.Error("un Cajero es exento")
	}
	// Con Cajero operando, RequierePIN pide el PIN del Dueño y autoriza al Dueño (CP-20).
	if _, err := e.svc.RequierePIN(cx, usuarios.Solicitud{Accion: accionDePrueba, OperadorID: c.ID, DispositivoID: e.caja}); !errors.Is(err, usuarios.ErrPINRequerido) {
		t.Errorf("Cajero sin PIN: err = %v; quiero ErrPINRequerido", err)
	}
	aut, err := e.svc.RequierePIN(cx, usuarios.Solicitud{Accion: accionDePrueba, OperadorID: c.ID, DispositivoID: e.caja, PIN: pinCentinela})
	if err != nil || aut.AutorizadoPor != dueno {
		t.Errorf("Cajero con PIN del Dueño = %+v, %v; quiero autorizante Dueño", aut, err)
	}
}

// RN-21, propuesta 0142: operando el Dueño, un PIN bueno lo deja verificado; uno malo no, y con un Cajero tampoco.
func TestRequierePIN_ElDuenoLoPoneUnaVez(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: e.caja})
	sol := usuarios.Solicitud{Accion: accionDePrueba, OperadorID: dueno, DispositivoID: e.caja, PIN: registro.Secreto(pinOtro)}
	if _, err := e.svc.RequierePIN(ctx, sol); err == nil || e.svc.Exento(ctx) {
		t.Fatalf("PIN malo: err = %v, exento = %v", err, e.svc.Exento(ctx))
	}
	sol.PIN = registro.Secreto(pinCentinela)
	cajero := operador.Con(t.Context(), operador.Operador{UsuarioID: dueno + 1000, Rol: "CAJERO", DispositivoID: e.caja})
	if _, err := e.svc.RequierePIN(cajero, sol); err != nil || e.svc.Exento(ctx) || e.svc.Exento(cajero) {
		t.Fatalf("con un Cajero: err = %v; el PIN autoriza solo esa acción", err)
	}
	if _, err := e.svc.RequierePIN(ctx, sol); err != nil || !e.svc.Exento(ctx) {
		t.Fatalf("PIN bueno: err = %v, exento = %v", err, e.svc.Exento(ctx))
	}
}

// RN-21: la marca es por dispositivo; OlvidarVerificacion la quita y reiniciar el servicio también.
func TestVerificados_PorDispositivoYSeOlvidan(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	visor := e.otroDispositivo()
	ctx := t.Context()
	op, _ := e.svc.CambiarOperador(ctx, e.caja, dueno, registro.Secreto(pinCentinela))
	if !e.svc.Exento(operador.Con(ctx, op)) {
		t.Fatal("tendría que ser exento en la caja")
	}
	otro := operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: visor, DuenoVerificado: true}
	if e.svc.Exento(operador.Con(ctx, otro)) {
		t.Error("la verificación de la caja valió para el visor")
	}
	e.svc.OlvidarVerificacion(e.caja)
	if e.svc.Exento(operador.Con(ctx, op)) {
		t.Error("tras OlvidarVerificacion sigue exento")
	}
	if got, _ := e.svc.OperadorDe(ctx, e.caja); got.DuenoVerificado {
		t.Error("OperadorDe sigue verificado tras OlvidarVerificacion")
	}
	// Reinicio: servicio nuevo sobre la misma base, la marca se pierde pero el operador persiste.
	c := e.cajero("Ana")
	if _, err := e.svc.CambiarOperador(ctx, visor, c.ID, registro.Secreto(pinCajero)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CambiarOperador(ctx, e.caja, dueno, registro.Secreto(pinCentinela)); err != nil {
		t.Fatal(err)
	}
	nuevo := usuarios.NuevoServicio(e.base, e.reloj, e.hash, e.aud)
	if got, _ := nuevo.OperadorDe(ctx, e.caja); got.DuenoVerificado {
		t.Error("tras reiniciar sigue verificado")
	}
	if got, _ := nuevo.OperadorDe(ctx, visor); got.UsuarioID != c.ID {
		t.Errorf("tras reiniciar el visor opera %+v; quiero Ana", got)
	}
}

// RN-21: pasar a un Cajero saca la verificación del Dueño de ese dispositivo.
func TestVerificados_CambiarACajeroDesverifica(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	op, _ := e.svc.CambiarOperador(t.Context(), e.caja, dueno, registro.Secreto(pinCentinela))
	if _, err := e.svc.CambiarOperador(t.Context(), e.caja, c.ID, registro.Secreto(pinCajero)); err != nil {
		t.Fatal(err)
	}
	if e.svc.Exento(operador.Con(t.Context(), op)) { // contexto viejo de Dueño verificado
		t.Error("el contexto viejo del Dueño sigue exento tras pasar a Cajero")
	}
}
