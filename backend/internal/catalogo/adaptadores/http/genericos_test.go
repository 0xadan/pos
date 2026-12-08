// T-PC1-24, RF-59, RN-17, RN-20, RN-21, RNF-04: API de los genéricos 01–09.
//
// Contrato (catalogo/adaptadores/http/genericos.go):
//
//	func RutasGenericos(g *servicio.Genericos, logger *slog.Logger) func(*http.ServeMux)
//
//	GET  /api/configuracion/genericos                  200 [{"id","codigo","nombre","categoria_id","margen_estimado_pb"}]
//	POST /api/configuracion/genericos                  {"codigo","nombre","categoria_id","margen_estimado_pb","pin"} -> 201 genérico
//	PUT  /api/configuracion/genericos/{codigo}         {"nombre","categoria_id","margen_estimado_pb","pin"} -> 200 genérico
//	POST /api/configuracion/genericos/{codigo}/baja    {"pin"} -> 204
//
//	Errores: 400 datos_invalidos | pin_formato, 403 pin_incorrecto,
//	404 no_existe, 409 codigo_generico_repetido.
package http_test

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	"pos/backend/internal/catalogo/adaptadores/sqlite"
	catusuarios "pos/backend/internal/catalogo/adaptadores/usuarios"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

const (
	pinGen     = "739154"
	pinGenMalo = "000000"
	tokenGen   = "token-de-caja-pc"
	rutaGen    = "/api/configuracion/genericos"
)

type sesionGen struct{}

func (sesionGen) Verificar(_ context.Context, tok registro.Secreto) (sesion.Dispositivo, error) {
	if tok == tokenGen {
		return cajaPC, nil
	}
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

// apiGenericos devuelve la API con sesión puesta y el handler sin cookie ni Origin.
func apiGenericos(t *testing.T) (*api, http.Handler, *bytes.Buffer) {
	t.Helper()
	a := armarAPI(t, false)
	acciones := append(append(servicio.Acciones(), usuarios.Acciones()...), auditoria.AccionConfiguracionCambiada)
	aud := auditoria.NuevoServicio(a.reloj, a.base, acciones...)
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(a.base, a.reloj, h, aud)
	d, _, err := usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	a.dueno = d.ID
	if err := usu.FijarPINDueno(t.Context(), pinGen, cajaPC.ID); err != nil {
		t.Fatal(err)
	}
	logs := &bytes.Buffer{}
	logger, err := registro.Nuevo(logs, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	a.svc = servicio.Nuevo(a.base, sqlite.NuevoRepositorio(a.base), a.reloj, aud)
	g := servicio.NuevosGenericos(a.svc, catusuarios.Nuevo(usu))
	mux := servidor.NuevoMux("v-prueba", catalogohttp.RutasConRegistro(a.svc, logger), catalogohttp.RutasGenericos(g, logger))
	segura := servidor.ProtegerOrigen("example.com", sesion.Exigir(sesionGen{}, mux, logger), logger)
	a.mux = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenGen})
		r.Header.Set("Origin", "http://example.com")
		segura.ServeHTTP(w, r)
	})
	return a, segura, logs
}

func (a *api) codigosGenericos() string {
	a.t.Helper()
	var c []string
	for _, g := range a.pedir("GET", rutaGen, nil).quiere(a.t, 200).lista(a.t) {
		c = append(c, g["codigo"].(string))
	}
	return strings.Join(c, " ")
}

func (a *api) filas(accion string) int {
	a.t.Helper()
	var n int
	if err := a.base.Lector().QueryRowContext(a.t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = ?", accion).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}

// RN-21 ADR 0003: 401 sin sesión y 403 con origen ajeno, sin cambios.
func TestAPIGenericos_Protegida(t *testing.T) {
	a, segura, _ := apiGenericos(t)
	for _, r := range []struct{ metodo, ruta string }{
		{"GET", rutaGen}, {"POST", rutaGen}, {"PUT", rutaGen + "/02"}, {"POST", rutaGen + "/02/baja"},
	} {
		req := httptest.NewRequest(r.metodo, r.ruta, strings.NewReader(`{"pin":"`+pinGen+`"}`))
		req.Header.Set("Origin", "http://example.com")
		w := httptest.NewRecorder()
		segura.ServeHTTP(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sin sesión = %d %s", r.metodo, r.ruta, w.Code, w.Body)
		}
		if r.metodo == "GET" {
			continue
		}
		req = httptest.NewRequest(r.metodo, r.ruta, strings.NewReader(`{"pin":"`+pinGen+`"}`))
		req.Header.Set("Origin", "http://evil.example")
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenGen})
		w = httptest.NewRecorder()
		segura.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s %s origen ajeno = %d %s", r.metodo, r.ruta, w.Code, w.Body)
		}
	}
	if got := a.codigosGenericos(); got != "01 02 03 04 05 06" {
		t.Errorf("genéricos = %q", got)
	}
}

