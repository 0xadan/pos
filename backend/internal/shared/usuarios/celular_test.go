// T-AND1-01 tanda 1: quién opera un celular (H1, H4, P1, P4, P5; RF-23, RF-26, RF-32).
//
// Contrato:
//
//	operador.ErrSinOperador
//	(*Servicio) EntrarCelular(ctx, dispositivoID, usuarioID int64, pin registro.Secreto) (operador.Operador, registro.Secreto, error)
//	    // la llave solo al Dueño; errores de PIN iguales a CambiarOperador
//	(*Servicio) OperadorCelular(ctx, dispositivoID int64, llave registro.Secreto) (operador.Operador, error)
//	    // pedido válido: reinicia los 15 min. ErrSinOperador
//	(*Servicio) SesionCelular(ctx, dispositivoID int64, llave registro.Secreto) (operador.Operador, error)
//	    // GET /api/celular/sesion: no reinicia; sin la llave correcta borra la verificación
//	(*Servicio) SalirCelular(ctx, dispositivoID int64) error
//	OperadorDe en un PWA: el Cajero guardado o ErrSinOperador; nunca el Dueño.
package usuarios_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const quince = 15 * time.Minute

// celular agrega un dispositivo PWA recién vinculado.
func (e *entorno) celular(nombre string) int64 {
	e.t.Helper()
	f := db.Fecha(inicio)
	r, err := e.base.Escritor().ExecContext(e.t.Context(),
		`INSERT INTO dispositivo (nombre, tipo, created_at, updated_at) VALUES (?, 'PWA', ?, ?)`, nombre, f, f)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (e *entorno) entrarDueno(disp, dueno int64) registro.Secreto {
	e.t.Helper()
	op, llave, err := e.svc.EntrarCelular(e.t.Context(), disp, dueno, registro.Secreto(pinCentinela))
	if err != nil {
		e.t.Fatalf("EntrarCelular: %v", err)
	}
	quiero := operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: disp, DuenoVerificado: true}
	if op != quiero || len(llave) < 20 {
		e.t.Fatalf("operador %+v, largo de la llave %d", op, len(llave))
	}
	return llave
}

func (e *entorno) entrarCajero(disp, id int64) {
	e.t.Helper()
	op, llave, err := e.svc.EntrarCelular(e.t.Context(), disp, id, registro.Secreto(pinCajero))
	if err != nil || op.Rol != "CAJERO" || op.UsuarioID != id || op.DuenoVerificado || llave != "" {
		e.t.Fatalf("operador %+v, con llave %v, err %v", op, llave != "", err)
	}
}

func (e *entorno) sinOperador(que string, op operador.Operador, err error) {
	e.t.Helper()
	if !errors.Is(err, operador.ErrSinOperador) || op.Rol == "DUENO" || op.DuenoVerificado {
		e.t.Errorf("%s: %+v, %v; quiero ErrSinOperador", que, op, err)
	}
}

// H1: un celular recién vinculado, o cuyo cajero está de baja, no opera como Dueño. La caja sigue igual.
func TestCelular_SinOperadorNoEsElDueno(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	cel := e.celular("Celu")
	ctx := t.Context()
	revisar := func(que string) {
		t.Helper()
		op, err := e.svc.OperadorDe(ctx, cel)
		e.sinOperador(que+": OperadorDe", op, err)
		op, err = e.svc.OperadorCelular(ctx, cel, "")
		e.sinOperador(que+": OperadorCelular", op, err)
		op, err = e.svc.SesionCelular(ctx, cel, "")
		e.sinOperador(que+": SesionCelular", op, err)
		if e.svc.Exento(operador.Con(ctx, operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: cel})) {
			t.Errorf("%s: exento", que)
		}
	}
	revisar("recién vinculado")
	e.entrarCajero(cel, c.ID)
	if _, err := e.base.Escritor().ExecContext(ctx, "UPDATE usuario SET activo = 0 WHERE id = ?", c.ID); err != nil {
		t.Fatal(err)
	}
	revisar("cajero dado de baja")
	op, err := e.svc.OperadorDe(ctx, e.caja)
	if err != nil || op.UsuarioID != dueno || op.Rol != "DUENO" {
		t.Errorf("la caja con NULL = %+v, %v; quiero el Dueño como hoy", op, err)
	}
}

