// Sesión por dispositivo y WebSocket en el servidor real (plan T-PC1-08 a):
// RNF-04 y hueco 12 (toda ruta /api y /ws exige sesión salvo GET
// /api/sesion y POST /api/sesion/emparejar; /salud y la interfaz son
// públicas), RN-21 (emparejar con PIN del Dueño, auditado; la auditoría del
// catálogo toma el dispositivo de la sesión, criterio 21 de T-PC1-05) y
// RNF-08 (la sesión sobrevive al reinicio; apagado ordenado con WS abierto,
// RegisterOnShutdown). Pruebas de proceso con run real. T-PC1-08 (a).
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

const cuerpoSinSesion = `{"error":{"codigo":"sin_sesion","mensaje":"Esta pantalla no está emparejada. Pedile al Dueño que la empareje."}}`

// sembrarSesion deja un token vigente para «Caja PC» escribiendo su hash en
// la base (sin pasar por emparejar: es la preparación de pruebas que no
// tratan la sesión). Sirve con el servidor corriendo o apagado.
func sembrarSesion(t *testing.T, dir string) registro.Secreto {
	t.Helper()
	b := abrirBase(t, dir)
	tok := sesion.NuevoToken()
	r, err := b.Escritor().ExecContext(t.Context(),
		"UPDATE dispositivo SET token_hash = ? WHERE nombre = 'Caja PC'", sesion.HashToken(tok))
	if err != nil {
		t.Fatal(err)
	}
	if n, _ := r.RowsAffected(); n != 1 {
		t.Fatalf("sembrarSesion: %d filas; quiero 1", n)
	}
	return tok
}

// emparejarPorAPI hace POST /api/sesion/emparejar y devuelve la cookie.
func emparejarPorAPI(t *testing.T, c clienteAPI, pin string) (int, registro.Secreto, []byte) {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"pin": pin})
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+c.addr+"/api/sesion/emparejar", strings.NewReader(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+c.addr)
	resp, err := c.client.Do(req)
	if err != nil {
		t.Fatalf("POST /api/sesion/emparejar: %v", err)
	}
	defer resp.Body.Close()
	cuerpo, _ := io.ReadAll(resp.Body)
	var tok registro.Secreto
	for _, ck := range resp.Cookies() {
		if ck.Name == sesion.NombreCookie {
			tok = registro.Secreto(ck.Value)
		}
	}
	return resp.StatusCode, tok, cuerpo
}

// abrirWS abre /ws con la cookie y el Origin propio.
func abrirWS(ctx context.Context, addr string, tok registro.Secreto) (*websocket.Conn, *http.Response, error) {
	h := http.Header{}
	h.Set("Origin", "http://"+addr)
	if tok != "" {
		h.Set("Cookie", sesion.NombreCookie+"="+string(tok))
	}
	return websocket.Dial(ctx, "ws://"+addr+"/ws", &websocket.DialOptions{HTTPHeader: h})
}

func mismoJSONProceso(got []byte, quiero string) bool {
	var g, q any
	if json.Unmarshal(got, &g) != nil || json.Unmarshal([]byte(quiero), &q) != nil {
		return false
	}
	gb, _ := json.Marshal(g)
	qb, _ := json.Marshal(q)
	return string(gb) == string(qb)
}

