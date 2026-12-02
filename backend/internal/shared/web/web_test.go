// S5 / 10.1 (el backend sirve la interfaz compilada: un solo binario),
// RNF-04 y offline primero (CSP solo mismo origen; sin CDN). Plan T-PC1-08
// (a), "Frontend servido por el backend": GET /{$} (index.html, no-cache) y
// GET /assets/ (immutable); CSP, nosniff, no-referrer; sin index.html → 503
// "Falta compilar la interfaz". fstest.MapFS: sin compilar Vite. T-PC1-08 (a).
//
// Contrato que asumen estas pruebas:
//
//	// Interfaz devuelve los archivos embebidos (//go:embed all:interfaz), con
//	// la carpeta interfaz/ como raíz.
//	func Interfaz() fs.FS
//	// Rutas registra GET /{$} y GET /assets/ sobre archivos; addr es la
//	// dirección real del listener (para connect-src ws://<addr>).
//	func Rutas(archivos fs.FS, addr string) servidor.Registrador
package web_test

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/web"
)

const addr = "127.0.0.1:7070"

const cspQuiero = "default-src 'self'; connect-src 'self' ws://127.0.0.1:7070; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"

const indexHTML = `<!doctype html><html><head><script type="module" src="/assets/index-abc123.js"></script></head><body><div id="app"></div></body></html>`

func interfazFalsa() fstest.MapFS {
	return fstest.MapFS{
		"index.html":              {Data: []byte(indexHTML)},
		"assets/index-abc123.js":  {Data: []byte("console.log('pos')")},
		"assets/index-abc123.css": {Data: []byte("body{margin:0}")},
		"assets/logo.svg":         {Data: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)},
		"secreto.txt":             {Data: []byte("NO-SE-SIRVE-FUERA-DE-ASSETS")},
		".gitkeep":                {Data: nil},
	}
}

func manejador(archivos fs.FS) http.Handler {
	return servidor.NuevoMux("v-prueba", web.Rutas(archivos, addr))
}

func pedir(t *testing.T, h http.Handler, metodo, ruta string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, "http://"+addr+ruta, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// revisarSeguridad: CSP exacta del plan, nosniff y no-referrer.
func revisarSeguridad(t *testing.T, ruta string, w *httptest.ResponseRecorder) {
	t.Helper()
	if got := w.Header().Get("Content-Security-Policy"); got != cspQuiero {
		t.Errorf("%s: CSP = %q; quiero %q", ruta, got, cspQuiero)
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("%s: X-Content-Type-Options = %q; quiero nosniff", ruta, got)
	}
	if got := w.Header().Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("%s: Referrer-Policy = %q; quiero no-referrer", ruta, got)
	}
}

// make build sin compilar la interfaz: GET / responde 503 con el aviso.
func TestWeb_SinInterfaz503(t *testing.T) {
	for nombre, archivos := range map[string]fs.FS{
		"vacía":        fstest.MapFS{},
		"solo gitkeep": fstest.MapFS{".gitkeep": {}},
	} {
		t.Run(nombre, func(t *testing.T) {
			w := pedir(t, manejador(archivos), "GET", "/")
			if w.Code != http.StatusServiceUnavailable {
				t.Fatalf("GET / = %d; quiero 503", w.Code)
			}
			if !strings.Contains(w.Body.String(), "Falta compilar la interfaz") {
				t.Errorf("cuerpo = %q; quiero el aviso \"Falta compilar la interfaz\"", w.Body.String())
			}
		})
	}
	// Lo embebido en un go build sin frontend (solo .gitkeep) también es un FS válido.
	if web.Interfaz() == nil {
		t.Fatal("Interfaz() = nil")
	}
	if _, err := fs.Stat(web.Interfaz(), "assets/../../web.go"); err == nil {
		t.Error("Interfaz() deja leer fuera de la carpeta interfaz/")
	}
}

