// API del turno de caja (plan T-PC1-09, "API"): GET /api/caja/turno, POST
// /api/caja/turno/apertura y GET /api/caja/turno/mas-usados, montadas bajo
// servidor.ProtegerOrigen y sesion.Exigir (RNF-04, ADR 0003, ADR 0010).
// RF-20 (apertura con fondo fijo), RF-63 (Más usados del turno), criterio
// Acepta A1 y A2, C4 ($0 a $100.000.000), RNF-12 (importes enteros), RNF-15
// (fechas UTC 2006-01-02T15:04:05.000Z). Integración con httptest, SQLite
// temporal, VentasRecientes falso y reloj falso. T-PC1-09.
//
// Contrato que asumen estas pruebas
// (backend/internal/contabilidad/adaptadores/http):
//
//	func Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador // nil logger = slog.Default()
//
// Errores {"error":{"codigo","mensaje"}}: 400 datos_invalidos «El fondo fijo
// tiene que ser un importe entre $0 y $100.000.000.» (también para JSON roto,
// campo faltante, nulo, desconocido o con decimales, y cuerpo sobre el
// límite), 409 turno_abierto, 409 falta_dueno, 409 sin_turno; sin sesión, 401
// sin_sesion (sesion.Exigir); Host u Origin ajenos, 403 (ProtegerOrigen).
package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/falso"
	contabilidadhttp "pos/backend/internal/contabilidad/adaptadores/http"
	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

// 2026-12-01 21:30 en Buenos Aires = 2026-12-02T00:30:00.000Z.
var apertura = time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)

const (
	hostPropio = "example.com" // el Host de httptest.NewRequest
	tokenCaja  = "token-de-caja-pc"

	msjFondo        = "El fondo fijo tiene que ser un importe entre $0 y $100.000.000."
	msjTurnoAbierto = "La caja ya está abierta."
	msjFaltaDueno   = "Primero configurá el PIN del Dueño."
	msjSinTurno     = "Abrí la caja con F antes de vender."
	msjSinSesion    = "Esta pantalla no está emparejada. Pedile al Dueño que la empareje."
)

var cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}

// verificador hace de sesion.Servicio: solo tokenCaja es «Caja PC».
type verificador struct{}

func (verificador) Verificar(_ context.Context, tok registro.Secreto) (sesion.Dispositivo, error) {
	if tok == tokenCaja {
		return cajaPC, nil
	}
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

type api struct {
	t      *testing.T
	h      http.Handler
	base   *db.Base
	ventas *falso.Ventas
	dueno  int64
}

func nuevaAPI(t *testing.T, conPIN bool) *api {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(apertura)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
	ventas := falso.NuevoVentas()
	svc, err := servicio.Nuevo(b, sqlite.NuevoRepositorio(b), ventas, r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if conPIN {
		if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
			t.Fatal(err)
		}
	}
	mux := servidor.NuevoMux("v-prueba", contabilidadhttp.Rutas(svc, nil))
	h := servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, nil), nil)
	return &api{t: t, h: h, base: b, ventas: ventas, dueno: u.ID}
}

type respuesta struct {
	codigo int
	cuerpo []byte
}

type pedido struct {
	metodo, ruta string
	cuerpo       *string // nil: sin cuerpo
	sinCookie    bool
	cabeceras    map[string]string
}

func (a *api) hacer(p pedido) respuesta {
	a.t.Helper()
	var cuerpo *bytes.Reader
	if p.cuerpo != nil {
		cuerpo = bytes.NewReader([]byte(*p.cuerpo))
	} else {
		cuerpo = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(p.metodo, p.ruta, cuerpo)
	if p.cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if !p.sinCookie {
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenCaja})
	}
	for k, v := range p.cabeceras {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, req)
	if w.Body.Len() > 0 && w.Code != http.StatusMethodNotAllowed {
		if mt, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type")); mt != "application/json" {
			a.t.Errorf("%s %s: %d con Content-Type %q; quiero application/json", p.metodo, p.ruta, w.Code, w.Header().Get("Content-Type"))
		}
	}
	return respuesta{codigo: w.Code, cuerpo: w.Body.Bytes()}
}

func (a *api) get(ruta string) respuesta {
	a.t.Helper()
	return a.hacer(pedido{metodo: "GET", ruta: ruta})
}

