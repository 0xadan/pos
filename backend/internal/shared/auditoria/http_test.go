// T-PC6-06: rutas del tablero de auditoría con httptest (RF-46, RN-21, HU-15 @PC-6).
package auditoria_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
)

// manejador arma el mux con las rutas; op nil = sin operador en el contexto.
func (e *entorno) manejador(op *operador.Operador) http.Handler {
	mux := servidor.NuevoMux("t", auditoria.Rutas(e.srv, nil))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if op != nil {
			r = r.WithContext(operador.Con(r.Context(), *op))
		}
		mux.ServeHTTP(w, r)
	})
}

func (e *entorno) get(h http.Handler, ruta string) (int, map[string]any) {
	e.t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequestWithContext(e.t.Context(), "GET", ruta, strings.NewReader("")))
	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		e.t.Fatalf("%s: cuerpo no es JSON: %q", ruta, w.Body.String())
	}
	return w.Code, m
}

func errorDe(m map[string]any) (string, string) {
	x, _ := m["error"].(map[string]any)
	c, _ := x["codigo"].(string)
	msj, _ := x["mensaje"].(string)
	return c, msj
}

// RF-46: forma del JSON, errores 400, 401 y 403.
func TestHTTPAuditoria_Contrato(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	dueno := &operador.Operador{UsuarioID: e.dueno, Rol: "DUENO", DispositivoID: e.caja}
	cajero := &operador.Operador{UsuarioID: e.usuario, Rol: "CAJERO", DispositivoID: e.caja}
	hDueno := e.manejador(dueno)
	periodo := "/api/auditoria?desde=2026-12-16&hasta=2026-12-16"

	t.Run("vacío es lista, no null", func(t *testing.T) {
		code, m := e.get(hDueno, periodo)
		lista, ok := m["entradas"].([]any)
		if code != 200 || !ok || len(lista) != 0 {
			t.Fatalf("= %d %v; quiero 200 con entradas []", code, m)
		}
		if v, ok := m["siguiente_antes_de"]; !ok || v != nil {
			t.Errorf("siguiente_antes_de = %v (presente %v); quiero null", v, ok)
		}
	})

	t.Run("forma de la entrada", func(t *testing.T) {
		id := e.insertar(time.Date(2026, 12, 16, 13, 5, 3, 0, time.UTC), e.usuario, ptr(e.dueno), accionPrueba, ptr(845),
			`{"motivo":"Vencido","monto_centavos":120000}`)
		sin := e.insertar(time.Date(2026, 12, 16, 13, 6, 0, 0, time.UTC), e.dueno, nil, accionPrueba, nil, "{}")
		code, m := e.get(hDueno, periodo+"&accion="+accionPrueba+"&limite=1")
		if code != 200 {
			t.Fatalf("code = %d %v", code, m)
		}
		if m["siguiente_antes_de"] != float64(sin) {
			t.Errorf("siguiente_antes_de = %v; quiero %d", m["siguiente_antes_de"], sin)
		}
		_, m = e.get(hDueno, periodo+"&antes_de="+itoa(sin))
		x := m["entradas"].([]any)[0].(map[string]any)
		quiero := map[string]any{
			"id": float64(id), "fecha_hora": "2026-12-16T10:05:03-03:00", "accion": accionPrueba,
			"usuario":     map[string]any{"id": float64(e.usuario), "nombre": "Ana"},
			"autorizante": map[string]any{"id": float64(e.dueno), "nombre": "Dueño"},
			"dispositivo": map[string]any{"id": float64(e.caja), "nombre": "Caja PC"},
			"entidad":     "venta", "entidad_id": float64(845),
			"detalle": map[string]any{"motivo": "Vencido", "monto_centavos": float64(120000)},
		}
		quiero["resumen"] = "$1.200 · «Vencido»"
		if m["total"] != float64(2) {
			t.Errorf("total = %v; quiero 2 (sin paginar)", m["total"])
		}
		b1, _ := json.Marshal(x)
		b2, _ := json.Marshal(quiero)
		if string(b1) != string(b2) {
			t.Errorf("entrada = %s\nquiero  = %s", b1, b2)
		}
		// Sin PIN ni fila asociada: null explícito.
		_, m = e.get(hDueno, periodo+"&usuario_id="+itoa(e.dueno))
		y := m["entradas"].([]any)[0].(map[string]any)
		if v, ok := y["autorizante"]; !ok || v != nil {
			t.Errorf("autorizante = %v (presente %v); quiero null", v, ok)
		}
		if v, ok := y["entidad_id"]; !ok || v != nil {
			t.Errorf("entidad_id = %v (presente %v); quiero null", v, ok)
		}
	})

	t.Run("400 datos_invalidos con mensaje", func(t *testing.T) {
		casos := map[string]string{
			"/api/auditoria": "Elegí desde y hasta qué fecha.",
			"/api/auditoria?desde=2026-12-16&hasta=2026-12-16&accion=X": "Esa acción no existe.",
			"/api/auditoria?desde=2026-12-17&hasta=2026-12-16":          "La fecha desde no puede ser posterior a la fecha hasta.",
			periodo + "&limite=501":                                     "El límite tiene que ser de 1 a 500.",
		}
		for ruta, msj := range casos {
			code, m := e.get(hDueno, ruta)
			c, got := errorDe(m)
			if code != 400 || c != "datos_invalidos" || got != msj {
				t.Errorf("%s = %d %s %q; quiero 400 datos_invalidos %q", ruta, code, c, got, msj)
			}
		}
	})

	t.Run("filtros", func(t *testing.T) {
		code, m := e.get(hDueno, "/api/auditoria/filtros")
		acc, _ := m["acciones"].([]any)
		usu, _ := m["usuarios"].([]any)
		if code != 200 || len(acc) != 1 || acc[0] != accionPrueba || len(usu) < 2 {
			t.Fatalf("filtros = %d %v", code, m)
		}
		u := usu[0].(map[string]any)
		for _, k := range []string{"id", "nombre", "rol", "activo"} {
			if _, ok := u[k]; !ok {
				t.Errorf("usuario sin clave %q: %v", k, u)
			}
		}
		if len(u) != 4 {
			t.Errorf("usuario con claves de más: %v", u)
		}
	})

	for _, ruta := range []string{periodo, "/api/auditoria/filtros"} {
		code, m := e.get(e.manejador(nil), ruta)
		if c, _ := errorDe(m); code != 401 || c != "sin_sesion" {
			t.Errorf("%s sin operador = %d %s; quiero 401 sin_sesion", ruta, code, c)
		}
		code, m = e.get(e.manejador(cajero), ruta)
		if c, msj := errorDe(m); code != 403 || c != "sin_permiso" || msj != "Esto lo puede hacer solo el Dueño." {
			t.Errorf("%s como Cajero = %d %s %q; quiero 403 sin_permiso", ruta, code, c, msj)
		}
	}
}

