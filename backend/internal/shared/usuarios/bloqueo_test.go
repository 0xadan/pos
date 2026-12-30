// T-PC4-02 tanda 1: bloqueo tras 5 PIN fallidos y verificación genérica
// (RF-26 PC-4, RN-21, CP-20, HU-03 @PC-4). Supuestos 3, 4 y 11 del plan.
package usuarios_test

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const (
	pinCajero    = "4321"
	pinCajeroMal = "4322"
)

// cajero da de alta a un Cajero con pinCajero (autorizado por el Dueño). El alta ya no deja repetir PIN
// (ADR 0107): se crea con uno propio y se le copia el hash de pinCajero, como en una base anterior a esa regla.
func (e *entorno) cajero(nombre string) usuarios.Usuario {
	e.t.Helper()
	d, err := e.svc.Dueno(e.t.Context())
	if err != nil {
		e.t.Fatal(err)
	}
	e.pinPropio++
	u, err := e.svc.CrearUsuario(e.t.Context(), "CAJERO", nombre, registro.Secreto(strconv.Itoa(70_000+e.pinPropio)),
		usuarios.Autorizacion{AutorizadoPor: d.ID}, d.ID, e.caja)
	if err != nil {
		e.t.Fatalf("CrearCajero: %v", err)
	}
	phc, err := e.hash.Hashear(registro.Secreto(pinCajero))
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), "UPDATE usuario SET pin_hash = ? WHERE id = ?", phc, u.ID); err != nil {
		e.t.Fatal(err)
	}
	return u
}

// intentos devuelve intentos_fallidos y bloqueado_hasta del usuario.
func (e *entorno) intentos(id int64) (int64, string) {
	e.t.Helper()
	var n int64
	var h *string
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT intentos_fallidos, bloqueado_hasta FROM usuario WHERE id = ?", id).Scan(&n, &h); err != nil {
		e.t.Fatal(err)
	}
	if h == nil {
		return n, ""
	}
	return n, *h
}

// cuentaAud cuenta filas de auditoría de una acción (y motivo, si no es "").
func (e *entorno) cuentaAud(accion, motivo string) int {
	e.t.Helper()
	n := 0
	for _, f := range e.auditoria() {
		if f.accion != accion {
			continue
		}
		if motivo != "" && detalleComoMapa(e.t, f.detalle)["motivo"] != motivo {
			continue
		}
		n++
	}
	return n
}

func (e *entorno) pedirDueno(ctx context.Context, disp int64, pin string) error {
	d, err := e.svc.Dueno(ctx)
	if err != nil {
		return err
	}
	_, err = e.svc.RequierePIN(ctx, solicitud(d.ID, disp, pin))
	return err
}

func (e *entorno) fallarN(ctx context.Context, n int) {
	e.t.Helper()
	for i := 0; i < n; i++ {
		if err := e.pedirDueno(ctx, e.caja, pinOtro); !errors.Is(err, usuarios.ErrPINIncorrecto) {
			e.t.Fatalf("fallo %d: err = %v; quiero PIN incorrecto", i+1, err)
		}
	}
}

// RN-21 RF-26: 4 fallos no bloquean; el 5.º sí, 5 minutos fijos, y se audita una vez.
func TestBloqueo_QuintoFalloBloquea(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	ctx := t.Context()
	e.fallarN(ctx, 4)
	if n, h := e.intentos(id); n != 4 || h != "" {
		t.Fatalf("tras 4 fallos: intentos=%d bloqueado=%q; quiero 4 y sin bloqueo", n, h)
	}
	if err := e.pedirDueno(ctx, e.caja, pinCentinela); err != nil { // un acierto pone en 0
		t.Fatal(err)
	}
	if n, _ := e.intentos(id); n != 0 {
		t.Fatalf("tras un acierto intentos=%d; quiero 0", n)
	}
	e.fallarN(ctx, 5)
	n, h := e.intentos(id)
	if n != 5 || h != db.Fecha(inicio.Add(usuarios.DuracionBloqueo)) {
		t.Fatalf("tras 5 fallos: intentos=%d bloqueado=%q; quiero 5 y %q", n, h, db.Fecha(inicio.Add(5*time.Minute)))
	}
	if usuarios.DuracionBloqueo != 5*time.Minute {
		t.Errorf("DuracionBloqueo = %v; quiero 5 min", usuarios.DuracionBloqueo)
	}
	if got := e.cuentaAud(usuarios.AccionPINRechazado, "incorrecto"); got != 9 {
		t.Errorf("PIN_RECHAZADO incorrecto = %d; quiero 9 (4+5)", got)
	}
	if got := e.cuentaAud(usuarios.AccionUsuarioBloqueado, ""); got != 1 {
		t.Errorf("USUARIO_BLOQUEADO = %d; quiero 1", got)
	}
}