// S5, seguridad: index.html sin caché, /assets/* inmutables con el tipo
// MIME correcto, y las cabeceras de seguridad en los dos.
func TestWeb_IndexYAssets(t *testing.T) {
	h := manejador(interfazFalsa())

	w := pedir(t, h, "GET", "/")
	if w.Code != 200 || w.Body.String() != indexHTML {
		t.Fatalf("GET / = %d %q; quiero 200 con index.html", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("GET /: Content-Type = %q; quiero text/html", ct)
	}
	if cc := w.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("GET /: Cache-Control = %q; quiero no-cache", cc)
	}
	revisarSeguridad(t, "/", w)

	assets := []struct{ ruta, tipo, cuerpo string }{
		{"/assets/index-abc123.js", "text/javascript", "console.log('pos')"},
		{"/assets/index-abc123.css", "text/css", "body{margin:0}"},
		{"/assets/logo.svg", "image/svg+xml", `<svg xmlns="http://www.w3.org/2000/svg"></svg>`},
	}
	for _, a := range assets {
		w := pedir(t, h, "GET", a.ruta)
		if w.Code != 200 || w.Body.String() != a.cuerpo {
			t.Errorf("GET %s = %d %q", a.ruta, w.Code, w.Body.String())
			continue
		}
		if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, a.tipo) {
			t.Errorf("GET %s: Content-Type = %q; quiero %s", a.ruta, ct, a.tipo)
		}
		if cc := w.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") || !strings.Contains(cc, "max-age=") {
			t.Errorf("GET %s: Cache-Control = %q; quiero max-age e immutable", a.ruta, cc)
		}
		revisarSeguridad(t, a.ruta, w)
	}

	// La CSP usa la dirección real (otro puerto en e2e).
	w = pedir(t, servidor.NuevoMux("v", web.Rutas(interfazFalsa(), "127.0.0.1:7171")), "GET", "/")
	if got := w.Header().Get("Content-Security-Policy"); !strings.Contains(got, "connect-src 'self' ws://127.0.0.1:7171;") {
		t.Errorf("CSP con 127.0.0.1:7171 = %q", got)
	}
}

// Seguridad: sin listado de carpeta, sin salir de assets/, sin servir otros
// archivos de la raíz, solo GET.
func TestWeb_RutasRaras(t *testing.T) {
	h := manejador(interfazFalsa())
	noEncontradas := []string{
		"/assets/", "/assets", "/assets/no-existe.js", "/no-existe", "/secreto.txt",
		"/index.html/", "/.gitkeep", "/assets/.gitkeep/x",
	}
	for _, ruta := range noEncontradas {
		w := pedir(t, h, "GET", ruta)
		if w.Code == 200 {
			t.Errorf("GET %s = 200 %q; quiero 404 (o redirección), nunca contenido", ruta, w.Body.String())
		}
		if b := w.Body.String(); strings.Contains(b, "index-abc123") || strings.Contains(b, "NO-SE-SIRVE") || strings.Contains(b, "<pre>") {
			t.Errorf("GET %s filtró contenido o un listado: %q", ruta, w.Body.String())
		}
	}
	if w := pedir(t, h, "GET", "/assets/"); w.Code != http.StatusNotFound {
		t.Errorf("GET /assets/ = %d; quiero 404 (sin listado)", w.Code)
	}
	if w := pedir(t, h, "GET", "/no-existe"); w.Code != http.StatusNotFound {
		t.Errorf("GET /no-existe = %d; quiero 404", w.Code)
	}

	// Saltos hacia arriba, crudos o codificados: nunca el contenido de otro archivo.
	for _, ruta := range []string{
		"/assets/../secreto.txt", "/assets/%2e%2e/secreto.txt", "/assets/%2E%2E%2Fsecreto.txt",
		"/assets/..%2fsecreto.txt", "/assets//../secreto.txt", "/assets/../../web.go",
	} {
		w := pedir(t, h, "GET", ruta)
		if w.Code == 200 || strings.Contains(w.Body.String(), "NO-SE-SIRVE") || strings.Contains(w.Body.String(), "package web") {
			t.Errorf("GET %s = %d %q; quiero 404/400/redirección sin contenido", ruta, w.Code, w.Body.String())
		}
	}

	for _, m := range []string{"POST", "PUT", "DELETE"} {
		if w := pedir(t, h, m, "/"); w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s / = %d; quiero 405", m, w.Code)
		}
		if w := pedir(t, h, m, "/assets/index-abc123.js"); w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s /assets/… = %d; quiero 405", m, w.Code)
		}
	}
}
