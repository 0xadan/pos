// Package web sirve la interfaz compilada (Vite) embebida en el binario
// (S5, 10.1; T-PC1-08): GET / (index.html) y GET /assets/*, con CSP de
// mismo origen y caché. make build copia frontend/dist/ a interfaz/; sin
// compilar, GET / responde 503.
package web

import (
	"bytes"
	"embed"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"time"

	"pos/backend/internal/shared/servidor"
)

//go:embed all:interfaz
var embebida embed.FS

// Interfaz devuelve los archivos embebidos con la carpeta interfaz/ como raíz.
func Interfaz() fs.FS {
	sub, err := fs.Sub(embebida, "interfaz")
	if err != nil { // no pasa: "interfaz" es un nombre válido y fijo
		panic(err)
	}
	return sub
}

const (
	archivoIndex   = "index.html"
	carpetaAssets  = "assets"
	cacheIndex     = "no-cache"
	tipoWasm       = "application/wasm"
	cacheAssets    = "public, max-age=31536000, immutable"
	msjSinInterfaz = "Falta compilar la interfaz. Corré make build."
)

// Rutas registra GET /{$} y GET /assets/ sobre archivos. addr es la
// dirección real del listener (para connect-src ws://<addr>).
func Rutas(archivos fs.FS, addr string) servidor.Registrador {
	s := nuevoSitio(archivos, archivoIndex, "ws://"+addr)
	return s.registrar
}

func nuevoSitio(archivos fs.FS, inicio, conexion string) *sitio {
	return sitioCon(archivos, inicio, "default-src 'self'; ", conexion)
}

// sitioCon arma la CSP: base son las primeras directivas.
func sitioCon(archivos fs.FS, inicio, base, conexion string) *sitio {
	csp := base + "connect-src 'self' " + conexion +
		"; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"
	return &sitio{archivos: archivos, inicio: inicio, csp: csp}
}

type sitio struct {
	archivos fs.FS
	inicio   string // el HTML de «/»: la caja o la app del celular
	csp      string
}

// registrar suma GET /{$} y GET /assets/, comunes a las dos entradas.
func (s *sitio) registrar(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", s.index)
	mux.HandleFunc("GET /assets/", s.asset)
}

func (s *sitio) cabeceras(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", s.csp)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
}

func (s *sitio) index(w http.ResponseWriter, r *http.Request) {
	s.cabeceras(w)
	b, err := fs.ReadFile(s.archivos, s.inicio)
	if err != nil {
		sinCompilar(w)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", cacheIndex)
	http.ServeContent(w, r, s.inicio, time.Time{}, bytes.NewReader(b))
}

func sinCompilar(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusServiceUnavailable)
	_, _ = w.Write([]byte(msjSinInterfaz + "\n"))
}

// asset sirve un archivo de assets/. Sin listados, sin salir de la carpeta.
func (s *sitio) asset(w http.ResponseWriter, r *http.Request) {
	s.cabeceras(w)
	nombre := strings.TrimPrefix(r.URL.Path, "/"+carpetaAssets+"/")
	if nombre == "" || !fs.ValidPath(nombre) || strings.Contains(nombre, "\\") {
		http.NotFound(w, r)
		return
	}
	ruta := carpetaAssets + "/" + nombre
	info, err := fs.Stat(s.archivos, ruta)
	if err != nil || !info.Mode().IsRegular() || strings.HasPrefix(path.Base(ruta), ".") {
		http.NotFound(w, r)
		return
	}
	b, err := fs.ReadFile(s.archivos, ruta)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	tipo := mime.TypeByExtension(path.Ext(ruta))
	switch {
	case path.Ext(ruta) == ".wasm":
		tipo = tipoWasm // sin este tipo el navegador no lo compila
	case tipo == "":
		tipo = "application/octet-stream"
	}
	w.Header().Set("Content-Type", tipo)
	w.Header().Set("Cache-Control", cacheAssets)
	http.ServeContent(w, r, nombre, time.Time{}, bytes.NewReader(b))
}
