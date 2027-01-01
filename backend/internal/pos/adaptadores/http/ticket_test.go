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
	"pos/backend/internal/shared/db/dbtest"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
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
	pos  *posservicio.Servicio
}

func nuevaAPI(t *testing.T, abrirTurno bool) *api {
	t.Helper()
	b, err := dbtest.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"))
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
	a := &api{t: t, h: h, base: b, cat: cat, cont: cont, pos: posSvc}
	if abrirTurno {
		ctx := sesion.ConDispositivo(t.Context(), cajaPC)
		if _, err := cont.AbrirTurno(ctx, 2_000_000); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

func (a *api) categoriaGeneral() int64 {
	return a.categoriaPorNombre("Almacén", "General")
}

func (a *api) categoriaPorNombre(rubro, nombre string) int64 {
	a.t.Helper()
	var id int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), `SELECT c.id FROM categoria c
		JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = ? AND c.nombre = ? AND c.deleted_at IS NULL`, rubro, nombre).Scan(&id); err != nil {
		a.t.Fatalf("categoría %s/%s: %v", rubro, nombre, err)
	}
	return id
}

func (a *api) rubroPorNombre(nombre string) int64 {
	a.t.Helper()
	var id int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(),
		"SELECT id FROM rubro WHERE nombre = ? AND deleted_at IS NULL", nombre).Scan(&id); err != nil {
		a.t.Fatalf("rubro %s: %v", nombre, err)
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

func (a *api) sembrarNormalSinCodigo(nombre string, precio int64) int64 {
	a.t.Helper()
	ctx := sesion.ConDispositivo(a.t.Context(), cajaPC)
	pVal := dinero.Centavos(precio)
	p, err := a.cat.CrearProducto(ctx, catdominio.DatosProducto{
		Nombre:              nombre,
		CategoriaID:         a.categoriaGeneral(),
		Tipo:                catdominio.TipoNormal,
		CostoCentavos:       40_000,
		PrecioVentaCentavos: &pVal,
	})
	if err != nil {
		a.t.Fatal(err)
	}
	return p.ID
}

func (a *api) sembrarPesable(nombre string, plu int64, precioKg int64, catID int64) int64 {
	a.t.Helper()
	ctx := sesion.ConDispositivo(a.t.Context(), cajaPC)
	pKg := dinero.Centavos(precioKg)
	p, err := a.cat.CrearProducto(ctx, catdominio.DatosProducto{
		Nombre:           nombre,
		CategoriaID:      catID,
		Tipo:             catdominio.TipoPesable,
		PLU:              &plu,
		CostoCentavos:    75_000, // bajo las ofertas por kilo de las pruebas (RN-25)
		PrecioKgCentavos: &pKg,
	})
	if err != nil {
		a.t.Fatal(err)
	}
	return p.ID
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
	if cuerpo != "" || strings.HasSuffix(ruta, "/escanear") || strings.HasSuffix(ruta, "/producto-rapido") ||
		strings.HasSuffix(ruta, "/pesables") || strings.HasSuffix(ruta, "/productos") {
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
		{metodo: "POST", ruta: "/api/caja/ticket/items/1/sumar", cuerpo: &vacio},
		{metodo: "POST", ruta: "/api/caja/ticket/items/1/quitar", cuerpo: &vacio},
		{metodo: "POST", ruta: "/api/caja/ticket/producto-rapido", cuerpo: &vacio},
		{metodo: "GET", ruta: "/api/caja/panel"},
		{metodo: "GET", ruta: "/api/caja/ticket/codigo/101"},
		{metodo: "POST", ruta: "/api/caja/ticket/pesables", cuerpo: &vacio},
		{metodo: "POST", ruta: "/api/caja/ticket/productos", cuerpo: &vacio},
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
		{metodo: "GET", ruta: "/api/caja/ticket/items/1/sumar"},
		{metodo: "GET", ruta: "/api/caja/ticket/producto-rapido"},
		{metodo: "PUT", ruta: "/api/caja/ticket/producto-rapido", cuerpo: &cuerpo},
		{metodo: "POST", ruta: "/api/caja/panel", cuerpo: &cuerpo},
		{metodo: "DELETE", ruta: "/api/caja/panel"},
		{metodo: "POST", ruta: "/api/caja/ticket/codigo/101", cuerpo: &cuerpo},
		{metodo: "DELETE", ruta: "/api/caja/ticket/codigo/101"},
		{metodo: "GET", ruta: "/api/caja/ticket/pesables"},
		{metodo: "PUT", ruta: "/api/caja/ticket/pesables", cuerpo: &cuerpo},
		{metodo: "GET", ruta: "/api/caja/ticket/productos"},
		{metodo: "PUT", ruta: "/api/caja/ticket/productos", cuerpo: &cuerpo},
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

	// 404 codigo_inexistente / plu_no_cargado / generico_no_cargado
	if cod := a.post("/api/caja/ticket/escanear", `{"codigo":"7799999000011","origen":"lector"}`).
		quiere(t, http.StatusNotFound).codigoError(t); cod != "codigo_inexistente" {
		t.Errorf("inexistente = %s; quiero codigo_inexistente", cod)
	}
	if cod := a.post("/api/caja/ticket/escanear", `{"codigo":"101","origen":"teclado"}`).
		quiere(t, http.StatusNotFound).codigoError(t); cod != "plu_no_cargado" {
		t.Errorf("PLU 101 sin cargar = %s; quiero plu_no_cargado", cod)
	}
	if cod := a.post("/api/caja/ticket/escanear", `{"codigo":"07","origen":"teclado","importe_centavos":100000}`).
		quiere(t, http.StatusNotFound).codigoError(t); cod != "generico_no_cargado" {
		t.Errorf("genérico 07 sin cargar = %s; quiero generico_no_cargado", cod)
	}
	if cod := a.post("/api/caja/ticket/escanear", `{"codigo":"101","origen":"lector"}`).
		quiere(t, http.StatusNotFound).codigoError(t); cod != "codigo_inexistente" {
		t.Errorf("PLU 101 por lector = %s; quiero codigo_inexistente", cod)
	}

	// Con PLU 101 cargado: teclado acepta gramos o importe, rechaza multiplicador != 1 y ambos campos.
	a.sembrarPesable("Jamón cocido", 101, 1_200_000, a.categoriaPorNombre("Fiambrería", "Fiambrería"))
	r101 := a.post("/api/caja/ticket/escanear", `{"codigo":"101","origen":"teclado","gramos_milesimas":250}`).quiere(t, http.StatusOK)
	if !strings.Contains(string(r101.cuerpo), `"total_final_centavos":1050000`) || !strings.Contains(string(r101.cuerpo), `"unidades":6`) {
		t.Errorf("101 teclado 250g = %s", r101.cuerpo)
	}
	for _, c := range []struct{ nombre, cuerpo string }{
		{"pesable con multiplicador != 1", `{"codigo":"101","origen":"teclado","multiplicador":2,"gramos_milesimas":250}`},
		{"pesable con gramos e importe", `{"codigo":"101","origen":"teclado","gramos_milesimas":250,"importe_centavos":300000}`},
		{"pesable sin gramos ni importe", `{"codigo":"101","origen":"teclado"}`},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if cod := a.post("/api/caja/ticket/escanear", c.cuerpo).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
				t.Errorf("codigo = %s; quiero datos_invalidos", cod)
			}
		})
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

// RF-01, RF-05, RF-20, RF-28, RF-29, RF-59, RF-60, RF-63, RF-68, RN-06, RN-17,
// RN-20, RN-21, RNF-04, RNF-12, RNF-15, HU-02, HU-18, CP-40.
func TestGetPanel_200YOrden_RF63(t *testing.T) {
	sin := nuevaAPI(t, false)
	// Sin turno se lee igual (solo lectura): turno_id null y los Más usados que tendría la apertura.
	var sinTurno struct {
		TurnoID   *int64 `json:"turno_id"`
		MasUsados []struct {
			ProductoID int64 `json:"producto_id"`
		} `json:"mas_usados"`
	}
	cuerpo := sin.get("/api/caja/panel").quiere(t, http.StatusOK).cuerpo
	if err := json.Unmarshal(cuerpo, &sinTurno); err != nil {
		t.Fatal(err)
	}
	if sinTurno.TurnoID != nil || len(sinTurno.MasUsados) == 0 {
		t.Errorf("sin turno = %+v; quiero turno_id null y productos", sinTurno)
	}

	a := nuevaAPI(t, true)
	ctx := sesion.ConDispositivo(t.Context(), cajaPC)
	catBeb, err := a.cat.CrearCategoria(ctx, catdominio.DatosCategoria{
		RubroID: a.rubroPorNombre("Almacén"), Nombre: "Bebidas y Copetín", MargenObjetivoPB: 3000,
	})
	if err != nil {
		t.Fatal(err)
	}
	catRot, err := a.cat.CrearCategoria(ctx, catdominio.DatosCategoria{
		RubroID: a.rubroPorNombre("Almacén"), Nombre: "Rotisería", MargenObjetivoPB: 3000,
	})
	if err != nil {
		t.Fatal(err)
	}
	jamonID := a.sembrarPesable("Jamón cocido", 101, 1_200_000, a.categoriaPorNombre("Fiambrería", "Fiambrería"))
	a.sembrarPesable("Aceitunas", 310, 650_000, catBeb.ID)
	a.sembrarPesable("Pollo arrollado", 350, 900_000, catRot.ID)
	a.sembrarNormalSinCodigo("Hielo 2 kg", 100_000)

	r := a.get("/api/caja/panel").quiere(t, http.StatusOK)
	if regexp.MustCompile(`":\s*-?\d+\.\d+`).Match(r.cuerpo) {
		t.Errorf("el panel contiene números decimales: %s", r.cuerpo)
	}
	var resp struct {
		TurnoID   int64 `json:"turno_id"`
		MasUsados []struct {
			Posicion            int     `json:"posicion"`
			ProductoID          int64   `json:"producto_id"`
			Nombre              string  `json:"nombre"`
			Tipo                string  `json:"tipo"`
			CodigoGenerico      *string `json:"codigo_generico"`
			PLU                 *int64  `json:"plu"`
			PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
			PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
			CategoriaID         int64   `json:"categoria_id"`
			CategoriaNombre     string  `json:"categoria_nombre"`
			RubroID             int64   `json:"rubro_id"`
			RubroNombre         string  `json:"rubro_nombre"`
			Activo              bool    `json:"activo"`
		} `json:"mas_usados"`
		Categorias []struct {
			CategoriaID     int64   `json:"categoria_id"`
			CategoriaNombre string  `json:"categoria_nombre"`
			RubroID         int64   `json:"rubro_id"`
			RubroNombre     string  `json:"rubro_nombre"`
			Atajo           *string `json:"atajo"`
			Productos       []struct {
				ProductoID       int64   `json:"producto_id"`
				Nombre           string  `json:"nombre"`
				Tipo             string  `json:"tipo"`
				CodigoGenerico   *string `json:"codigo_generico"`
				PLU              *int64  `json:"plu"`
				PrecioKgCentavos *int64  `json:"precio_kg_centavos"`
				RubroNombre      string  `json:"rubro_nombre"`
			} `json:"productos"`
		} `json:"categorias"`
	}
	if err := json.Unmarshal(r.cuerpo, &resp); err != nil {
		t.Fatalf("JSON inválido: %v (%s)", err, r.cuerpo)
	}
	if resp.TurnoID <= 0 || len(resp.MasUsados) < 6 {
		t.Fatalf("panel = %+v", resp)
	}
	wantCats := []string{"Fiambrería", "Panadería", "Verdulería", "Almacén", "Bebidas y Copetín", "Rotisería"}
	if len(resp.Categorias) != len(wantCats) {
		t.Fatalf("categorias = %d; quiero %d (%+v)", len(resp.Categorias), len(wantCats), resp.Categorias)
	}
	for i, w := range wantCats {
		c := resp.Categorias[i]
		if c.CategoriaNombre != w {
			t.Errorf("categoria[%d] = %q; quiero %q", i, c.CategoriaNombre, w)
		}
		if i < 4 && (c.Atajo == nil || *c.Atajo != fmt.Sprintf("Alt+%d", 2+i)) {
			t.Errorf("categoria[%d] atajo = %v; quiero Alt+%d", i, c.Atajo, 2+i)
		}
		if i >= 4 && c.Atajo != nil {
			t.Errorf("categoria[%d] atajo = %q; quiero nil", i, *c.Atajo)
		}
	}
	fiam := resp.Categorias[0].Productos
	if len(fiam) != 2 || fiam[0].CodigoGenerico == nil || *fiam[0].CodigoGenerico != "01" ||
		fiam[1].ProductoID != jamonID || fiam[1].PLU == nil || *fiam[1].PLU != 101 ||
		fiam[1].PrecioKgCentavos == nil || *fiam[1].PrecioKgCentavos != 1_200_000 ||
		fiam[1].RubroNombre != "Fiambrería" {
		t.Errorf("Fiambrería = %+v", fiam)
	}
}

// RN-20, RF-28, RF-59, RF-63, HU-02: GET /api/caja/ticket/codigo/{codigo}
// devuelve 200 con producto, 404 generico_no_cargado / plu_no_cargado,
// 409 sin_turno / pesable_sin_precio o 400 datos_invalidos.
func TestGetCodigoCaja_200YErrores_RN20(t *testing.T) {
	sin := nuevaAPI(t, false)
	if cod := sin.get("/api/caja/ticket/codigo/02").quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("sin turno = %s; quiero sin_turno", cod)
	}

	a := nuevaAPI(t, true)
	catFiam := a.categoriaPorNombre("Fiambrería", "Fiambrería")
	jamonID := a.sembrarPesable("Jamón cocido", 101, 1_200_000, catFiam)
	a.sembrarPesable("Salame sin precio", 105, 0, catFiam)

	r02 := a.get("/api/caja/ticket/codigo/02").quiere(t, http.StatusOK)
	var p02 struct {
		Producto struct {
			Nombre         string  `json:"nombre"`
			Tipo           string  `json:"tipo"`
			CodigoGenerico *string `json:"codigo_generico"`
			RubroNombre    string  `json:"rubro_nombre"`
		} `json:"producto"`
	}
	if err := json.Unmarshal(r02.cuerpo, &p02); err != nil {
		t.Fatal(err)
	}
	if p02.Producto.Nombre != "Pan" || p02.Producto.Tipo != "PRECIO_LIBRE" || p02.Producto.CodigoGenerico == nil || *p02.Producto.CodigoGenerico != "02" {
		t.Errorf("02 = %+v", p02.Producto)
	}

	r101 := a.get("/api/caja/ticket/codigo/101").quiere(t, http.StatusOK)
	if regexp.MustCompile(`":\s*-?\d+\.\d+`).Match(r101.cuerpo) {
		t.Errorf("respuesta con decimales: %s", r101.cuerpo)
	}
	var p101 struct {
		Producto struct {
			ProductoID       int64  `json:"producto_id"`
			Nombre           string `json:"nombre"`
			Tipo             string `json:"tipo"`
			PLU              *int64 `json:"plu"`
			PrecioKgCentavos *int64 `json:"precio_kg_centavos"`
			RubroNombre      string `json:"rubro_nombre"`
			CategoriaNombre  string `json:"categoria_nombre"`
		} `json:"producto"`
	}
	if err := json.Unmarshal(r101.cuerpo, &p101); err != nil {
		t.Fatal(err)
	}
	if p101.Producto.ProductoID != jamonID || p101.Producto.PLU == nil || *p101.Producto.PLU != 101 ||
		p101.Producto.PrecioKgCentavos == nil || *p101.Producto.PrecioKgCentavos != 1_200_000 ||
		p101.Producto.RubroNombre != "Fiambrería" {
		t.Errorf("101 = %+v", p101.Producto)
	}

	if r := a.get("/api/caja/ticket/codigo/07").quiere(t, http.StatusNotFound); r.codigoError(t) != "generico_no_cargado" {
		t.Errorf("07 = %s; quiero generico_no_cargado", r.cuerpo)
	}
	r199 := a.get("/api/caja/ticket/codigo/199").quiere(t, http.StatusNotFound)
	if r199.codigoError(t) != "plu_no_cargado" || !strings.Contains(string(r199.cuerpo), "PLU 199") {
		t.Errorf("199 = %s; quiero plu_no_cargado con PLU 199", r199.cuerpo)
	}
	if cod := a.get("/api/caja/ticket/codigo/105").quiere(t, http.StatusConflict).codigoError(t); cod != "pesable_sin_precio" {
		t.Errorf("105 sin precio = %s; quiero pesable_sin_precio", cod)
	}
	for _, malo := range []string{"abc", "400", "00", "7790895000997"} {
		if cod := a.get("/api/caja/ticket/codigo/"+malo).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s = %s; quiero datos_invalidos", malo, cod)
		}
	}
}