// RF-59 RN-17 RN-20 RN-21: listar, modificar, dar de baja y de alta.
func TestAPIGenericos_Ciclo_RF59(t *testing.T) {
	a, _, logs := apiGenericos(t)
	cat := a.categoria("Almacén", "General")
	datos := map[string]any{"nombre": "Pan francés", "categoria_id": cat, "margen_estimado_pb": 3500, "pin": pinGen}

	p := a.pedir("PUT", rutaGen+"/02", datos).quiere(t, 200).objeto(t)
	if p["codigo"] != "02" || p["nombre"] != "Pan francés" || num(t, p, "margen_estimado_pb") != 3500 ||
		num(t, p, "categoria_id") != cat || id(t, p) == 0 {
		t.Errorf("PUT 02 = %v", p)
	}
	a.pedir("POST", rutaGen+"/02/baja", map[string]any{"pin": pinGen}).quiere(t, 204)
	if got := a.codigosGenericos(); got != "01 03 04 05 06" {
		t.Errorf("tras la baja = %q", got)
	}
	datos["codigo"], datos["nombre"] = "07", "Varios"
	p = a.pedir("POST", rutaGen, datos).quiere(t, 201).objeto(t)
	if p["codigo"] != "07" || p["nombre"] != "Varios" {
		t.Errorf("alta = %v", p)
	}
	if got := a.codigosGenericos(); got != "01 03 04 05 06 07" {
		t.Errorf("tras el alta = %q", got)
	}
	if a.filas("CONFIGURACION_CAMBIADA") < 3 {
		t.Errorf("auditoría = %d", a.filas("CONFIGURACION_CAMBIADA"))
	}
	if strings.Contains(logs.String(), pinGen) {
		t.Error("RNF-04: el PIN en el registro")
	}
}

// RN-21 RNF-04: errores con su código, sin cambios y sin repetir el PIN.
func TestAPIGenericos_Errores_RN21(t *testing.T) {
	a, _, logs := apiGenericos(t)
	cat := a.categoria("Almacén", "General")
	datos := func(codigo, clave string) map[string]any {
		m := map[string]any{"nombre": "Varios", "categoria_id": cat, "margen_estimado_pb": 3000, "pin": clave}
		if codigo != "" {
			m["codigo"] = codigo
		}
		return m
	}
	casos := []struct {
		metodo, ruta string
		cuerpo       any
		status       int
		codigo       string
	}{
		{"POST", rutaGen, datos("07", pinGenMalo), 403, "pin_incorrecto"},
		{"PUT", rutaGen + "/02", datos("", pinGenMalo), 403, "pin_incorrecto"},
		{"POST", rutaGen + "/02/baja", map[string]any{"pin": pinGenMalo}, 403, "pin_incorrecto"},
		{"PUT", rutaGen + "/02", datos("", "1"), 400, "pin_formato"},
		{"POST", rutaGen, datos("02", pinGen), 409, "codigo_generico_repetido"},
		{"POST", rutaGen, datos("10", pinGen), 400, "datos_invalidos"},
		{"POST", rutaGen, `{"codigo":`, 400, "datos_invalidos"},
		{"PUT", rutaGen + "/09", datos("", pinGen), 404, "no_existe"},
		{"POST", rutaGen + "/09/baja", map[string]any{"pin": pinGen}, 404, "no_existe"},
	}
	for _, c := range casos {
		r := a.pedir(c.metodo, c.ruta, c.cuerpo)
		r.quiereError(t, c.status, c.codigo)
		if bytes.Contains(r.cuerpo, []byte(pinGen)) || bytes.Contains(r.cuerpo, []byte(pinGenMalo)) {
			t.Errorf("%s %s repite el PIN: %s", c.metodo, c.ruta, r.cuerpo)
		}
	}
	if got := a.codigosGenericos(); got != "01 02 03 04 05 06" {
		t.Errorf("genéricos = %q", got)
	}
	if n := a.filas("CONFIGURACION_CAMBIADA"); n != 0 {
		t.Errorf("auditoría = %d", n)
	}
	if strings.Contains(logs.String(), pinGen) || strings.Contains(logs.String(), pinGenMalo) {
		t.Error("RNF-04: un PIN en el registro")
	}
}
