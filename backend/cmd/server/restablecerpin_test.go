// Subcomando `pos-server dueno-pin restablecer` (T-NUE-139, propuesta 0126): RF-26 RNF-04 RN-21 HU-03 CP-84.
package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/config"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

// Textos aprobados en la propuesta 0126.
const (
	pedirFrase       = "Contraseña de las copias (no se muestra):"
	msjOtraFrase     = "Esa no es la contraseña de las copias."
	msjTresFrases    = "Demasiados intentos: el PIN no cambió."
	msjSinFrase      = "No hay una contraseña de las copias cargada: el PIN no se puede restablecer."
	msjFraseIlegible = "La contraseña de las copias guardada no se puede leer: el PIN no se puede restablecer."
	msjSinPIN        = "Todavía no hay un PIN: usá dueno-pin para crearlo."
	msjRestablecido  = "Listo: el PIN nuevo ya funciona. Anotalo fuera de la PC."
	pinRestablecido  = "86420"
)

// correrRestablecer corre el comando y revisa que ni la frase ni los PIN salgan por la terminal.
func correrRestablecer(t *testing.T, env map[string]string, l *lectorFalso) salidaDuenoPIN {
	t.Helper()
	s := salidaDuenoPIN{stdout: &bufferSeguro{}, stderr: &bufferSeguro{}}
	s.err = runRestablecerPIN(t.Context(), entorno(env), l, s.stdout, s.stderr)
	verificarSinSecretosEnSalida(t, "salida", s.todo(), frasePruebaAct, "otra frase", pinBueno, pinRestablecido)
	return s
}

// pcConFrase deja una PC con PIN y la frase cargada (como el primer arranque) y devuelve su copia.
func pcConFrase(t *testing.T) (env map[string]string, dir, copia string) {
	t.Helper()
	env, dir = envBase(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("crear-backup: %v\n%s", err, errOut.String())
	}
	return env, dir, archivosBackup(t, dirBackups)[0]
}

func ejecutarSQL(t *testing.T, dir, q string, args ...any) {
	t.Helper()
	if _, err := abrirBase(t, dir).Escritor().ExecContext(t.Context(), q, args...); err != nil {
		t.Fatal(err)
	}
}

// revisarPIN exige que valga ese PIN y que haya tantos PIN_DUENO_RESTABLECIDO y PIN_RECHAZADO.
func revisarPIN(t *testing.T, dir, pin string, restablecidos, rechazos int) {
	t.Helper()
	b := abrirBase(t, dir)
	if _, h := unDueno(t, b); !h.Valid || !verificaPIN(t, dir, pin, h.String) {
		t.Errorf("no vale el PIN %s", pin)
	}
	if n := filasAuditoria(t, b, usuarios.AccionPINDuenoRestablecido); n != restablecidos {
		t.Errorf("PIN_DUENO_RESTABLECIDO = %d; quiero %d", n, restablecidos)
	}
	if n := filasAuditoria(t, b, usuarios.AccionPINRechazado); n != rechazos {
		t.Errorf("PIN_RECHAZADO = %d; quiero %d", n, rechazos)
	}
	verificarSinSecretosEnAuditoria(t, b, frasePruebaAct, "otra frase", pinBueno, pinRestablecido)
}

// HU-03 «Poner un PIN nuevo con la frase»: con el servidor prendido, el nuevo autoriza y el anterior no, aunque el
// Dueño estuviera bloqueado.
func TestRestablecerPIN_ConLaFrase(t *testing.T) {
	env, dir, _ := pcConFrase(t)
	e := arrancar(t, env)
	defer apagar(t, e)
	ejecutarSQL(t, dir, "UPDATE usuario SET intentos_fallidos = 5, bloqueado_hasta = '2999-01-01T00:00:00.000Z' WHERE rol = 'DUENO'")

	l := nuevoLectorFalso(frasePruebaAct, pinRestablecido, pinRestablecido)
	s := correrRestablecer(t, env, l)
	if s.err != nil || s.stdout.String() != msjRestablecido+"\n" {
		t.Fatalf("restablecer = %v\n%s", s.err, s.todo())
	}
	if got := l.lecturas(); !slices.Equal(got, []string{pedirFrase, pedirPIN, pedirRepetir}) {
		t.Errorf("pidió %q", got)
	}
	revisarPIN(t, dir, pinRestablecido, 1, 0)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	if st, _, b := emparejarPorAPI(t, c, pinRestablecido); st >= 300 {
		t.Errorf("emparejar con el PIN nuevo = %d %s", st, b)
	}
	if st, _, _ := emparejarPorAPI(t, c, pinBueno); st != http.StatusForbidden {
		t.Errorf("emparejar con el PIN anterior = %d; quiero 403", st)
	}
}

