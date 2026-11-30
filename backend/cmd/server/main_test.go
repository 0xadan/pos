// Pruebas de proceso de run: criterio Acepta de T-PC1-01 (GET /salud 200),
// RNF-04 (solo 127.0.0.1), 10.1 (rutas configurables, no se crean carpetas),
// RNF-10 (sin features.json no arranca) y, desde T-PC1-03, RNF-14 (crea y
// migra pos.db; no arranca con una migración alterada o permisos abiertos) y
// RNF-08 (recupera huérfanos del outbox, apagado servidor → worker → base).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// bufferSeguro es un io.Writer concurrente para capturar stderr.
type bufferSeguro struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *bufferSeguro) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *bufferSeguro) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func entorno(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// copiarFeatures copia config/features.json del repositorio a dir.
func copiarFeatures(t *testing.T, dir string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "config", "features.json"))
	if err != nil {
		t.Fatalf("falta config/features.json del repositorio (10.5): %v", err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "features.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

type ejecucion struct {
	addr   string
	cancel context.CancelFunc
	fin    <-chan error
	stderr *bufferSeguro
}

// arrancar corre run en una goroutine y espera a que llame a listo.
func arrancar(t *testing.T, env map[string]string) ejecucion {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	stderr := &bufferSeguro{}
	listo := make(chan string, 1)
	fin := make(chan error, 1)
	go func() { fin <- run(ctx, entorno(env), stderr, func(a string) { listo <- a }) }()

	select {
	case addr := <-listo:
		return ejecucion{addr: addr, cancel: cancel, fin: fin, stderr: stderr}
	case err := <-fin:
		t.Fatalf("run terminó sin llamar a listo: err=%v\nstderr:\n%s", err, stderr.String())
	case <-time.After(10 * time.Second):
		t.Fatalf("run no arrancó en 10 s\nstderr:\n%s", stderr.String())
	}
	return ejecucion{}
}

// apagar cancela el contexto y espera el apagado ordenado.
func apagar(t *testing.T, e ejecucion) {
	t.Helper()
	e.cancel()
	select {
	case err := <-e.fin:
		if err != nil {
			t.Errorf("run al apagar devolvió %v; quiero nil\nstderr:\n%s", err, e.stderr.String())
		}
	case <-time.After(15 * time.Second):
		t.Fatal("run no terminó 15 s después de cancelar el contexto")
	}
}

// esperarError corre run y exige que falle sin llamar a listo. Devuelve stderr.
func esperarError(t *testing.T, env map[string]string) string {
	t.Helper()
	stderr := &bufferSeguro{}
	llamado := make(chan string, 1)
	fin := make(chan error, 1)
	go func() { fin <- run(t.Context(), entorno(env), stderr, func(a string) { llamado <- a }) }()
	select {
	case err := <-fin:
		if err == nil {
			t.Errorf("run devolvió nil; quiero error\nstderr:\n%s", stderr.String())
		}
		select {
		case a := <-llamado:
			t.Errorf("run llamó a listo(%q) con configuración inválida", a)
		default:
		}
	case a := <-llamado:
		t.Fatalf("run arrancó en %q con configuración inválida", a)
	case <-time.After(10 * time.Second):
		t.Fatal("run no terminó en 10 s con configuración inválida")
	}
	return stderr.String()
}

// listar devuelve las rutas relativas de todo lo que hay bajo dir.
func listar(t *testing.T, dir string) []string {
	t.Helper()
	var rutas []string
	err := filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		rutas = append(rutas, rel)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(rutas)
	return rutas
}

// T-PC1-01 Acepta + RNF-04: arranca en 127.0.0.1, responde /salud y apaga ordenado.
func TestRunArrancaYApaga(t *testing.T) {
	dir := t.TempDir()
	dirConfig := filepath.Join(dir, "config")
	copiarFeatures(t, dirConfig)

	e := arrancar(t, map[string]string{
		"POS_DIR_DATOS":   dir,
		"POS_DIR_CONFIG":  dirConfig,
		"POS_DIRECCION":   "127.0.0.1:0",
		"POS_LOG_FORMATO": "json",
		"POS_LOG_NIVEL":   "info",
	})

	host, puerto, err := net.SplitHostPort(e.addr)
	if err != nil || host != "127.0.0.1" || puerto == "0" {
		t.Fatalf("listo(%q); quiero 127.0.0.1 con puerto asignado", e.addr)
	}

	cliente := &http.Client{Timeout: 5 * time.Second}
	resp, err := cliente.Get("http://" + e.addr + "/salud")
	if err != nil {
		t.Fatalf("GET /salud: %v", err)
	}
	var cuerpo struct {
		Estado  string `json:"estado"`
		Version string `json:"version"`
	}
	errJSON := json.NewDecoder(resp.Body).Decode(&cuerpo)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /salud = %d; quiero 200", resp.StatusCode)
	}
	if errJSON != nil || cuerpo.Estado != "ok" || cuerpo.Version == "" {
		t.Errorf("cuerpo = %+v (err %v); quiero estado ok y versión no vacía", cuerpo, errJSON)
	}

	apagar(t, e)

	if c, err := net.DialTimeout("tcp", e.addr, time.Second); err == nil {
		c.Close()
		t.Error("después de apagar el puerto sigue aceptando conexiones")
	}
}

// RNF-04 / 10.1: configuración inválida → run devuelve error y no escucha.
func TestRunConfigInvalida(t *testing.T) {
	dir := t.TempDir()
	dirConfig := filepath.Join(dir, "config")
	copiarFeatures(t, dirConfig)

	casos := []struct {
		nombre string
		env    map[string]string
	}{
		{"todas las interfaces", map[string]string{"POS_DIR_DATOS": dir, "POS_DIR_CONFIG": dirConfig, "POS_DIRECCION": "0.0.0.0:0"}}, // guardarrailes:permitir caso rechazado a propósito (RNF-04)
		{"solo puerto", map[string]string{"POS_DIR_DATOS": dir, "POS_DIR_CONFIG": dirConfig, "POS_DIRECCION": ":0"}},                 // guardarrailes:permitir caso rechazado a propósito (RNF-04)
		{"localhost", map[string]string{"POS_DIR_DATOS": dir, "POS_DIR_CONFIG": dirConfig, "POS_DIRECCION": "localhost:0"}},
		{"datos relativa", map[string]string{"POS_DIR_DATOS": "datos", "POS_DIR_CONFIG": dirConfig, "POS_DIRECCION": "127.0.0.1:0"}},
		{"formato desconocido", map[string]string{"POS_DIR_DATOS": dir, "POS_DIR_CONFIG": dirConfig, "POS_DIRECCION": "127.0.0.1:0", "POS_LOG_FORMATO": "xml"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) { esperarError(t, c.env) })
	}
}

// RNF-10 10.5: sin features.json válido el servicio no arranca.
func TestRunSinFeatures(t *testing.T) {
	t.Run("carpeta de config vacía", func(t *testing.T) {
		dir := t.TempDir()
		dirConfig := filepath.Join(dir, "config")
		if err := os.Mkdir(dirConfig, 0o700); err != nil {
			t.Fatal(err)
		}
		esperarError(t, map[string]string{"POS_DIR_DATOS": dir, "POS_DIR_CONFIG": dirConfig, "POS_DIRECCION": "127.0.0.1:0"})
	})

	t.Run("features.json truncado", func(t *testing.T) {
		dir := t.TempDir()
		dirConfig := filepath.Join(dir, "config")
		if err := os.Mkdir(dirConfig, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dirConfig, "features.json"), []byte(`{"fiado_enabled": tr`), 0o600); err != nil {
			t.Fatal(err)
		}
		esperarError(t, map[string]string{"POS_DIR_DATOS": dir, "POS_DIR_CONFIG": dirConfig, "POS_DIRECCION": "127.0.0.1:0"})
	})
}

