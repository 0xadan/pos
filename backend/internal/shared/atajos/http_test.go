// GET /api/caja/teclado: RF-27 (la caja lee el mapa de atajos vigente; toda
// función de la PC está expuesta por API) y documento maestro 10.5
// (lector_umbral_ms). Solo lectura, montada bajo servidor.ProtegerOrigen y
// sesion.Exigir (RNF-04, ADR 0003, ADR 0010). Plan T-PC1-11, "API".
// Integración con httptest, sin base. T-PC1-11.
//
// Contrato que asumen estas pruebas (backend/internal/shared/atajos):
//
//	func Rutas(m Mapa, umbralMs int, logger *slog.Logger) servidor.Registrador // nil logger = slog.Default()
//
// Respuesta 200 (application/json):
//
//	{"lector_umbral_ms": 50,
//	 "atajos": [{"accion","tecla","modo","descripcion","etapa","tema","corto"}, …],  // orden del catálogo
//	 "temas": ["venta","cobro_panel","turno_dinero","otros"],  // columnas de la ayuda H (T-DIS-04)
//	 "fijas": […], "eliminadas": […], "reservadas": […], "bloqueadas": […]}
//
// Sin sesión: 401 sin_sesion. Host u Origin ajenos: 403. Otro método: 405.
package atajos_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"pos/backend/internal/shared/atajos"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

const (
	hostPropio = "example.com" // el Host de httptest.NewRequest
	tokenCaja  = "token-de-caja-pc"
	rutaTec    = "/api/caja/teclado"
)

// verificador hace de sesion.Servicio: solo tokenCaja es «Caja PC».
type verificador struct{}

func (verificador) Verificar(_ context.Context, tok registro.Secreto) (sesion.Dispositivo, error) {
	if tok == tokenCaja {
		return sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}, nil
	}
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

func manejador(m atajos.Mapa, umbral int) http.Handler {
	mux := servidor.NuevoMux("v-prueba", atajos.Rutas(func() (atajos.Mapa, int) { return m, umbral }, nil))
	return servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, nil), nil)
}

type respuestaTeclado struct {
	LectorUmbralMs *int `json:"lector_umbral_ms"`
	Atajos         []struct {
		Accion      string `json:"accion"`
		Tecla       string `json:"tecla"`
		Modo        string `json:"modo"`
		Descripcion string `json:"descripcion"`
		Etapa       string `json:"etapa"`
		Tema        string `json:"tema"`
		Corto       string `json:"corto"`
	} `json:"atajos"`
	Temas      []string `json:"temas"`
	Fijas      []string `json:"fijas"`
	Eliminadas []string `json:"eliminadas"`
	Reservadas []string `json:"reservadas"`
	Bloqueadas []string `json:"bloqueadas"`
}

func pedir(t *testing.T, h http.Handler, metodo string, cookie bool, cab map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, rutaTec, nil)
	if cookie {
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenCaja})
	}
	for k, v := range cab {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func decodificar(t *testing.T, w *httptest.ResponseRecorder) respuestaTeclado {
	t.Helper()
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s = %d %s; quiero 200", rutaTec, w.Code, w.Body.String())
	}
	if mt, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type")); mt != "application/json" {
		t.Errorf("Content-Type %q; quiero application/json", w.Header().Get("Content-Type"))
	}
	dec := json.NewDecoder(bytes.NewReader(w.Body.Bytes()))
	dec.DisallowUnknownFields()
	var r respuestaTeclado
	if err := dec.Decode(&r); err != nil {
		t.Fatalf("cuerpo %s: %v", w.Body.String(), err)
	}
	return r
}

