// Cableado de la IA en el servidor (plan T-PC1-07 a, cmd/server): rutas
// /api/ia/* bajo ProtegerOrigen (ADR 0003), CONFIGURACION_CAMBIADA aceptada
// por la auditoría del servidor (RN-21), clave cifrada que sobrevive al
// reinicio (RNF-04), POS_LLM (RNF-07/RNF-08) y config/ia.json estricto
// (RNF-06). Prueba de proceso con run real; nunca llama al proveedor real
// (las rutas de la parte a no llaman al LLM). T-PC1-07 (a).
package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type estadoIA struct {
	Habilitada bool   `json:"habilitada"`
	Clave      string `json:"clave"`
	Modelo     string `json:"modelo"`
	Lote       int    `json:"lote"`
}

func leerEstadoIA(t *testing.T, c clienteAPI) estadoIA {
	t.Helper()
	s, b := c.pedir("GET", "/api/ia/estado", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/ia/estado = %d %s", s, b)
	}
	var e estadoIA
	if err := json.Unmarshal(b, &e); err != nil {
		t.Fatalf("estado %s: %v", b, err)
	}
	return e
}

// RN-21 RNF-04 ADR 0003: estado, carga con PIN y auditoría, reinicio.
func TestRun_ClaveIAPorAPI(t *testing.T) {
	env, dir := envMigrada(t)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	c.cookie = sembrarSesion(t, dir)

	if s, _ := c.pedir("GET", "/api/ia/estado", nil, map[string]string{"Host": "localhost"}); s != http.StatusForbidden {
		t.Errorf("GET /api/ia/estado con Host ajeno = %d; quiero 403", s)
	}
	// features.json del repositorio: ia_module_enabled = true. Sin ia.json en
	// la carpeta de config, valores por defecto.
	quiero := estadoIA{Habilitada: true, Clave: "falta", Modelo: "gemini-3.5-flash-lite", Lote: 50}
	if got := leerEstadoIA(t, c); got != quiero {
		t.Errorf("estado = %+v; quiero %+v", got, quiero)
	}

	cuerpo := map[string]string{"clave": claveCentinela, "pin": pinBueno}
	if s, _ := c.pedir("PUT", "/api/ia/clave", cuerpo, map[string]string{"Origin": "http://evil.example"}); s != http.StatusForbidden {
		t.Errorf("PUT con Origin ajeno = %d; quiero 403", s)
	}
	// Primer arranque: el Dueño todavía no tiene PIN.
	s, b := c.pedir("PUT", "/api/ia/clave", cuerpo, nil)
	if s != http.StatusConflict || !strings.Contains(string(b), `"falta_dueno"`) {
		t.Errorf("PUT con el Dueño sin PIN = %d %s; quiero 409 falta_dueno", s, b)
	}
	apagar(t, e)
	salidas := e.stderr.String()

	fijarPINPrevio(t, env)
	e = arrancar(t, env)
	c.addr = e.addr
	if s, b := c.pedir("PUT", "/api/ia/clave", cuerpo, map[string]string{"Origin": "http://" + e.addr}); s != http.StatusNoContent {
		t.Fatalf("PUT /api/ia/clave = %d %s (¿falta CONFIGURACION_CAMBIADA en la auditoría?)", s, b)
	}
	quiero.Clave = "configurada"
	if got := leerEstadoIA(t, c); got != quiero {
		t.Errorf("estado = %+v; quiero %+v", got, quiero)
	}
	apagar(t, e)
	salidas += e.stderr.String()

	// Reinicio: se descifra con la misma clave de datos.
	e = arrancar(t, env)
	c.addr = e.addr
	if got := leerEstadoIA(t, c); got.Clave != "configurada" {
		t.Errorf("estado después de reiniciar = %+v; quiero configurada", got)
	}
	apagar(t, e)
	salidas += e.stderr.String()

	if strings.Contains(salidas, claveCentinela) {
		t.Error("el log del servidor tiene la clave")
	}
	if got, ok := claveIA(t, dir); !ok || got != claveCentinela {
		t.Error("la clave guardada no es la cargada")
	}
	b2 := abrirBase(t, dir)
	fs := auditoriasConfig(t, b2)
	if len(fs) != 1 {
		t.Fatalf("filas CONFIGURACION_CAMBIADA = %d; quiero 1", len(fs))
	}
	id, _ := unDueno(t, b2)
	if fs[0].usuario != id || fs[0].autorizado != id || fs[0].dispositivo != "Caja PC" ||
		fs[0].detalle["origen"] != "api" || fs[0].detalle["operacion"] != "cargada" || fs[0].detalle["ajuste"] != "ia_clave" {
		t.Errorf("auditoría = %+v; quiero del Dueño en «Caja PC», origen api, cargada", fs[0])
	}
}

// RNF-07 RNF-08: POS_LLM=falso arranca; un valor desconocido no arranca.
func TestRun_POSLLM(t *testing.T) {
	t.Run("falso", func(t *testing.T) {
		env, _ := envMigrada(t)
		env["POS_LLM"] = "falso"
		e := arrancar(t, env)
		c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
		c.cookie = sembrarSesion(t, env["POS_DIR_DATOS"])
		if got := leerEstadoIA(t, c); got.Modelo == "" {
			t.Errorf("estado = %+v", got)
		}
		apagar(t, e)
	})
	t.Run("desconocido no arranca", func(t *testing.T) {
		env, _ := envMigrada(t)
		env["POS_LLM"] = "openai"
		if out := esperarError(t, env); !strings.Contains(out, "POS_LLM") {
			t.Errorf("la salida no nombra POS_LLM:\n%s", out)
		}
	})
}

// RNF-06 10.1: config/ia.json de la carpeta de config manda; si es
// inválido, no arranca.
func TestRun_ConfigIA(t *testing.T) {
	t.Run("válido", func(t *testing.T) {
		env, _ := envMigrada(t)
		contenido := `{"modelo":"otro-modelo","endpoint":"https://generativelanguage.googleapis.com/v1beta/interactions","api_revision":"2026-05-20","lote":20,"timeout_segundos":30,"max_output_tokens":4096}`
		if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "ia.json"), []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
		e := arrancar(t, env)
		c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
		c.cookie = sembrarSesion(t, env["POS_DIR_DATOS"])
		if got := leerEstadoIA(t, c); got.Modelo != "otro-modelo" || got.Lote != 20 {
			t.Errorf("estado = %+v; quiero modelo otro-modelo y lote 20", got)
		}
		apagar(t, e)
	})
	for nombre, contenido := range map[string]string{
		"campo desconocido": `{"modelo":"m","endpoint":"https://x.invalid/i","api_revision":"r","lote":20,"timeout_segundos":30,"max_output_tokens":4096,"otro":1}`,
		"endpoint http":     `{"modelo":"m","endpoint":"http://x.invalid/i","api_revision":"r","lote":20,"timeout_segundos":30,"max_output_tokens":4096}`,
		"lote 0":            `{"modelo":"m","endpoint":"https://x.invalid/i","api_revision":"r","lote":0,"timeout_segundos":30,"max_output_tokens":4096}`,
	} {
		t.Run(nombre+" no arranca", func(t *testing.T) {
			env, _ := envMigrada(t)
			if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "ia.json"), []byte(contenido), 0o600); err != nil {
				t.Fatal(err)
			}
			esperarError(t, env)
		})
	}
}