// 10.1: run no crea carpetas (ni datos ni secretos); eso es de la instalación.
func TestRunNoCreaCarpetas(t *testing.T) {
	t.Run("arranque y apagado completos", func(t *testing.T) {
		dir := t.TempDir()
		copiarFeatures(t, filepath.Join(dir, "config")) // config derivada de POS_DIR_DATOS
		antes := listar(t, dir)

		e := arrancar(t, map[string]string{"POS_DIR_DATOS": dir, "POS_DIRECCION": "127.0.0.1:0", "POS_LOG_FORMATO": "texto"})
		apagar(t, e)

		// T-PC1-03: lo único nuevo puede ser la base (pos.db y sus -wal/-shm), como archivos.
		despues := listar(t, dir)
		habia := map[string]bool{}
		for _, r := range antes {
			habia[r] = true
		}
		quedan := map[string]bool{}
		for _, r := range despues {
			quedan[r] = true
			if habia[r] {
				continue
			}
			switch r {
			case "pos.db", "pos.db-wal", "pos.db-shm":
				if info, err := os.Stat(filepath.Join(dir, r)); err != nil || info.IsDir() {
					t.Errorf("%s no es un archivo (err=%v)", r, err)
				}
			default:
				t.Errorf("run creó %q en POS_DIR_DATOS:\nantes   %v\ndespués %v", r, antes, despues)
			}
		}
		for _, r := range antes {
			if !quedan[r] {
				t.Errorf("run borró %q de POS_DIR_DATOS", r)
			}
		}
	})

	t.Run("datos inexistente", func(t *testing.T) {
		base := t.TempDir()
		datos := filepath.Join(base, "no-existe")
		esperarError(t, map[string]string{"POS_DIR_DATOS": datos, "POS_DIRECCION": "127.0.0.1:0"})
		if _, err := os.Stat(datos); !os.IsNotExist(err) {
			t.Errorf("run creó %s (err=%v)", datos, err)
		}
	})
}