// RNF-04 hueco 12: todas las rutas de catálogo, importador, categorización
// e IA, y /ws, dan 401 sin_sesion sin cookie; /salud 200; / 200 o 503 (sin
// interfaz compilada); GET /api/sesion 200 emparejado:false.
func TestRun_RutasExigenSesion(t *testing.T) {
	env, _ := envMigrada(t)
	env["POS_LLM"] = "falso"
	e := arrancar(t, env)
	defer apagar(t, e)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}

	rutas := []struct{ metodo, ruta string }{
		{"GET", "/api/rubros"}, {"POST", "/api/rubros"}, {"GET", "/api/rubros/1"}, {"PUT", "/api/rubros/1"},
		{"POST", "/api/rubros/1/baja"}, {"POST", "/api/rubros/1/reactivar"},
		{"GET", "/api/categorias"}, {"POST", "/api/categorias"}, {"GET", "/api/categorias/1"}, {"PUT", "/api/categorias/1"},
		{"POST", "/api/categorias/1/baja"}, {"POST", "/api/categorias/1/reactivar"},
		{"GET", "/api/productos"}, {"POST", "/api/productos"}, {"GET", "/api/productos/1"}, {"PUT", "/api/productos/1"},
		{"POST", "/api/productos/1/baja"}, {"POST", "/api/productos/1/reactivar"}, {"GET", "/api/productos/1/historial"},
		{"POST", "/api/productos/1/codigos"}, {"PUT", "/api/codigos/7790001234567"}, {"DELETE", "/api/codigos/7790001234567"},
		{"GET", "/api/proveedores"}, {"POST", "/api/proveedores"}, {"GET", "/api/proveedores/1"}, {"PUT", "/api/proveedores/1"},
		{"POST", "/api/proveedores/1/baja"}, {"POST", "/api/proveedores/1/reactivar"},
		{"GET", "/api/catalogo/importar/starpos/config"}, {"POST", "/api/catalogo/importar/starpos/previsualizar"}, {"POST", "/api/catalogo/importar/starpos/analizar"},
		{"POST", "/api/catalogo/importar/starpos"}, {"POST", "/api/catalogo/importar/starpos/exportar"},
		{"POST", "/api/catalogo/categorizacion/aplicar"},
		{"GET", "/api/ia/estado"}, {"PUT", "/api/ia/clave"}, {"POST", "/api/ia/clave/borrar"},
		{"POST", "/api/ia/categorizacion/sugerir"}, {"POST", "/api/ia/categorizacion/sugerir-filas"},
		{"GET", "/api/diagnostico"}, {"POST", "/api/diagnostico/imprimir"},
		{"GET", "/ws"}, {"GET", "/api/no-existe"},
	}
	for _, cookie := range []registro.Secreto{"", "token-que-no-existe"} {
		c.cookie = cookie
		for _, r := range rutas {
			s, b := c.pedir(r.metodo, r.ruta, map[string]any{}, nil)
			if s != http.StatusUnauthorized || !mismoJSONProceso(b, cuerpoSinSesion) {
				t.Errorf("%s %s (cookie %q) = %d %s; quiero 401 sin_sesion", r.metodo, r.ruta, cookie, s, b)
			}
		}
	}
	c.cookie = ""

	// El upgrade de /ws sin cookie también da 401.
	if _, resp, err := abrirWS(t.Context(), e.addr, ""); err == nil || resp == nil || resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("Dial /ws sin cookie = %v; quiero 401", err)
	}

	if s, b := c.pedir("GET", "/salud", nil, nil); s != 200 {
		t.Errorf("GET /salud = %d %s", s, b)
	}
	if s, b := c.pedir("GET", "/", nil, nil); s != 200 && s != http.StatusServiceUnavailable {
		t.Errorf("GET / = %d %s; quiero 200 (interfaz) o 503 (sin compilar)", s, b)
	} else if s == http.StatusServiceUnavailable && !strings.Contains(string(b), "Falta compilar la interfaz") {
		t.Errorf("GET / 503 sin el aviso: %s", b)
	}
	if s, b := c.pedir("GET", "/api/sesion", nil, nil); s != 200 || !mismoJSONProceso(b, `{"emparejado":false,"falta_pin_dueno":true}`) {
		t.Errorf("GET /api/sesion = %d %s; quiero 200 emparejado:false", s, b)
	}
	// Host ajeno: 403 antes que 401 (ProtegerOrigen envuelve a Exigir).
	if s, _ := c.pedir("GET", "/api/rubros", nil, map[string]string{"Host": "localhost"}); s != http.StatusForbidden {
		t.Errorf("GET /api/rubros con Host ajeno = %d; quiero 403", s)
	}
}

// RN-21 RNF-04: emparejar con el PIN → cookie → la API anda y la auditoría
// del cambio de precio lleva el dispositivo de la sesión («Caja PC»); el
// emparejamiento queda auditado; el PIN malo no da cookie.
func TestRun_EmparejarYUsar(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}

	if s, tok, b := emparejarPorAPI(t, c, pinMalo); s != http.StatusForbidden || tok != "" {
		t.Errorf("emparejar con PIN malo = %d %s (cookie: %v); quiero 403 sin cookie", s, b, tok != "")
	}
	s, tok, b := emparejarPorAPI(t, c, pinBueno)
	if s < 200 || s > 299 || tok == "" {
		t.Fatalf("emparejar = %d %s (cookie: %v); quiero 2xx con cookie", s, b, tok != "")
	}
	c.cookie = tok

	if s, b := c.pedir("GET", "/api/sesion", nil, nil); s != 200 || !strings.Contains(string(b), `"emparejado":true`) {
		t.Errorf("GET /api/sesion con la cookie = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/rubros", map[string]any{"nombre": "Kiosco"}, map[string]string{"Origin": "http://" + e.addr}); s != http.StatusCreated {
		t.Fatalf("POST /api/rubros con sesión = %d %s; quiero 201", s, b)
	}

	// HU-02: Jamón cocido $12.000/kg → $13.000/kg (PRECIO_CAMBIADO).
	s, b = c.pedir("GET", "/api/rubros", nil, nil)
	var rubros []struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	}
	if err := json.Unmarshal(b, &rubros); s != 200 || err != nil {
		t.Fatalf("GET /api/rubros = %d %s", s, b)
	}
	var fiambreria int64
	for _, r := range rubros {
		if r.Nombre == "Fiambrería" {
			fiambreria = r.ID
		}
	}
	s, b = c.pedir("GET", fmt.Sprintf("/api/categorias?rubro_id=%d", fiambreria), nil, nil)
	var cats []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &cats); s != 200 || err != nil || len(cats) == 0 {
		t.Fatalf("categorías = %d %s", s, b)
	}
	jamon := map[string]any{
		"referencia": nil, "nombre": "Jamón cocido", "marca": nil, "categoria_id": cats[0].ID,
		"proveedor_id": nil, "tipo": "PESABLE", "codigo_generico": nil, "plu": 101, "costo_centavos": 0,
		"precio_venta_centavos": nil, "precio_kg_centavos": 1_200_000, "margen_estimado_pb": nil,
	}
	s, b = c.pedir("POST", "/api/productos", jamon, nil)
	var p struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &p); s != http.StatusCreated || err != nil {
		t.Fatalf("POST /api/productos = %d %s", s, b)
	}
	jamon["precio_kg_centavos"] = 1_300_000
	if s, b := c.pedir("PUT", fmt.Sprintf("/api/productos/%d", p.ID), jamon, nil); s != 200 {
		t.Fatalf("PUT /api/productos = %d %s", s, b)
	}
	apagar(t, e)

	base := abrirBase(t, dir)
	var caja int64
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	var disp, n int64
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT dispositivo_id, count(*) FROM log_auditoria WHERE accion = 'PRECIO_CAMBIADO' AND entidad_id = ?", p.ID).
		Scan(&disp, &n); err != nil {
		t.Fatal(err)
	}
	if n != 1 || disp != caja {
		t.Errorf("PRECIO_CAMBIADO: %d filas con dispositivo %d; quiero 1 con «Caja PC» (%d)", n, disp, caja)
	}
	var det string
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT detalle_json FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' AND entidad = 'dispositivo'").Scan(&det); err != nil {
		t.Fatalf("falta la auditoría del emparejamiento: %v", err)
	}
	if !mismoJSONProceso([]byte(det), `{"ajuste":"dispositivo_emparejado","operacion":"emparejado"}`) {
		t.Errorf("detalle del emparejamiento = %s", det)
	}
	if n := filasAuditoria(t, base, "PIN_RECHAZADO"); n != 1 {
		t.Errorf("PIN_RECHAZADO = %d; quiero 1 (el PIN malo)", n)
	}
}

