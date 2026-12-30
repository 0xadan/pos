// T-AND1-01 tanda 2: la entrada de celulares sirve su propia app, el service worker y la CSP con wss (RF-23, RNF-04).
//
// Contrato:
//
//	func RutasCelular(archivos fs.FS, origen string) servidor.Registrador
//	    // GET /{$} (celular.html), GET /assets/, GET /sw.js (con .vite/manifest.json), GET /celular/{archivo}
package web_test

import (
	"encoding/json"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/web"
)

const origenCel = "https://pc.prueba.ts.net"

const manifestVite = `{
 "celular.html": {"file":"assets/celular-a1.js","src":"celular.html","isEntry":true,"css":["assets/celular-a1.css"],"imports":["_comun.js"]},
 "index.html": {"file":"assets/index-b2.js","src":"index.html","isEntry":true,"css":["assets/index-b2.css"],"imports":["_comun.js"]},
 "_comun.js": {"file":"assets/comun-c3.js"}
}`

func compilada() fstest.MapFS {
	f := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	return fstest.MapFS{
		"celular.html":                   f("<html>APP-CELULAR</html>"),
		"index.html":                     f("<html>CAJA</html>"),
		".vite/manifest.json":            f(manifestVite),
		"assets/celular-a1.js":           f("celular()"),
		"assets/celular-a1.css":          f("body{}"),
		"assets/comun-c3.js":             f("comun()"),
		"assets/index-b2.js":             f("caja()"),
		"assets/index-b2.css":            f("main{}"),
		"celular/manifest.webmanifest":   f(`{"name":"El Molino"}`),
		"celular/icono-192.png":          f("png192"),
		"celular/icono-512.png":          f("png512"),
		"celular/icono-maskable-512.png": f("pngm"),
	}
}

func pedirSitio(t *testing.T, r func(*http.ServeMux), ruta string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	r(mux)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, ruta, nil))
	return w
}

func remoto(t *testing.T, a fs.FS, ruta string) *httptest.ResponseRecorder {
	t.Helper()
	return pedirSitio(t, web.RutasCelular(a, origenCel), ruta)
}

func csp(conexion string) string {
	return "default-src 'self'; connect-src 'self' " + conexion +
		"; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"
}

// ADR 0145: solo la entrada de celulares suma 'wasm-unsafe-eval' (el lector de la cámara); la caja no cambia.
func cspCelular(conexion string) string {
	return "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; connect-src 'self' " + conexion +
		"; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"
}

// RNF-04: / es la app del celular, nunca la caja; CSP con wss del origen.
func TestCelular_Inicio(t *testing.T) {
	w := remoto(t, compilada(), "/")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "APP-CELULAR") || strings.Contains(w.Body.String(), "CAJA") {
		t.Fatalf("/ = %d %s", w.Code, w.Body)
	}
	h := w.Header()
	if h.Get("Content-Security-Policy") != cspCelular("wss://pc.prueba.ts.net") {
		t.Errorf("CSP = %q", h.Get("Content-Security-Policy"))
	}
	if h.Get("Cache-Control") != "no-cache" || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("cabeceras = %v", h)
	}
	dev := pedirSitio(t, web.RutasCelular(compilada(), "http://127.0.0.1:7081"), "/")
	if got := dev.Header().Get("Content-Security-Policy"); got != cspCelular("ws://127.0.0.1:7081") {
		t.Errorf("CSP de desarrollo = %q", got)
	}
	for _, ruta := range []string{"/index.html", "/celular/..%2findex.html", "/celular/%2e%2e%2findex.html", "/celular/nada.png", "/.vite/manifest.json", "/assets/../index.html"} {
		if w := remoto(t, compilada(), ruta); w.Code == 200 {
			t.Errorf("%s = 200 %s", ruta, w.Body)
		}
	}
	if w := remoto(t, fstest.MapFS{"index.html": compilada()["index.html"]}, "/"); w.Code != 503 || strings.Contains(w.Body.String(), "CAJA") {
		t.Errorf("sin compilar = %d %s", w.Code, w.Body)
	}
}

// La caja sigue igual: su CSP, su index y sin las rutas del celular.
func TestCelular_LaCajaNoCambia(t *testing.T) {
	caja := web.Rutas(compilada(), "127.0.0.1:7070")
	w := pedirSitio(t, caja, "/")
	if !strings.Contains(w.Body.String(), "CAJA") || w.Header().Get("Content-Security-Policy") != csp("ws://127.0.0.1:7070") {
		t.Errorf("caja = %s %q", w.Body, w.Header().Get("Content-Security-Policy"))
	}
	for _, ruta := range []string{"/sw.js", "/celular/manifest.webmanifest"} {
		if w := pedirSitio(t, caja, ruta); w.Code != 404 {
			t.Errorf("la caja sirve %s: %d", ruta, w.Code)
		}
	}
}