func (a *api) post(ruta, cuerpo string) respuesta {
	a.t.Helper()
	return a.hacer(pedido{metodo: "POST", ruta: ruta, cuerpo: &cuerpo, cabeceras: map[string]string{"Origin": "http://" + hostPropio}})
}

func (r respuesta) quiere(t *testing.T, codigo int) respuesta {
	t.Helper()
	if r.codigo != codigo {
		t.Fatalf("status %d; quiero %d. Cuerpo: %s", r.codigo, codigo, r.cuerpo)
	}
	return r
}

// quiereJSON compara el cuerpo con el JSON esperado (sin importar espacios ni orden de claves).
func (r respuesta) quiereJSON(t *testing.T, quiero string) {
	t.Helper()
	if !mismoJSON(r.cuerpo, []byte(quiero)) {
		t.Errorf("cuerpo = %s\nquiero  %s", r.cuerpo, quiero)
	}
}

func (r respuesta) quiereError(t *testing.T, status int, codigo, mensaje string) {
	t.Helper()
	if r.codigo != status {
		t.Fatalf("status %d; quiero %d %s. Cuerpo: %s", r.codigo, status, codigo, r.cuerpo)
	}
	b, _ := json.Marshal(map[string]any{"error": map[string]string{"codigo": codigo, "mensaje": mensaje}})
	r.quiereJSON(t, string(b))
}

func mismoJSON(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	xa, _ := json.Marshal(x)
	ya, _ := json.Marshal(y)
	return bytes.Equal(xa, ya)
}

func (a *api) contar(q string, args ...any) int {
	a.t.Helper()
	var n int
	if err := a.base.Lector().QueryRowContext(a.t.Context(), q, args...).Scan(&n); err != nil {
		a.t.Fatalf("%s: %v", q, err)
	}
	return n
}

func (a *api) turnoJSON(id int64, fondo int64) string {
	return fmt.Sprintf(`{"id":%d,"estado":"ABIERTO","fondo_fijo_centavos":%d,"apertura":"2026-12-02T00:30:00.000Z",`+
		`"usuario":{"id":%d,"nombre":"Dueño"},"dispositivo":{"id":1,"nombre":"Caja PC"}}`, id, fondo, a.dueno)
}

// RF-20 A1: sin turno, {"turno": null}.
func TestGetTurno_Nulo(t *testing.T) {
	a := nuevaAPI(t, true)
	a.get("/api/caja/turno").quiere(t, 200).quiereJSON(t, `{"turno":null}`)
}

// RF-20 A2 RNF-15: 201 con el turno completo; el GET posterior devuelve lo mismo.
func TestPostApertura_201(t *testing.T) {
	a := nuevaAPI(t, true)
	r := a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).quiere(t, http.StatusCreated)
	var c struct {
		Turno struct {
			ID int64 `json:"id"`
		} `json:"turno"`
	}
	if err := json.Unmarshal(r.cuerpo, &c); err != nil || c.Turno.ID <= 0 {
		t.Fatalf("respuesta sin turno.id: %s", r.cuerpo)
	}
	quiero := `{"turno":` + a.turnoJSON(c.Turno.ID, 2_000_000) + `}`
	r.quiereJSON(t, quiero)
	if !strings.Contains(string(r.cuerpo), `"apertura":"2026-12-02T00:30:00.000Z"`) {
		t.Errorf("apertura sin el formato UTC con milisegundos: %s", r.cuerpo)
	}
	a.get("/api/caja/turno").quiere(t, 200).quiereJSON(t, quiero)
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TURNO_ABIERTO'"); n != 1 {
		t.Errorf("TURNO_ABIERTO = %d; quiero 1", n)
	}
}