// RN-21: durante el bloqueo, aun con el PIN correcto, ErrPINBloqueado con Hasta; sin Argon2.
func TestBloqueo_PINCorrectoDuranteBloqueo(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	ctx := t.Context()
	e.fallarN(ctx, 5)
	var calculos atomic.Int64
	usuarios.EnvolverCalculo(e.hash, func(f usuarios.FuncArgon2) usuarios.FuncArgon2 {
		return func(c, s []byte, p, m uint32, h uint8, l uint32) []byte { calculos.Add(1); return f(c, s, p, m, h, l) }
	})
	err := e.pedirDueno(ctx, e.caja, pinCentinela)
	var bl usuarios.ErrPINBloqueado
	if !errors.As(err, &bl) {
		t.Fatalf("err = %v; quiero ErrPINBloqueado", err)
	}
	if !bl.Hasta.Equal(inicio.Add(5 * time.Minute)) {
		t.Errorf("Hasta = %v; quiero %v", bl.Hasta, inicio.Add(5*time.Minute))
	}
	if !errors.Is(err, usuarios.ErrPINIncorrecto) { // falla cerrada con traducciones viejas
		t.Error("ErrPINBloqueado no cumple errors.Is(ErrPINIncorrecto)")
	}
	if got := calculos.Load(); got != 0 {
		t.Errorf("Argon2 corrió %d veces durante el bloqueo; quiero 0", got)
	}
}

// RN-21: un PIN con formato inválido se audita pero no suma intentos (supuesto 3).
func TestBloqueo_FormatoNoSumaIntentos(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	for i := 0; i < 6; i++ {
		if err := e.pedirDueno(t.Context(), e.caja, pinFormatoMalo); !errors.Is(err, usuarios.ErrFormatoPIN) {
			t.Fatalf("err = %v; quiero ErrFormatoPIN", err)
		}
	}
	if n, h := e.intentos(id); n != 0 || h != "" {
		t.Errorf("intentos=%d bloqueado=%q; el formato no suma", n, h)
	}
	if got := e.cuentaAud(usuarios.AccionPINRechazado, "formato"); got != 6 {
		t.Errorf("rechazos de formato auditados = %d; quiero 6", got)
	}
}

// RN-21: límite exacto. A 4:59.999 sigue bloqueado; a los 5:00 ya no (ahora >= bloqueado_hasta).
func TestBloqueo_LimiteExactoCincoMinutos(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	ctx := t.Context()
	e.fallarN(ctx, 5)
	e.reloj.Avanzar(5*time.Minute - time.Millisecond)
	var bl usuarios.ErrPINBloqueado
	if err := e.pedirDueno(ctx, e.caja, pinCentinela); !errors.As(err, &bl) {
		t.Fatalf("a 4:59.999: err = %v; quiero bloqueado", err)
	}
	e.reloj.Avanzar(time.Millisecond)
	if err := e.pedirDueno(ctx, e.caja, pinCentinela); err != nil {
		t.Fatalf("a los 5:00 exactos: err = %v; quiero éxito", err)
	}
	if n, h := e.intentos(id); n != 0 || h != "" {
		t.Errorf("tras el acierto intentos=%d bloqueado=%q; quiero 0 y NULL", n, h)
	}
}

// RN-21: al vencer el bloqueo el contador vuelve a 0: un fallo nuevo cuenta 1, no bloquea.
func TestBloqueo_VencidoReiniciaContador(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	ctx := t.Context()
	e.fallarN(ctx, 5)
	e.reloj.Avanzar(5 * time.Minute)
	e.fallarN(ctx, 1)
	if n, h := e.intentos(id); n != 1 || h != "" {
		t.Fatalf("intentos=%d bloqueado=%q; quiero 1 y sin bloqueo", n, h)
	}
}

// RN-21: Retry-After redondea hacia arriba los segundos que faltan.
func TestErrPINBloqueado_SegundosRedondeaArriba(t *testing.T) {
	hasta := inicio.Add(5 * time.Minute)
	casos := []struct {
		ahora  time.Time
		quiero int
	}{
		{inicio, 300},
		{inicio.Add(500 * time.Millisecond), 300}, // 299,5 s -> 300
		{inicio.Add(299 * time.Second), 1},
		{hasta.Add(-time.Millisecond), 1},
		{hasta.Add(-1500 * time.Millisecond), 2},
		{hasta, 0},
		{hasta.Add(time.Second), 0},
	}
	for _, c := range casos {
		if got := (usuarios.ErrPINBloqueado{Hasta: hasta}).Segundos(c.ahora); got != c.quiero {
			t.Errorf("Segundos(%v) = %d; quiero %d", c.ahora.Sub(inicio), got, c.quiero)
		}
	}
}