// H4 P1: el Dueño vence a los 15 minutos sin pedidos.
func TestCelular_DuenoVence(t *testing.T) {
	for _, c := range []struct {
		nombre string
		pasa   time.Duration
		vale   bool
	}{{"14:59.999", quince - time.Millisecond, true}, {"15:00", quince, false}, {"15:01", quince + time.Second, false}} {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			dueno := e.duenoConPIN()
			cel := e.celular("Celu")
			llave := e.entrarDueno(cel, dueno)
			ctxDueno := operador.Con(t.Context(), operador.Operador{UsuarioID: dueno, Rol: "DUENO", DispositivoID: cel})
			e.reloj.Avanzar(c.pasa)
			if got := e.svc.Exento(ctxDueno); got != c.vale {
				t.Errorf("Exento = %v; quiero %v", got, c.vale)
			}
			op, err := e.svc.OperadorCelular(t.Context(), cel, llave)
			if !c.vale {
				e.sinOperador("vencido", op, err)
				return
			}
			if err != nil || op.UsuarioID != dueno || !op.DuenoVerificado {
				t.Errorf("= %+v, %v", op, err)
			}
		})
	}
}

// H4: cada pedido válido reinicia los 15 minutos; sin la llave o con otra no vale ni reinicia.
func TestCelular_SoloElPedidoConLlaveReinicia(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel, otro := e.celular("Celu"), e.celular("Otro")
	llave := e.entrarDueno(cel, dueno)
	llaveAjena := e.entrarDueno(otro, dueno)
	ctx := t.Context()
	for range 3 { // tres pedidos separados 14 minutos: sigue
		e.reloj.Avanzar(14 * time.Minute)
		if _, err := e.svc.OperadorCelular(ctx, cel, llave); err != nil {
			t.Fatalf("con la llave: %v", err)
		}
	}
	e.reloj.Avanzar(14 * time.Minute)
	for que, mala := range map[string]registro.Secreto{"sin llave": "", "otra": "x" + llave, "de otro celular": llaveAjena} {
		op, err := e.svc.OperadorCelular(ctx, cel, mala)
		e.sinOperador(que, op, err)
	}
	op, err := e.svc.OperadorDe(ctx, cel) // sin llave: nunca el Dueño (es lo que ve /ws)
	e.sinOperador("OperadorDe", op, err)
	e.reloj.Avanzar(time.Minute)
	op, err = e.svc.OperadorCelular(ctx, cel, llave)
	e.sinOperador("los pedidos sin llave no reinician", op, err)
}

// T-AND2-01: lo que la app pide sola vale con la llave, pero no reinicia los 15 minutos.
func TestCelular_SinUsoNoReinicia(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	llave := e.entrarDueno(cel, dueno)
	for range 2 {
		e.reloj.Avanzar(7 * time.Minute)
		if op, err := e.svc.OperadorCelularSinUso(t.Context(), cel, llave); err != nil || op.UsuarioID != dueno || op.Rol != "DUENO" {
			t.Fatalf("con la llave = %+v, %v", op, err)
		}
	}
	e.reloj.Avanzar(time.Minute)
	op, err := e.svc.OperadorCelularSinUso(t.Context(), cel, llave)
	e.sinOperador("a los 15 minutos", op, err)
}

// H4: GET sesión con la llave no reinicia; sin la llave borra la verificación.
func TestCelular_Sesion(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	ctx := t.Context()
	llave := e.entrarDueno(cel, dueno)
	e.reloj.Avanzar(14 * time.Minute)
	if op, err := e.svc.SesionCelular(ctx, cel, llave); err != nil || op.Rol != "DUENO" {
		t.Fatalf("sesión con llave = %+v, %v", op, err)
	}
	e.reloj.Avanzar(time.Minute)
	op, err := e.svc.OperadorCelular(ctx, cel, llave)
	e.sinOperador("la sesión no reinicia", op, err)

	llave = e.entrarDueno(cel, dueno)
	op, err = e.svc.SesionCelular(ctx, cel, "")
	e.sinOperador("sesión sin llave (app reabierta)", op, err)
	op, err = e.svc.OperadorCelular(ctx, cel, llave)
	e.sinOperador("la llave vieja tras reabrir", op, err)
}