// RF-29, RF-60, RF-63, RF-68, RN-06, RNF-12, HU-02, HU-18, CP-40:
// POST /api/caja/ticket/pesables por gramos y por importe exacto sin recálculo.
func TestPostPesables_GramosEImporte_RF29_CP40(t *testing.T) {
	sin := nuevaAPI(t, false)
	if cod := sin.post("/api/caja/ticket/pesables", `{"producto_id":1,"gramos_milesimas":250}`).
		quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("sin turno = %s; quiero sin_turno", cod)
	}

	a := nuevaAPI(t, true)
	catFiam := a.categoriaPorNombre("Fiambrería", "Fiambrería")
	rubroFiam := a.rubroPorNombre("Fiambrería")
	jamonID := a.sembrarPesable("Jamón cocido", 101, 1_200_000, catFiam)
	sinPrecioID := a.sembrarPesable("Salame sin precio", 105, 0, catFiam)
	hieloID := a.sembrarNormalSinCodigo("Hielo 2 kg", 100_000)

	// HU-02 por gramos: 250 g -> $3.000.
	r1 := a.post("/api/caja/ticket/pesables", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":250}`, jamonID)).quiere(t, http.StatusOK)
	if !strings.Contains(string(r1.cuerpo), `"total_final_centavos":300000`) || !strings.Contains(string(r1.cuerpo), `"unidades":1`) {
		t.Errorf("250 g = %s", r1.cuerpo)
	}

	// CP-40 por importe: $1.000 -> 83 g por $1.000 exacto, línea separada.
	r2 := a.post("/api/caja/ticket/pesables", fmt.Sprintf(`{"producto_id":%d,"importe_centavos":100000}`, jamonID)).quiere(t, http.StatusOK)
	if regexp.MustCompile(`":\s*-?\d+\.\d+`).Match(r2.cuerpo) {
		t.Errorf("respuesta con decimales: %s", r2.cuerpo)
	}
	var resp struct {
		Venta struct {
			TotalFinalCentavos int64 `json:"total_final_centavos"`
			Unidades           int64 `json:"unidades"`
			Items              []struct {
				ID                     int64  `json:"id"`
				RubroID                *int64 `json:"rubro_id"`
				RubroNombre            string `json:"rubro_nombre"`
				Tipo                   string `json:"tipo"`
				CantidadMilesimas      int64  `json:"cantidad_milesimas"`
				PrecioUnitarioCentavos int64  `json:"precio_unitario_centavos"`
				ImporteCentavos        int64  `json:"importe_centavos"`
			} `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(r2.cuerpo, &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Venta.Items) != 2 || resp.Venta.Unidades != 2 || resp.Venta.TotalFinalCentavos != 400_000 {
		t.Fatalf("CP-40 venta = %+v; quiero 2 ítems, 2 unidades y $4.000", resp.Venta)
	}
	cp40 := resp.Venta.Items[1]
	// La insignia del ticket necesita el nombre del rubro de cada renglón.
	if cp40.RubroNombre != "Fiambrería" {
		t.Errorf("rubro_nombre = %q; quiero Fiambrería", cp40.RubroNombre)
	}
	if cp40.Tipo != "PESABLE" || cp40.RubroID == nil || *cp40.RubroID != rubroFiam ||
		cp40.CantidadMilesimas != 83 || cp40.ImporteCentavos != 100_000 || cp40.PrecioUnitarioCentavos != 1_200_000 {
		t.Errorf("ítem CP-40 = %+v", cp40)
	}

	if cod := a.post("/api/caja/ticket/pesables", `{"producto_id":999999,"gramos_milesimas":250}`).quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
		t.Errorf("inexistente = %s; quiero no_existe", cod)
	}
	if cod := a.post("/api/caja/ticket/pesables", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":250}`, sinPrecioID)).quiere(t, http.StatusConflict).codigoError(t); cod != "pesable_sin_precio" {
		t.Errorf("sin precio = %s; quiero pesable_sin_precio", cod)
	}

	invalidos := []struct{ nombre, cuerpo string }{
		{"cuerpo vacío", ``},
		{"sin gramos ni importe", fmt.Sprintf(`{"producto_id":%d}`, jamonID)},
		{"ambos nulos", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":null,"importe_centavos":null}`, jamonID)},
		{"ambos presentes", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":250,"importe_centavos":300000}`, jamonID)},
		{"gramos 0", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":0}`, jamonID)},
		{"gramos > 1.000.000", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":1000001}`, jamonID)},
		{"gramos decimal", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":250.5}`, jamonID)},
		{"importe 0", fmt.Sprintf(`{"producto_id":%d,"importe_centavos":0}`, jamonID)},
		{"importe decimal", fmt.Sprintf(`{"producto_id":%d,"importe_centavos":100.5}`, jamonID)},
		{"importe que da 0 g", fmt.Sprintf(`{"producto_id":%d,"importe_centavos":100}`, jamonID)},
		{"campo desconocido", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":250,"extra":1}`, jamonID)},
		{"producto NORMAL", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":250}`, hieloID)},
	}
	for _, c := range invalidos {
		t.Run(c.nombre, func(t *testing.T) {
			if cod := a.post("/api/caja/ticket/pesables", c.cuerpo).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
				t.Errorf("codigo = %s; quiero datos_invalidos", cod)
			}
		})
	}
}

// RF-01, RF-27, RF-60, RF-63, RF-68: POST /api/caja/ticket/productos agrega
// producto NORMAL directo por producto_id con multiplicador y agrupación.
func TestPostProductosPanel_200YValidacion_RF63(t *testing.T) {
	sin := nuevaAPI(t, false)
	if cod := sin.post("/api/caja/ticket/productos", `{"producto_id":1}`).
		quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("sin turno = %s; quiero sin_turno", cod)
	}

	a := nuevaAPI(t, true)
	hieloID := a.sembrarNormalSinCodigo("Hielo 2 kg", 100_000)
	jamonID := a.sembrarPesable("Jamón cocido", 101, 1_200_000, a.categoriaPorNombre("Fiambrería", "Fiambrería"))

	r := a.post("/api/caja/ticket/productos", fmt.Sprintf(`{"producto_id":%d,"multiplicador":2}`, hieloID)).quiere(t, http.StatusOK)
	if !strings.Contains(string(r.cuerpo), `"total_final_centavos":200000`) || !strings.Contains(string(r.cuerpo), `"unidades":2`) {
		t.Errorf("2* Hielo = %s", r.cuerpo)
	}
	// Sin multiplicador toma default 1 y agrupa a x3.
	r = a.post("/api/caja/ticket/productos", fmt.Sprintf(`{"producto_id":%d}`, hieloID)).quiere(t, http.StatusOK)
	if !strings.Contains(string(r.cuerpo), `"total_final_centavos":300000`) || !strings.Contains(string(r.cuerpo), `"unidades":3`) {
		t.Errorf("Hielo agrupado = %s", r.cuerpo)
	}

	if cod := a.post("/api/caja/ticket/productos", `{"producto_id":999999}`).quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
		t.Errorf("inexistente = %s; quiero no_existe", cod)
	}
	for _, c := range []struct{ nombre, cuerpo string }{
		{"multiplicador 0", fmt.Sprintf(`{"producto_id":%d,"multiplicador":0}`, hieloID)},
		{"multiplicador 1001", fmt.Sprintf(`{"producto_id":%d,"multiplicador":1001}`, hieloID)},
		{"multiplicador decimal", fmt.Sprintf(`{"producto_id":%d,"multiplicador":1.5}`, hieloID)},
		{"campo desconocido", fmt.Sprintf(`{"producto_id":%d,"extra":1}`, hieloID)},
		{"pesable en /productos", fmt.Sprintf(`{"producto_id":%d}`, jamonID)},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			if cod := a.post("/api/caja/ticket/productos", c.cuerpo).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
				t.Errorf("codigo = %s; quiero datos_invalidos", cod)
			}
		})
	}
}

// RN-21: Supr por HTTP borra línea completa en PESABLE > 1 kg (1.500 g) y
// en PESABLE por importe (83 g / $1.000), dejando ITEM_BORRADO en auditoría.
func TestPostSuprimirItem_PesableCompleto_RN21(t *testing.T) {
	a := nuevaAPI(t, true)
	jamonID := a.sembrarPesable("Jamón cocido", 101, 1_200_000, a.categoriaPorNombre("Fiambrería", "Fiambrería"))

	a.post("/api/caja/ticket/pesables", fmt.Sprintf(`{"producto_id":%d,"gramos_milesimas":1500}`, jamonID)).quiere(t, http.StatusOK)
	r := a.post("/api/caja/ticket/pesables", fmt.Sprintf(`{"producto_id":%d,"importe_centavos":100000}`, jamonID)).quiere(t, http.StatusOK)

	var esc struct {
		Venta struct {
			Items []struct {
				ID int64 `json:"id"`
			} `json:"items"`
		} `json:"venta"`
	}
	_ = json.Unmarshal(r.cuerpo, &esc)
	if len(esc.Venta.Items) != 2 {
		t.Fatalf("items = %+v; quiero 2", esc.Venta.Items)
	}

	// Borra completo el pesable de 1.500 g; queda solo el de $1.000.
	r1 := a.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", esc.Venta.Items[0].ID), "").quiere(t, http.StatusOK)
	if !strings.Contains(string(r1.cuerpo), `"total_final_centavos":100000`) || !strings.Contains(string(r1.cuerpo), `"unidades":1`) {
		t.Errorf("supr 1.500 g = %s", r1.cuerpo)
	}
	// Borra completo el de $1.000 -> ticket vacío en $0.
	r2 := a.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", esc.Venta.Items[1].ID), "").quiere(t, http.StatusOK)
	if !strings.Contains(string(r2.cuerpo), `"total_final_centavos":0`) || !strings.Contains(string(r2.cuerpo), `"unidades":0`) {
		t.Errorf("supr importe = %s", r2.cuerpo)
	}
	var n int
	if err := a.base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = 'ITEM_BORRADO' AND autorizado_por IS NULL").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Errorf("ITEM_BORRADO = %d; quiero 2", n)
	}
}

