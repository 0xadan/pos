// Subcomando `pos-server llm-clave [borrar]` (plan T-PC1-07, "CLI"; decisión
// del Dueño: la clave se carga por API y por terminal, con PIN y auditoría).
// RN-21: exige el PIN del Dueño configurado y lo verifica; audita
// CONFIGURACION_CAMBIADA con origen "terminal". RNF-04: PIN y clave sin
// eco, nunca por un pipe, nunca en stdout/stderr ni en el log.
//
// El lector falso contesta según el mensaje: si menciona "PIN" devuelve el
// PIN; si no, la clave. Así la prueba no fija el orden ni la cantidad de
// preguntas. T-PC1-07 (a).
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

const (
	claveCentinela  = "CLAVE-CENTINELA-T07"
	otraCentinela   = "OTRA-CLAVE-CENTINELA"
	msjClaveGuardad = "Listo: la clave de la IA quedó guardada."
	msjClaveBorrada = "Listo: se borró la clave de la IA."
)

// propositoLLM ("llm.clave_api") está declarado en logs_test.go.

// lectorPorMensaje implementa LectorPIN contestando según el mensaje.
type lectorPorMensaje struct {
	mu       sync.Mutex
	pin      string
	clave    string
	mensajes []string
}

func (l *lectorPorMensaje) LeerPIN(_ context.Context, mensaje string) (registro.Secreto, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.mensajes = append(l.mensajes, mensaje)
	if len(l.mensajes) > 20 {
		return "", errors.New("demasiadas lecturas")
	}
	if strings.Contains(mensaje, "PIN") {
		return registro.Secreto(l.pin), nil
	}
	return registro.Secreto(l.clave), nil
}

// lecturas cuenta los pedidos de PIN y los de otra cosa (la clave).
func (l *lectorPorMensaje) lecturas() (pin, otras int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, m := range l.mensajes {
		if strings.Contains(m, "PIN") {
			pin++
		} else {
			otras++
		}
	}
	return pin, otras
}

var _ LectorPIN = (*lectorPorMensaje)(nil)

type salidaLLMClave struct {
	err            error
	stdout, stderr *bufferSeguro
}

func (s salidaLLMClave) todo() string { return s.stdout.String() + s.stderr.String() }

func correrLLMClave(t *testing.T, env map[string]string, l LectorPIN, args ...string) salidaLLMClave {
	t.Helper()
	s := salidaLLMClave{stdout: &bufferSeguro{}, stderr: &bufferSeguro{}}
	fin := make(chan error, 1)
	go func() { fin <- runLLMClave(t.Context(), entorno(env), l, args, s.stdout, s.stderr) }()
	select {
	case s.err = <-fin:
	case <-time.After(30 * time.Second):
		t.Fatalf("runLLMClave no terminó en 30 s\nstdout:\n%s\nstderr:\n%s", s.stdout, s.stderr)
	}
	return s
}