// RN-21: el bloqueo se audita como mucho una vez por usuario y dispositivo (supuesto 3, ajuste 4).
func TestBloqueo_UnSoloRechazoBloqueadoPorDispositivo(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	visor := e.otroDispositivo()
	ctx := t.Context()
	e.fallarN(ctx, 5)
	for i := 0; i < 4; i++ {
		_ = e.pedirDueno(ctx, e.caja, pinCentinela)
	}
	if got := e.cuentaAud(usuarios.AccionPINRechazado, "bloqueado"); got != 1 {
		t.Fatalf("rechazos bloqueado en la caja = %d; quiero 1", got)
	}
	_ = e.pedirDueno(ctx, visor, pinCentinela)
	_ = e.pedirDueno(ctx, visor, pinCentinela)
	if got := e.cuentaAud(usuarios.AccionPINRechazado, "bloqueado"); got != 2 {
		t.Fatalf("rechazos bloqueado con otro dispositivo = %d; quiero 2", got)
	}
}

// RN-21: 5.º fallo en paralelo. Con N goroutines con PIN malo, cuentan exactamente 5 y se bloquea una vez.
func TestBloqueo_ConcurrenteCuentaExactamenteCinco(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	const n = 12
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); errs[i] = e.pedirDueno(t.Context(), e.caja, pinOtro) }()
	}
	wg.Wait()
	for i, err := range errs {
		if !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Errorf("goroutine %d: err = %v; quiero PIN incorrecto o bloqueado", i, err)
		}
	}
	if got, _ := e.intentos(id); got != 5 {
		t.Errorf("intentos = %d; quiero exactamente 5", got)
	}
	if got := e.cuentaAud(usuarios.AccionPINRechazado, "incorrecto"); got != 5 {
		t.Errorf("rechazos incorrecto = %d; quiero 5", got)
	}
	if got := e.cuentaAud(usuarios.AccionUsuarioBloqueado, ""); got != 1 {
		t.Errorf("USUARIO_BLOQUEADO = %d; quiero 1", got)
	}
	if err := e.pedirDueno(t.Context(), e.caja, pinCentinela); !errors.As(err, new(usuarios.ErrPINBloqueado)) {
		t.Errorf("con el PIN correcto después: err = %v; quiero bloqueado", err)
	}
}

// RN-21 supuesto 11: con un Cajero operando, el PIN del Dueño equivocado cuenta contra ESE Cajero.
func TestBloqueo_CajeroPidiendoPINDuenoSeBloqueaElCajero(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: c.ID, Rol: "CAJERO", DispositivoID: e.caja})
	for i := 0; i < 5; i++ {
		_, err := e.svc.RequierePIN(ctx, usuarios.Solicitud{Accion: accionDePrueba, OperadorID: c.ID, DispositivoID: e.caja, PIN: pinOtro})
		if !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("fallo %d: %v", i+1, err)
		}
	}
	if n, h := e.intentos(c.ID); n != 5 || h == "" {
		t.Errorf("Cajero: intentos=%d bloqueado=%q; quiero 5 y bloqueado", n, h)
	}
	if n, h := e.intentos(dueno); n != 0 || h != "" {
		t.Errorf("Dueño: intentos=%d bloqueado=%q; no se toca", n, h)
	}
	// El Cajero bloqueado no autoriza ni con el PIN correcto del Dueño...
	_, err := e.svc.RequierePIN(ctx, usuarios.Solicitud{Accion: accionDePrueba, OperadorID: c.ID, DispositivoID: e.caja, PIN: pinCentinela})
	if !errors.As(err, new(usuarios.ErrPINBloqueado)) {
		t.Errorf("Cajero bloqueado con PIN correcto: err = %v; quiero bloqueado", err)
	}
	// ...pero el Dueño sin operador Cajero (otro dispositivo) sí puede autorizar.
	visor := e.otroDispositivo()
	if err := e.pedirDueno(t.Context(), visor, pinCentinela); err != nil {
		t.Errorf("el Dueño quedó trabado por el Cajero: %v", err)
	}
}

// RN-21 supuesto 11: con el Dueño operando (sin Cajero), el fallo cuenta contra el Dueño.
func TestBloqueo_DuenoOperandoCuentaContraElDueno(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: e.caja})
	e.fallarN(ctx, 5)
	if n, h := e.intentos(dueno); n != 5 || h == "" {
		t.Errorf("Dueño: intentos=%d bloqueado=%q; quiero 5 y bloqueado", n, h)
	}
}
