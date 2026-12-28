// Subcomando `pos-server dueno-pin` (RF-26 parte PC-1, hueco 1 con la
// decisión del Dueño: el PIN se carga una vez por terminal, dos veces y sin
// eco; Parada 1 punto 6: solo si todavía no hay uno). Con lector falso; el
// chequeo de terminal vive en el lector real (P6) y Ctrl+C se prueba a mano.
// T-PC1-04 (b), pruebas b28 a b35.
package main

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

// Textos acordados en el plan ("Subcomando pos-server dueno-pin").
const (
	pedirPIN       = "PIN del Dueño (4 a 8 números):"
	pedirRepetir   = "Repetilo:"
	msjListo       = "Listo: el PIN quedó guardado."
	msjYaConfig    = "El PIN ya está configurado. Para cambiarlo, usá Configuración. Si lo olvidaste, usá restablecer-pin.sh."
	msjFormatoPIN  = "El PIN tiene que tener de 4 a 8 números."
	pinBueno       = "7391"
	pinMalo        = "73915"
	pinSinFormato  = "12a4"
	accionDePrueba = "ACCION_PRUEBA"
)

// respuesta es lo que devuelve el lector falso en una lectura.
type respuesta struct {
	pin string
	err error
}

// lectorFalso implementa LectorPIN: devuelve las respuestas en orden y, si
// se terminan, io.EOF. Anota los mensajes que le pidieron mostrar.
type lectorFalso struct {
	mu         sync.Mutex
	respuestas []respuesta
	mensajes   []string
}

func nuevoLectorFalso(pines ...string) *lectorFalso {
	l := &lectorFalso{}
	for _, p := range pines {
		l.respuestas = append(l.respuestas, respuesta{pin: p})
	}
	return l
}

func (l *lectorFalso) LeerPIN(_ context.Context, mensaje string) (registro.Secreto, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.mensajes = append(l.mensajes, mensaje)
	if len(l.respuestas) == 0 {
		return "", io.EOF
	}
	r := l.respuestas[0]
	l.respuestas = l.respuestas[1:]
	return registro.Secreto(r.pin), r.err
}

func (l *lectorFalso) lecturas() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.mensajes...)
}

var _ LectorPIN = (*lectorFalso)(nil)

// salidaDuenoPIN es el resultado de correr runDuenoPIN.
type salidaDuenoPIN struct {
	err            error
	stdout, stderr *bufferSeguro
}

func (s salidaDuenoPIN) todo() string { return s.stdout.String() + s.stderr.String() }

// correrDuenoPIN corre runDuenoPIN con el lector dado y un plazo.
func correrDuenoPIN(t *testing.T, env map[string]string, l LectorPIN) salidaDuenoPIN {
	t.Helper()
	s := salidaDuenoPIN{stdout: &bufferSeguro{}, stderr: &bufferSeguro{}}
	fin := make(chan error, 1)
	go func() { fin <- runDuenoPIN(t.Context(), entorno(env), l, s.stdout, s.stderr) }()
	select {
	case s.err = <-fin:
	case <-time.After(30 * time.Second):
		t.Fatalf("runDuenoPIN no terminó en 30 s\nstdout:\n%s\nstderr:\n%s", s.stdout, s.stderr)
	}
	return s
}

