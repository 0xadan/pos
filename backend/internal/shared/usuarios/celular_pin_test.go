// T-AND1-01, ronda 1 de F4: PIN malo desde un celular, cambio de PIN y candado (RF-26, RN-21).
package usuarios_test

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

func (e *entorno) entrarConPIN(disp, id int64, pin string) error {
	e.t.Helper()
	_, _, err := e.svc.EntrarCelular(e.t.Context(), disp, id, registro.Secreto(pin))
	return err
}

// fallarCelular pone n PIN malos seguidos desde el celular.
func (e *entorno) fallarCelular(disp, id int64, n int) {
	e.t.Helper()
	for i := range n {
		if err := e.entrarConPIN(disp, id, "0000"); !errors.Is(err, usuarios.ErrPINIncorrecto) || errors.As(err, new(usuarios.ErrPINBloqueado)) {
			e.t.Fatalf("PIN malo %d desde el celular = %v; quiero incorrecto", i+1, err)
		}
	}
}

// bloqueo exige que err sea un bloqueo que vence en d.
func (e *entorno) bloqueo(que string, err error, d time.Duration) {
	e.t.Helper()
	var b usuarios.ErrPINBloqueado
	if !errors.As(err, &b) {
		e.t.Errorf("%s = %v; quiero bloqueado", que, err)
		return
	}
	if falta := b.Hasta.Sub(e.reloj.Ahora()); falta != d {
		e.t.Errorf("%s: faltan %v; quiero %v", que, falta, d)
	}
}

func (e *entorno) cambiarCajero(dueno int64, disp, id int64) {
	e.t.Helper()
	if _, err := e.svc.CambiarOperador(e.t.Context(), disp, id, pinCajero); err != nil {
		e.t.Fatalf("CambiarOperador: %v", err)
	}
}

// Los PIN malos de los celulares se suman entre todos, bloquean solo los celulares y quedan auditados.
func TestCelularPIN_NoBloqueaLaCaja(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	uno, dos := e.celular("Uno"), e.celular("Dos")
	e.fallarCelular(uno, dueno, 3)
	e.fallarCelular(dos, dueno, 2)
	e.bloqueo("celular uno", e.entrarConPIN(uno, dueno, pinCentinela), 5*time.Minute)
	e.bloqueo("celular dos", e.entrarConPIN(dos, dueno, pinCentinela), 5*time.Minute)

	if n, h := e.intentos(dueno); n != 0 || h != "" {
		t.Errorf("la cuenta de la caja quedó en %d %q", n, h)
	}
	if n, err := e.svc.IntentosRestantesDueno(t.Context()); err != nil || n != usuarios.MaxIntentos {
		t.Errorf("la caja tiene %d intentos (%v)", n, err)
	}
	if _, err := e.svc.CambiarOperador(t.Context(), e.caja, dueno, pinCentinela); err != nil {
		t.Errorf("la caja = %v", err)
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
		t.Errorf("auditoría de los celulares: %d rechazos, %d bloqueos", rechazos, bloqueos)
	}
}

func TestCelularPIN_ElBloqueoDeLaCajaValeEnElCelular(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	ana := e.cajero("Ana")
	cel := e.celular("Celu")
	for range usuarios.MaxIntentos {
		_, _ = e.svc.CambiarOperador(t.Context(), e.caja, ana.ID, "0000")
	}
	e.bloqueo("celular", e.entrarConPIN(cel, ana.ID, pinCajero), 5*time.Minute)
	e.quedanEnCelular(ana.ID, 429, "")
}

// quedanEnCelular comprueba lo que el celular recibe después de err: el estado y los intentos.
func (e *entorno) quedanEnCelular(id int64, estado int, quedan string) {
	e.t.Helper()
	err := error(usuarios.ErrPINIncorrecto)
	if estado == 429 {
		err = e.entrarConPIN(e.celular("Mirador"), id, "0000")
	}
	w := httptest.NewRecorder()
	if !e.svc.ResponderErrorPINCelular(e.t.Context(), w, err, id) || w.Code != estado ||
		(quedan != "" && !strings.Contains(w.Body.String(), `"intentos_restantes":`+quedan)) {
		e.t.Errorf("respuesta = %d %s; quiero %d, quedan %s", w.Code, w.Body, estado, quedan)
	}
	if estado == 429 && w.Header().Get("Retry-After") == "" {
		e.t.Error("sin Retry-After")
	}
}