// P4: vencido o salido el Dueño no vuelve el cajero anterior; el cajero sigue tras reiniciar y el Dueño no.
func TestCelular_CajeroSeRecuerdaYElDuenoNo(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	cel, delDueno := e.celular("Celu"), e.celular("Del Dueño")
	ctx := t.Context()
	e.entrarCajero(cel, c.ID)
	llave := e.entrarDueno(cel, dueno)
	e.reloj.Avanzar(quince)
	op, err := e.svc.OperadorCelular(ctx, cel, llave)
	e.sinOperador("vencido", op, err)
	if e.columnaOperador(cel).Valid {
		t.Error("quedó el cajero anterior guardado")
	}

	e.entrarCajero(cel, c.ID)
	llave = e.entrarDueno(delDueno, dueno)
	reiniciado := usuarios.NuevoServicio(e.base, e.reloj, e.hash, e.aud)
	e.reloj.Avanzar(48 * time.Hour) // el cajero no vence
	if op, err := reiniciado.OperadorCelular(ctx, cel, ""); err != nil || op.UsuarioID != c.ID || op.Rol != "CAJERO" {
		t.Errorf("cajero tras reiniciar = %+v, %v", op, err)
	}
	if op, err := reiniciado.OperadorDe(ctx, cel); err != nil || op.UsuarioID != c.ID {
		t.Errorf("OperadorDe del cajero = %+v, %v", op, err)
	}
	op, err = reiniciado.OperadorCelular(ctx, delDueno, llave)
	e.sinOperador("Dueño tras reiniciar", op, err)

	if err := e.svc.SalirCelular(ctx, cel); err != nil {
		t.Fatal(err)
	}
	op, err = e.svc.OperadorCelular(ctx, cel, "")
	e.sinOperador("salir el cajero", op, err)
	llave = e.entrarDueno(cel, dueno)
	if err := e.svc.SalirCelular(ctx, cel); err != nil {
		t.Fatal(err)
	}
	op, err = e.svc.OperadorCelular(ctx, cel, llave)
	e.sinOperador("salir el Dueño", op, err)
}

// H4 (ADR 0133): pedir de nuevo el PIN desde el celular no convierte su verificación en una sin llave ni vencimiento.
func TestCelular_RepetirElPINNoQuitaElVencimiento(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	llave := e.entrarDueno(cel, dueno)
	op, err := e.svc.OperadorCelular(t.Context(), cel, llave)
	if err != nil {
		t.Fatal(err)
	}
	sol := solicitud(dueno, cel, pinCentinela)
	sol.SiemprePIN = true
	if _, err := e.svc.RequierePIN(operador.Con(t.Context(), op), sol); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(quince)
	if e.svc.Exento(operador.Con(t.Context(), op)) {
		t.Error("sigue exento a los 15 minutos")
	}
	got, err := e.svc.OperadorCelular(t.Context(), cel, llave)
	e.sinOperador("vencido", got, err)
}

// RF-26 P5: mismo tope que en la caja, en cuenta aparte; un PIN malo se audita y no deja operador.
func TestCelular_PINMaloYBloqueo(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	cel := e.celular("Celu")
	ctx := t.Context()
	_, llave, err := e.svc.EntrarCelular(ctx, cel, dueno, registro.Secreto(pinOtro))
	if !errors.Is(err, usuarios.ErrPINIncorrecto) || llave != "" {
		t.Fatalf("PIN malo = %v", err)
	}
	op, err := e.svc.OperadorCelular(ctx, cel, "")
	e.sinOperador("tras PIN malo", op, err)
	fs := e.auditoria()
	if ultima := fs[len(fs)-1]; ultima.accion != "PIN_RECHAZADO" || ultima.dispositivo != cel {
		t.Errorf("auditoría = %+v", ultima)
	}
	for i := range 4 {
		if _, _, err = e.svc.EntrarCelular(ctx, cel, dueno, registro.Secreto(pinOtro)); !errors.Is(err, usuarios.ErrPINIncorrecto) {
			t.Fatalf("PIN malo %d = %v; quiero incorrecto", i+2, err)
		}
	}
	// El quinto dejó bloqueado: ya no entra ni con el PIN correcto.
	if _, llave, err := e.svc.EntrarCelular(ctx, cel, dueno, registro.Secreto(pinCentinela)); !errors.As(err, new(usuarios.ErrPINBloqueado)) || llave != "" {
		t.Fatalf("PIN correcto tras cinco malos = %v; quiero bloqueado", err)
	}
	// La caja no se entera: un celular perdido no le bloquea el PIN al Dueño.
	if _, err := e.svc.CambiarOperador(ctx, e.caja, dueno, registro.Secreto(pinCentinela)); err != nil {
		t.Errorf("en la caja = %v; quiero que entre", err)
	}
}