// CP-84: copia recuperada en una PC nueva; con la frase de esa copia se pone el PIN nuevo y lo demás queda igual.
func TestRestablecerPIN_CP84_PCNueva(t *testing.T) {
	env, dir, primera := pcConFrase(t)
	venta := sembrarVentaEnN(t, env, dir)
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno), &out, &errOut); err != nil {
		t.Fatal(err)
	}
	// El nombre de la copia es al azar: la que tiene la venta es la que no es la primera.
	copias := slices.DeleteFunc(archivosBackup(t, filepath.Dir(primera)), func(r string) bool { return r == primera })
	if len(copias) != 1 {
		t.Fatalf("copias nuevas = %d; quiero 1", len(copias))
	}

	envNueva, dirNueva := envBase(t)
	if err := runRestaurarBackup(t.Context(), entorno(envNueva), nuevoLectorFalso(frasePruebaAct), copias, &out, &errOut); err != nil {
		t.Fatalf("restaurar = %v\n%s", err, errOut.String())
	}
	if s := correrRestablecer(t, envNueva, nuevoLectorFalso("otra frase", "otra frase", "otra frase", frasePruebaAct)); s.err == nil {
		t.Error("con otra frase no falló")
	}
	revisarPIN(t, dirNueva, pinBueno, 0, 3)
	contar := func() (total, tablas int64) {
		if err := abrirBase(t, dirNueva).Lector().QueryRowContext(t.Context(), `SELECT
			(SELECT total_final_centavos FROM venta WHERE id = ?),
			(SELECT count(*) FROM pago) + (SELECT count(*) FROM comprobante_fiscal) + (SELECT count(*) FROM secreto)`, venta).Scan(&total, &tablas); err != nil {
			t.Fatal(err)
		}
		return total, tablas
	}
	total, tablas := contar()
	if s := correrRestablecer(t, envNueva, nuevoLectorFalso(frasePruebaAct, pinRestablecido, pinRestablecido)); s.err != nil {
		t.Fatalf("restablecer = %v\n%s", s.err, s.todo())
	}
	revisarPIN(t, dirNueva, pinRestablecido, 1, 3)
	if a, b := contar(); total != 113_000 || a != total || b != tablas {
		t.Errorf("cambiaron otros datos: venta %d → %d, filas %d → %d", total, a, tablas, b)
	}

	e := arrancar(t, envNueva)
	defer apagar(t, e)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	if st, _, b := emparejarPorAPI(t, c, pinRestablecido); st >= 300 {
		t.Errorf("vincular la pantalla con el PIN nuevo = %d %s", st, b)
	}
}

// HU-03 «Sin la frase correcta el PIN no cambia»: tres intentos auditados y corta. Una vacía también cuenta.
func TestRestablecerPIN_FraseEquivocada(t *testing.T) {
	env, dir, _ := pcConFrase(t)
	l := nuevoLectorFalso("otra frase", "", "otra frase", frasePruebaAct, pinRestablecido, pinRestablecido)
	s := correrRestablecer(t, env, l)
	if s.err == nil || strings.Count(s.stderr.String(), msjOtraFrase) != 3 || !strings.Contains(s.stderr.String(), msjTresFrases) {
		t.Errorf("restablecer = %v\n%s", s.err, s.todo())
	}
	if n := len(l.lecturas()); n != 3 {
		t.Errorf("leyó %d veces; quiero 3", n)
	}
	revisarPIN(t, dir, pinBueno, 0, 3)

	// A la segunda, sirve.
	if s := correrRestablecer(t, env, nuevoLectorFalso("otra frase", frasePruebaAct, pinRestablecido, pinRestablecido)); s.err != nil {
		t.Errorf("con la buena a la segunda = %v\n%s", s.err, s.todo())
	}
	revisarPIN(t, dir, pinRestablecido, 1, 4)
}