func TestCelularPIN_IntentosRestantesPropios(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	ana := e.cajero("Ana")
	cel := e.celular("Celu")
	for range 3 {
		_, _ = e.svc.CambiarOperador(t.Context(), e.caja, ana.ID, "0000")
	}
	e.fallarCelular(cel, ana.ID, 1)
	e.quedanEnCelular(ana.ID, 403, "4")
	e.fallarCelular(cel, ana.ID, 4)
	e.quedanEnCelular(ana.ID, 429, "")
}

// La escala de 5, 15 y 60 minutos se cuenta aparte para la caja y para los celulares.
func TestCelularPIN_EscalaPorSeparado(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	fallarCaja := func() {
		t.Helper()
		for range usuarios.MaxIntentos {
			_, _ = e.svc.CambiarOperador(t.Context(), e.caja, dueno, "0000")
		}
	}
	for i, d := range []time.Duration{5 * time.Minute, 15 * time.Minute, time.Hour, time.Hour} {
		e.fallarCelular(cel, dueno, usuarios.MaxIntentos)
		e.bloqueo("celular, vuelta "+string(rune('1'+i)), e.entrarConPIN(cel, dueno, pinCentinela), d)
		e.reloj.Avanzar(d)
	}
	fallarCaja()
	_, err := e.svc.CambiarOperador(t.Context(), e.caja, dueno, pinCentinela)
	e.bloqueo("primer bloqueo de la caja, con cuatro de celulares", err, 5*time.Minute)
	e.reloj.Avanzar(5 * time.Minute)
	fallarCaja()
	_, err = e.svc.CambiarOperador(t.Context(), e.caja, dueno, pinCentinela)
	e.bloqueo("segundo de la caja", err, 15*time.Minute)
}

func TestCelularPIN_ElBuenoBorraSoloLaCuentaDelCelular(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	ana := e.cajero("Ana")
	cel := e.celular("Celu")
	for range 2 {
		_, _ = e.svc.CambiarOperador(t.Context(), e.caja, ana.ID, "0000")
	}
	e.fallarCelular(cel, ana.ID, 4)
	e.entrarCajero(cel, ana.ID)
	if n, _ := e.intentos(ana.ID); n != 2 {
		t.Errorf("la cuenta de la caja quedó en %d; quiero 2", n)
	}
	e.fallarCelular(cel, ana.ID, 4) // arrancó de nuevo
}

// Un PIN nuevo y el desbloqueo desde la PC borran la cuenta y el bloqueo del celular.
func TestCelularPIN_SeBorraConPINNuevoODesbloqueo(t *testing.T) {
	for _, c := range []struct {
		nombre string
		hacer  func(e *entorno, dueno, ana int64) (pin string)
	}{
		{"PIN nuevo", func(e *entorno, dueno, ana int64) string {
			if err := e.svc.CambiarPINCajero(e.t.Context(), ana, "86420", usuarios.Autorizacion{AutorizadoPor: dueno}, dueno, e.caja); err != nil {
				e.t.Fatal(err)
			}
			return "86420"
		}},
		{"desbloqueo", func(e *entorno, dueno, ana int64) string {
			if err := e.svc.DesbloquearCajero(e.t.Context(), ana, usuarios.Autorizacion{AutorizadoPor: dueno}, dueno, e.caja); err != nil {
				e.t.Fatal(err)
			}
			return pinCajero
		}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			dueno := e.duenoConPIN()
			ana := e.cajero("Ana")
			cel := e.celular("Celu")
			e.fallarCelular(cel, ana.ID, usuarios.MaxIntentos)
			pin := c.hacer(e, dueno, ana.ID)
			if err := e.entrarConPIN(cel, ana.ID, pin); err != nil {
				t.Errorf("entrar = %v", err)
			}
		})
	}
}

