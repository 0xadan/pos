// API del ticket de caja (plan T-PC1-10, "API"): GET /api/caja/ticket, POST
// /api/caja/ticket/escanear, POST /api/caja/ticket/items/{id}/supr y POST
// /api/caja/ticket/producto-rapido, montadas bajo servidor.ProtegerOrigen y
// sesion.Exigir (RNF-04, ADR 0003, ADR 0010).
// RF-01, RF-05, RF-20, RF-68, RN-20, RN-21, CP-01, CP-02, Sección 5, RNF-12
// (enteros *_centavos/*_milesimas), RNF-15 (fechas UTC 2006-01-02T15:04:05.000Z).
//
// Contrato que asumen estas pruebas (backend/internal/pos/adaptadores/http):
//
//	func Rutas(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador
//
// Respuestas:
//   - GET  /api/caja/ticket                    → 200 {"venta": null | VentaJSON}
//   - POST /api/caja/ticket/escanear           → 200 {"venta": VentaJSON}
//     Entrada: {"codigo": string, "origen": "lector"|"teclado", "multiplicador": int (opcional=1), "importe_centavos": int|null}
//   - POST /api/caja/ticket/items/{id}/supr    → 200 {"venta": VentaJSON}
//   - POST /api/caja/ticket/producto-rapido    → 201 {"venta": VentaJSON, "producto": ProductoRapidoJSON}
//     Entrada: {"codigo": string, "nombre": string, "precio_venta_centavos": int, "categoria_id": int, "marca": string|null, "costo_centavos": int (opcional=0), "multiplicador": int (opcional=1)}
//
// Errores {"error":{"codigo","mensaje"}}: 400 datos_invalidos, 404
// codigo_inexistente / no_existe, 409 sin_turno / no_disponible /
// codigo_barra_repetido / falta_dueno.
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
	"regexp"
	"strings"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contservicio "pos/backend/internal/contabilidad/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	poshttp "pos/backend/internal/pos/adaptadores/http"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

var fechaRef = time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)

const (
	hostPropio   = "example.com"
	tokenCaja    = "token-de-caja-pc"
	msjSinSesion = "Esta pantalla no está emparejada. Pedile al Dueño que la empareje."
)

var cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}

type verificador struct{}

func (verificador) Verificar(_ context.Context, tok registro.Secreto) (sesion.Dispositivo, error) {
	if tok == tokenCaja {
		return cajaPC, nil
	}
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

type api struct {
	t    *testing.T
	h    http.Handler
	base *db.Base
	cat  *catservicio.Servicio
	cont *contservicio.Servicio
}

func nuevaAPI(t *testing.T, abrirTurno bool) *api {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(fechaRef)
	acciones := append(append(catservicio.Acciones(), contservicio.Acciones()...), posservicio.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
		t.Fatal(err)
	}
	cat := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	cont, err := contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	posSvc := posservicio.Nuevo(b, possqlite.NuevoRepositorio(b), poscont.Nuevo(cont), poscat.Nuevo(cat), r, aud, true)
	mux := servidor.NuevoMux("v-prueba", poshttp.Rutas(posSvc, nil))
	h := servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, nil), nil)
	a := &api{t: t, h: h, base: b, cat: cat, cont: cont}
	if abrirTurno {
		ctx := sesion.ConDispositivo(t.Context(), cajaPC)
		if _, err := cont.AbrirTurno(ctx, 2_000_000); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

func (a *api) categoriaGeneral() int64 {
	a.t.Helper()
	var id int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(),
		"SELECT id FROM categoria WHERE nombre = 'General' AND deleted_at IS NULL").Scan(&id); err != nil {
		a.t.Fatal(err)
	}
	return id
}

func (a *api) sembrarProducto(nombre string, precio int64, cod string) {
	a.t.Helper()
	ctx := sesion.ConDispositivo(a.t.Context(), cajaPC)
	pVal := dinero.Centavos(precio)
	p, err := a.cat.CrearProducto(ctx, catdominio.DatosProducto{
		Nombre:              nombre,
		CategoriaID:         a.categoriaGeneral(),
		Tipo:                catdominio.TipoNormal,
		CostoCentavos:       90_000,
		PrecioVentaCentavos: &pVal,
	})
	if err != nil {
		a.t.Fatal(err)
	}
	if _, err := a.cat.AgregarCodigo(ctx, p.ID, cod, catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		a.t.Fatal(err)
	}
}

