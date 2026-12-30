// Ayudas de las pruebas de integración de T-AND1-01 (RF-23, RNF-04): el servidor entero con sus dos entradas en puertos libres de
// 127.0.0.1. Nunca Tailscale: el celular es un cliente HTTP que manda el Host y el Origin del origen de prueba.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"pos/backend/internal/shared/db"
)

const (
	hostCel      = "pc.prueba.ts.net"
	origenCel    = "https://" + hostCel
	cookieCel    = "__Host-pos_celular"
	txtCodigoMal = "Ese código no sirve o ya venció. Pedí otro en la PC."
	txtSinVinc   = "Este celular no está vinculado. Pedile un código al Dueño."
	txtNoDesde   = "Eso se hace en la PC del local."
)

// puertoLibre devuelve una dirección de 127.0.0.1 que estaba libre: run solo informa la de la caja.
// Lo busca debajo de los puertos que el sistema reparte solo (32768): si no, otra conexión de las pruebas que corren a la vez lo
// puede tomar antes de que arranque el servidor.
func puertoLibre(t *testing.T) string {
	t.Helper()
	for range 50 {
		ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", 20_000+rand.IntN(12_000)))
		if err != nil {
			continue
		}
		defer ln.Close()
		return ln.Addr().String()
	}
	t.Fatal("no hay un puerto libre")
	return ""
}

func envCelulares(t *testing.T) (map[string]string, string) {
	t.Helper()
	env, dir := envMigrada(t)
	env["POS_ORIGEN_REMOTO"] = origenCel
	env["POS_DIRECCION_REMOTA"] = puertoLibre(t)
	fijarPINPrevio(t, env)
	return env, dir
}

type pcConCelulares struct {
	cajaOperador
	e   ejecucion
	env map[string]string
}

func arrancarCelulares(t *testing.T, env map[string]string, dir string) pcConCelulares {
	t.Helper()
	c, e := operadorConEjecucion(t, env, dir)
	return pcConCelulares{cajaOperador: c, e: e, env: env}
}

func nuevaPCConCelulares(t *testing.T) pcConCelulares {
	t.Helper()
	env, dir := envCelulares(t)
	return arrancarCelulares(t, env, dir)
}