// envBase arma un entorno válido con la config copiada en dir/config.
func envBase(t *testing.T) (map[string]string, string) {
	t.Helper()
	dir := t.TempDir()
	dirConfig := filepath.Join(dir, "config")
	copiarFeatures(t, dirConfig)
	return map[string]string{
		"POS_DIR_DATOS":   dir,
		"POS_DIR_CONFIG":  dirConfig,
		"POS_DIRECCION":   "127.0.0.1:0",
		"POS_LOG_FORMATO": "json",
	}, dir
}

// RNF-14 10.1 y plan T-PC1-03 "Arranque": al arrancar crea <POS_DIR_DATOS>/pos.db
// en 0600 y la migra; al apagar la cierra limpia; un segundo arranque no
// vuelve a migrar.
func TestRunCreaYMigraLaBase(t *testing.T) {
	anterior := syscall.Umask(0o022)
	t.Cleanup(func() { syscall.Umask(anterior) })

	env, dir := envBase(t)
	ruta := filepath.Join(dir, "pos.db")

	e := arrancar(t, env)
	info, err := os.Stat(ruta)
	if err != nil {
		t.Fatalf("con el servidor escuchando no está pos.db: %v", err)
	}
	if p := info.Mode().Perm(); p != 0o600 {
		t.Errorf("pos.db con permisos %04o; quiero 0600", p)
	}
	apagar(t, e)

	if _, err := os.Stat(ruta + "-wal"); !os.IsNotExist(err) {
		t.Errorf("después de apagar quedó pos.db-wal (err=%v); quiero la base cerrada limpia", err)
	}

	// Segundo arranque sobre la misma base.
	apagar(t, arrancar(t, env))

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("abrir la base que dejó run: %v", err)
	}
	defer b.Cerrar()
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	var n int
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM schema_migraciones").Scan(&n); err != nil {
		t.Fatalf("leer schema_migraciones: %v", err)
	}
	if n != len(entradas) {
		t.Errorf("schema_migraciones tiene %d filas; quiero %d", n, len(entradas))
	}
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("hay %d dispositivos Caja PC después de dos arranques; quiero 1", n)
	}
}

// RNF-14 10.1 y hueco 12: si una migración aplicada cambió, el servicio no arranca.
func TestRunNoArrancaConMigracionAlterada(t *testing.T) {
	env, dir := envBase(t)
	ruta := filepath.Join(dir, "pos.db")
	apagar(t, arrancar(t, env))

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(),
		"UPDATE schema_migraciones SET checksum = 'alterado' WHERE version = 1"); err != nil {
		t.Fatalf("alterar el checksum: %v", err)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	salida := esperarError(t, env)
	if !strings.Contains(salida, "0001_inicial.sql") {
		t.Errorf("el registro no dice qué migración cambió:\n%s", salida)
	}
}

