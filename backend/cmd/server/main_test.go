// Pruebas de proceso de run: criterio Acepta de T-PC1-01 (GET /salud 200),
// RNF-04 (solo 127.0.0.1), 10.1 (rutas configurables, no se crean carpetas)
// y RNF-10 (sin features.json no arranca).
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
	"sync"
	"testing"
	"time"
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

// esperarError corre run y exige que falle sin llamar a listo.
func esperarError(t *testing.T, env map[string]string) {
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

		despues := listar(t, dir)
		if len(antes) != len(despues) {
			t.Fatalf("run cambió el contenido de POS_DIR_DATOS:\nantes   %v\ndespués %v", antes, despues)
		}
		for i := range antes {
			if antes[i] != despues[i] {
				t.Fatalf("run cambió el contenido de POS_DIR_DATOS:\nantes   %v\ndespués %v", antes, despues)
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