// RF-26: vale solo la frase cargada ahora; la anterior no.
func TestRestablecerPIN_FraseCambiada(t *testing.T) {
	env, dir, _ := pcConFrase(t)
	p := arrancarCaja(t, env, dir)
	p.post("/api/backups/frase", map[string]any{"pin": pinBueno, "frase": "la frase nueva", "confirmacion": "la frase nueva"}, http.StatusNoContent)
	apagar(t, p.e)
	if s := correrRestablecer(t, env, nuevoLectorFalso(frasePruebaAct, frasePruebaAct, frasePruebaAct)); s.err == nil {
		t.Error("la frase anterior sirvió")
	}
	revisarPIN(t, dir, pinBueno, 0, 3)
	if s := correrRestablecer(t, env, nuevoLectorFalso("la frase nueva", pinRestablecido, pinRestablecido)); s.err != nil {
		t.Errorf("con la frase cargada = %v\n%s", s.err, s.todo())
	}
	revisarPIN(t, dir, pinRestablecido, 1, 3)
}

// RF-26: sin frase cargada, con la guardada ilegible o sin PIN todavía, lo dice, no pide nada y no toca nada.
func TestRestablecerPIN_NoSePuede(t *testing.T) {
	t.Run("sin frase", func(t *testing.T) {
		env, dir := envBase(t)
		fijarPINPrevio(t, env)
		l := nuevoLectorFalso(frasePruebaAct, pinRestablecido, pinRestablecido)
		if s := correrRestablecer(t, env, l); s.err == nil || s.stderr.String() != msjSinFrase+"\n" || len(l.lecturas()) != 0 {
			t.Errorf("restablecer = %v, pidió %q\n%s", s.err, l.lecturas(), s.todo())
		}
		revisarPIN(t, dir, pinBueno, 0, 0)
	})
	t.Run("frase ilegible", func(t *testing.T) {
		env, dir, _ := pcConFrase(t)
		ejecutarSQL(t, dir, "UPDATE secreto SET valor_cifrado = 'v1:AAAA' WHERE proposito = ?", cifrado.PropositoClaveFrase)
		l := nuevoLectorFalso(frasePruebaAct, pinRestablecido, pinRestablecido)
		if s := correrRestablecer(t, env, l); s.err == nil || !strings.Contains(s.stderr.String(), msjFraseIlegible) || len(l.lecturas()) != 0 {
			t.Errorf("restablecer = %v, pidió %q\n%s", s.err, l.lecturas(), s.todo())
		}
		revisarPIN(t, dir, pinBueno, 0, 0)
	})
	t.Run("sin PIN todavía", func(t *testing.T) {
		env, dir := envBase(t)
		apagar(t, arrancar(t, env))
		l := nuevoLectorFalso(frasePruebaAct)
		if s := correrRestablecer(t, env, l); !errors.Is(s.err, usuarios.ErrPINSinConfigurar) || s.stderr.String() != msjSinPIN+"\n" || len(l.lecturas()) != 0 {
			t.Errorf("restablecer = %v, pidió %q\n%s", s.err, l.lecturas(), s.todo())
		}
		if _, h := unDueno(t, abrirBase(t, dir)); h.Valid {
			t.Error("quedó un PIN")
		}
	})
	t.Run("PC sin datos", func(t *testing.T) { // no crea una base vacía antes de recuperar la copia
		env, dir := envBase(t)
		if s := correrRestablecer(t, env, nuevoLectorFalso(frasePruebaAct)); !errors.Is(s.err, usuarios.ErrPINSinConfigurar) || s.stderr.String() != msjSinPIN+"\n" {
			t.Errorf("restablecer = %v\n%s", s.err, s.todo())
		}
		for _, r := range []string{filepath.Join(dir, "pos.db"), rutaClave(dir)} {
			if _, err := os.Lstat(r); !os.IsNotExist(err) {
				t.Errorf("creó %s (err=%v)", filepath.Base(r), err)
			}
		}
	})
}

