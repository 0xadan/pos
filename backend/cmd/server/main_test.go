// Pruebas de proceso de run: criterio Acepta de T-PC1-01 (GET /salud 200),
// RNF-04 (solo 127.0.0.1), 10.1 (rutas configurables, no se crean carpetas),
// RNF-10 (sin features.json no arranca) y, desde T-PC1-03, RNF-14 (crea y
// migra pos.db; no arranca con una migración alterada o permisos abiertos) y
// RNF-08 (recupera huérfanos del outbox, apagado servidor → worker → base).
// Desde T-PC1-04 (a): las pruebas preparan secretos/ en 0700 (el programa no
// crea carpetas) y se suman las del primer arranque y la clave de datos
// (RNF-04, 13 paso 4, Acepta 1, huecos 5, 10 y 11) y Host/Origin (ADR 0003).
// Desde T-PC1-04 (b): aviso de "falta PIN" al arrancar (decisión del Dueño).
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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

// entorno arma getenv desde m. POS_IMPRESORA sin definir vale "falso": ninguna
// prueba de cmd/server puede abrir la impresora real (T-PC1-17, CLAUDE.md).
func entorno(m map[string]string) func(string) string {
	return func(k string) string {
		if k == "POS_IMPRESORA" && m[k] == "" {
			return "falso"
		}
		// T-PC1-20 (RF-12): las pruebas nunca consultan Open Food Facts real.
		if k == "POS_EAN" && m[k] == "" {
			return "falso"
		}
		// T-PC2-02 (RF-07): las pruebas nunca consultan Mercado Pago real.
		if k == "POS_MP" && m[k] == "" {
			return "falso"
		}
		// T-PC3-01 (RF-09): las pruebas nunca hablan con WSAA de ARCA real.
		if k == "POS_ARCA" && m[k] == "" {
			return "falso"
		}
		// T-PC4-03 (RF-25): las pruebas nunca hablan con Google Drive real.
		if k == "POS_DRIVE" && m[k] == "" {
			return "falso"
		}
		return m[k]
	}
}