// RNF-04 RNF-08: apagar y volver a arrancar no pide emparejar de nuevo.
func TestRun_SesionSobreviveReinicio(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	s, tok, b := emparejarPorAPI(t, c, pinBueno)
	if s < 200 || s > 299 || tok == "" {
		t.Fatalf("emparejar = %d %s", s, b)
	}
	apagar(t, e)

	e = arrancar(t, env)
	defer apagar(t, e)
	c.addr, c.cookie = e.addr, tok
	if s, b := c.pedir("GET", "/api/sesion", nil, nil); s != 200 || !strings.Contains(string(b), `"emparejado":true`) {
		t.Errorf("GET /api/sesion tras reiniciar = %d %s; quiero emparejado:true", s, b)
	}
	if s, b := c.pedir("GET", "/api/rubros", nil, nil); s != 200 {
		t.Errorf("GET /api/rubros tras reiniciar = %d %s; quiero 200", s, b)
	}
	if n := filasAuditoria(t, abrirBase(t, dir), "CONFIGURACION_CAMBIADA"); n != 1 {
		t.Errorf("CONFIGURACION_CAMBIADA = %d; quiero 1 (no se volvió a emparejar)", n)
	}
}

// RNF-08: con un WS abierto, cancelar el contexto apaga dentro del plazo y
// el cliente recibe el cierre (Shutdown no cierra conexiones secuestradas:
// RegisterOnShutdown → difusor.Cerrar).
func TestRun_WSApagadoOrdenado(t *testing.T) {
	env, _ := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	s, tok, b := emparejarPorAPI(t, c, pinBueno)
	if s < 200 || s > 299 || tok == "" {
		t.Fatalf("emparejar = %d %s", s, b)
	}
	ws, resp, err := abrirWS(t.Context(), e.addr, tok)
	if err != nil {
		cod := 0
		if resp != nil {
			cod = resp.StatusCode
		}
		t.Fatalf("Dial /ws = %v (HTTP %d)", err, cod)
	}
	defer ws.CloseNow()
	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	_, hola, err := ws.Read(ctx)
	cancelar()
	if err != nil || !strings.Contains(string(hola), `"tipo":"hola"`) {
		t.Fatalf("hola = %s, %v", hola, err)
	}

	// El cliente queda leyendo (contesta pings) hasta que el servidor cierre.
	cerrado := make(chan error, 1)
	go func() {
		_, _, err := ws.Read(context.Background())
		cerrado <- err
	}()

	inicioApagado := time.Now()
	e.cancel()
	select {
	case err := <-e.fin:
		if err != nil {
			t.Errorf("run al apagar = %v; quiero nil\n%s", err, e.stderr.String())
		}
		if d := time.Since(inicioApagado); d > tiempoApagado {
			t.Errorf("el apagado tardó %v; quiero menos de %v", d, tiempoApagado)
		}
	case <-time.After(tiempoApagado + 5*time.Second):
		t.Fatalf("run no terminó con un WS abierto\n%s", e.stderr.String())
	}
	select {
	case err := <-cerrado:
		if err == nil {
			t.Error("el cliente no recibió el cierre")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("el WS sigue abierto después de apagar")
	}
}