// RF-27 10.5: forma completa con el mapa por defecto y el umbral de 50 ms.
func TestRutaTeclado_Forma(t *testing.T) {
	v := leerVector(t)
	r := decodificar(t, pedir(t, manejador(atajos.PorDefecto(), 50), http.MethodGet, true, nil))

	if r.LectorUmbralMs == nil || *r.LectorUmbralMs != 50 {
		t.Errorf("lector_umbral_ms = %v; quiero 50", r.LectorUmbralMs)
	}
	if len(r.Atajos) != len(v.Acciones) {
		t.Fatalf("atajos = %d; quiero %d", len(r.Atajos), len(v.Acciones))
	}
	for i, q := range v.Acciones {
		g := r.Atajos[i]
		if g.Accion != q.Accion || g.Tecla != q.Tecla || g.Modo != q.Modo || g.Descripcion != q.Descripcion || g.Etapa != q.Etapa ||
			g.Tema != q.Tema || g.Corto != q.Corto {
			t.Errorf("atajos[%d] = %+v; quiero %+v", i, g, q)
		}
	}
	if !slices.Equal(r.Temas, []string{"venta", "cobro_panel", "turno_dinero", "otros"}) {
		t.Errorf("temas = %v; quiero las 4 columnas del lienzo Ayuda en orden", r.Temas)
	}
	if !slices.Equal(ordenadas(r.Fijas), ordenadas(v.Fijas)) {
		t.Errorf("fijas = %v; quiero %v", r.Fijas, v.Fijas)
	}
	if !slices.Equal(ordenadas(r.Eliminadas), ordenadas(v.Eliminadas)) {
		t.Errorf("eliminadas = %v; quiero %v", r.Eliminadas, v.Eliminadas)
	}
	if !slices.Equal(ordenadas(r.Reservadas), ordenadas(v.Reservadas)) {
		t.Errorf("reservadas = %v; quiero %v", r.Reservadas, v.Reservadas)
	}
	if !slices.Equal(ordenadas(r.Bloqueadas), ordenadas(atajos.Bloqueadas())) {
		t.Errorf("bloqueadas = %v; quiero %v", r.Bloqueadas, atajos.Bloqueadas())
	}
}

// RF-27 10.5: la respuesta refleja el mapa cargado y el umbral recibidos.
func TestRutaTeclado_MapaYUmbralVigentes(t *testing.T) {
	m, err := atajos.Cargar(archivoAtajos(t, conTeclas(t, map[string]any{"retiro": "Alt+R"})))
	if err != nil {
		t.Fatal(err)
	}
	r := decodificar(t, pedir(t, manejador(m, 37), http.MethodGet, true, nil))
	if r.LectorUmbralMs == nil || *r.LectorUmbralMs != 37 {
		t.Errorf("lector_umbral_ms = %v; quiero 37", r.LectorUmbralMs)
	}
	var tecla string
	for _, a := range r.Atajos {
		if a.Accion == "retiro" {
			tecla = a.Tecla
		}
	}
	if tecla != "Alt+R" {
		t.Errorf("retiro = %q; quiero Alt+R", tecla)
	}
}

// RNF-04 ADR 0010: sin cookie, 401 sin_sesion.
func TestRutaTeclado_ExigeSesion(t *testing.T) {
	w := pedir(t, manejador(atajos.PorDefecto(), 50), http.MethodGet, false, nil)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("sin cookie = %d %s; quiero 401", w.Code, w.Body.String())
	}
	var e struct {
		Error struct {
			Codigo string `json:"codigo"`
		} `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil || e.Error.Codigo != "sin_sesion" {
		t.Errorf("cuerpo %s; quiero error sin_sesion", w.Body.String())
	}
}

// RNF-04 ADR 0003: Host u Origin ajenos dan 403 aunque haya cookie.
func TestRutaTeclado_Origen(t *testing.T) {
	h := manejador(atajos.PorDefecto(), 50)
	for _, cab := range []map[string]string{
		{"Origin": "http://evil.example"},
		{"Host": "evil.example"},
	} {
		if w := pedir(t, h, http.MethodGet, true, cab); w.Code != http.StatusForbidden {
			t.Errorf("GET con %v = %d %s; quiero 403", cab, w.Code, w.Body.String())
		}
	}
	// Con el Origin propio anda.
	if w := pedir(t, h, http.MethodGet, true, map[string]string{"Origin": "http://" + hostPropio}); w.Code != http.StatusOK {
		t.Errorf("GET con Origin propio = %d; quiero 200", w.Code)
	}
}

// RF-27: la ruta es de solo lectura (la edición del mapa es de T-PC1-24).
func TestRutaTeclado_SoloLectura(t *testing.T) {
	h := manejador(atajos.PorDefecto(), 50)
	for _, metodo := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		w := pedir(t, h, metodo, true, map[string]string{"Origin": "http://" + hostPropio})
		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d; quiero 405", metodo, rutaTec, w.Code)
		}
	}
}