// Los fallos de un celular no tapan, en la caja, un fallo contra el PIN del Dueño.
func TestCelularPIN_NoTapaLosFallosContraElDueno(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ana := e.cajero("Ana")
	cel := e.celular("Celu")
	ctx := operador.Con(t.Context(), operador.Operador{UsuarioID: ana.ID, Rol: "CAJERO", DispositivoID: e.caja})
	if _, err := e.svc.RequierePIN(ctx, solicitud(dueno, e.caja, pinOtro)); !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Fatalf("probar el PIN del Dueño = %v", err)
	}
	e.fallarCelular(cel, ana.ID, 1)
	e.cambiarCajero(dueno, e.caja, ana.ID)
	if n, _ := e.intentos(ana.ID); n != 1 {
		t.Errorf("intentos = %d; el fallo contra el Dueño no se borra", n)
	}
}

// contarCalculos cuenta los Argon2; con alCalcular se puede frenar uno.
func (e *entorno) contarCalculos(alCalcular func(n int32)) *atomic.Int32 {
	n := &atomic.Int32{}
	usuarios.EnvolverCalculo(e.hash, func(f usuarios.FuncArgon2) usuarios.FuncArgon2 {
		return func(clave, sal []byte, pasadas, memoria uint32, hilos uint8, largo uint32) []byte {
			v := n.Add(1)
			if alCalcular != nil {
				alCalcular(v)
			}
			return f(clave, sal, pasadas, memoria, hilos, largo)
		}
	})
	return n
}

func TestCelularPIN_MuchosJuntosCalculanComoMuchoCinco(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	n := e.contarCalculos(nil)
	var wg sync.WaitGroup
	for range 500 {
		wg.Go(func() { _ = e.entrarConPIN(cel, dueno, "0000") })
	}
	wg.Wait()
	if got := n.Load(); got > usuarios.MaxIntentos {
		t.Errorf("Argon2 calculados = %d; quiero como mucho %d", got, usuarios.MaxIntentos)
	}
}

// Quien espera su turno se puede ir: no calcula nada.
func TestCelularPIN_ElTurnoRespetaLaCancelacion(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel, otro := e.celular("Celu"), e.celular("Otro")
	adentro, soltar := make(chan struct{}), make(chan struct{})
	n := e.contarCalculos(func(v int32) {
		if v == 1 {
			close(adentro)
			<-soltar
		}
	})
	primero := make(chan error, 1)
	go func() { primero <- e.entrarConPIN(cel, dueno, "0000") }()
	<-adentro
	ctx, cancelar := context.WithCancel(t.Context())
	segundo := make(chan error, 1)
	go func() {
		_, _, err := e.svc.EntrarCelular(ctx, otro, dueno, "0000")
		segundo <- err
	}()
	cancelar()
	select {
	case err := <-segundo:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("cancelado = %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Error("el pedido cancelado sigue esperando")
	}
	close(soltar)
	if err := <-primero; !errors.Is(err, usuarios.ErrPINIncorrecto) {
		t.Errorf("el primero = %v", err)
	}
	if n.Load() != 1 {
		t.Errorf("Argon2 calculados = %d; quiero 1", n.Load())
	}
}

// La llave del Dueño vale solo con el PIN con el que se abrió, lo cambie quien lo cambie.
func TestCelularPIN_CambiarElPINDelDuenoCierraLosCelulares(t *testing.T) {
	const nuevo = "86420"
	casos := map[string]func(e *entorno){
		"desde la PC": func(e *entorno) {
			if err := e.svc.CambiarPINDueno(e.t.Context(), pinCentinela, nuevo, e.caja); err != nil {
				e.t.Fatal(err)
			}
		},
		"por terminal, en otro proceso": func(e *entorno) {
			otro := usuarios.NuevoServicio(e.base, e.reloj, e.hash, e.aud)
			if err := otro.RestablecerPINDueno(e.t.Context(), nuevo, e.caja); err != nil {
				e.t.Fatal(err)
			}
		},
	}
	for nombre, cambiar := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			dueno := e.duenoConPIN()
			a, b, c := e.celular("A"), e.celular("B"), e.celular("C")
			la, lb := e.entrarDueno(a, dueno), e.entrarDueno(b, dueno)
			e.entrarDueno(c, dueno)
			cortes := conCortes(e)
			cambiar(e)
			op, err := e.svc.OperadorCelular(t.Context(), a, la)
			e.sinOperador("pedido con la llave vieja", op, err)
			cortes.quiere(t, "pedido", a)
			if e.svc.Exento(operador.Con(t.Context(), operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: a})) {
				t.Error("sigue exento")
			}
			op, err = e.svc.SesionCelular(t.Context(), b, lb)
			e.sinOperador("sesión con la llave vieja", op, err)
			cortes.quiere(t, "sesión", b)
			e.svc.VencerCelulares()
			cortes.quiere(t, "tic, sin ningún pedido", c)
		})
	}
}