// RF-20 C4 RNF-12: todo lo que no es un entero entre 0 y 10000000000 en
// fondo_fijo_centavos da 400 con el mismo mensaje y no abre nada (nunca con $0).
func TestPostApertura_DatosInvalidos(t *testing.T) {
	a := nuevaAPI(t, true)
	grande := `{"fondo_fijo_centavos":` + strings.Repeat(" ", servidor.MaxCuerpo) + `2000000}`
	casos := []struct{ nombre, cuerpo string }{
		{"negativo", `{"fondo_fijo_centavos":-1}`},
		{"sobre el tope", `{"fondo_fijo_centavos":10000000001}`},
		{"con decimales", `{"fondo_fijo_centavos":2000000.5}`},
		{"exponente", `{"fondo_fijo_centavos":2e6}`},
		{"como texto", `{"fondo_fijo_centavos":"2000000"}`},
		{"campo nulo", `{"fondo_fijo_centavos":null}`},
		{"cuerpo null", `null`},
		{"sin el campo", `{}`},
		{"campo desconocido", `{"fondo_fijo_centavos":2000000,"pin":"1234"}`},
		{"solo campo desconocido", `{"fondo":2000000}`},
		{"cuerpo vacío", ``},
		{"JSON roto", `{"fondo_fijo_centavos":`},
		{"dos valores", `{"fondo_fijo_centavos":1}{"fondo_fijo_centavos":2}`},
		{"arreglo", `[2000000]`},
		{"sobre el límite de cuerpo", grande},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a.post("/api/caja/turno/apertura", c.cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos", msjFondo)
		})
	}
	if n := a.contar("SELECT count(*) FROM caja_turno"); n != 0 {
		t.Errorf("caja_turno = %d filas; quiero 0", n)
	}
	a.get("/api/caja/turno").quiere(t, 200).quiereJSON(t, `{"turno":null}`)
}

// RF-20 C4: los bordes válidos abren.
func TestPostApertura_Bordes(t *testing.T) {
	for _, fondo := range []int64{0, 10_000_000_000} {
		t.Run(fmt.Sprint(fondo), func(t *testing.T) {
			a := nuevaAPI(t, true)
			r := a.post("/api/caja/turno/apertura", fmt.Sprintf(`{"fondo_fijo_centavos":%d}`, fondo)).quiere(t, http.StatusCreated)
			if !strings.Contains(string(r.cuerpo), fmt.Sprintf(`"fondo_fijo_centavos":%d`, fondo)) {
				t.Errorf("cuerpo = %s", r.cuerpo)
			}
		})
	}
}

// RF-20, decisión 9.
func TestPostApertura_YaAbierta(t *testing.T) {
	a := nuevaAPI(t, true)
	a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).quiere(t, http.StatusCreated)
	a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":500000}`).
		quiereError(t, http.StatusConflict, "turno_abierto", msjTurnoAbierto)
	if n := a.contar("SELECT count(*) FROM caja_turno"); n != 1 {
		t.Errorf("caja_turno = %d filas; quiero 1", n)
	}
}

// Decisión 10: sin PIN del Dueño no se abre.
func TestPostApertura_FaltaDueno(t *testing.T) {
	a := nuevaAPI(t, false)
	a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).
		quiereError(t, http.StatusConflict, "falta_dueno", msjFaltaDueno)
	if n := a.contar("SELECT count(*) FROM caja_turno"); n != 0 {
		t.Errorf("caja_turno = %d filas; quiero 0", n)
	}
}

// RF-63 A1: sin turno no hay Más usados.
func TestGetMasUsados_SinTurno(t *testing.T) {
	a := nuevaAPI(t, true)
	a.get("/api/caja/turno/mas-usados").quiereError(t, http.StatusConflict, "sin_turno", msjSinTurno)
}