// claveIA descifra la clave de la IA guardada en <dir> (ok = false si no hay).
func claveIA(t *testing.T, dir string) (string, bool) {
	t.Helper()
	b := abrirBase(t, dir)
	defer b.Cerrar()
	var v string
	err := b.Lector().QueryRowContext(t.Context(), "SELECT valor_cifrado FROM secreto WHERE proposito = ?", propositoLLM).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false
	}
	if err != nil {
		t.Fatal(err)
	}
	clave, err := cifrado.CargarClave(filepath.Join(dir, "secretos"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := cifrado.NuevoCifrador(clave)
	if err != nil {
		t.Fatal(err)
	}
	plano, err := c.Descifrar(v, propositoLLM)
	if err != nil {
		t.Fatalf("Descifrar: %v", err)
	}
	return string(plano), true
}

type auditConfig struct {
	usuario, autorizado int64
	dispositivo         string
	detalle             map[string]any
	crudo               string
}

// auditoriasConfig devuelve las filas CONFIGURACION_CAMBIADA en orden.
func auditoriasConfig(t *testing.T, b *db.Base) []auditConfig {
	t.Helper()
	rows, err := b.Lector().QueryContext(t.Context(), `SELECT a.usuario_id, coalesce(a.autorizado_por, 0), d.nombre, a.detalle_json
		FROM log_auditoria a JOIN dispositivo d ON d.id = a.dispositivo_id
		WHERE a.accion = 'CONFIGURACION_CAMBIADA' ORDER BY a.id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var fs []auditConfig
	for rows.Next() {
		var f auditConfig
		if err := rows.Scan(&f.usuario, &f.autorizado, &f.dispositivo, &f.crudo); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(f.crudo), &f.detalle); err != nil {
			t.Fatalf("detalle_json %q: %v", f.crudo, err)
		}
		fs = append(fs, f)
	}
	return fs
}

// revisarAuditTerminal exige la fila del Dueño en «Caja PC», autorizada por
// él, con el detalle del plan y origen terminal.
func revisarAuditTerminal(t *testing.T, b *db.Base, f auditConfig, operacion string) {
	t.Helper()
	id, _ := unDueno(t, b)
	if f.usuario != id || f.autorizado != id || f.dispositivo != "Caja PC" {
		t.Errorf("auditoría usuario=%d autorizado_por=%d en %q; quiero el Dueño %d en «Caja PC»", f.usuario, f.autorizado, f.dispositivo, id)
	}
	quiero := map[string]any{"ajuste": "ia_clave", "operacion": operacion, "origen": "terminal"}
	if !reflect.DeepEqual(f.detalle, quiero) {
		t.Errorf("detalle_json = %s; quiero %v", f.crudo, quiero)
	}
}

// RN-21 RNF-04: carga la clave con el PIN correcto, avisa y audita.
func TestLLMClave_Carga(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	l := &lectorPorMensaje{pin: pinBueno, clave: claveCentinela}
	s := correrLLMClave(t, env, l)
	if s.err != nil {
		t.Fatalf("runLLMClave = %v\n%s", s.err, s.todo())
	}
	if !strings.Contains(s.stdout.String(), msjClaveGuardad) {
		t.Errorf("stdout no dice %q:\n%s", msjClaveGuardad, s.stdout)
	}
	if p, o := l.lecturas(); p == 0 || o == 0 {
		t.Errorf("lecturas: %d de PIN y %d de clave; quiero las dos sin eco (por el lector)", p, o)
	}
	if got, ok := claveIA(t, dir); !ok || got != claveCentinela {
		t.Fatal("no quedó guardada la clave ingresada")
	}
	b := abrirBase(t, dir)
	fs := auditoriasConfig(t, b)
	if len(fs) != 1 {
		t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 1", len(fs))
	}
	revisarAuditTerminal(t, b, fs[0], "cargada")
}

// Decisión 15: volver a cargar reemplaza (auditado como "reemplazada").
func TestLLMClave_Reemplaza(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	if s := correrLLMClave(t, env, &lectorPorMensaje{pin: pinBueno, clave: claveCentinela}); s.err != nil {
		t.Fatalf("primera carga: %v\n%s", s.err, s.todo())
	}
	s := correrLLMClave(t, env, &lectorPorMensaje{pin: pinBueno, clave: otraCentinela})
	if s.err != nil {
		t.Fatalf("reemplazo: %v\n%s", s.err, s.todo())
	}
	if !strings.Contains(s.stdout.String(), msjClaveGuardad) {
		t.Errorf("stdout no dice %q:\n%s", msjClaveGuardad, s.stdout)
	}
	if got, _ := claveIA(t, dir); got != otraCentinela {
		t.Error("no quedó la clave nueva")
	}
	b := abrirBase(t, dir)
	fs := auditoriasConfig(t, b)
	if len(fs) != 2 {
		t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 2", len(fs))
	}
	revisarAuditTerminal(t, b, fs[1], "reemplazada")
}

// Decisión 15: `llm-clave borrar` pide solo el PIN, borra y audita.
func TestLLMClave_Borra(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	if s := correrLLMClave(t, env, &lectorPorMensaje{pin: pinBueno, clave: claveCentinela}); s.err != nil {
		t.Fatalf("carga: %v\n%s", s.err, s.todo())
	}
	l := &lectorPorMensaje{pin: pinBueno, clave: claveCentinela}
	s := correrLLMClave(t, env, l, "borrar")
	if s.err != nil {
		t.Fatalf("borrar: %v\n%s", s.err, s.todo())
	}
	if !strings.Contains(s.stdout.String(), msjClaveBorrada) {
		t.Errorf("stdout no dice %q:\n%s", msjClaveBorrada, s.stdout)
	}
	if p, o := l.lecturas(); p == 0 || o != 0 {
		t.Errorf("lecturas: %d de PIN y %d de otra cosa; borrar pide solo el PIN", p, o)
	}
	if _, ok := claveIA(t, dir); ok {
		t.Error("la clave sigue guardada")
	}
	b := abrirBase(t, dir)
	fs := auditoriasConfig(t, b)
	if len(fs) != 2 {
		t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 2", len(fs))
	}
	revisarAuditTerminal(t, b, fs[1], "borrada")
}

// RN-21: sin PIN del Dueño configurado no pide nada ni guarda.
func TestLLMClave_SinPIN(t *testing.T) {
	for _, args := range [][]string{nil, {"borrar"}} {
		t.Run(strings.Join(append([]string{"llm-clave"}, args...), " "), func(t *testing.T) {
			env, dir := envBase(t)
			l := &lectorPorMensaje{pin: pinBueno, clave: claveCentinela}
			s := correrLLMClave(t, env, l, args...)
			if s.err == nil {
				t.Fatalf("runLLMClave sin PIN del Dueño = nil; quiero error\n%s", s.todo())
			}
			if p, o := l.lecturas(); p+o != 0 {
				t.Errorf("leyó %d veces; quiero 0 (falta el PIN del Dueño)", p+o)
			}
			if !strings.Contains(s.stderr.String(), "PIN") {
				t.Errorf("stderr no explica que falta el PIN del Dueño:\n%s", s.stderr)
			}
			if _, ok := claveIA(t, dir); ok {
				t.Error("guardó una clave")
			}
		})
	}
}

// RN-21: PIN incorrecto → no guarda, no audita la configuración y queda el
// rechazo del PIN (PIN_RECHAZADO de T-PC1-04).
func TestLLMClave_PINIncorrecto(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	s := correrLLMClave(t, env, &lectorPorMensaje{pin: pinMalo, clave: claveCentinela})
	if s.err == nil {
		t.Fatalf("runLLMClave con PIN incorrecto = nil; quiero error\n%s", s.todo())
	}
	if _, ok := claveIA(t, dir); ok {
		t.Error("guardó la clave con un PIN incorrecto")
	}
	b := abrirBase(t, dir)
	if n := len(auditoriasConfig(t, b)); n != 0 {
		t.Errorf("filas CONFIGURACION_CAMBIADA = %d; quiero 0", n)
	}
	var n int
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM log_auditoria
		WHERE accion = 'PIN_RECHAZADO' AND json_extract(detalle_json, '$.accion_solicitada') = 'CONFIGURACION_CAMBIADA'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		t.Error("no quedó PIN_RECHAZADO para CONFIGURACION_CAMBIADA")
	}
	if strings.Contains(s.todo(), claveCentinela) {
		t.Error("la salida tiene la clave")
	}
}

// RNF-04: una clave inválida no se guarda.
func TestLLMClave_ClaveInvalida(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	s := correrLLMClave(t, env, &lectorPorMensaje{pin: pinBueno, clave: "CLAVE CON ESPACIO"})
	if s.err == nil {
		t.Fatalf("runLLMClave con clave inválida = nil; quiero error\n%s", s.todo())
	}
	if _, ok := claveIA(t, dir); ok {
		t.Error("guardó una clave inválida")
	}
	if strings.Contains(s.todo(), "CLAVE CON ESPACIO") {
		t.Error("la salida repite la clave")
	}
}

// Hueco 1 de T-PC1-04 aplicado a la clave: el lector real se niega si la
// entrada no es una terminal (ni la clave ni el PIN llegan por un pipe).
func TestLLMClave_Pipe(t *testing.T) {
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := w.WriteString(pinBueno + "\n" + claveCentinela + "\n" + claveCentinela + "\n"); err != nil {
		t.Fatal(err)
	}
	w.Close()
	s := salidaLLMClave{stdout: &bufferSeguro{}, stderr: &bufferSeguro{}}
	s.err = runLLMClave(t.Context(), entorno(env), nuevoLectorTerminal(r, s.stderr), nil, s.stdout, s.stderr)
	if !errors.Is(s.err, errSinTerminal) {
		t.Errorf("runLLMClave desde un pipe = %v; quiero errSinTerminal", s.err)
	}
	if !strings.Contains(strings.ToLower(s.todo()), "terminal") {
		t.Errorf("la salida no explica que hace falta una terminal:\n%s", s.todo())
	}
	if _, ok := claveIA(t, dir); ok {
		t.Error("guardó una clave leída de un pipe")
	}
}

// Uso: un argumento desconocido falla sin leer nada.
func TestLLMClave_ArgumentoDesconocido(t *testing.T) {
	env, _ := envBase(t)
	fijarPINPrevio(t, env)
	for _, args := range [][]string{{"mostrar"}, {"borrar", "ya"}} {
		l := &lectorPorMensaje{pin: pinBueno, clave: claveCentinela}
		if s := correrLLMClave(t, env, l, args...); s.err == nil {
			t.Errorf("llm-clave %v = nil; quiero error", args)
		}
		if p, o := l.lecturas(); p+o != 0 {
			t.Errorf("llm-clave %v leyó %d veces; quiero 0", args, p+o)
		}
	}
}

// RNF-04: con log en debug, ninguna corrida (carga, reemplazo, PIN
// incorrecto, borrado) escribe la clave en stdout, stderr ni el log.
func TestLLMClave_SinFuga(t *testing.T) {
	for _, formato := range []string{"json", "texto"} {
		t.Run(formato, func(t *testing.T) {
			env, _ := envBase(t)
			env["POS_LOG_NIVEL"] = "debug"
			env["POS_LOG_FORMATO"] = formato
			fijarPINPrevio(t, env)
			corridas := []struct {
				l    *lectorPorMensaje
				args []string
			}{
				{&lectorPorMensaje{pin: pinBueno, clave: claveCentinela}, nil},
				{&lectorPorMensaje{pin: pinBueno, clave: otraCentinela}, nil},
				{&lectorPorMensaje{pin: pinMalo, clave: claveCentinela}, nil},
				{&lectorPorMensaje{pin: pinBueno, clave: claveCentinela + " "}, nil},
				{&lectorPorMensaje{pin: pinBueno}, []string{"borrar"}},
			}
			for i, c := range corridas {
				s := correrLLMClave(t, env, c.l, c.args...)
				for _, clave := range []string{claveCentinela, otraCentinela} {
					if strings.Contains(s.todo(), clave) {
						t.Errorf("corrida %d: la salida tiene la clave", i)
					}
				}
			}
		})
	}
}