func TestCelularPIN_CambiarElPINDeUnCajeroLoSaca(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ana := e.cajero("Ana")
	uno, dos := e.celular("Uno"), e.celular("Dos")
	e.entrarCajero(uno, ana.ID)
	e.entrarCajero(dos, ana.ID)
	e.cambiarCajero(dueno, e.caja, ana.ID)
	cortes := conCortes(e)
	if err := e.svc.CambiarPINCajero(t.Context(), ana.ID, "86420", usuarios.Autorizacion{AutorizadoPor: dueno}, dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	cortes.quiere(t, "cambio de PIN", uno, dos)
	for _, c := range []int64{uno, dos} {
		op, err := e.svc.OperadorCelular(t.Context(), c, "")
		e.sinOperador("tras el PIN nuevo", op, err)
	}
	if e.columnaOperador(e.caja).Int64 != ana.ID {
		t.Error("sacó a Ana de la caja")
	}
}

// Entrar y salir en un celular no retienen el candado de la caja mientras esperan la conexión de escritura.
func TestCelular_EsperarLaEscrituraNoFrenaLaCaja(t *testing.T) {
	for _, caso := range []string{"entrar", "salir"} {
		t.Run(caso, func(t *testing.T) {
			e := nuevoEntorno(t)
			dueno := e.duenoConPIN()
			cel := e.celular("Celu")
			llave := e.entrarDueno(cel, dueno)
			tomada, soltar, liberada := make(chan struct{}), make(chan struct{}), make(chan error, 1)
			go func() {
				liberada <- e.base.EnTransaccion(context.Background(), func(db.Ejecutor) error {
					close(tomada)
					<-soltar
					return nil
				})
			}()
			<-tomada
			antes := e.base.Escritor().Stats().WaitCount
			fin := make(chan error, 1)
			go func() {
				if caso == "salir" {
					fin <- e.svc.SalirCelular(context.Background(), cel)
					return
				}
				_, _, err := e.svc.EntrarCelular(context.Background(), cel, dueno, pinCentinela)
				fin <- err
			}()
			for limite := time.Now().Add(20 * time.Second); e.base.Escritor().Stats().WaitCount == antes; time.Sleep(time.Millisecond) {
				if time.Now().After(limite) {
					close(soltar)
					t.Fatal("nunca esperó la conexión de escritura")
				}
			}
			caja := make(chan struct{})
			go func() {
				defer close(caja)
				e.svc.Exento(operador.Con(context.Background(), operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: e.caja}))
				_, _ = e.svc.OperadorDe(context.Background(), e.caja)
				op, err := e.svc.OperadorCelular(context.Background(), cel, llave)
				e.sinOperador("la llave anterior, a mitad del cambio", op, err)
			}()
			select {
			case <-caja:
			case <-time.After(3 * time.Second):
				t.Error("la caja quedó esperando")
			}
			close(soltar)
			if err := <-liberada; err != nil {
				t.Error(err)
			}
			if err := <-fin; err != nil {
				t.Error(err)
			}
			<-caja
		})
	}
}

