// Cableado del mapa de atajos y del umbral del lector en el servidor (plan
// T-PC1-11, "Archivos" main.go y "Plan de pruebas" Go): RF-27 (mapa en
// config/atajos.json, leído de POS_DIR_CONFIG; sin archivo, el mapa por
// defecto y un registro; inválido, no arranca nombrando la acción), 10.5
// (lector_umbral_ms entre 1 y 500; fuera de rango, no arranca) y RNF-04 (GET
// /api/caja/teclado exige sesión). Pruebas de proceso con run real. Van en
// un archivo propio (el plan las ubicaba en main_test.go). T-PC1-11.
package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/config"
)

// cambiarFeature reescribe una clave de features.json en dirConfig.
func cambiarFeature(t *testing.T, dirConfig, clave, valorJSON string) {
	t.Helper()
	ruta := filepath.Join(dirConfig, "features.json")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m[clave]; !ok {
		t.Fatalf("config/features.json sin %s", clave)
	}
	m[clave] = json.RawMessage(valorJSON)
	if b, err = json.Marshal(m); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// atajosConCambio escribe <dirConfig>/atajos.json: el mapa por defecto del
// vector testdata/teclado/catalogo.json con una acción cambiada.
func atajosConCambio(t *testing.T, dirConfig, accion, tecla string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "teclado", "catalogo.json"))
	if err != nil {
		t.Fatalf("falta testdata/teclado/catalogo.json: %v", err)
	}
	var v struct {
		Acciones []struct {
			Accion string `json:"accion"`
			Tecla  string `json:"tecla"`
		} `json:"acciones"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	teclas := map[string]string{}
	for _, a := range v.Acciones {
		teclas[a.Accion] = a.Tecla
	}
	if _, ok := teclas[accion]; !ok {
		t.Fatalf("el vector no tiene la acción %q", accion)
	}
	teclas[accion] = tecla
	out, err := json.Marshal(map[string]any{"version": 1, "teclas": teclas})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dirConfig, "atajos.json"), out, 0o600); err != nil {
		t.Fatal(err)
	}
}

type tecladoProceso struct {
	LectorUmbralMs int `json:"lector_umbral_ms"`
	Atajos         []struct {
		Accion string `json:"accion"`
		Tecla  string `json:"tecla"`
	} `json:"atajos"`
}

func (r tecladoProceso) tecla(accion string) string {
	for _, a := range r.Atajos {
		if a.Accion == accion {
			return a.Tecla
		}
	}
	return ""
}

// leerTeclado arranca, siembra la sesión, pide GET /api/caja/teclado y apaga.
func leerTeclado(t *testing.T, env map[string]string, dir string) (tecladoProceso, string) {
	t.Helper()
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	if s, b := c.pedir("GET", "/api/caja/teclado", nil, nil); s != http.StatusUnauthorized || !mismoJSONProceso(b, cuerpoSinSesion) {
		t.Errorf("GET /api/caja/teclado sin cookie = %d %s; quiero 401 sin_sesion", s, b)
	}
	c.cookie = sembrarSesion(t, dir)
	s, b := c.pedir("GET", "/api/caja/teclado", nil, nil)
	apagar(t, e)
	if s != http.StatusOK {
		t.Fatalf("GET /api/caja/teclado = %d %s; quiero 200", s, b)
	}
	var r tecladoProceso
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("cuerpo %s: %v", b, err)
	}
	return r, e.stderr.String()
}

// RF-27 hueco 5 10.5: sin atajos.json en POS_DIR_CONFIG arranca con el mapa
// por defecto, lo registra y expone lector_umbral_ms de features.json (50).
func TestRun_SinAtajosUsaPorDefecto(t *testing.T) {
	env, dir := envMigrada(t)
	env["POS_LOG_NIVEL"] = "info"
	r, salida := leerTeclado(t, env, dir)
	if r.LectorUmbralMs != 50 {
		t.Errorf("lector_umbral_ms = %d; quiero 50 (10.5)", r.LectorUmbralMs)
	}
	for acc, tecla := range map[string]string{"retiro": "R", "buscar_nombre": "M", "ayuda": "H", "volver": "Alt+V"} {
		if got := r.tecla(acc); got != tecla {
			t.Errorf("%s = %q; quiero %q (por defecto)", acc, got, tecla)
		}
	}
	if !strings.Contains(salida, "atajos") {
		t.Errorf("el registro no avisa que falta atajos.json:\n%s", salida)
	}
}

// RF-27 10.1: el atajos.json de POS_DIR_CONFIG manda (R reasignada a Alt+R)
// y el umbral sale de features.json.
func TestRun_AtajosDeLaConfigVigente(t *testing.T) {
	env, dir := envMigrada(t)
	atajosConCambio(t, env["POS_DIR_CONFIG"], "retiro", "Alt+R")
	cambiarFeature(t, env["POS_DIR_CONFIG"], "lector_umbral_ms", "40")
	r, _ := leerTeclado(t, env, dir)
	if got := r.tecla("retiro"); got != "Alt+R" {
		t.Errorf("retiro = %q; quiero Alt+R (config vigente)", got)
	}
	if r.LectorUmbralMs != 40 {
		t.Errorf("lector_umbral_ms = %d; quiero 40", r.LectorUmbralMs)
	}
}

// RF-27 hueco 5: con un atajos.json inválido no arranca y el registro nombra
// el archivo y la acción.
func TestRun_AtajosInvalidoNoArranca(t *testing.T) {
	casos := []struct{ nombre, accion, tecla string }{
		{"eliminada", "retiro", "N"},
		{"fija", "recargo", "Enter"},
		{"duplicada", "descuento", "E"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			env, _ := envMigrada(t)
			atajosConCambio(t, env["POS_DIR_CONFIG"], c.accion, c.tecla)
			salida := esperarError(t, env)
			if !strings.Contains(salida, "atajos") || !strings.Contains(salida, c.accion) {
				t.Errorf("el registro no nombra atajos.json y %q:\n%s", c.accion, salida)
			}
		})
	}
	t.Run("JSON roto", func(t *testing.T) {
		env, _ := envMigrada(t)
		if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "atajos.json"), []byte(`{"version":1,"teclas":{`), 0o600); err != nil {
			t.Fatal(err)
		}
		if salida := esperarError(t, env); !strings.Contains(salida, "atajos") {
			t.Errorf("el registro no nombra atajos.json:\n%s", salida)
		}
	})
}

// RF-27 M179 (ADR 0116): el atajos.json de una versión anterior, sin una acción
// nueva, no frena el arranque ni la recuperación de una copia; queda registrado.
func TestRun_AtajosDeVersionAnterior_M179(t *testing.T) {
	env, dir := envMigrada(t)
	atajosConCambio(t, env["POS_DIR_CONFIG"], "retiro", "Alt+R")
	ruta := filepath.Join(env["POS_DIR_CONFIG"], "atajos.json")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	viejo := strings.Replace(string(b), `"abrir_cajon":"G",`, "", 1)
	if viejo == string(b) {
		t.Fatal("no se pudo sacar abrir_cajon")
	}
	if err := os.WriteFile(ruta, []byte(viejo), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := validarConfigRestaurable(env["POS_DIR_CONFIG"], config.Config{}, slog.New(slog.DiscardHandler)); err != nil {
		t.Errorf("la copia no se puede recuperar: %v", err)
	}
	r, salida := leerTeclado(t, env, dir)
	if r.tecla("abrir_cajon") != "G" || r.tecla("retiro") != "Alt+R" {
		t.Errorf("abrir_cajon = %q, retiro = %q; quiero G y Alt+R", r.tecla("abrir_cajon"), r.tecla("retiro"))
	}
	if !strings.Contains(salida, "abrir_cajon") {
		t.Errorf("el registro no nombra la acción completada:\n%s", salida)
	}
}

// 10.5 (plan T-PC1-11, "Validación"): lector_umbral_ms fuera de 1…500 no
// arranca y el registro lo nombra; los extremos 1 y 500 arrancan.
func TestRun_UmbralFueraDeRango(t *testing.T) {
	for _, v := range []string{"0", "501"} {
		t.Run(v, func(t *testing.T) {
			env, _ := envMigrada(t)
			cambiarFeature(t, env["POS_DIR_CONFIG"], "lector_umbral_ms", v)
			if salida := esperarError(t, env); !strings.Contains(salida, "lector_umbral_ms") {
				t.Errorf("el registro no menciona lector_umbral_ms:\n%s", salida)
			}
		})
	}
	for _, v := range []string{"1", "500"} {
		t.Run(v, func(t *testing.T) {
			env, _ := envMigrada(t)
			cambiarFeature(t, env["POS_DIR_CONFIG"], "lector_umbral_ms", v)
			apagar(t, arrancar(t, env))
		})
	}
}