// abrirBase abre <dir>/pos.db (migrada) y la cierra al final de la prueba.
func abrirBase(t *testing.T, dir string) *db.Base {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(dir, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

// duenos devuelve id y pin_hash de los Dueños activos.
func duenos(t *testing.T, b *db.Base) (ids []int64, hashes []sql.NullString) {
	t.Helper()
	rows, err := b.Lector().QueryContext(t.Context(),
		"SELECT id, pin_hash FROM usuario WHERE rol = 'DUENO' AND deleted_at IS NULL ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var h sql.NullString
		if err := rows.Scan(&id, &h); err != nil {
			t.Fatal(err)
		}
		ids, hashes = append(ids, id), append(hashes, h)
	}
	return ids, hashes
}

// unDueno exige un solo Dueño activo y devuelve su id y pin_hash.
func unDueno(t *testing.T, b *db.Base) (int64, sql.NullString) {
	t.Helper()
	ids, hashes := duenos(t, b)
	if len(ids) != 1 {
		t.Fatalf("hay %d Dueños activos; quiero 1", len(ids))
	}
	return ids[0], hashes[0]
}

// verificaPIN dice si pin verifica contra phc con la clave de <dir>/secretos.
func verificaPIN(t *testing.T, dir, pin, phc string) bool {
	t.Helper()
	clave, err := cifrado.CargarClave(filepath.Join(dir, "secretos"))
	if err != nil {
		t.Fatalf("CargarClave: %v", err)
	}
	ok, err := usuarios.NuevoHasheador(clave, cifrado.ParametrosPIN).Verificar(registro.Secreto(pin), phc)
	if err != nil {
		t.Fatalf("Verificar: %v", err)
	}
	return ok
}

// filasAuditoria cuenta las filas de log_auditoria con la acción dada.
func filasAuditoria(t *testing.T, b *db.Base, accion string) int {
	t.Helper()
	var n int
	if err := b.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = ?", accion).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// fijarPINPrevio deja la base con el Dueño y su PIN (primera corrida de dueno-pin).
func fijarPINPrevio(t *testing.T, env map[string]string) {
	t.Helper()
	if s := correrDuenoPIN(t, env, nuevoLectorFalso(pinBueno, pinBueno)); s.err != nil {
		t.Fatalf("primera corrida de dueno-pin: %v\n%s", s.err, s.todo())
	}
}

// b28 — RF-26, hueco 1 (decisión del Dueño): la primera vez pide el PIN dos
// veces, lo guarda, avisa y audita PIN_DUENO_CONFIGURADO en «Caja PC».
func TestDuenoPIN_PrimeraVez(t *testing.T) {
	env, dir := envBase(t)
	apagar(t, arrancar(t, env)) // el servidor ya creó la base, la clave y el Dueño sin PIN

	l := nuevoLectorFalso(pinBueno, pinBueno)
	s := correrDuenoPIN(t, env, l)
	if s.err != nil {
		t.Fatalf("runDuenoPIN = %v; quiero nil\n%s", s.err, s.todo())
	}
	if !strings.Contains(s.todo(), msjListo) {
		t.Errorf("no dice %q:\n%s", msjListo, s.todo())
	}
	if got := l.lecturas(); len(got) != 2 || got[0] != pedirPIN || got[1] != pedirRepetir {
		t.Errorf("mensajes al leer = %q; quiero [%q %q]", got, pedirPIN, pedirRepetir)
	}

	b := abrirBase(t, dir)
	id, h := unDueno(t, b)
	if !h.Valid || !verificaPIN(t, dir, pinBueno, h.String) {
		t.Fatalf("pin_hash = %v; quiero uno que verifique con el PIN ingresado", h)
	}
	if verificaPIN(t, dir, pinMalo, h.String) {
		t.Error("el pin_hash verifica con otro PIN")
	}
	var usuario, dispositivo int64
	var nombreDisp string
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT a.usuario_id, a.dispositivo_id, d.nombre
		FROM log_auditoria a JOIN dispositivo d ON d.id = a.dispositivo_id
		WHERE a.accion = 'PIN_DUENO_CONFIGURADO'`).Scan(&usuario, &dispositivo, &nombreDisp); err != nil {
		t.Fatalf("auditoría PIN_DUENO_CONFIGURADO: %v", err)
	}
	if usuario != id || nombreDisp != "Caja PC" {
		t.Errorf("auditoría de usuario %d en %q; quiero el Dueño %d en «Caja PC»", usuario, nombreDisp, id)
	}
}

// b29 — Hueco 1: hasta 3 intentos ante formato inválido o diferencia. Las
// secuencias sirven tanto si un PIN inválido pide "Repetilo" como si no.
func TestDuenoPIN_Reintentos(t *testing.T) {
	casos := []struct {
		nombre string
		pines  []string
		ok     bool
		aviso  string // texto que tiene que aparecer en la salida
	}{
		{"no coincide y después coincide", []string{"1234", "5678", pinBueno, pinBueno}, true, msjListo},
		{"formato inválido y después válido", []string{pinSinFormato, pinSinFormato, pinBueno, pinBueno}, true, msjFormatoPIN},
		{"3 veces no coincide", []string{"1234", "5678", "1234", "5678", "1234", "5678", pinBueno, pinBueno}, false, ""},
		{"3 veces formato inválido", []string{pinSinFormato, pinSinFormato, pinSinFormato, pinSinFormato,
			pinSinFormato, pinSinFormato, pinBueno, pinBueno}, false, msjFormatoPIN},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			env, dir := envBase(t)
			l := nuevoLectorFalso(c.pines...)
			s := correrDuenoPIN(t, env, l)
			if c.ok && s.err != nil {
				t.Fatalf("runDuenoPIN = %v; quiero nil\n%s", s.err, s.todo())
			}
			if !c.ok && s.err == nil {
				t.Fatalf("runDuenoPIN = nil después de 3 fallos; quiero error (código ≠ 0)\n%s", s.todo())
			}
			if c.aviso != "" && !strings.Contains(s.todo(), c.aviso) {
				t.Errorf("no dice %q:\n%s", c.aviso, s.todo())
			}
			if n := len(l.lecturas()); n > 6 {
				t.Errorf("leyó %d veces; quiero como mucho 3 intentos (6 lecturas)", n)
			}
			b := abrirBase(t, dir)
			_, h := unDueno(t, b)
			if c.ok {
				if !h.Valid || !verificaPIN(t, dir, pinBueno, h.String) {
					t.Errorf("pin_hash = %v; quiero el del PIN que coincidió", h)
				}
				return
			}
			if h.Valid {
				t.Error("quedó un pin_hash después de 3 fallos")
			}
			if n := filasAuditoria(t, b, usuarios.AccionPINDuenoConfigurado); n != 0 {
				t.Errorf("hay %d filas PIN_DUENO_CONFIGURADO; quiero 0", n)
			}
		})
	}
}

// b30 — Parada 1 punto 6: si ya hay PIN, lo dice, no lee nada y no lo cambia.
func TestDuenoPIN_YaConfigurado(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	b := abrirBase(t, dir)
	_, antes := unDueno(t, b)
	filas := filasAuditoria(t, b, usuarios.AccionPINDuenoConfigurado)

	l := nuevoLectorFalso(pinMalo, pinMalo)
	s := correrDuenoPIN(t, env, l)
	if s.err == nil {
		t.Error("runDuenoPIN con PIN ya configurado = nil; quiero error (código ≠ 0)")
	}
	if !errors.Is(s.err, usuarios.ErrPINYaConfigurado) {
		t.Errorf("runDuenoPIN = %v; quiero ErrPINYaConfigurado", s.err)
	}
	if !strings.Contains(s.todo(), msjYaConfig) {
		t.Errorf("no dice %q:\n%s", msjYaConfig, s.todo())
	}
	if n := len(l.lecturas()); n != 0 {
		t.Errorf("leyó %d veces; quiero 0 (ya hay PIN)", n)
	}
	if _, despues := unDueno(t, b); despues != antes {
		t.Error("cambió el pin_hash")
	}
	if n := filasAuditoria(t, b, usuarios.AccionPINDuenoConfigurado); n != filas {
		t.Errorf("hay %d filas PIN_DUENO_CONFIGURADO; quiero %d", n, filas)
	}
}

// b31 — Hueco 1: si la lectura se interrumpe (Ctrl+C) o llega EOF, sale con
// error, sin seguir leyendo y sin escribir el PIN.
func TestDuenoPIN_InterrupcionOEOF(t *testing.T) {
	errInterrupcion := errors.New("interrumpido")
	casos := []struct {
		nombre     string
		respuestas []respuesta
		quiero     error
	}{
		{"EOF al pedir", []respuesta{{err: io.EOF}, {pin: pinBueno}, {pin: pinBueno}}, io.EOF},
		{"EOF al repetir", []respuesta{{pin: pinBueno}, {err: io.EOF}, {pin: pinBueno}, {pin: pinBueno}}, io.EOF},
		{"interrupción al pedir", []respuesta{{err: errInterrupcion}, {pin: pinBueno}, {pin: pinBueno}}, errInterrupcion},
		{"interrupción al repetir", []respuesta{{pin: pinBueno}, {err: errInterrupcion}, {pin: pinBueno}, {pin: pinBueno}}, errInterrupcion},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			env, dir := envBase(t)
			l := &lectorFalso{respuestas: c.respuestas}
			largo := len(c.respuestas)
			s := correrDuenoPIN(t, env, l)
			if !errors.Is(s.err, c.quiero) {
				t.Errorf("runDuenoPIN = %v; quiero %v", s.err, c.quiero)
			}
			if leidas := len(l.lecturas()); largo-leidas < 2 {
				t.Errorf("siguió leyendo después del error (%d lecturas)", leidas)
			}
			b := abrirBase(t, dir)
			if _, h := unDueno(t, b); h.Valid {
				t.Error("quedó un pin_hash")
			}
			if n := filasAuditoria(t, b, usuarios.AccionPINDuenoConfigurado); n != 0 {
				t.Errorf("hay %d filas PIN_DUENO_CONFIGURADO; quiero 0", n)
			}
		})
	}
}

// b32 — 13 paso 4, RF-26: desde cero (sin clave, sin base, sin Dueño)
// genera la clave, crea la base y el Dueño y fija el PIN (camino del
// instalador de T-PC1-26).
func TestDuenoPIN_DesdeCero(t *testing.T) {
	env, dir := envBase(t)
	if _, err := os.Lstat(filepath.Join(dir, "pos.db")); !os.IsNotExist(err) {
		t.Fatalf("pos.db ya existía (err=%v)", err)
	}
	s := correrDuenoPIN(t, env, nuevoLectorFalso(pinBueno, pinBueno))
	if s.err != nil {
		t.Fatalf("runDuenoPIN desde cero = %v; quiero nil\n%s", s.err, s.todo())
	}
	revisarClave(t, dir)
	b := abrirBase(t, dir)
	_, h := unDueno(t, b)
	if !h.Valid || !verificaPIN(t, dir, pinBueno, h.String) {
		t.Errorf("pin_hash = %v; quiero el del PIN ingresado", h)
	}
	if n := filasAuditoria(t, b, usuarios.AccionPINDuenoConfigurado); n != 1 {
		t.Errorf("hay %d filas PIN_DUENO_CONFIGURADO; quiero 1", n)
	}

	// Después, el servidor arranca con esa clave y ese Dueño.
	apagar(t, arrancar(t, env))
	if ids, _ := duenos(t, b); len(ids) != 1 {
		t.Errorf("después de arrancar hay %d Dueños; quiero 1", len(ids))
	}
}

// b33 — Hueco 5 (decisión del Dueño): con un Dueño en la base y sin clave,
// dueno-pin no sigue, dice el mismo mensaje que el servidor y no genera clave.
func TestDuenoPIN_SinClaveConDueno(t *testing.T) {
	env, dir := envBase(t)
	apagar(t, arrancar(t, env)) // base, clave y Dueño
	if err := os.Remove(rutaClave(dir)); err != nil {
		t.Fatal(err)
	}
	l := nuevoLectorFalso(pinBueno, pinBueno)
	s := correrDuenoPIN(t, env, l)
	if s.err == nil {
		t.Fatal("runDuenoPIN sin clave y con Dueño = nil; quiero error")
	}
	if !strings.Contains(s.todo(), mensajeSinClave) {
		t.Errorf("no dice %q:\n%s", mensajeSinClave, s.todo())
	}
	if _, err := os.Lstat(rutaClave(dir)); !os.IsNotExist(err) {
		t.Errorf("generó una clave nueva con un Dueño ya cargado (err=%v)", err)
	}
	if n := len(l.lecturas()); n != 0 {
		t.Errorf("leyó %d veces; quiero 0 (no arranca antes de pedir el PIN)", n)
	}
}

// b34 — Diseño (busy_timeout): dueno-pin corre con el servidor levantado
// sobre la misma carpeta; otra instancia del servicio ve el PIN nuevo.
func TestDuenoPIN_ConServidorCorriendo(t *testing.T) {
	env, dir := envBase(t)
	e := arrancar(t, env)
	defer apagar(t, e)

	s := correrDuenoPIN(t, env, nuevoLectorFalso(pinBueno, pinBueno))
	if s.err != nil {
		t.Fatalf("runDuenoPIN con el servidor corriendo = %v; quiero nil\n%s", s.err, s.todo())
	}

	b := abrirBase(t, dir)
	clave, err := cifrado.CargarClave(filepath.Join(dir, "secretos"))
	if err != nil {
		t.Fatal(err)
	}
	r := reloj.NuevoFalso(time.Date(2026, 11, 30, 15, 0, 0, 0, time.UTC))
	svc := usuarios.NuevoServicio(b, r, usuarios.NuevoHasheador(clave, cifrado.ParametrosPIN),
		auditoria.NuevoServicio(r, b, usuarios.Acciones()...))
	id, _ := unDueno(t, b)
	var caja int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	aut, err := svc.RequierePIN(t.Context(), usuarios.Solicitud{
		Accion: accionDePrueba, OperadorID: id, DispositivoID: caja, PIN: registro.Secreto(pinBueno)})
	if err != nil || aut.AutorizadoPor != id {
		t.Errorf("RequierePIN desde otra instancia = %+v, %v; quiero el Dueño %d", aut, err, id)
	}
}

// b35 — Hueco 1 y P6: el lector real se niega si la entrada no es una
// terminal (el PIN no puede llegar por un pipe), sin leer nada.
func TestLectorPINReal_SinTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := w.WriteString(pinBueno + "\n" + pinBueno + "\n"); err != nil {
		t.Fatal(err)
	}
	w.Close()

	salida := &bufferSeguro{}
	l := nuevoLectorTerminal(r, salida)
	pin, err := l.LeerPIN(t.Context(), pedirPIN)
	if !errors.Is(err, errSinTerminal) {
		t.Errorf("LeerPIN desde un pipe = %v; quiero errSinTerminal", err)
	}
	if err != nil && !strings.Contains(strings.ToLower(err.Error()), "terminal") {
		t.Errorf("el mensaje no es claro (no habla de la terminal): %q", err)
	}
	if string(pin) != "" {
		t.Error("devolvió un PIN leído del pipe")
	}
	resto, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if string(resto) != pinBueno+"\n"+pinBueno+"\n" {
		t.Errorf("leyó del pipe: quedó %q", resto)
	}

	t.Run("dueno-pin con el lector real sobre un pipe", func(t *testing.T) {
		env, dir := envBase(t)
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		if _, err := w.WriteString(pinBueno + "\n" + pinBueno + "\n"); err != nil {
			t.Fatal(err)
		}
		w.Close()
		s := salidaDuenoPIN{stdout: &bufferSeguro{}, stderr: &bufferSeguro{}}
		s.err = runDuenoPIN(t.Context(), entorno(env), nuevoLectorTerminal(r, s.stderr), s.stdout, s.stderr)
		if !errors.Is(s.err, errSinTerminal) {
			t.Errorf("runDuenoPIN = %v; quiero errSinTerminal", s.err)
		}
		if !strings.Contains(strings.ToLower(s.todo()), "terminal") {
			t.Errorf("la salida no explica que hace falta una terminal:\n%s", s.todo())
		}
		b := abrirBase(t, dir)
		if _, h := unDueno(t, b); h.Valid {
			t.Error("quedó un pin_hash leído de un pipe")
		}
	})
}