type respuesta struct {
	codigo int
	cuerpo []byte
}

type pedido struct {
	metodo, ruta string
	cuerpo       *string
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
	var ptr *string
	if cuerpo != "" || strings.HasSuffix(ruta, "/escanear") || strings.HasSuffix(ruta, "/producto-rapido") {
		ptr = &cuerpo
	}
	return a.hacer(pedido{metodo: "POST", ruta: ruta, cuerpo: ptr, cabeceras: map[string]string{"Origin": "http://" + hostPropio}})
}

func (r respuesta) quiere(t *testing.T, codigo int) respuesta {
	t.Helper()
	if r.codigo != codigo {
		t.Fatalf("status %d; quiero %d. Cuerpo: %s", r.codigo, codigo, r.cuerpo)
	}
	return r
}

func (r respuesta) codigoError(t *testing.T) string {
	t.Helper()
	var e struct {
		Error struct {
			Codigo  string `json:"codigo"`
			Mensaje string `json:"mensaje"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &e); err != nil {
		t.Fatalf("error JSON inválido %s: %v", r.cuerpo, err)
	}
	if e.Error.Mensaje == "" {
		t.Errorf("error sin mensaje: %s", r.cuerpo)
	}
	return e.Error.Codigo
}

// RNF-04, ADR 0010, 10.1: todas las rutas del ticket exigen sesión (401
// sin_sesion) y Host/Origin propio (403).
func TestRutasTicket_SinSesionYOrigenAjeno(t *testing.T) {
	a := nuevaAPI(t, true)
	cuerpo := `{"codigo":"7790895000997","origen":"lector"}`
	vacio := `{}`

	for _, p := range []pedido{
		{metodo: "GET", ruta: "/api/caja/ticket"},
		{metodo: "POST", ruta: "/api/caja/ticket/escanear", cuerpo: &cuerpo},
		{metodo: "POST", ruta: "/api/caja/ticket/items/1/supr", cuerpo: &vacio},
		{metodo: "POST", ruta: "/api/caja/ticket/producto-rapido", cuerpo: &vacio},
	} {
		t.Run("sin sesión "+p.metodo+" "+p.ruta, func(t *testing.T) {
			p.sinCookie = true
			r := a.hacer(p).quiere(t, http.StatusUnauthorized)
			if cod := r.codigoError(t); cod != "sin_sesion" || !strings.Contains(string(r.cuerpo), msjSinSesion) {
				t.Errorf("error = %s; quiero sin_sesion", r.cuerpo)
			}
		})
		t.Run("Origin ajeno "+p.metodo+" "+p.ruta, func(t *testing.T) {
			p.cabeceras = map[string]string{"Origin": "http://evil.example"}
			a.hacer(p).quiere(t, http.StatusForbidden)
		})
	}
}

// 10.1: métodos incorrectos devuelven 405.
func TestRutasTicket_MetodoIncorrecto(t *testing.T) {
	a := nuevaAPI(t, true)
	cuerpo := `{}`
	for _, p := range []pedido{
		{metodo: "POST", ruta: "/api/caja/ticket", cuerpo: &cuerpo},
		{metodo: "DELETE", ruta: "/api/caja/ticket"},
		{metodo: "GET", ruta: "/api/caja/ticket/escanear"},
		{metodo: "PUT", ruta: "/api/caja/ticket/escanear", cuerpo: &cuerpo},
		{metodo: "GET", ruta: "/api/caja/ticket/items/1/supr"},
		{metodo: "DELETE", ruta: "/api/caja/ticket/items/1/supr"},
		{metodo: "GET", ruta: "/api/caja/ticket/producto-rapido"},
		{metodo: "PUT", ruta: "/api/caja/ticket/producto-rapido", cuerpo: &cuerpo},
	} {
		if r := a.hacer(p); r.codigo != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d; quiero 405", p.metodo, p.ruta, r.codigo)
		}
	}
}

// RF-20, RF-05, RF-68, RNF-12, RNF-15: sin turno -> 409 sin_turno; con turno
// sin ticket -> 200 {"venta":null}; con ticket -> enteros *_centavos /
// *_milesimas, unidades, ultimo_item_id y fecha UTC ...000Z sin decimales.
func TestGetTicket_SinTurnoYConTicket(t *testing.T) {
	sin := nuevaAPI(t, false)
	r := sin.get("/api/caja/ticket").quiere(t, http.StatusConflict)
	if cod := r.codigoError(t); cod != "sin_turno" {
		t.Errorf("codigo = %s; quiero sin_turno", cod)
	}

	a := nuevaAPI(t, true)
	r = a.get("/api/caja/ticket").quiere(t, http.StatusOK)
	if strings.TrimSpace(string(r.cuerpo)) != `{"venta":null}` {
		t.Errorf("cuerpo = %s; quiero {\"venta\":null}", r.cuerpo)
	}

	a.sembrarProducto("Coca-Cola 2.25L", 150_000, "7790895000997")
	a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"lector","multiplicador":3}`).quiere(t, http.StatusOK)

	r = a.get("/api/caja/ticket").quiere(t, http.StatusOK)
	if regexp.MustCompile(`":\s*-?\d+\.\d+`).Match(r.cuerpo) {
		t.Errorf("la respuesta contiene números decimales: %s", r.cuerpo)
	}
	if !strings.Contains(string(r.cuerpo), `"fecha_hora":"2026-12-02T00:30:00.000Z"`) {
		t.Errorf("fecha_hora sin formato UTC con ms: %s", r.cuerpo)
	}
	var resp struct {
		Venta struct {
			ID                 int64  `json:"id"`
			NumeroTicket       int64  `json:"numero_ticket"`
			TurnoID            int64  `json:"turno_id"`
			Estado             string `json:"estado"`
			TotalBrutoCentavos int64  `json:"total_bruto_centavos"`
			AjustesCentavos    int64  `json:"ajustes_centavos"`
			TotalFinalCentavos int64  `json:"total_final_centavos"`
			Unidades           int64  `json:"unidades"`
			UltimoItemID       *int64 `json:"ultimo_item_id"`
			Items              []struct {
				ID                     int64  `json:"id"`
				Tipo                   string `json:"tipo"`
				Descripcion            string `json:"descripcion"`
				CantidadMilesimas      int64  `json:"cantidad_milesimas"`
				UnidadesPorPack        int64  `json:"unidades_por_pack"`
				PrecioUnitarioCentavos int64  `json:"precio_unitario_centavos"`
				ImporteCentavos        int64  `json:"importe_centavos"`
			} `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(r.cuerpo, &resp); err != nil {
		t.Fatalf("JSON inválido: %v (%s)", err, r.cuerpo)
	}
	v := resp.Venta
	if v.Estado != "EnCurso" || v.TotalFinalCentavos != 450_000 || v.Unidades != 3 || v.UltimoItemID == nil || len(v.Items) != 1 || *v.UltimoItemID != v.Items[0].ID {
		t.Errorf("venta = %+v", v)
	}
}

// CP-01, CP-02, RF-01, RF-20, RN-20, RNF-12: escanear con 200, tabla 400
// datos_invalidos, 404 codigo_inexistente, 409 sin_turno y 409 no_disponible.
func TestPostEscanear_CodigosEstadoYValidacion(t *testing.T) {
	sin := nuevaAPI(t, false)
	if cod := sin.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"lector"}`).
		quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("sin turno codigo = %s; quiero sin_turno", cod)
	}

	a := nuevaAPI(t, true)
	a.sembrarProducto("Coca-Cola 2.25L", 150_000, "7790895000997")

	// Flujo CP-01 por HTTP: 3* EAN + 02 ($1.500) + EAN -> x4 + Pan, total $7.500, 5 u.
	a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"teclado","multiplicador":3}`).quiere(t, http.StatusOK)
	a.post("/api/caja/ticket/escanear", `{"codigo":"02","origen":"teclado","multiplicador":1,"importe_centavos":150000}`).quiere(t, http.StatusOK)
	r := a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"lector"}`).quiere(t, http.StatusOK)
	if !strings.Contains(string(r.cuerpo), `"total_final_centavos":750000`) || !strings.Contains(string(r.cuerpo), `"unidades":5`) {
		t.Errorf("CP-01 respuesta inesperada: %s", r.cuerpo)
	}

	invalidos := []struct{ nombre, cuerpo string }{
		{"JSON roto", `{"codigo":`},
		{"campo desconocido", `{"codigo":"7790895000997","origen":"lector","extra":1}`},
		{"dos objetos JSON", `{"codigo":"7790895000997","origen":"lector"}{}`},
		{"multiplicador 0", `{"codigo":"7790895000997","origen":"lector","multiplicador":0}`},
		{"multiplicador -1", `{"codigo":"7790895000997","origen":"lector","multiplicador":-1}`},
		{"multiplicador 1001", `{"codigo":"7790895000997","origen":"lector","multiplicador":1001}`},
		{"multiplicador decimal", `{"codigo":"7790895000997","origen":"lector","multiplicador":1.5}`},
		{"origen inválido", `{"codigo":"7790895000997","origen":"voz"}`},
		{"código vacío", `{"codigo":"","origen":"teclado"}`},
		{"genérico sin importe", `{"codigo":"02","origen":"teclado"}`},
		{"genérico importe 0", `{"codigo":"02","origen":"teclado","importe_centavos":0}`},
		{"genérico importe negativo", `{"codigo":"02","origen":"teclado","importe_centavos":-100}`},
		{"genérico importe decimal", `{"codigo":"02","origen":"teclado","importe_centavos":1500.5}`},
	}
	for _, c := range invalidos {
		t.Run(c.nombre, func(t *testing.T) {
			if cod := a.post("/api/caja/ticket/escanear", c.cuerpo).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
				t.Errorf("codigo = %s; quiero datos_invalidos", cod)
			}
		})
	}

	// 404 codigo_inexistente
	if cod := a.post("/api/caja/ticket/escanear", `{"codigo":"7799999000011","origen":"lector"}`).
		quiere(t, http.StatusNotFound).codigoError(t); cod != "codigo_inexistente" {
		t.Errorf("inexistente = %s; quiero codigo_inexistente", cod)
	}
	// 409 no_disponible (PLU 100-399)
	if cod := a.post("/api/caja/ticket/escanear", `{"codigo":"101","origen":"teclado"}`).
		quiere(t, http.StatusConflict).codigoError(t); cod != "no_disponible" {
		t.Errorf("PLU 101 = %s; quiero no_disponible", cod)
	}
}

