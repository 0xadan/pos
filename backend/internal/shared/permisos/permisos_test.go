// T-PC4-02 tanda 2: permisos del Cajero (rutas vedadas, filtro de costos y
// márgenes; RF-26 PC-4, sección 3, supuestos 2 y 14 del plan).
package permisos_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/sesion"
)

type usuariosFalso struct{ op operador.Operador }

func (u usuariosFalso) OperadorDe(_ context.Context, disp int64) (operador.Operador, error) {
	op := u.op
	op.DispositivoID = disp
	return op, nil
}

var cajero = operador.Operador{UsuarioID: 2, Rol: "CAJERO"}
var dueno = operador.Operador{UsuarioID: 1, Rol: "DUENO"}

// muxPrueba tiene rutas reales (patrones del plan) con manejadores que devuelven
// lo que se les configura y recuerdan el cuerpo y el operador que vieron.
type muxPrueba struct {
	mux         *http.ServeMux
	cuerpoVisto string
	opVisto     operador.Operador
	respuesta   string
	tipo        string
}

func nuevoMux() *muxPrueba {
	m := &muxPrueba{tipo: "application/json"}
	h := func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		m.cuerpoVisto = string(b)
		m.opVisto, _ = operador.De(r.Context())
		w.Header().Set("Content-Type", m.tipo)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(m.respuesta))
	}
	m.mux = http.NewServeMux()
	for _, p := range []string{
		"GET /api/cuits", "PUT /api/cuits/{cuit}", "GET /api/compras/{id}", "GET /api/proveedores", "GET /api/proveedores/{id}",
		"GET /api/productos/{id}/historial", "GET /api/productos", "POST /api/productos", "POST /api/caja/ticket/producto-rapido",
		"POST /api/caja/ticket/items", "GET /ws", "POST /api/otra",
	} {
		m.mux.HandleFunc(p, h)
	}
	return m
}