// RF-46: la planilla trae todas las entradas del período; el Cajero no la baja.
func TestHTTPAuditoria_Planilla(t *testing.T) {
	e := nuevoEntorno(t, accionPrueba)
	e.insertar(time.Date(2026, 12, 16, 13, 5, 3, 0, time.UTC), e.usuario, ptr(e.dueno), accionPrueba, ptr(845), `{"motivo":"Vencido"}`)
	ruta := "/api/auditoria.csv?desde=2026-12-16&hasta=2026-12-16"
	w := httptest.NewRecorder()
	e.manejador(&operador.Operador{UsuarioID: e.dueno, Rol: "DUENO", DispositivoID: e.caja}).
		ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", ruta, nil))
	if b := w.Body.String(); w.Code != 200 || !strings.Contains(b, "2026-12-16 10:05:03;") || !strings.Contains(b, ";Ana;Dueño;Caja PC;venta;845;") {
		t.Errorf("planilla = %d %q", w.Code, b)
	}
	code, _ := e.get(e.manejador(&operador.Operador{UsuarioID: e.usuario, Rol: "CAJERO", DispositivoID: e.caja}), ruta)
	if code != 403 {
		t.Errorf("cajero = %d; quiero 403", code)
	}
}

// RF-20, RN-21, CP-96 (T-NUE-130, propuesta 0135): de una llave reservada, quien no es el Dueño verificado ve que cambió
// pero no el valor. Las demás se ven igual y lo guardado no se toca.
func TestHTTPAuditoria_LlaveReservada(t *testing.T) {
	e := nuevoEntorno(t, auditoria.AccionConfiguracionCambiada)
	e.srv.ReservarConfiguracion("flags", []string{"secreta_centavos"})
	cuando := time.Date(2026, 12, 16, 13, 0, 0, 0, time.UTC)
	for _, d := range []string{
		`{"seccion":"flags","campo":"secreta_centavos","antes":0,"despues":23456700}`,
		`{"seccion":"flags","campo":"comun","antes":1,"despues":77}`,
		`{"seccion":"otra","campo":"secreta_centavos","antes":1,"despues":88}`,
	} {
		e.insertar(cuando, e.dueno, ptr(e.dueno), auditoria.AccionConfiguracionCambiada, nil, d)
	}
	for _, verificado := range []bool{false, true, false} {
		h := e.manejador(&operador.Operador{UsuarioID: e.dueno, Rol: "DUENO", DispositivoID: e.caja, DuenoVerificado: verificado})
		for _, ruta := range []string{"/api/auditoria", "/api/auditoria.csv"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), "GET", ruta+"?desde=2026-12-16&hasta=2026-12-16", nil))
			b := w.Body.String()
			if w.Code != 200 || strings.Contains(b, "23456700") != verificado {
				t.Errorf("%s verificado=%v = %d %s", ruta, verificado, w.Code, b)
			}
			for _, texto := range []string{"flags · secreta_centavos", "comun · 1 → 77", "secreta_centavos · 1 → 88"} {
				if verificado && strings.HasPrefix(texto, "flags") {
					texto = "secreta_centavos · 0 → 23456700"
				}
				if !strings.Contains(b, texto) {
					t.Errorf("%s verificado=%v: falta %q en %s", ruta, verificado, texto, b)
				}
			}
		}
	}
}