// codigo pide un código en la PC, con el PIN del Dueño.
func (p pcConCelulares) codigo() string {
	p.t.Helper()
	s, b := p.post("/api/dispositivos/codigo", map[string]any{"pin": pinBueno})
	var r struct {
		Codigo string `json:"codigo"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil || len(r.Codigo) != 6 {
		p.t.Fatalf("pedir código = %d %s", s, b)
	}
	return r.Codigo
}

// telefono es un celular: cookie y llave se mandan a mano (la cookie es Secure y acá no hay TLS).
type telefono struct {
	t      *testing.T
	addr   string
	cookie string
	llave  string
}

func (p pcConCelulares) telefono() *telefono {
	return &telefono{t: p.t, addr: p.env["POS_DIRECCION_REMOTA"]}
}

var clienteSinSeguir = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (c *telefono) pedirCon(metodo, ruta string, cuerpo any, extra map[string]string) (int, []byte, *http.Response) {
	c.t.Helper()
	var r io.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			c.t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(c.t.Context(), metodo, "http://"+c.addr+ruta, r)
	if err != nil {
		c.t.Fatal(err)
	}
	req.Host = hostCel
	req.Header.Set("Origin", origenCel)
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cookie != "" {
		req.Header.Set("Cookie", cookieCel+"="+c.cookie)
	}
	if c.llave != "" {
		req.Header.Set("X-Pos-Llave", c.llave)
	}
	for k, v := range extra {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := clienteSinSeguir.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s desde el celular: %v", metodo, ruta, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b, resp
}

func (c *telefono) pedir(metodo, ruta string, cuerpo any) (int, []byte) {
	c.t.Helper()
	s, b, _ := c.pedirCon(metodo, ruta, cuerpo, nil)
	return s, b
}

// vincular exige el alta y guarda la cookie. Devuelve la cookie tal como llegó.
func (c *telefono) vincular(codigo, nombre string) *http.Cookie {
	c.t.Helper()
	s, b, resp := c.pedirCon("POST", "/api/celular/vincular", map[string]any{"codigo": codigo, "nombre": nombre}, nil)
	if s != http.StatusCreated {
		c.t.Fatalf("vincular %q = %d %s", nombre, s, b)
	}
	for _, ck := range resp.Cookies() {
		if ck.Name == cookieCel && ck.Value != "" {
			c.cookie = ck.Value
			return ck
		}
	}
	c.t.Fatalf("vincular no dejó la cookie %s: %v", cookieCel, resp.Header["Set-Cookie"])
	return nil
}

// entrar elige quién opera el celular; devuelve la respuesta decodificada y guarda la llave si vino.
func (c *telefono) entrar(usuarioID int64, pin string) map[string]any {
	c.t.Helper()
	s, b := c.pedir("POST", "/api/celular/operador", map[string]any{"usuario_id": usuarioID, "pin": pin})
	var r map[string]any
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		c.t.Fatalf("entrar = %d %s", s, b)
	}
	c.llave, _ = r["llave"].(string)
	return r
}

// operador es lo que responde GET /api/celular/sesion; nil si no hay.
func (c *telefono) operador() map[string]any {
	c.t.Helper()
	s, b := c.pedir("GET", "/api/celular/sesion", nil)
	var r map[string]any
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		c.t.Fatalf("sesión del celular = %d %s", s, b)
	}
	op, hay := r["operador"]
	if !hay {
		c.t.Fatalf("la sesión no trae «operador»: %s", b)
	}
	m, _ := op.(map[string]any)
	return m
}

// abrirWS abre /ws del celular y consume el saludo.
func (c *telefono) abrirWS() *websocket.Conn {
	c.t.Helper()
	ctx, cancelar := context.WithTimeout(c.t.Context(), 5*time.Second)
	defer cancelar()
	h := http.Header{"Cookie": {cookieCel + "=" + c.cookie}, "Origin": {origenCel}}
	ws, resp, err := websocket.Dial(ctx, "ws://"+c.addr+"/ws", &websocket.DialOptions{Host: hostCel, HTTPHeader: h})
	if err != nil {
		estado := 0
		if resp != nil {
			estado = resp.StatusCode
		}
		c.t.Fatalf("/ws del celular: %v (%d)", err, estado)
	}
	c.t.Cleanup(func() { _ = ws.CloseNow() })
	if m, err := leerAviso(c.t, ws); err != nil || m.Tipo != "hola" {
		c.t.Fatalf("saludo = %+v, %v", m, err)
	}
	return ws
}

type aviso struct {
	Tipo  string          `json:"tipo"`
	Datos json.RawMessage `json:"datos"`
}

func leerAviso(t *testing.T, ws *websocket.Conn) (aviso, error) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelar()
	var m aviso
	_, b, err := ws.Read(ctx)
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("aviso no JSON %q: %v", b, err)
	}
	return m, nil
}

// debeCortarse exige que el servidor cierre la conexión sin mandar nada más (no alcanza con que venza el plazo).
func debeCortarse(t *testing.T, ws *websocket.Conn, que string) {
	t.Helper()
	m, err := leerAviso(t, ws)
	switch {
	case err == nil:
		t.Errorf("%s: el celular recibió %q", que, m.Tipo)
	case strings.Contains(err.Error(), "deadline exceeded"):
		t.Errorf("%s: la conexión siguió abierta", que)
	}
}

// consultar lee un número de la base y la suelta enseguida (el servidor puede estar andando).
func consultar(t *testing.T, dir, q string, args ...any) int {
	t.Helper()
	b, err := db.AbrirExistenteSinMigrar(t.Context(), dir+"/"+archivoBase)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Cerrar() }()
	var n int
	if err := b.Lector().QueryRowContext(t.Context(), q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

func texto(t *testing.T, dir, q string, args ...any) string {
	t.Helper()
	b, err := db.AbrirExistenteSinMigrar(t.Context(), dir+"/"+archivoBase)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Cerrar() }()
	var s string
	if err := b.Lector().QueryRowContext(t.Context(), q, args...).Scan(&s); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return s
}

// errorDe devuelve código y mensaje de una respuesta de error.
func errorDe(b []byte) (string, string) {
	var e struct {
		Error struct {
			Codigo  string `json:"codigo"`
			Mensaje string `json:"mensaje"`
		} `json:"error"`
	}
	_ = json.Unmarshal(b, &e)
	return e.Error.Codigo, e.Error.Mensaje
}

func quiereError(t *testing.T, que string, s int, b []byte, estado int, codigo, mensaje string) {
	t.Helper()
	c, m := errorDe(b)
	if s != estado || c != codigo || (mensaje != "" && m != mensaje) {
		t.Errorf("%s = %d %s; quiero %d %s %q", que, s, b, estado, codigo, mensaje)
	}
}

// ana crea la cajera (PIN 4321) sin cambiar el operador de la caja; devuelve su id.
func (p pcConCelulares) ana() int64 {
	p.t.Helper()
	s, b := p.post("/api/usuarios", map[string]string{"nombre": "Ana", "pin_cajero": "4321", "pin": pinBueno})
	var r struct {
		Usuario struct {
			ID int64 `json:"id"`
		} `json:"usuario"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil || r.Usuario.ID == 0 {
		p.t.Fatalf("alta de Ana = %d %s", s, b)
	}
	return r.Usuario.ID
}

func (p pcConCelulares) dueno() int64 {
	p.t.Helper()
	return int64(consultar(p.t, p.dir, "SELECT id FROM usuario WHERE rol = 'DUENO'"))
}