// RF-20, RN-21, Sección 5: Supr por HTTP devuelve 200 actualizado; 400 si {id}
// es inválido; 404 no_existe si no pertenece al ticket; 409 sin_turno sin turno.
func TestPostSuprimirItem_200YErrores(t *testing.T) {
	sin := nuevaAPI(t, false)
	if cod := sin.post("/api/caja/ticket/items/1/supr", "").quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("sin turno = %s; quiero sin_turno", cod)
	}

	a := nuevaAPI(t, true)
	a.sembrarProducto("Coca-Cola 2.25L", 150_000, "7790895000997")
	r := a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"lector","multiplicador":2}`).quiere(t, http.StatusOK)
	var esc struct {
		Venta struct {
			Items []struct {
				ID int64 `json:"id"`
			} `json:"items"`
		} `json:"venta"`
	}
	_ = json.Unmarshal(r.cuerpo, &esc)
	itemID := esc.Venta.Items[0].ID

	// 400 datos_invalidos
	for _, malo := range []string{"abc", "0", "-5"} {
		if cod := a.post(fmt.Sprintf("/api/caja/ticket/items/%s/supr", malo), "").quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("id=%s -> %s; quiero datos_invalidos", malo, cod)
		}
	}
	// 404 no_existe
	if cod := a.post("/api/caja/ticket/items/99999/supr", "").quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
		t.Errorf("id inexistente -> %s; quiero no_existe", cod)
	}

	// 200 decrementa x2 -> x1 y x1 -> vacío
	r = a.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", itemID), "").quiere(t, http.StatusOK)
	if !strings.Contains(string(r.cuerpo), `"total_final_centavos":150000`) {
		t.Errorf("x2 -> x1: %s", r.cuerpo)
	}
	r = a.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", itemID), "").quiere(t, http.StatusOK)
	if !strings.Contains(string(r.cuerpo), `"total_final_centavos":0`) || !strings.Contains(string(r.cuerpo), `"unidades":0`) {
		t.Errorf("x1 -> vacío: %s", r.cuerpo)
	}
	// Ya en 0 -> 404 no_existe
	if cod := a.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", itemID), "").quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
		t.Errorf("ya en 0 -> %s; quiero no_existe", cod)
	}
}

// CP-02, RF-01, RNF-12: POST /api/caja/ticket/producto-rapido responde 201 con
// {venta, producto}; valida datos (400), código repetido (409) y turno (409).
func TestPostProductoRapido_201YValidacion(t *testing.T) {
	sin := nuevaAPI(t, false)
	if cod := sin.post("/api/caja/ticket/producto-rapido", `{"codigo":"7799999000011","nombre":"Alfajor","precio_venta_centavos":80000,"categoria_id":1}`).
		quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("sin turno = %s; quiero sin_turno", cod)
	}

	a := nuevaAPI(t, true)
	catID := a.categoriaGeneral()
	a.sembrarProducto("Coca-Cola 2.25L", 150_000, "7790895000997")

	r := a.post("/api/caja/ticket/producto-rapido", fmt.Sprintf(
		`{"codigo":"7799999000011","nombre":"Alfajor Jorgito","precio_venta_centavos":80000,"categoria_id":%d,"marca":"Jorgito","costo_centavos":50000,"multiplicador":2}`,
		catID)).quiere(t, http.StatusCreated)
	var creado struct {
		Venta struct {
			TotalFinalCentavos int64 `json:"total_final_centavos"`
			Unidades           int64 `json:"unidades"`
		} `json:"venta"`
		Producto struct {
			ID                  int64  `json:"id"`
			Nombre              string `json:"nombre"`
			PrecioVentaCentavos int64  `json:"precio_venta_centavos"`
			Codigo              string `json:"codigo"`
		} `json:"producto"`
	}
	if err := json.Unmarshal(r.cuerpo, &creado); err != nil {
		t.Fatalf("JSON inválido: %v (%s)", err, r.cuerpo)
	}
	if creado.Producto.ID <= 0 || creado.Producto.Nombre != "Alfajor Jorgito" || creado.Producto.PrecioVentaCentavos != 80_000 || creado.Producto.Codigo != "7799999000011" {
		t.Errorf("producto = %+v", creado.Producto)
	}
	if creado.Venta.TotalFinalCentavos != 160_000 || creado.Venta.Unidades != 2 {
		t.Errorf("venta = %+v; quiero 160000 y 2", creado.Venta)
	}

	// 409 código ya existente
	if cod := a.post("/api/caja/ticket/producto-rapido", fmt.Sprintf(
		`{"codigo":"7790895000997","nombre":"Otra Cola","precio_venta_centavos":100000,"categoria_id":%d}`, catID)).
		quiere(t, http.StatusConflict).codigoError(t); cod == "" {
		t.Error("se esperaba código de error 409")
	}

	// 400 datos_invalidos
	invalidos := []struct{ nombre, cuerpo string }{
		{"precio 0", fmt.Sprintf(`{"codigo":"7799999000022","nombre":"X","precio_venta_centavos":0,"categoria_id":%d}`, catID)},
		{"precio negativo", fmt.Sprintf(`{"codigo":"7799999000022","nombre":"X","precio_venta_centavos":-10,"categoria_id":%d}`, catID)},
		{"precio decimal", fmt.Sprintf(`{"codigo":"7799999000022","nombre":"X","precio_venta_centavos":100.5,"categoria_id":%d}`, catID)},
		{"nombre vacío", fmt.Sprintf(`{"codigo":"7799999000022","nombre":"  ","precio_venta_centavos":10000,"categoria_id":%d}`, catID)},
		{"categoría inexistente", `{"codigo":"7799999000022","nombre":"X","precio_venta_centavos":10000,"categoria_id":99999}`},
		{"código reservado 02", fmt.Sprintf(`{"codigo":"02","nombre":"X","precio_venta_centavos":10000,"categoria_id":%d}`, catID)},
		{"código reservado 101", fmt.Sprintf(`{"codigo":"101","nombre":"X","precio_venta_centavos":10000,"categoria_id":%d}`, catID)},
		{"campo desconocido", fmt.Sprintf(`{"codigo":"7799999000022","nombre":"X","precio_venta_centavos":10000,"categoria_id":%d,"foo":1}`, catID)},
	}
	for _, c := range invalidos {
		t.Run(c.nombre, func(t *testing.T) {
			if cod := a.post("/api/caja/ticket/producto-rapido", c.cuerpo).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
				t.Errorf("codigo = %s; quiero datos_invalidos", cod)
			}
		})
	}
}