// Las equivocaciones al escribir el PIN tienen sus propios 3 intentos; el de un cajero no se puede repetir (ADR 0107).
func TestRestablecerPIN_IntentosDelPIN(t *testing.T) {
	env, dir, _ := pcConFrase(t)
	b := abrirBase(t, dir)
	id, _ := unDueno(t, b)
	cfg, err := config.Cargar(entorno(env))
	if err != nil {
		t.Fatal(err)
	}
	ini, err := inicializar(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	caja, err := idCajaPC(t.Context(), ini.base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ini.usuarios.CrearUsuario(t.Context(), "CAJERO", "Ana", "2468", usuarios.Autorizacion{AutorizadoPor: id}, id, caja); err != nil {
		t.Fatal(err)
	}
	if err := ini.base.Cerrar(); err != nil {
		t.Fatal(err)
	}

	s := correrRestablecer(t, env, nuevoLectorFalso("otra frase", "otra frase", frasePruebaAct,
		pinSinFormato, "1234", "5678", "2468", "2468", pinRestablecido, pinRestablecido))
	for _, txt := range []string{msjFormatoPIN, txtNoCoinciden, usuarios.ErrPINRepetido.Error(), msjTresFrases} {
		if !strings.Contains(s.stderr.String(), txt) {
			t.Errorf("no dice %q:\n%s", txt, s.todo())
		}
	}
	if s.err == nil {
		t.Error("después de 3 fallos = nil; quiero error")
	}
	revisarPIN(t, dir, pinBueno, 0, 3) // dos frases y el PIN repetido

	if s := correrRestablecer(t, env, nuevoLectorFalso(frasePruebaAct, "2468", "2468", pinRestablecido, pinRestablecido)); s.err != nil {
		t.Errorf("con uno libre a la segunda = %v\n%s", s.err, s.todo())
	}
	revisarPIN(t, dir, pinRestablecido, 1, 4)
}

// Cancelar en cualquier paso, o no estar en una terminal, no cambia nada.
func TestRestablecerPIN_Cancelar(t *testing.T) {
	env, dir, _ := pcConFrase(t)
	for paso := range 3 {
		resp := []respuesta{{pin: frasePruebaAct}, {pin: pinRestablecido}, {pin: pinRestablecido}}
		resp[paso] = respuesta{err: io.EOF}
		s := correrRestablecer(t, env, &lectorFalso{respuestas: resp})
		if !errors.Is(s.err, io.EOF) || !strings.Contains(s.stderr.String(), "Se canceló: el PIN no cambió.") {
			t.Errorf("cancelar en el paso %d = %v\n%s", paso, s.err, s.todo())
		}
	}
	s := correrRestablecer(t, env, &lectorFalso{respuestas: []respuesta{{err: errSinTerminal}}})
	if !errors.Is(s.err, errSinTerminal) || !strings.Contains(s.stderr.String(), "desde una terminal") {
		t.Errorf("sin terminal = %v\n%s", s.err, s.todo())
	}
	revisarPIN(t, dir, pinBueno, 0, 0)
}

// lectorQueCancela entrega la respuesta y cancela, como un Ctrl+C mientras se comprueba la frase.
type lectorQueCancela struct {
	*lectorFalso
	cancelar context.CancelFunc
}

func (l lectorQueCancela) LeerPIN(ctx context.Context, mensaje string) (registro.Secreto, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	defer l.cancelar()
	return l.lectorFalso.LeerPIN(ctx, mensaje)
}

// RF-26, RN-21: cortar mientras se comprueba la frase no saltea la auditoría ni deja ver si la frase era la buena.
func TestRestablecerPIN_CortarAlComprobarLaFrase(t *testing.T) {
	env, dir, _ := pcConFrase(t)
	correr := func(frase string) string {
		ctx, cancelar := context.WithCancel(t.Context())
		defer cancelar()
		var out, errOut bufferSeguro
		err := runRestablecerPIN(ctx, entorno(env), lectorQueCancela{nuevoLectorFalso(frase), cancelar}, &out, &errOut)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("cortar = %v; quiero context.Canceled", err)
		}
		return out.String() + errOut.String()
	}
	mala := correr("otra frase")
	revisarPIN(t, dir, pinBueno, 0, 1)
	buena := correr(frasePruebaAct)
	revisarPIN(t, dir, pinBueno, 0, 1)
	if quiero := txtPINCancelado + "\n"; mala != quiero || buena != quiero {
		t.Errorf("con la mala dijo %q y con la buena %q; quiero %q en las dos", mala, buena, quiero)
	}
}