// RF-63 (contrato para T-PC1-12): turno_id, posiciones 1..n en orden, tipo,
// codigo_generico y plu con null donde no corresponde, activo.
func TestGetMasUsados_Forma(t *testing.T) {
	a := nuevaAPI(t, true)
	f := "2026-11-01T12:00:00.000Z"
	var cat int64
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM categoria ORDER BY id LIMIT 1").Scan(&cat); err != nil {
		t.Fatal(err)
	}
	r, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO producto (nombre, categoria_id, tipo, plu,
		costo_centavos, costo_real, precio_kg_centavos, precio_actualizado_en, activo, created_at, updated_at)
		VALUES ('Jamón cocido', ?, 'PESABLE', 120, 0, 0, 1200000, ?, 1, ?, ?)`, cat, f, f, f)
	if err != nil {
		t.Fatal(err)
	}
	jamon, _ := r.LastInsertId()
	a.ventas.Fijar(dominio.VentaProducto{VentaID: 1, ProductoID: jamon, Fecha: apertura.Add(-time.Hour)})

	ap := a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).quiere(t, http.StatusCreated)
	var c struct {
		Turno struct {
			ID int64 `json:"id"`
		} `json:"turno"`
	}
	_ = json.Unmarshal(ap.cuerpo, &c)

	m := a.get("/api/caja/turno/mas-usados").quiere(t, 200)
	gen := func(pos int, id int64, cod, nombre string) string {
		return fmt.Sprintf(`{"posicion":%d,"producto_id":%d,"nombre":%q,"tipo":"PRECIO_LIBRE","codigo_generico":%q,"plu":null,"activo":true}`,
			pos, id, nombre, cod)
	}
	quiero := fmt.Sprintf(`{"turno_id":%d,"productos":[`, c.Turno.ID) +
		fmt.Sprintf(`{"posicion":1,"producto_id":%d,"nombre":"Jamón cocido","tipo":"PESABLE","codigo_generico":null,"plu":120,"activo":true},`, jamon) +
		strings.Join([]string{
			gen(2, 1, "01", "Fiambres"), gen(3, 2, "02", "Pan"), gen(4, 3, "03", "Facturas"),
			gen(5, 4, "04", "Verdulería"), gen(6, 5, "05", "Huevos"), gen(7, 6, "06", "Oferta"),
		}, ",") + `]}`
	m.quiereJSON(t, quiero)
}

// RNF-04 ADR 0010: las tres rutas exigen sesión.
func TestRutasCaja_SinSesion(t *testing.T) {
	a := nuevaAPI(t, true)
	cuerpo := `{"fondo_fijo_centavos":2000000}`
	for _, p := range []pedido{
		{metodo: "GET", ruta: "/api/caja/turno"},
		{metodo: "POST", ruta: "/api/caja/turno/apertura", cuerpo: &cuerpo},
		{metodo: "GET", ruta: "/api/caja/turno/mas-usados"},
	} {
		t.Run(p.metodo+" "+p.ruta, func(t *testing.T) {
			p.sinCookie = true
			a.hacer(p).quiereError(t, http.StatusUnauthorized, "sin_sesion", msjSinSesion)
		})
	}
	if n := a.contar("SELECT count(*) FROM caja_turno"); n != 0 {
		t.Errorf("caja_turno = %d filas; quiero 0", n)
	}
}

// RNF-04 ADR 0003: Host u Origin ajenos dan 403 aunque haya cookie.
func TestRutasCaja_OrigenAjeno(t *testing.T) {
	a := nuevaAPI(t, true)
	cuerpo := `{"fondo_fijo_centavos":2000000}`
	for _, p := range []pedido{
		{metodo: "POST", ruta: "/api/caja/turno/apertura", cuerpo: &cuerpo, cabeceras: map[string]string{"Origin": "http://evil.example"}},
		{metodo: "POST", ruta: "/api/caja/turno/apertura", cuerpo: &cuerpo, cabeceras: map[string]string{"Host": "localhost"}},
		{metodo: "GET", ruta: "/api/caja/turno", cabeceras: map[string]string{"Origin": "http://evil.example"}},
		{metodo: "GET", ruta: "/api/caja/turno/mas-usados", cabeceras: map[string]string{"Host": "127.0.0.1:9999"}},
	} {
		if r := a.hacer(p); r.codigo != http.StatusForbidden {
			t.Errorf("%s %s %v = %d %s; quiero 403", p.metodo, p.ruta, p.cabeceras, r.codigo, r.cuerpo)
		}
	}
	if n := a.contar("SELECT count(*) FROM caja_turno"); n != 0 {
		t.Errorf("caja_turno = %d filas; quiero 0", n)
	}
}

// API: método equivocado → 405.
func TestRutasCaja_MetodoIncorrecto(t *testing.T) {
	a := nuevaAPI(t, true)
	cuerpo := `{"fondo_fijo_centavos":2000000}`
	for _, p := range []pedido{
		{metodo: "GET", ruta: "/api/caja/turno/apertura"},
		{metodo: "POST", ruta: "/api/caja/turno", cuerpo: &cuerpo},
		{metodo: "PUT", ruta: "/api/caja/turno/apertura", cuerpo: &cuerpo},
		{metodo: "DELETE", ruta: "/api/caja/turno"},
		{metodo: "POST", ruta: "/api/caja/turno/mas-usados", cuerpo: &cuerpo},
	} {
		if r := a.hacer(p); r.codigo != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d; quiero 405", p.metodo, p.ruta, r.codigo)
		}
	}
	if n := a.contar("SELECT count(*) FROM caja_turno"); n != 0 {
		t.Errorf("caja_turno = %d filas; quiero 0", n)
	}
}