func TestCelular_ManifestEIconos(t *testing.T) {
	for ruta, tipo := range map[string]string{
		"/celular/manifest.webmanifest":   "application/manifest+json",
		"/celular/icono-192.png":          "image/png",
		"/celular/icono-512.png":          "image/png",
		"/celular/icono-maskable-512.png": "image/png",
		"/assets/celular-a1.js":           "javascript",
	} {
		w := remoto(t, compilada(), ruta)
		if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), tipo) {
			t.Errorf("%s = %d %q", ruta, w.Code, w.Header().Get("Content-Type"))
		}
	}
}

// ADR 0145: el .wasm del lector sale con su tipo (sin eso no compila en streaming) y queda guardado por el service worker.
func TestCelular_WasmDelLector(t *testing.T) {
	a := compilada()
	a["assets/zxing-d4.wasm"] = &fstest.MapFile{Data: []byte("\x00asm")}
	a[".vite/manifest.json"] = &fstest.MapFile{Data: []byte(strings.Replace(manifestVite,
		`"css":["assets/celular-a1.css"]`, `"css":["assets/celular-a1.css"],"assets":["assets/zxing-d4.wasm"]`, 1))}
	w := remoto(t, a, "/assets/zxing-d4.wasm")
	if w.Code != 200 || w.Header().Get("Content-Type") != "application/wasm" {
		t.Errorf("wasm = %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if !strings.Contains(sw(t, a), "/assets/zxing-d4.wasm") {
		t.Error("el service worker no guarda el .wasm")
	}
}

func sw(t *testing.T, a fs.FS) string {
	t.Helper()
	w := remoto(t, a, "/sw.js")
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "javascript") || w.Header().Get("Cache-Control") != "no-cache" {
		t.Fatalf("/sw.js = %d %v", w.Code, w.Header())
	}
	return w.Body.String()
}

// La caché junta solo lo de celular.html y cambia con un byte de eso, no con los de la caja.
func TestServiceWorker_Lista(t *testing.T) {
	base := sw(t, compilada())
	for _, a := range []string{"/assets/celular-a1.js", "/assets/celular-a1.css", "/assets/comun-c3.js"} {
		if !strings.Contains(base, a) {
			t.Errorf("falta %s en la caché", a)
		}
	}
	for _, a := range []string{"index-b2", "index.html"} {
		if strings.Contains(base, a) {
			t.Errorf("la caché trae lo de la caja: %s", a)
		}
	}
	if sw(t, compilada()) != base {
		t.Error("el mismo contenido da otro sw.js")
	}
	con := func(nombre, contenido string) string {
		a := maps.Clone(compilada())
		a[nombre] = &fstest.MapFile{Data: []byte(contenido)}
		return sw(t, a)
	}
	for nombre, contenido := range map[string]string{"assets/comun-c3.js": "comun();", "celular.html": "<html>APP-CELULAR </html>"} {
		if con(nombre, contenido) == base {
			t.Errorf("cambió %s y la caché se llama igual", nombre)
		}
	}
	if con("assets/index-b2.js", "caja();") != base {
		t.Error("un cambio de la caja cambia la caché del celular")
	}
}

// La app pide activar la versión en espera con {tipo:'activar'} (actualizacion.ts).
func TestServiceWorker_Activar(t *testing.T) {
	if js := sw(t, compilada()); !strings.Contains(js, "e.data?.tipo === 'activar'") || !strings.Contains(js, "self.skipWaiting()") {
		t.Errorf("sw.js no atiende {tipo:'activar'}:\n%s", js)
	}
}

// arnes carga sw.js con un «self» falso y dice qué pedidos intercepta.
const arnes = `
const vm = require('vm'), fs = require('fs')
const oyentes = {}
const nada = () => Promise.resolve(undefined)
const cache = { addAll: nada, add: nada, put: nada, match: nada, keys: () => Promise.resolve([]), delete: nada }
const self = { location: new URL('https://pc.prueba.ts.net/sw.js'), registration: {}, clients: { claim: nada },
  skipWaiting: nada, addEventListener: (t, f) => { oyentes[t] = f } }
const ctx = vm.createContext({ self, URL, Response: class {}, Request: class {}, fetch: nada,
  caches: { open: () => Promise.resolve(cache), match: nada, keys: () => Promise.resolve([]), delete: nada },
  addEventListener: self.addEventListener, location: self.location })
vm.runInContext(fs.readFileSync(process.argv[2], 'utf8'), ctx)
if (!oyentes.fetch) { console.log('SIN_FETCH'); process.exit(0) }
for (const [metodo, ruta] of JSON.parse(process.argv[3])) {
  let toma = false
  oyentes.fetch({ request: { method: metodo, url: 'https://pc.prueba.ts.net' + ruta, mode: ruta === '/' ? 'navigate' : 'cors',
    headers: new Map() }, respondWith: (p) => { toma = true; Promise.resolve(p).catch(() => {}) }, waitUntil: () => {} })
  console.log(metodo + ' ' + ruta + ' ' + (toma ? 'TOMA' : 'PASA'))
}
`

