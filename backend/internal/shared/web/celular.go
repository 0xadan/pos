package web

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"slices"
	"strings"
	"text/template"
	"time"

	"pos/backend/internal/shared/servidor"
)

// La app del celular (T-AND1-01): sale del mismo build de Vite, con otra entrada. La sirve solo la entrada de celulares.

const (
	archivoCelular  = "celular.html"
	carpetaCelular  = "celular"
	manifestVite    = ".vite/manifest.json"
	tipoWebManifest = "application/manifest+json"
)

//go:embed sw.js.tmpl
var plantillaSW string

var tmplSW = template.Must(template.New("sw.js").Parse(plantillaSW))

// RutasCelular registra GET /{$} (celular.html), GET /assets/, GET /sw.js y GET /celular/{archivo}. origen es el de la
// entrada de celulares (https://…, o http://127.0.0.1:<puerto> en desarrollo): de él sale el connect-src del WebSocket.
func RutasCelular(archivos fs.FS, origen string) servidor.Registrador {
	// "https://x" → "wss://x"; "http://x" → "ws://x".
	// ADR 0145: solo esta entrada suma 'wasm-unsafe-eval', para el lector de códigos de la cámara.
	s := sitioCon(archivos, archivoCelular, "default-src 'self'; script-src 'self' 'wasm-unsafe-eval'; ",
		"ws"+strings.TrimPrefix(origen, "http"))
	// Los archivos van embebidos en el binario: el service worker se arma una vez.
	sw, errSW := armarSW(archivos)
	return func(mux *http.ServeMux) {
		s.registrar(mux)
		mux.HandleFunc("GET /sw.js", func(w http.ResponseWriter, r *http.Request) {
			s.cabeceras(w)
			if errSW != nil {
				sinCompilar(w)
				return
			}
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Header().Set("Cache-Control", cacheIndex)
			http.ServeContent(w, r, "sw.js", time.Time{}, bytes.NewReader(sw))
		})
		mux.HandleFunc("GET /celular/{archivo}", s.delCelular)
	}
}

// delCelular sirve el manifest y los íconos (carpeta celular/ del build).
func (s *sitio) delCelular(w http.ResponseWriter, r *http.Request) {
	s.cabeceras(w)
	nombre := r.PathValue("archivo")
	if !fs.ValidPath(nombre) || strings.ContainsAny(nombre, `/\`) || strings.HasPrefix(nombre, ".") {
		http.NotFound(w, r)
		return
	}
	ruta := carpetaCelular + "/" + nombre
	b, err := fs.ReadFile(s.archivos, ruta)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	tipo := mime.TypeByExtension(path.Ext(ruta))
	switch {
	case path.Ext(ruta) == ".webmanifest":
		tipo = tipoWebManifest
	case tipo == "":
		tipo = "application/octet-stream"
	}
	w.Header().Set("Content-Type", tipo)
	w.Header().Set("Cache-Control", cacheIndex)
	http.ServeContent(w, r, nombre, time.Time{}, bytes.NewReader(b))
}

// trozo es una entrada del manifest de Vite.
type trozo struct {
	File           string   `json:"file"`
	CSS            []string `json:"css"`
	Assets         []string `json:"assets"`
	Imports        []string `json:"imports"`
	DynamicImports []string `json:"dynamicImports"`
}

// archivosCelular devuelve lo que usa celular.html según el manifest de Vite: nada de la caja.
func archivosCelular(archivos fs.FS) ([]string, error) {
	b, err := fs.ReadFile(archivos, manifestVite)
	if err != nil {
		return nil, fmt.Errorf("leer el manifest de Vite: %w", err)
	}
	var m map[string]trozo
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("leer el manifest de Vite: %w", err)
	}
	if _, hay := m[archivoCelular]; !hay {
		return nil, fmt.Errorf("el manifest de Vite no tiene %s", archivoCelular)
	}
	var out []string
	vistos := map[string]bool{}
	var sumar func(clave string)
	sumar = func(clave string) {
		t, hay := m[clave]
		if !hay || vistos[clave] {
			return
		}
		vistos[clave] = true
		out = append(append(append(out, t.File), t.CSS...), t.Assets...)
		for _, otra := range slices.Concat(t.Imports, t.DynamicImports) {
			sumar(otra)
		}
	}
	sumar(archivoCelular)
	// El manifest de la app y los íconos no pasan por Vite (van de public/).
	fijos, err := fs.Glob(archivos, carpetaCelular+"/*")
	if err != nil {
		return nil, err
	}
	out = append(out, fijos...)
	slices.Sort(out)
	return slices.Compact(out), nil
}

// armarSW arma sw.js: la lista de lo que se guarda y una caché con nombre según el contenido.
func armarSW(archivos fs.FS) ([]byte, error) {
	lista, err := archivosCelular(archivos)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	h.Write([]byte(plantillaSW))
	rutas := []string{"/"}
	for _, a := range append([]string{archivoCelular}, lista...) {
		b, err := fs.ReadFile(archivos, a)
		if err != nil {
			return nil, fmt.Errorf("leer %s: %w", a, err)
		}
		// Nombre y largo delante: dos repartos distintos de los mismos bytes dan otra huella.
		h.Write([]byte(a))
		h.Write(binary.BigEndian.AppendUint64(nil, uint64(len(b))))
		h.Write(b)
		if a != archivoCelular {
			rutas = append(rutas, "/"+a)
		}
	}
	js, err := json.Marshal(rutas)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	err = tmplSW.Execute(&out, map[string]string{"Cache": hex.EncodeToString(h.Sum(nil))[:16], "Archivos": string(js)})
	if err != nil {
		return nil, fmt.Errorf("armar sw.js: %w", err)
	}
	return out.Bytes(), nil
}