func (m *muxPrueba) pedir(t *testing.T, op operador.Operador, metodo, ruta, cuerpo string, conSesion bool) *httptest.ResponseRecorder {
	t.Helper()
	h := permisos.Aplicar(usuariosFalso{op}, m.mux)
	r := httptest.NewRequestWithContext(t.Context(), metodo, ruta, strings.NewReader(cuerpo))
	if conSesion {
		r = r.WithContext(sesion.ConDispositivo(r.Context(), sesion.Dispositivo{ID: 7, Nombre: "Caja PC", Tipo: "CAJA"}))
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func codigoError(w *httptest.ResponseRecorder) string {
	var e struct {
		Error struct{ Codigo, Mensaje string } `json:"error"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	return e.Error.Codigo
}

// RF-26 PC-4: el Cajero no entra a las rutas vedadas (403 sin_permiso, por patrón exacto).
func TestVedadas_CajeroRecibe403(t *testing.T) {
	casos := []struct{ metodo, ruta string }{
		{"GET", "/api/cuits"},
		{"PUT", "/api/cuits/20123456786"},
		{"GET", "/api/compras/3"},
		{"GET", "/api/proveedores/3"},
		{"GET", "/api/productos/3/historial"},
	}
	for _, c := range casos {
		m := nuevoMux()
		w := m.pedir(t, cajero, c.metodo, c.ruta, "", true)
		if w.Code != 403 || codigoError(w) != "sin_permiso" {
			t.Errorf("%s %s: %d %s; quiero 403 sin_permiso", c.metodo, c.ruta, w.Code, w.Body.String())
		}
		if !strings.Contains(w.Body.String(), "Esto lo puede hacer solo el Dueño.") {
			t.Errorf("%s %s: mensaje %s", c.metodo, c.ruta, w.Body.String())
		}
		if m.cuerpoVisto != "" || m.opVisto.UsuarioID != 0 {
			t.Errorf("%s %s: llegó al manejador", c.metodo, c.ruta)
		}
	}
}

// El Dueño pasa por todo, y el Cajero por las rutas permitidas (GET /api/proveedores incluida).
func TestVedadas_DuenoYPermitidas(t *testing.T) {
	m := nuevoMux()
	m.respuesta = `{"ok":true}`
	for _, ruta := range []string{"/api/cuits", "/api/compras/3", "/api/productos/3/historial"} {
		if w := m.pedir(t, dueno, "GET", ruta, "", true); w.Code != 200 {
			t.Errorf("Dueño %s: %d", ruta, w.Code)
		}
	}
	for _, ruta := range []string{"/api/proveedores", "/api/productos"} {
		if w := m.pedir(t, cajero, "GET", ruta, "", true); w.Code != 200 {
			t.Errorf("Cajero %s: %d", ruta, w.Code)
		}
	}
	// El operador queda en el contexto del manejador.
	m.pedir(t, cajero, "GET", "/api/proveedores", "", true)
	if m.opVisto.UsuarioID != 2 || m.opVisto.DispositivoID != 7 {
		t.Errorf("operador en el contexto = %+v", m.opVisto)
	}
}

// Sin dispositivo en el contexto (ruta pública) no actúa ni siquiera con un Cajero.
func TestSinDispositivoNoActua(t *testing.T) {
	m := nuevoMux()
	if w := m.pedir(t, cajero, "GET", "/api/cuits", "", false); w.Code != 200 {
		t.Errorf("sin dispositivo: %d", w.Code)
	}
}

// /ws no se toca: ni veda, ni filtra, ni envuelve la respuesta.
func TestWSNoSeToca(t *testing.T) {
	m := nuevoMux()
	m.tipo = "text/plain"
	m.respuesta = `{"costo_centavos":5}`
	w := m.pedir(t, cajero, "GET", "/ws", "", true)
	if w.Code != 200 || w.Body.String() != m.respuesta {
		t.Errorf("/ws: %d %s", w.Code, w.Body.String())
	}
}

// Sección 3: el Cajero no ve costos ni márgenes en ninguna respuesta JSON, a cualquier nivel.
func TestFiltroRespuesta_SacaClavesDeCosto(t *testing.T) {
	m := nuevoMux()
	m.respuesta = `{"id":3,"nombre":"Yerba","precio_centavos":150000,"costo_centavos":90000,` +
		`"detalle":{"margen_pb":2500,"x":[{"costo_real":1,"y":2},{"sumar_iva_al_costo":true}]},"grande":12345678901234567}`
	w := m.pedir(t, cajero, "GET", "/api/productos", "", true)
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	cuerpo := w.Body.String()
	for _, k := range permisos.ClavesCosto {
		if strings.Contains(cuerpo, `"`+k+`"`) {
			t.Errorf("la respuesta del Cajero trae %s: %s", k, cuerpo)
		}
	}
	for _, quiero := range []string{`"precio_centavos":150000`, `"nombre":"Yerba"`, `"y":2`, `12345678901234567`} {
		if !strings.Contains(cuerpo, quiero) {
			t.Errorf("falta %s en %s", quiero, cuerpo)
		}
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
	// El Dueño lo ve completo.
	w = m.pedir(t, dueno, "GET", "/api/productos", "", true)
	if !strings.Contains(w.Body.String(), `"costo_centavos":90000`) {
		t.Errorf("el Dueño no ve el costo: %s", w.Body.String())
	}
}

// Una lista JSON en la raíz también se limpia; lo que no es JSON no se toca.
func TestFiltroRespuesta_ListaYNoJSON(t *testing.T) {
	m := nuevoMux()
	m.respuesta = `[{"id":1,"costo_estimado":4},{"id":2}]`
	w := m.pedir(t, cajero, "GET", "/api/productos", "", true)
	if strings.Contains(w.Body.String(), "costo_estimado") || !strings.Contains(w.Body.String(), `"id":2`) {
		t.Errorf("lista: %s", w.Body.String())
	}
	m.tipo = "text/csv"
	m.respuesta = "costo_centavos,1\n"
	w = m.pedir(t, cajero, "GET", "/api/productos", "", true)
	if w.Body.String() != m.respuesta {
		t.Errorf("no JSON se tocó: %q", w.Body.String())
	}
}

// Un cuerpo con una clave de costo con valor no nulo es 403 sin_permiso_costos; null pasa.
func TestFiltroCuerpo_ClaveNoNula403(t *testing.T) {
	casos := []struct {
		cuerpo string
		quiero int
	}{
		{`{"nombre":"x","costo_centavos":100}`, 403},
		{`{"nombre":"x","costo_centavos":0}`, 403},
		{`{"a":{"b":[{"margen_objetivo_pb":10}]}}`, 403},
		{`{"sumar_iva_al_costo":false}`, 403},
		{`{"Costo_Centavos":150000}`, 403}, // encoding/json no distingue mayúsculas
		{`{"a":{"MARGEN_ESTIMADO_PB":5}}`, 403},
		{`{"nombre":"x","costo_centavos":null}`, 200},
		{`{"nombre":"x"}`, 200},
		{`no es json`, 200}, // el manejador lo rechaza como siempre
	}
	for _, c := range casos {
		m := nuevoMux()
		m.respuesta = `{}`
		w := m.pedir(t, cajero, "POST", "/api/productos", c.cuerpo, true)
		if w.Code != c.quiero {
			t.Errorf("%s: %d; quiero %d", c.cuerpo, w.Code, c.quiero)
		}
		if c.quiero == 403 {
			if codigoError(w) != "sin_permiso_costos" || !strings.Contains(w.Body.String(), "Los costos y márgenes los carga solo el Dueño.") {
				t.Errorf("%s: %s", c.cuerpo, w.Body.String())
			}
			if m.cuerpoVisto != "" {
				t.Errorf("%s: llegó al manejador", c.cuerpo)
			}
		} else if m.cuerpoVisto != c.cuerpo {
			t.Errorf("el manejador vio %q; quiero %q (cuerpo intacto)", m.cuerpoVisto, c.cuerpo)
		}
	}
	// El Dueño manda costos sin problema.
	m := nuevoMux()
	m.respuesta = `{}`
	if w := m.pedir(t, dueno, "POST", "/api/productos", `{"costo_centavos":100}`, true); w.Code != 200 {
		t.Errorf("Dueño con costo: %d", w.Code)
	}
}

// Supuesto 14 (CP-02): en producto-rapido, 0 vale como null para el Cajero; otro valor, no.
func TestFiltroCuerpo_ProductoRapidoAceptaCero(t *testing.T) {
	const ruta = "/api/caja/ticket/producto-rapido"
	casos := []struct {
		cuerpo string
		quiero int
	}{
		{`{"nombre":"x","precio_centavos":500,"costo_centavos":0}`, 200},
		{`{"nombre":"x","precio_centavos":500,"costo_centavos":null}`, 200},
		{`{"nombre":"x","precio_centavos":500}`, 200},
		{`{"nombre":"x","precio_centavos":500,"costo_centavos":100}`, 403},
		{`{"nombre":"x","margen_pb":0}`, 403}, // el 0 vale solo para costo_centavos
	}
	for _, c := range casos {
		m := nuevoMux()
		m.respuesta = `{}`
		if w := m.pedir(t, cajero, "POST", ruta, c.cuerpo, true); w.Code != c.quiero {
			t.Errorf("%s: %d; quiero %d", c.cuerpo, w.Code, c.quiero)
		}
	}
	// En otra ruta, 0 no pasa.
	m := nuevoMux()
	if w := m.pedir(t, cajero, "POST", "/api/caja/ticket/items", `{"costo_centavos":0}`, true); w.Code != 403 {
		t.Errorf("0 fuera de producto-rapido: %d", w.Code)
	}
}

// El cuerpo grande que el manejador rechazaría pasa intacto (el límite lo pone el manejador).
func TestFiltroCuerpo_GrandeNoSeRompe(t *testing.T) {
	m := nuevoMux()
	m.respuesta = `{}`
	grande := `{"nombre":"` + strings.Repeat("a", 70<<10) + `"}`
	m.pedir(t, cajero, "POST", "/api/productos", grande, true)
	if m.cuerpoVisto != grande {
		t.Errorf("el manejador vio %d bytes; quiero %d", len(m.cuerpoVisto), len(grande))
	}
}

// Cada patrón vedado tiene que existir como patrón de ruta con método.
func TestVedadasSonPatronesValidos(t *testing.T) {
	if len(permisos.Vedadas) < 30 {
		t.Fatalf("Vedadas tiene %d patrones", len(permisos.Vedadas))
	}
	for p := range permisos.Vedadas {
		if permisos.Permitidas[p] {
			t.Errorf("%q está en Vedadas y en Permitidas", p)
		}
		mux := http.NewServeMux()
		mux.HandleFunc(p, func(http.ResponseWriter, *http.Request) {}) // entra en pánico si es inválido
	}
	if permisos.Vedadas["GET /api/proveedores"] {
		t.Error("GET /api/proveedores no se veda (la usa Y)")
	}
}

// RF-26: las rutas de costos, fiscal y compras quedan vedadas; esta lista está escrita a
// mano para que mover una de Vedadas a Permitidas por error haga fallar la prueba.
func TestVedadas_ListaFijaDeRutasCriticas(t *testing.T) {
	for _, p := range []string{
		"POST /api/cuits", "POST /api/fiscal/cuits/{cuit}/certificado", "POST /api/fiscal/topes",
		"GET /api/compras", "POST /api/compras", "POST /api/catalogo/aumento",
		"POST /api/catalogo/precio-sugerido", "GET /api/productos/{id}/historial",
		"POST /api/catalogo/importar/starpos", "POST /api/proveedores",
		// T-PC5-09 (RN-24, RF-72): leer boletas con IA, confirmarlas y revisar costos son del Dueño.
		"POST /api/compras/boleta/leer", "POST /api/compras/boleta/confirmar", "POST /api/compras/revisar-costos",
		// T-PC6-13 (RF-56): quitar el fondo con IA es del Dueño; subir la foto sigue permitida.
		"POST /api/productos/{id}/foto/quitar-fondo", "POST /api/productos/{id}/foto/volver",
		// SIM-20261229 G1 (RN-21, RF-62): cambiar la categoría de los productos y dar de baja o reactivar categorías.
		"POST /api/catalogo/categorizacion/aplicar", "POST /api/categorias/{id}/baja", "POST /api/categorias/{id}/reactivar",
		"POST /api/rubros/{id}/baja", "POST /api/rubros/{id}/reactivar", "POST /api/productos/{id}/reactivar",
	} {
		if !permisos.Vedadas[p] || permisos.Permitidas[p] {
			t.Errorf("%s tiene que estar vedada al Cajero", p)
		}
	}
}

// RN-21 (T-PC6-02, RF-18, RF-90): la reposición y los pedidos al proveedor son solo del Dueño.
func TestVedadas_ReposicionYPedidos(t *testing.T) {
	rutas := []string{
		"GET /api/reposicion", "GET /api/pedidos", "POST /api/pedidos", "GET /api/pedidos/{id}",
		"PUT /api/pedidos/{id}", "POST /api/pedidos/{id}/descartar", "POST /api/pedidos/{id}/enviar",
	}
	for _, p := range rutas {
		if !permisos.Vedadas[p] || permisos.Permitidas[p] {
			t.Errorf("%s tiene que estar vedada al Cajero y no permitida", p)
		}
	}
}

// RN-21 (T-PC6-03, RF-43, RF-90): la agenda de proveedores (comparación y cierre del pedido, pagos
// pendientes y sus avisos) es solo del Dueño.
func TestVedadas_AgendaProveedores(t *testing.T) {
	rutas := []string{
		"GET /api/pedidos/{id}/comparacion", "POST /api/pedidos/{id}/recibido", "POST /api/pedidos/{id}/anular",
		"GET /api/pagos-pendientes", "POST /api/pagos-pendientes", "GET /api/pagos-pendientes/{id}",
		"POST /api/pagos-pendientes/{id}/pagado", "POST /api/pagos-pendientes/{id}/anular", "GET /api/pagos-pendientes/avisos",
		"POST /api/pagos-pendientes/{id}/reabrir", "POST /api/compras/{id}/pedido",
	}
	for _, p := range rutas {
		if !permisos.Vedadas[p] || permisos.Permitidas[p] {
			t.Errorf("%s tiene que estar vedada al Cajero y no permitida", p)
		}
	}
}

// RF-19 RN-21 @PC-6 (T-PC6-04): el ajuste manual de stock es del Dueño y está vedado al Cajero; las rutas de
// producto y categoría siguen permitidas (el 403 de controla_stock lo da el servicio, no este filtro).
func TestVedadas_AjusteStock(t *testing.T) {
	const ajuste = "POST /api/productos/{id}/stock/ajuste"
	for _, p := range []string{ajuste, "GET /api/productos/{id}/stock/movimientos"} { // propuesta 0133
		if !permisos.Vedadas[p] || permisos.Permitidas[p] {
			t.Errorf("%s tiene que estar vedada al Cajero", p)
		}
	}
	for _, p := range []string{"POST /api/productos", "PUT /api/productos/{id}", "POST /api/categorias", "PUT /api/categorias/{id}",
		"GET /api/productos/{id}", "GET /api/categorias"} {
		if permisos.Vedadas[p] {
			t.Errorf("%s no se veda: el Cajero sigue usándola", p)
		}
	}
}

// Lienzo L-Sin-turno: al cliente lo da de baja solo el Dueño (el Cajero recibe 403 y la pantalla no lo ofrece).
func TestVedadas_BajaDeCliente(t *testing.T) {
	const baja = "POST /api/clientes/{id}/baja"
	if !permisos.Vedadas[baja] || permisos.Permitidas[baja] {
		t.Errorf("%s tiene que estar vedada al Cajero", baja)
	}
	m := nuevoMux()
	m.mux.HandleFunc(baja, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	if w := m.pedir(t, cajero, "POST", "/api/clientes/1/baja", "", true); w.Code != 403 || codigoError(w) != "sin_permiso" {
		t.Errorf("Cajero: %d %s; quiero 403 sin_permiso", w.Code, w.Body.String())
	}
	if w := m.pedir(t, dueno, "POST", "/api/clientes/1/baja", "", true); w.Code != 204 {
		t.Errorf("Dueño: %d; quiero 204", w.Code)
	}
}
