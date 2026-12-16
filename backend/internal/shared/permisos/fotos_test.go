// RF-56 y ADR 0052 (plan T-PC5-04, H5): las 4 rutas de fotos las puede usar el
// Cajero igual que PUT /api/productos/{id}: están en Permitidas (no en
// Vedadas) y el filtro del Cajero no rompe ni el cuerpo binario de la subida
// ni la imagen de la respuesta.
package permisos_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/sesion"
)

var rutasFoto = []string{
	"POST /api/productos/{id}/foto",
	"GET /api/productos/{id}/foto",
	"DELETE /api/productos/{id}/foto",
}

// rutaQuitarFondo: desde T-PC6-13 solo el Dueño (RF-56, RN-24).
const rutaQuitarFondo = "POST /api/productos/{id}/foto/quitar-fondo"

// RF-56 H5 y T-PC6-13: subir, ver y borrar la foto son del Cajero; quitar el fondo, vedada.
func TestFotosPermitidasAlCajero(t *testing.T) {
	if permisos.Permitidas[rutaQuitarFondo] || !permisos.Vedadas[rutaQuitarFondo] {
		t.Errorf("%q tiene que estar en Vedadas y no en Permitidas", rutaQuitarFondo)
	}
	for _, p := range rutasFoto {
		if !permisos.Permitidas[p] {
			t.Errorf("%q no está en permisos.Permitidas", p)
		}
		if permisos.Vedadas[p] {
			t.Errorf("%q está en permisos.Vedadas; el Cajero puede subir fotos", p)
		}
	}
}

// RF-56 H5: el Cajero sube una foto binaria (chica y mayor que MaxCuerpo) y la
// ve; el manejador recibe los bytes intactos y la imagen sale sin tocar.
func TestFotosCajeroBinarioIntacto(t *testing.T) {
	var visto []byte
	imagen := append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, bytes.Repeat([]byte{0x00, 0xFF, 0x7B, 0x22}, 100)...)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/productos/{id}/foto", func(w http.ResponseWriter, r *http.Request) {
		visto, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"foto_url":"/api/productos/1/foto?v=ab12cd34ef567890","formato":"png","ancho":10,"alto":10}`))
	})
	mux.HandleFunc("GET /api/productos/{id}/foto", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(imagen)
	})
	mux.HandleFunc("DELETE /api/productos/{id}/foto", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	mux.HandleFunc("POST /api/productos/{id}/foto/quitar-fondo", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"foto_url":"/api/productos/1/foto?v=ab12cd34ef567890","formato":"png","ancho":10,"alto":10}`))
	})

	pedir := func(metodo, ruta string, cuerpo []byte) *httptest.ResponseRecorder {
		h := permisos.Aplicar(usuariosFalso{cajero}, mux)
		r := httptest.NewRequestWithContext(t.Context(), metodo, ruta, bytes.NewReader(cuerpo))
		r = r.WithContext(sesion.ConDispositivo(r.Context(), sesion.Dispositivo{ID: 7, Nombre: "Caja PC", Tipo: "CAJA"}))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	for nombre, cuerpo := range map[string][]byte{
		"chica":                  imagen,
		"mayor que el tope JSON": bytes.Repeat(imagen, 400), // ~160 KB
	} {
		visto = nil
		if w := pedir("POST", "/api/productos/1/foto", cuerpo); w.Code != 200 {
			t.Errorf("Cajero POST foto %s: %d %s", nombre, w.Code, w.Body)
		}
		if !bytes.Equal(visto, cuerpo) {
			t.Errorf("Cajero POST foto %s: el manejador vio %d bytes; quiero %d intactos", nombre, len(visto), len(cuerpo))
		}
	}
	w := pedir("GET", "/api/productos/1/foto", nil)
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), imagen) || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("Cajero GET foto: %d %q (%d bytes); quiero la imagen intacta", w.Code, w.Header().Get("Content-Type"), w.Body.Len())
	}
	if w := pedir("DELETE", "/api/productos/1/foto", nil); w.Code != 204 {
		t.Errorf("Cajero DELETE foto: %d", w.Code)
	}
	if w := pedir("POST", "/api/productos/1/foto/quitar-fondo", nil); w.Code != 403 || !bytes.Contains(w.Body.Bytes(), []byte("sin_permiso")) {
		t.Errorf("Cajero quitar-fondo: %d %s; quiero 403 sin_permiso", w.Code, w.Body)
	}
}
