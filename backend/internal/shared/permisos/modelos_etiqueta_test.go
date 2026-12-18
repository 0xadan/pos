// RF-15 CP-76, D4 (T-PC6-21, tanda 2): permisos de los modelos de etiqueta, sin PIN ni auditoría.
// El Cajero lista y ve modelos, pide los datos de las etiquetas e imprime con un modelo;
// subir, validar, eliminar, predeterminar, probar y los datos de un producto son del Dueño.
// El 403 sale antes de leer el cuerpo (A5).
package permisos_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/sesion"
)

var rutasModelosDelCajero = []string{
	"GET /api/etiquetas/modelos",
	"GET /api/etiquetas/modelos/{id}",
	"GET /api/etiquetas/datos",
	"POST /api/etiquetas/imprimir-modelo",
}

var rutasModelosSoloDueno = []string{
	"POST /api/etiquetas/modelos/validar",
	"POST /api/etiquetas/modelos",
	"POST /api/etiquetas/modelos/{id}/predeterminado",
	"POST /api/etiquetas/modelos/{id}/baja",
	"POST /api/etiquetas/modelos/{id}/prueba",
	"POST /api/etiquetas/modelos/prueba",
	"GET /api/productos/{id}/etiqueta",
}

func muxModelos(leido *string) *muxPrueba {
	m := nuevoMux()
	for _, p := range append(append([]string{}, rutasModelosDelCajero...), rutasModelosSoloDueno...) {
		m.mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			*leido += string(b)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
	}
	return m
}

func TestPermisos_ModelosEtiqueta_CajeroPermitido(t *testing.T) {
	var leido string
	m := muxModelos(&leido)
	for _, p := range rutasModelosDelCajero {
		if !permisosPermitidas(p) {
			t.Errorf("%s tiene que estar en Permitidas (y no en Vedadas)", p)
		}
		metodo, ruta := concreta(p)
		for nombre, op := range map[string]operador.Operador{"Cajero": cajero, "Dueño": dueno} {
			if w := m.pedir(t, op, metodo, ruta, `{"x":1}`, true); w.Code != 200 {
				t.Errorf("%s %s: %d %s; quiero 200", nombre, p, w.Code, w.Body.String())
			}
		}
	}
}

func TestPermisos_ModelosEtiqueta_SoloDueno(t *testing.T) {
	var leido string
	m := muxModelos(&leido)
	for _, p := range rutasModelosSoloDueno {
		if !permisosVedadas(p) {
			t.Errorf("%s tiene que estar vedada al Cajero (y no en Permitidas)", p)
		}
		metodo, ruta := concreta(p)
		leido = ""
		w := m.pedir(t, cajero, metodo, ruta, `{"svg":"<svg/>","secreto":"no-leer"}`, true)
		if w.Code != 403 || codigoError(w) != "sin_permiso" || !strings.Contains(w.Body.String(), "Esto lo puede hacer solo el Dueño.") {
			t.Errorf("Cajero %s: %d %s; quiero 403 sin_permiso", p, w.Code, w.Body.String())
		}
		if leido != "" {
			t.Errorf("Cajero %s: el manejador leyó el cuerpo %q; el 403 sale antes", p, leido)
		}
		if w := m.pedir(t, dueno, metodo, ruta, `{"svg":"<svg/>"}`, true); w.Code != 200 {
			t.Errorf("Dueño %s: %d; quiero 200", p, w.Code)
		}
	}
}

// El filtro no debe tragarse el cuerpo antes de decidir: pedido directo con un lector que cuenta lecturas.
type lectorContado struct{ leyo bool }

func (l *lectorContado) Read([]byte) (int, error) { l.leyo = true; return 0, io.EOF }

func TestPermisos_ModelosEtiqueta_NoLeeElCuerpoDelCajero(t *testing.T) {
	m := nuevoMux()
	m.mux.HandleFunc("POST /api/etiquetas/modelos/validar", func(w http.ResponseWriter, r *http.Request) { _, _ = io.ReadAll(r.Body) })
	h := permisos.Aplicar(usuariosFalso{cajero}, m.mux)
	l := &lectorContado{}
	r := httptest.NewRequestWithContext(t.Context(), "POST", "/api/etiquetas/modelos/validar", l)
	r = r.WithContext(sesion.ConDispositivo(r.Context(), sesion.Dispositivo{ID: 7, Nombre: "Caja PC", Tipo: "CAJA"}))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 403 || l.leyo {
		t.Errorf("código %d, cuerpo leído %v; quiero 403 sin leer el cuerpo", w.Code, l.leyo)
	}
}