// T-DIS-05 1.2: POST /api/caja/ticket/items/{id}/sumar responde 200 con la venta
// y los errores de dominio (400, 404, 409).
func TestPostSumarItem_200YErrores(t *testing.T) {
	sin := nuevaAPI(t, false)
	if cod := sin.post("/api/caja/ticket/items/1/sumar", "").quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("sin turno = %s; quiero sin_turno", cod)
	}

	a := nuevaAPI(t, true)
	a.sembrarProducto("Coca-Cola 2.25L", 150_000, "7790895000997")
	r := a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"lector","multiplicador":1}`).quiere(t, http.StatusOK)
	var esc struct {
		Venta struct {
			Items []struct {
				ID int64 `json:"id"`
			} `json:"items"`
		} `json:"venta"`
	}
	_ = json.Unmarshal(r.cuerpo, &esc)
	itemID := esc.Venta.Items[0].ID

	for _, malo := range []string{"abc", "0", "-5"} {
		if cod := a.post(fmt.Sprintf("/api/caja/ticket/items/%s/sumar", malo), "").quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("id=%s -> %s; quiero datos_invalidos", malo, cod)
		}
	}
	if cod := a.post("/api/caja/ticket/items/99999/sumar", "").quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
		t.Errorf("id inexistente -> %s; quiero no_existe", cod)
	}
	r = a.post(fmt.Sprintf("/api/caja/ticket/items/%d/sumar", itemID), "").quiere(t, http.StatusOK)
	if !strings.Contains(string(r.cuerpo), `"total_final_centavos":300000`) || !strings.Contains(string(r.cuerpo), `"unidades":2`) {
		t.Errorf("x1 -> x2: %s", r.cuerpo)
	}
}

// RF-36, propuesta 0143: el renglón lleva el vencimiento de la ficha desde que nace, y vender algo vencido no se frena.
func TestPostEscanear_LlevaElVencimiento_RF36(t *testing.T) {
	a := nuevaAPI(t, true)
	a.sembrarProducto("Yogur", 150_000, "7790895000997")
	a.sembrarProducto("Fideos", 90_000, "7790895000998")
	if _, err := a.base.Escritor().ExecContext(t.Context(), `UPDATE producto SET vence_el = '2020-01-05' WHERE nombre = 'Yogur'`); err != nil {
		t.Fatal(err)
	}
	r := a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"lector"}`).quiere(t, http.StatusOK)
	if !strings.Contains(string(r.cuerpo), `"vence_el":"2020-01-05"`) {
		t.Errorf("recién agregado, sin su vencimiento: %s", r.cuerpo)
	}
	r = a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000998","origen":"lector"}`).quiere(t, http.StatusOK)
	if n := strings.Count(string(r.cuerpo), `"vence_el"`); n != 1 {
		t.Errorf("vence_el aparece %d veces; quiero 1 (solo el que tiene fecha): %s", n, r.cuerpo)
	}
}