// Pasar el celular del Dueño a un Cajero mata la llave.
func TestCelular_DeDuenoACajeroLaLlaveNoSirve(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ana := e.cajero("Ana")
	cel := e.celular("Celu")
	llave := e.entrarDueno(cel, dueno)
	e.entrarCajero(cel, ana.ID)
	op, err := e.svc.OperadorCelular(t.Context(), cel, llave)
	if err != nil || op.Rol != "CAJERO" || op.UsuarioID != ana.ID || op.DuenoVerificado {
		t.Errorf("con la llave vieja = %+v, %v; quiero Ana", op, err)
	}
	if e.svc.Exento(operador.Con(t.Context(), operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: cel})) {
		t.Error("sigue exento")
	}
}

func TestCelular_DuenoGuardadoComoOperadorNoVale(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE dispositivo SET operador_usuario_id = ? WHERE id = ?", dueno, cel); err != nil {
		t.Fatal(err)
	}
	op, err := e.svc.OperadorDe(t.Context(), cel)
	e.sinOperador("OperadorDe", op, err)
	op, err = e.svc.OperadorCelular(t.Context(), cel, "")
	e.sinOperador("OperadorCelular", op, err)
}

func TestCelular_EntrarDondeNoCorresponde(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	ana := e.cajero("Ana")
	baja := e.celular("De baja")
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE dispositivo SET activo = 0, deleted_at = updated_at WHERE id = ?", baja); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CambiarOperador(t.Context(), e.caja, dueno, pinCentinela); err != nil {
		t.Fatal(err)
	}
	foto := func() (s string) {
		t.Helper()
		if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT group_concat(d, ';') FROM (
			SELECT id || ':' || coalesce(operador_usuario_id, '-') || ':' || updated_at d FROM dispositivo ORDER BY id)`).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	antes := foto()
	cortes := conCortes(e)
	for _, disp := range []int64{baja, e.caja} {
		for id, pin := range map[int64]string{dueno: pinCentinela, ana.ID: pinCajero} {
			op, llave, err := e.svc.EntrarCelular(t.Context(), disp, id, registro.Secreto(pin))
			if err == nil || llave != "" || op.UsuarioID != 0 {
				t.Errorf("dispositivo %d: %+v, %v", disp, op, err)
			}
		}
	}
	cortes.quiere(t, "nada que cortar")
	if foto() != antes {
		t.Errorf("cambió algo: %s -> %s", antes, foto())
	}
	if !e.svc.Exento(operador.Con(t.Context(), operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: e.caja})) {
		t.Error("la caja perdió al Dueño verificado")
	}
}

func TestCelular_RecordarVerificacionNoPisaLaLlave(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	llave := e.entrarDueno(cel, dueno)
	e.svc.RecordarVerificacion(cel, dueno)
	if op, err := e.svc.OperadorCelular(t.Context(), cel, llave); err != nil || op.Rol != "DUENO" {
		t.Errorf("la llave = %+v, %v", op, err)
	}
	e.reloj.Avanzar(quince)
	op, err := e.svc.OperadorCelular(t.Context(), cel, llave)
	e.sinOperador("vence igual", op, err)
}

// Si no se puede auditar, el PIN malo se cuenta igual y el quinto bloquea.
func TestCelularPIN_SinAuditoriaCuentaIgual(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	e.ejecutar(`CREATE TRIGGER falla_celular BEFORE INSERT ON log_auditoria BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`)
	for i := range usuarios.MaxIntentos {
		if err := e.entrarConPIN(cel, dueno, "0000"); err == nil || errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("PIN malo %d sin auditoría = %v; quiero la falla", i+1, err)
		}
	}
	e.ejecutar("DROP TRIGGER falla_celular")
	e.bloqueo("arreglada la base", e.entrarConPIN(cel, dueno, pinCentinela), 5*time.Minute)
}