// RNF-14 y plan "Conexiones": si pos.db existe con permisos más abiertos que
// 0600, el servicio no arranca.
func TestRunNoArrancaConPermisosAbiertos(t *testing.T) {
	env, dir := envBase(t)
	ruta := filepath.Join(dir, "pos.db")
	if err := os.WriteFile(ruta, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, 0o644); err != nil {
		t.Fatal(err)
	}

	salida := esperarError(t, env)
	if !strings.Contains(salida, ruta) {
		t.Errorf("el registro no dice qué archivo tiene los permisos abiertos:\n%s", salida)
	}
}

// RNF-08 y plan T-PC1-03 "Arranque": antes de escuchar, lo que quedó EN_PROCESO
// vuelve a PENDIENTE y se avisa (Warn) de los pendientes sin manejador.
func TestRunRecuperaHuerfanos(t *testing.T) {
	env, dir := envBase(t)
	ruta := filepath.Join(dir, "pos.db")
	apagar(t, arrancar(t, env)) // crea y migra la base

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	ahora := db.Fecha(time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)) // fecha fija, no la hora real
	r, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO outbox
		(evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES ('PruebaHuerfano', '{}', 'EN_PROCESO', 1, ?, ?)`, ahora, ahora)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	e := arrancar(t, env) // listo llega después de recuperar
	apagar(t, e)

	b, err = db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	var estado string
	var intentos int
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT estado, intentos FROM outbox WHERE id = ?", id).
		Scan(&estado, &intentos); err != nil {
		t.Fatal(err)
	}
	if estado != "PENDIENTE" {
		t.Errorf("el evento huérfano quedó %s; quiero PENDIENTE", estado)
	}

	aviso := false
	for _, l := range strings.Split(strings.TrimSpace(e.stderr.String()), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) == nil && m["level"] == "WARN" && strings.Contains(l, "PruebaHuerfano") {
			aviso = true
		}
	}
	if !aviso {
		t.Errorf("no hay aviso Warn del pendiente sin manejador PruebaHuerfano:\n%s", e.stderr.String())
	}
}

// Plan T-PC1-03 "Arranque": apagado ordenado servidor → worker → base. El
// worker avisa al detenerse (mensaje con "outbox") entre "apagando" y
// "apagado", y la base queda cerrada limpia.
func TestRunApagadoOrdenado(t *testing.T) {
	env, dir := envBase(t)
	e := arrancar(t, env)
	apagar(t, e)

	var mensajes []string
	for _, l := range strings.Split(strings.TrimSpace(e.stderr.String()), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("línea de registro no es JSON: %q", l)
		}
		if m["level"] == "ERROR" {
			t.Errorf("error en el apagado: %s", l)
		}
		msg, _ := m["msg"].(string)
		mensajes = append(mensajes, msg)
	}
	pos := func(pred func(string) bool, desde int) int {
		for i := desde; i < len(mensajes); i++ {
			if pred(mensajes[i]) {
				return i
			}
		}
		return -1
	}
	apagando := pos(func(s string) bool { return s == "apagando" }, 0)
	worker := pos(func(s string) bool { return strings.Contains(strings.ToLower(s), "outbox") }, apagando+1)
	apagado := pos(func(s string) bool { return s == "apagado" }, 0)
	if apagando < 0 || worker < 0 || apagado < 0 || !(apagando < worker && worker < apagado) {
		t.Errorf("orden de apagado: apagando=%d, worker del outbox=%d, apagado=%d; quiero apagando < outbox < apagado\n%v",
			apagando, worker, apagado, mensajes)
	}
	if apagado != len(mensajes)-1 {
		t.Errorf("\"apagado\" no es el último mensaje: %v", mensajes)
	}
	if _, err := os.Stat(filepath.Join(dir, "pos.db-wal")); !os.IsNotExist(err) {
		t.Errorf("después de apagar quedó pos.db-wal (err=%v); quiero la base cerrada", err)
	}
}