// El service worker nunca toca /api, /ws ni lo que no sea GET. Se ejecuta con node (sin red).
func TestServiceWorker_NoTocaLaAPI(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("sin node")
	}
	dir := t.TempDir()
	for nombre, c := range map[string]string{"sw.js": sw(t, compilada()), "arnes.cjs": arnes} {
		if err := os.WriteFile(filepath.Join(dir, nombre), []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	pedidos := `[["GET","/"],["GET","/assets/celular-a1.js"],["GET","/api/celular/sesion"],["GET","/api/celular/personas"],
		["GET","/ws"],["POST","/api/celular/vincular"],["POST","/"],["PUT","/assets/celular-a1.js"]]`
	out, err := exec.CommandContext(t.Context(), node, filepath.Join(dir, "arnes.cjs"), filepath.Join(dir, "sw.js"), pedidos).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	quiero := "GET / TOMA\nGET /assets/celular-a1.js TOMA\nGET /api/celular/sesion PASA\nGET /api/celular/personas PASA\n" +
		"GET /ws PASA\nPOST /api/celular/vincular PASA\nPOST / PASA\nPUT /assets/celular-a1.js PASA\n"
	if string(out) != quiero {
		t.Errorf("sw.js:\n%s\nquiero:\n%s", out, quiero)
	}
}

// arnesVida dispara install, activate, message y fetch de sw.js con cachés falsas y cuenta lo que hizo.
const arnesVida = `
const vm = require('vm'), fs = require('fs')
const origen = 'https://pc.prueba.ts.net'
const oyentes = {}, almacenes = new Map()
let hechos = []
const abrir = (n) => {
  if (!almacenes.has(n)) almacenes.set(n, new Map())
  const m = almacenes.get(n)
  return Promise.resolve({
    addAll: async (l) => { for (const r of l) m.set(r, 'guardado ' + r); hechos.push('addAll ' + n + ' ' + l.join(',')) },
    add: async (r) => { m.set(r, 'guardado ' + r); hechos.push('add ' + r) },
    put: async (r) => { hechos.push('put ' + (r.url || r)) },
    match: async (r) => m.get(r),
  })
}
const caches = { open: abrir, keys: async () => [...almacenes.keys()],
  delete: async (n) => { await null; almacenes.delete(n); hechos.push('borra ' + n); return true },
  match: async () => undefined }
const self = { location: new URL(origen + '/sw.js'), registration: {},
  clients: { claim: async () => { hechos.push('claim') } },
  skipWaiting: async () => { hechos.push('skipWaiting') }, addEventListener: (t, f) => { oyentes[t] = f } }
const fetch = async (r) => { hechos.push('red ' + r.url); return 'de la red' }
const ctx = vm.createContext({ self, URL, caches, fetch, location: self.location, addEventListener: self.addEventListener })
vm.runInContext(fs.readFileSync(process.argv[2], 'utf8'), ctx)

const disparar = async (tipo, datos) => {
  let espera, respuesta
  oyentes[tipo]({ ...datos, waitUntil: (p) => { espera = p }, respondWith: (p) => { respuesta = p } })
  await espera
  return respuesta === undefined ? undefined : await respuesta
}
const tomar = () => { const h = hechos; hechos = []; return h }

;(async () => {
  const sale = {}
  await disparar('install', {})
  sale.install = tomar()
  const propia = [...almacenes.keys()][0]
  sale.propia = propia
  for (const n of ['pos-celular-vieja', 'pos-celular-otra', 'otra-app', 'x-pos-celular-ajena']) await abrir(n)
  await disparar('activate', {})
  sale.activate = tomar()
  sale.quedan = [...almacenes.keys()].sort()
  sale.message = {}
  for (const data of [{ tipo: 'activar' }, { tipo: 'otro' }, {}, null, 'activar']) {
    await disparar('message', { data })
    sale.message[JSON.stringify(data)] = tomar()
  }
  almacenes.get(propia).delete('/assets/comun-c3.js')
  sale.fetch = []
  for (const [method, url] of JSON.parse(process.argv[3])) {
    const respuesta = await disparar('fetch', { request: { method, url: new URL(url, origen).href } })
    sale.fetch.push({ pedido: method + ' ' + url, respuesta: respuesta ?? '', hechos: tomar() })
  }
  console.log(JSON.stringify(sale))
})().catch((e) => { console.error(e); process.exit(1) })
`

type vidaSW struct {
	Install  []string            `json:"install"`
	Propia   string              `json:"propia"`
	Activate []string            `json:"activate"`
	Quedan   []string            `json:"quedan"`
	Message  map[string][]string `json:"message"`
	Fetch    []struct {
		Pedido    string   `json:"pedido"`
		Respuesta string   `json:"respuesta"`
		Hechos    []string `json:"hechos"`
	} `json:"fetch"`
}

func vivirSW(t *testing.T, pedidos string) vidaSW {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("sin node")
	}
	dir := t.TempDir()
	for nombre, c := range map[string]string{"sw.js": sw(t, compilada()), "arnes.cjs": arnesVida} {
		if err := os.WriteFile(filepath.Join(dir, nombre), []byte(c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, err := exec.CommandContext(t.Context(), node, filepath.Join(dir, "arnes.cjs"), filepath.Join(dir, "sw.js"), pedidos).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	var v vidaSW
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatalf("salida de node: %v\n%s", err, out)
	}
	return v
}

// RF-23: al instalarse guarda exactamente los archivos de la app y espera; no reemplaza solo a la versión en uso.
func TestServiceWorker_Instalar(t *testing.T) {
	v := vivirSW(t, `[]`)
	if !strings.HasPrefix(v.Propia, "pos-celular-") {
		t.Errorf("caché = %q", v.Propia)
	}
	quiero := []string{"addAll " + v.Propia + " /,/assets/celular-a1.css,/assets/celular-a1.js,/assets/comun-c3.js," +
		"/celular/icono-192.png,/celular/icono-512.png,/celular/icono-maskable-512.png,/celular/manifest.webmanifest"}
	if !slices.Equal(v.Install, quiero) {
		t.Errorf("install = %q\nquiero %q", v.Install, quiero)
	}
}

// Al activarse borra solo las cachés viejas de la app y después toma las pantallas abiertas.
func TestServiceWorker_Activado(t *testing.T) {
	v := vivirSW(t, `[]`)
	quiero := []string{"borra pos-celular-vieja", "borra pos-celular-otra", "claim"}
	if !slices.Equal(v.Activate, quiero) {
		t.Errorf("activate = %q, quiero %q", v.Activate, quiero)
	}
	quedan := []string{"otra-app", v.Propia, "x-pos-celular-ajena"}
	slices.Sort(quedan)
	if !slices.Equal(v.Quedan, quedan) {
		t.Errorf("quedan = %q, quiero %q", v.Quedan, quedan)
	}
}

// Solo {tipo:'activar'} hace que la versión en espera tome el lugar.
func TestServiceWorker_Mensajes(t *testing.T) {
	v := vivirSW(t, `[]`)
	if len(v.Message) != 5 {
		t.Fatalf("mensajes = %v", v.Message)
	}
	for data, hechos := range v.Message {
		quiero := []string{}
		if data == `{"tipo":"activar"}` {
			quiero = []string{"skipWaiting"}
		}
		if !slices.Equal(hechos, quiero) {
			t.Errorf("message %s = %q, quiero %q", data, hechos, quiero)
		}
	}
}

// Sirve de la caché y va a la red solo si falta; /api, /ws, otro origen y lo que no es GET ni los toca.
func TestServiceWorker_CacheYRed(t *testing.T) {
	v := vivirSW(t, `[["GET","/"],["GET","/assets/celular-a1.js"],["GET","/celular/icono-192.png?v=2"],["GET","/assets/comun-c3.js"],
		["GET","/api/celular/sesion"],["GET","/ws"],["GET","/assets/index-b2.js"],["GET","https://otro.prueba/assets/celular-a1.js"],
		["GET","https://otro.prueba/"],["POST","/"],["PUT","/assets/celular-a1.js"],["DELETE","/assets/celular-a1.js"],["HEAD","/"]]`)
	red := "red https://pc.prueba.ts.net/assets/comun-c3.js"
	quiero := map[string][2]string{
		"GET /":                          {"guardado /", ""},
		"GET /assets/celular-a1.js":      {"guardado /assets/celular-a1.js", ""},
		"GET /celular/icono-192.png?v=2": {"guardado /celular/icono-192.png", ""},
		"GET /assets/comun-c3.js":        {"de la red", red},
	}
	if len(v.Fetch) != 13 {
		t.Fatalf("pedidos = %d", len(v.Fetch))
	}
	for _, f := range v.Fetch {
		q := quiero[f.Pedido] // los que no están: ni respuesta ni red
		if f.Respuesta != q[0] || strings.Join(f.Hechos, ";") != q[1] {
			t.Errorf("%s = %q %q, quiero %q %q", f.Pedido, f.Respuesta, f.Hechos, q[0], q[1])
		}
	}
}