// prepararSecretos crea <dir>/secretos con 0700 (T-PC1-04: el programa no
// crea carpetas; la instalación la deja así).
func prepararSecretos(t *testing.T, dir string) string {
	t.Helper()
	sec := filepath.Join(dir, "secretos")
	if err := os.Mkdir(sec, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(sec, 0o700); err != nil {
		t.Fatal(err)
	}
	return sec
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

// plazoArranque alcanza para crear la base desde cero con -race y la PC cargada.
const plazoArranque = 2 * time.Minute

// arrancar corre run en una goroutine y espera a que llame a listo.
func arrancar(t *testing.T, env map[string]string) ejecucion {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	stderr := &bufferSeguro{}
	listo := make(chan string, 1)
	fin := make(chan error, 1)
	terminado := make(chan struct{})
	go func() {
		defer close(terminado)
		fin <- run(ctx, entorno(env), stderr, func(a string) { listo <- a })
	}()
	// Al terminar la prueba, apagar y esperar a run antes de que TempDir borre la
	// carpeta: si no, el servidor sigue escribiendo (pos.db-wal) y RemoveAll falla.
	t.Cleanup(func() {
		cancel()
		select {
		case <-terminado:
		case <-time.After(15 * time.Second):
			t.Error("run no terminó 15 s después de cancelar el contexto (limpieza)")
		}
	})

	select {
	case addr := <-listo:
		return ejecucion{addr: addr, cancel: cancel, fin: fin, stderr: stderr}
	case err := <-fin:
		t.Fatalf("run terminó sin llamar a listo: err=%v\nstderr:\n%s", err, stderr.String())
	case <-time.After(plazoArranque):
		t.Fatalf("run no arrancó en %v\nstderr:\n%s", plazoArranque, stderr.String())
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
	prepararSecretos(t, dir)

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
		prepararSecretos(t, dir)                        // secretos derivada de POS_DIR_DATOS
		antes := listar(t, dir)

		e := arrancar(t, map[string]string{"POS_DIR_DATOS": dir, "POS_DIRECCION": "127.0.0.1:0", "POS_LOG_FORMATO": "texto"})
		apagar(t, e)

		// T-PC1-03: lo único nuevo puede ser la base (pos.db y sus -wal/-shm), como archivos.
		// T-PC1-04: y la clave de datos del primer arranque, dentro de secretos/.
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
			case "pos.db", "pos.db-wal", "pos.db-shm", filepath.Join("secretos", "clave-datos"):
				if info, err := os.Stat(filepath.Join(dir, r)); err != nil || info.IsDir() {
					t.Errorf("%s no es un archivo (err=%v)", r, err)
				}
			case "balanza", filepath.Join("balanza", "plu.csv"):
				// T-PC4-01: el arranque pide la exportación de PLU a la balanza (I2).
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
	prepararSecretos(t, dir)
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

// --- T-PC1-04 (a): primer arranque, clave de datos y Host/Origin ---

// mensajeSinClave es el texto acordado con el Dueño (hueco 5).
const mensajeSinClave = "Falta la clave de datos. Restaurá un backup con tu frase."

// rutaClave es <POS_DIR_DATOS>/secretos/clave-datos (POS_DIR_SECRETOS por defecto).
func rutaClave(dir string) string { return filepath.Join(dir, "secretos", "clave-datos") }

// revisarClave exige secretos/clave-datos como archivo común 0600 de 32 bytes
// y devuelve sus bytes.
func revisarClave(t *testing.T, dir string) []byte {
	t.Helper()
	info, err := os.Lstat(rutaClave(dir))
	if err != nil {
		t.Fatalf("no está la clave de datos: %v", err)
	}
	if !info.Mode().IsRegular() {
		t.Errorf("la clave no es un archivo común: %v", info.Mode())
	}
	if p := info.Mode().Perm(); p != 0o600 {
		t.Errorf("la clave tiene %04o; quiero 0600", p)
	}
	b, err := os.ReadFile(rutaClave(dir))
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 32 {
		t.Errorf("la clave tiene %d bytes; quiero 32", len(b))
	}
	return b
}

// insertarDueno deja en la base un usuario DUENO activo o, con deBaja, solo
// Dueños dados de baja. En la parte (a) lo insertaba por SQL; desde la parte
// (b) run ya crea el Dueño (AsegurarDueno), así que si hay uno se reutiliza y,
// con deBaja, se le pone deleted_at.
func insertarDueno(t *testing.T, dir string, deBaja bool) {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(dir, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	ahora := db.Fecha(time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	if _, err := b.Escritor().ExecContext(t.Context(),
		`INSERT INTO usuario (nombre, rol, created_at, updated_at)
		 SELECT 'Dueño', 'DUENO', ?, ? WHERE NOT EXISTS (SELECT 1 FROM usuario WHERE rol = 'DUENO')`,
		ahora, ahora); err != nil {
		t.Fatalf("insertar el Dueño: %v", err)
	}
	if deBaja {
		if _, err := b.Escritor().ExecContext(t.Context(),
			`UPDATE usuario SET deleted_at = ?, updated_at = ? WHERE rol = 'DUENO'`, ahora, ahora); err != nil {
			t.Fatalf("dar de baja al Dueño: %v", err)
		}
	}
	// Cada subcaso tiene que probar lo que dice: todos los Dueños quedaron
	// de baja, o hay uno activo.
	var activos, total int
	if err := b.Escritor().QueryRowContext(t.Context(),
		`SELECT count(*) FILTER (WHERE deleted_at IS NULL), count(*) FROM usuario WHERE rol = 'DUENO'`).
		Scan(&activos, &total); err != nil {
		t.Fatalf("leer el Dueño: %v", err)
	}
	if total == 0 || deBaja && activos != 0 || !deBaja && activos == 0 {
		t.Fatalf("Dueños: %d activos de %d; se esperaba deBaja = %v", activos, total, deBaja)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
}

// 13 paso 4, RNF-04 (a30): sin clave ni Dueño, el primer arranque genera
// secretos/clave-datos en 0600 con 32 bytes.
func TestRun_PrimerArranqueGeneraClave(t *testing.T) {
	anterior := syscall.Umask(0o022)
	t.Cleanup(func() { syscall.Umask(anterior) })

	env, dir := envBase(t)
	if _, err := os.Lstat(rutaClave(dir)); !os.IsNotExist(err) {
		t.Fatalf("la clave ya existía antes de arrancar (err=%v)", err)
	}
	e := arrancar(t, env)
	revisarClave(t, dir) // con el servidor escuchando
	apagar(t, e)
}

// Acepta 1 (a31): dos arranques seguidos usan la misma clave; no se regenera.
func TestRun_ReinicioUsaLaMismaClave(t *testing.T) {
	env, dir := envBase(t)
	apagar(t, arrancar(t, env))
	primera := revisarClave(t, dir)
	infoAntes, _ := os.Stat(rutaClave(dir))

	apagar(t, arrancar(t, env))
	segunda := revisarClave(t, dir)
	infoDespues, _ := os.Stat(rutaClave(dir))

	if !bytes.Equal(primera, segunda) {
		t.Error("el segundo arranque cambió la clave de datos")
	}
	if !os.SameFile(infoAntes, infoDespues) {
		t.Error("el segundo arranque reemplazó el archivo de la clave")
	}
}

// Hueco 5, decisión del Dueño (a32): con un Dueño en la base y sin clave, no
// arranca, lo dice con el mensaje acordado y no genera otra clave. Revisión
// (a), hallazgo 1: un Dueño dado de baja también cuenta (la base ya se
// inicializó y puede tener datos cifrados con la clave perdida).
func TestRun_SinClaveConDuenoNoArranca(t *testing.T) {
	for _, c := range []struct {
		nombre string
		deBaja bool
	}{{"Dueño activo", false}, {"Dueño dado de baja", true}} {
		t.Run(c.nombre, func(t *testing.T) {
			env, dir := envBase(t)
			apagar(t, arrancar(t, env)) // crea la base y la clave
			insertarDueno(t, dir, c.deBaja)
			if err := os.Remove(rutaClave(dir)); err != nil {
				t.Fatal(err)
			}

			salida := esperarError(t, env)
			if !strings.Contains(salida, mensajeSinClave) {
				t.Errorf("el registro no dice %q:\n%s", mensajeSinClave, salida)
			}
			if _, err := os.Lstat(rutaClave(dir)); !os.IsNotExist(err) {
				t.Errorf("run generó una clave nueva con un Dueño ya cargado (err=%v)", err)
			}
		})
	}
}

// Huecos 10 y 11 (a33): problemas con secretos/ o con la clave → no arranca y
// no toca la clave existente.
func TestRun_NoArrancaPorSecretos(t *testing.T) {
	clave32 := bytes.Repeat([]byte{0x5a}, 32)

	t.Run("sin carpeta de secretos", func(t *testing.T) {
		env, dir := envBase(t)
		if err := os.Remove(filepath.Join(dir, "secretos")); err != nil {
			t.Fatal(err)
		}
		salida := esperarError(t, env)
		if !strings.Contains(salida, "Falta la carpeta de secretos") {
			t.Errorf("el registro no dice \"Falta la carpeta de secretos\":\n%s", salida)
		}
		if _, err := os.Lstat(filepath.Join(dir, "secretos")); !os.IsNotExist(err) {
			t.Errorf("run creó la carpeta de secretos (err=%v)", err)
		}
		if _, err := os.Lstat(filepath.Join(dir, "pos.db")); !os.IsNotExist(err) {
			t.Errorf("run creó pos.db antes de verificar secretos/ (err=%v)", err)
		}
	})

	t.Run("secretos 0755", func(t *testing.T) {
		env, dir := envBase(t)
		if err := os.Chmod(filepath.Join(dir, "secretos"), 0o755); err != nil {
			t.Fatal(err)
		}
		esperarError(t, env)
		if _, err := os.Lstat(rutaClave(dir)); !os.IsNotExist(err) {
			t.Errorf("run generó la clave en una carpeta 0755 (err=%v)", err)
		}
	})

	casos := []struct {
		nombre string
		armar  func(t *testing.T, ruta string)
	}{
		{"clave 0644", func(t *testing.T, r string) {
			if err := os.WriteFile(r, clave32, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(r, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"clave de 31 bytes", func(t *testing.T, r string) {
			if err := os.WriteFile(r, clave32[:31], 0o600); err != nil {
				t.Fatal(err)
			}
		}},
		{"clave enlace", func(t *testing.T, r string) {
			otra := filepath.Join(t.TempDir(), "otra")
			if err := os.WriteFile(otra, clave32, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(otra, r); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			env, dir := envBase(t)
			c.armar(t, rutaClave(dir))
			infoAntes, _ := os.Lstat(rutaClave(dir))
			antes, _ := os.ReadFile(rutaClave(dir))

			esperarError(t, env)

			infoDespues, err := os.Lstat(rutaClave(dir))
			if err != nil || !os.SameFile(infoAntes, infoDespues) || infoAntes.Mode() != infoDespues.Mode() {
				t.Errorf("run reemplazó o cambió la clave existente (err=%v)", err)
			}
			if despues, _ := os.ReadFile(rutaClave(dir)); !bytes.Equal(antes, despues) {
				t.Error("run cambió los bytes de la clave existente")
			}
		})
	}
}

// Hueco 10, ADR 0005 (a34): carpeta de datos escribible por grupo u otros → no arranca.
func TestRun_NoArrancaConDatosEscribiblesPorOtros(t *testing.T) {
	for _, perm := range []os.FileMode{0o777, 0o775, 0o757} {
		t.Run(fmt.Sprintf("%04o", perm), func(t *testing.T) {
			env, dir := envBase(t)
			if err := os.Chmod(dir, perm); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
			esperarError(t, env)
			if _, err := os.Lstat(filepath.Join(dir, "pos.db")); !os.IsNotExist(err) {
				t.Errorf("run creó pos.db en una carpeta %04o (err=%v)", perm, err)
			}
			if _, err := os.Lstat(rutaClave(dir)); !os.IsNotExist(err) {
				t.Errorf("run generó la clave con la carpeta de datos %04o (err=%v)", perm, err)
			}
		})
	}
}

// ADR 0003 (a35): con el servidor real (puerto 0), /salud responde 200 con el
// Host correcto y 403 con un Host o un Origin ajenos.
func TestRun_SaludRechazaHostAjeno(t *testing.T) {
	env, _ := envBase(t)
	e := arrancar(t, env)
	defer apagar(t, e)
	_, puerto, err := net.SplitHostPort(e.addr)
	if err != nil {
		t.Fatal(err)
	}

	cliente := &http.Client{Timeout: 5 * time.Second}
	pedir := func(host, origin string) int {
		t.Helper()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+e.addr+"/salud", nil)
		if err != nil {
			t.Fatal(err)
		}
		if host != "" {
			req.Host = host
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := cliente.Do(req)
		if err != nil {
			t.Fatalf("GET /salud: %v", err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}

	if c := pedir("", ""); c != http.StatusOK {
		t.Errorf("GET /salud con Host %s = %d; quiero 200", e.addr, c)
	}
	if c := pedir("", "http://"+e.addr); c != http.StatusOK {
		t.Errorf("GET /salud con Origin propio = %d; quiero 200", c)
	}
	if c := pedir("localhost:"+puerto, ""); c != http.StatusForbidden {
		t.Errorf("GET /salud con Host localhost:%s = %d; quiero 403", puerto, c)
	}
	if c := pedir("", "http://evil.example"); c != http.StatusForbidden {
		t.Errorf("GET /salud con Origin ajeno = %d; quiero 403", c)
	}
}

// --- T-PC1-04 (b): aviso de PIN sin configurar ---

// avisoFaltaPIN es el texto del plan ("Primer arranque", paso 5).
const avisoFaltaPIN = "Falta configurar el PIN del Dueño: corré pos-server dueno-pin"

// lineasConAviso devuelve las líneas JSON del registro cuyo mensaje contiene
// el aviso de falta de PIN, con su nivel.
func lineasConAviso(t *testing.T, salida string) []string {
	t.Helper()
	var niveles []string
	for _, l := range strings.Split(strings.TrimSpace(salida), "\n") {
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("línea de registro no es JSON: %q", l)
		}
		if msg, _ := m["msg"].(string); strings.Contains(msg, "Falta configurar el PIN") {
			nivel, _ := m["level"].(string)
			niveles = append(niveles, nivel)
			if msg != avisoFaltaPIN {
				t.Errorf("aviso = %q; quiero %q", msg, avisoFaltaPIN)
			}
		}
	}
	return niveles
}

// Decisión del Dueño (b36): con el Dueño sin PIN, el servidor avisa en Warn
// cómo configurarlo y arranca igual.
func TestRun_AvisaFaltaPIN(t *testing.T) {
	env, _ := envBase(t)
	e := arrancar(t, env) // si no arrancara, arrancar corta la prueba
	apagar(t, e)
	niveles := lineasConAviso(t, e.stderr.String())
	if len(niveles) != 1 || niveles[0] != "WARN" {
		t.Errorf("avisos de falta de PIN con niveles %v; quiero uno en WARN\n%s", niveles, e.stderr.String())
	}
}

// Decisión del Dueño (b36): con el PIN configurado, no hay aviso.
func TestRun_SinAvisoConPIN(t *testing.T) {
	env, _ := envBase(t)
	fijarPINPrevio(t, env) // dueno-pin desde cero
	e := arrancar(t, env)
	apagar(t, e)
	if niveles := lineasConAviso(t, e.stderr.String()); len(niveles) != 0 {
		t.Errorf("con el PIN configurado hay %d avisos de falta de PIN; quiero 0\n%s", len(niveles), e.stderr.String())
	}
}
