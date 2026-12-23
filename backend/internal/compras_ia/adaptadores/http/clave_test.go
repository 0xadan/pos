// RN-21 (PIN del Dueño para cambiar la configuración) y RNF-04 (la clave
// nunca vuelve por la API ni al log): rutas de la clave de la IA (plan
// T-PC1-07, "API"): GET /api/ia/estado, PUT /api/ia/clave (204) y
// POST /api/ia/clave/borrar (204). Errores {"error":{"codigo","mensaje"}}.
// Mux real, SQLite en t.TempDir(), autorizador y LLM falsos. T-PC1-07 (a).
package http_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/falso"
	iahttp "pos/backend/internal/compras_ia/adaptadores/http"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	centinela = "CLAVE-CENTINELA-T07"
	pinBueno  = "7391"
	proposito = "llm.clave_api"
)

var inicio = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// cajaPC es «Caja PC» (0001_inicial.sql: la primera fila de dispositivo).
var cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}

// conCaja hace de sesion.Exigir con la cookie de «Caja PC»: pone el
// dispositivo en el contexto de cada pedido (T-PC1-08 a: el dispositivo de
// la auditoría sale de la sesión).
func conCaja(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(sesion.ConDispositivo(r.Context(), cajaPC)))
	})
}

// autorizadorFalso: PIN correcto → Dueño; formato inválido → ErrFormatoPIN;
// otro → ErrPINIncorrecto; con err fijo, ese error.
type autorizadorFalso struct {
	dueno int64
	err   error
}

func (a *autorizadorFalso) RequierePIN(_ context.Context, s usuarios.Solicitud) (usuarios.Autorizacion, error) {
	if a.err != nil {
		return usuarios.Autorizacion{}, a.err
	}
	if err := usuarios.ValidarFormatoPIN(s.PIN); err != nil {
		return usuarios.Autorizacion{}, err
	}
	if s.PIN != registro.Secreto(pinBueno) {
		return usuarios.Autorizacion{}, usuarios.ErrPINIncorrecto
	}
	return usuarios.Autorizacion{AutorizadoPor: a.dueno}, nil
}

type api struct {
	t    *testing.T
	mux  http.Handler
	base *db.Base
	aut  *autorizadorFalso
	log  *bytes.Buffer
	// respuestas junta todo lo que devolvió la API (estado, cabeceras y cuerpo).
	respuestas bytes.Buffer
}

func nuevaAPI(t *testing.T, iaHabilitada bool) *api {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(r, b, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var caja int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	c, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	a := &api{t: t, base: b, aut: &autorizadorFalso{dueno: u.ID}, log: &bytes.Buffer{}}
	// Logger sin filtro de secretos: más estricto que el del servidor.
	logger := slog.New(slog.NewTextHandler(a.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	svc := servicio.Nuevo(servicio.Deps{
		Base: b, Reloj: r, Auditoria: aud, Almacen: sqlite.NuevoAlmacenClave(c), LLM: falso.Nuevo(),
		Autorizador: a.aut, Config: servicio.ConfigPorDefecto(), IAHabilitada: iaHabilitada,
		DuenoID: u.ID, Logger: logger, UsosFondo: sqlite.NuevoUsosFondo(b),
	})
	mux := http.NewServeMux()
	iahttp.Rutas(svc, logger)(mux)
	a.mux = conCaja(mux)
	return a
}

// pedir manda el pedido con cuerpo crudo (o nil) y devuelve estado y cuerpo.
func (a *api) pedir(metodo, ruta, cuerpo string) (int, []byte) {
	a.t.Helper()
	var r *http.Request
	if cuerpo == "" {
		r = httptest.NewRequestWithContext(a.t.Context(), metodo, ruta, nil)
	} else {
		r = httptest.NewRequestWithContext(a.t.Context(), metodo, ruta, strings.NewReader(cuerpo))
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	a.mux.ServeHTTP(w, r)
	_ = w.Result().Header.Write(&a.respuestas)
	a.respuestas.Write(w.Body.Bytes())
	return w.Code, w.Body.Bytes()
}

func (a *api) json(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		a.t.Fatal(err)
	}
	return string(b)
}

// codigoError lee {"error":{"codigo","mensaje"}}.
func codigoError(t *testing.T, cuerpo []byte) (string, string) {
	t.Helper()
	var e struct {
		Error struct {
			Codigo  string `json:"codigo"`
			Mensaje string `json:"mensaje"`
		} `json:"error"`
	}
	if err := json.Unmarshal(cuerpo, &e); err != nil {
		t.Fatalf("cuerpo de error %q: %v", cuerpo, err)
	}
	return e.Error.Codigo, e.Error.Mensaje
}

func (a *api) hayClave() bool {
	a.t.Helper()
	var n int
	if err := a.base.Lector().QueryRowContext(a.t.Context(), "SELECT count(*) FROM secreto WHERE proposito = ?", proposito).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n == 1
}

func (a *api) auditoriasConfig() int {
	a.t.Helper()
	var n int
	if err := a.base.Lector().QueryRowContext(a.t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'").Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}

type estadoAPI struct {
	Habilitada bool   `json:"habilitada"`
	Clave      string `json:"clave"`
	// ClaveCargadaEn (T-NUE-64): solo la fecha de carga.
	ClaveCargadaEn *string `json:"clave_cargada_en"`
	Modelo         string  `json:"modelo"`
	Lote           int     `json:"lote"`
	Uso            struct {
		Boletas, Listas, Fondos struct {
			Usadas int `json:"usadas"`
			Tope   int `json:"tope"`
		}
	} `json:"uso"`
}

func (a *api) estado() estadoAPI {
	a.t.Helper()
	s, b := a.pedir("GET", "/api/ia/estado", "")
	if s != http.StatusOK {
		a.t.Fatalf("GET /api/ia/estado = %d %s", s, b)
	}
	var crudo map[string]json.RawMessage
	if err := json.Unmarshal(b, &crudo); err != nil {
		a.t.Fatalf("estado %s: %v", b, err)
	}
	if len(crudo) != 6 {
		a.t.Errorf("estado = %s; quiero exactamente habilitada, clave, clave_cargada_en, modelo, lote y uso", b)
	}
	var e estadoAPI
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		a.t.Fatalf("estado %s: %v", b, err)
	}
	return e
}

// RNF-04: estado sin la clave; falta → configurada → falta; flag apagado.
func TestAPI_Estado(t *testing.T) {
	a := nuevaAPI(t, true)
	quiero := estadoAPI{Habilitada: true, Clave: "falta", Modelo: "gemini-3.5-flash-lite", Lote: 50}
	got := a.estado()
	quiero.Uso = got.Uso // el uso se prueba aparte (uso_test.go)
	if got != quiero {
		t.Errorf("estado = %+v; quiero %+v", got, quiero)
	}
	if s, b := a.pedir("PUT", "/api/ia/clave", a.json(map[string]string{"clave": centinela, "pin": pinBueno})); s != http.StatusNoContent {
		t.Fatalf("PUT /api/ia/clave = %d %s", s, b)
	}
	quiero.Clave = "configurada"
	got = a.estado()
	if got.ClaveCargadaEn == nil || *got.ClaveCargadaEn == "" {
		t.Error("con la clave cargada falta clave_cargada_en")
	}
	got.ClaveCargadaEn = nil
	if got != quiero {
		t.Errorf("estado = %+v; quiero %+v", got, quiero)
	}

	// Dañada: la fila no descifra con la clave de datos.
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE secreto SET valor_cifrado = 'v1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA' WHERE proposito = ?", proposito); err != nil {
		t.Fatal(err)
	}
	quiero.Clave = "danada"
	if got := a.estado(); got != quiero {
		t.Errorf("estado = %+v; quiero %+v", got, quiero)
	}

	t.Run("flag apagado", func(t *testing.T) {
		a := nuevaAPI(t, false)
		if got := a.estado(); got.Habilitada || got.Clave != "falta" {
			t.Errorf("estado = %+v; quiero habilitada = false y clave falta", got)
		}
	})
}

// RN-21 RNF-04: PUT /api/ia/clave.
func TestAPI_PutClave(t *testing.T) {
	casos := []struct {
		nombre  string
		cuerpo  string
		autErr  error
		estado  int
		codigo  string
		mensaje string
		guarda  bool
	}{
		{"ok", `{"clave":"` + centinela + `","pin":"` + pinBueno + `"}`, nil, http.StatusNoContent, "", "", true},
		{"clave vacía", `{"clave":"","pin":"` + pinBueno + `"}`, nil, http.StatusBadRequest, "clave_invalida", "La clave no es válida.", false},
		{"clave con espacio", `{"clave":"` + centinela + ` x","pin":"` + pinBueno + `"}`, nil, http.StatusBadRequest, "clave_invalida", "La clave no es válida.", false},
		{"clave de 257", `{"clave":"` + strings.Repeat("k", 257) + `","pin":"` + pinBueno + `"}`, nil, http.StatusBadRequest, "clave_invalida", "La clave no es válida.", false},
		{"PIN incorrecto", `{"clave":"` + centinela + `","pin":"0000"}`, nil, http.StatusForbidden, "pin_incorrecto", "", false},
		{"PIN con formato inválido", `{"clave":"` + centinela + `","pin":"12a"}`, nil, http.StatusBadRequest, "pin_formato", "", false},
		{"sin Dueño", `{"clave":"` + centinela + `","pin":"` + pinBueno + `"}`, usuarios.ErrSinDueno, http.StatusConflict, "falta_dueno", "", false},
		{"Dueño sin PIN", `{"clave":"` + centinela + `","pin":"` + pinBueno + `"}`, usuarios.ErrPINSinConfigurar, http.StatusConflict, "falta_dueno", "", false},
		{"campo desconocido", `{"clave":"` + centinela + `","pin":"` + pinBueno + `","modelo":"x"}`, nil, http.StatusBadRequest, "datos_invalidos", "", false},
		{"JSON roto", `{"clave":"` + centinela, nil, http.StatusBadRequest, "datos_invalidos", "", false},
		{"clave no texto", `{"clave":123,"pin":"` + pinBueno + `"}`, nil, http.StatusBadRequest, "datos_invalidos", "", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a := nuevaAPI(t, true)
			a.aut.err = c.autErr
			s, b := a.pedir("PUT", "/api/ia/clave", c.cuerpo)
			if s != c.estado {
				t.Fatalf("PUT /api/ia/clave = %d %s; quiero %d", s, b, c.estado)
			}
			if c.codigo != "" {
				cod, msj := codigoError(t, b)
				if cod != c.codigo || (c.mensaje != "" && msj != c.mensaje) || msj == "" {
					t.Errorf("error = %q %q; quiero %q %q", cod, msj, c.codigo, c.mensaje)
				}
			} else if len(bytes.TrimSpace(b)) != 0 {
				t.Errorf("204 con cuerpo %q", b)
			}
			if a.hayClave() != c.guarda {
				t.Errorf("clave guardada = %v; quiero %v", a.hayClave(), c.guarda)
			}
			quieroAudit := 0
			if c.guarda {
				quieroAudit = 1
			}
			if n := a.auditoriasConfig(); n != quieroAudit {
				t.Errorf("filas CONFIGURACION_CAMBIADA = %d; quiero %d", n, quieroAudit)
			}
			if strings.Contains(a.respuestas.String(), centinela) || strings.Contains(a.log.String(), centinela) {
				t.Error("la clave aparece en la respuesta o en el log")
			}
		})
	}

	t.Run("origen api en la auditoría", func(t *testing.T) {
		a := nuevaAPI(t, true)
		a.pedir("PUT", "/api/ia/clave", a.json(map[string]string{"clave": centinela, "pin": pinBueno}))
		var d string
		if err := a.base.Lector().QueryRowContext(t.Context(),
			"SELECT detalle_json FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'").Scan(&d); err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(d), &m); err != nil || m["origen"] != "api" || m["operacion"] != "cargada" {
			t.Errorf("detalle_json = %s; quiero origen api, operación cargada", d)
		}
	})
}

// RN-21: POST /api/ia/clave/borrar.
func TestAPI_BorrarClave(t *testing.T) {
	a := nuevaAPI(t, true)
	if s, b := a.pedir("POST", "/api/ia/clave/borrar", `{"pin":"`+pinBueno+`"}`); s != http.StatusNoContent {
		t.Fatalf("borrar sin clave = %d %s; quiero 204", s, b)
	}
	if n := a.auditoriasConfig(); n != 0 {
		t.Errorf("borrar sin clave auditó %d filas; quiero 0", n)
	}
	a.pedir("PUT", "/api/ia/clave", a.json(map[string]string{"clave": centinela, "pin": pinBueno}))

	s, b := a.pedir("POST", "/api/ia/clave/borrar", `{"pin":"0000"}`)
	if cod, _ := codigoError(t, b); s != http.StatusForbidden || cod != "pin_incorrecto" {
		t.Errorf("borrar con PIN incorrecto = %d %s; quiero 403 pin_incorrecto", s, b)
	}
	if !a.hayClave() {
		t.Fatal("borró con PIN incorrecto")
	}
	s, b = a.pedir("POST", "/api/ia/clave/borrar", `{"pin":"`+pinBueno+`","clave":"x"}`)
	if cod, _ := codigoError(t, b); s != http.StatusBadRequest || cod != "datos_invalidos" {
		t.Errorf("borrar con campo desconocido = %d %s; quiero 400 datos_invalidos", s, b)
	}
	if s, b := a.pedir("POST", "/api/ia/clave/borrar", `{"pin":"`+pinBueno+`"}`); s != http.StatusNoContent {
		t.Fatalf("borrar = %d %s; quiero 204", s, b)
	}
	if a.hayClave() {
		t.Error("la clave sigue guardada")
	}
	if n := a.auditoriasConfig(); n != 2 {
		t.Errorf("filas CONFIGURACION_CAMBIADA = %d; quiero 2 (cargada y borrada)", n)
	}
	if got := a.estado(); got.Clave != "falta" {
		t.Errorf("estado después de borrar = %+v; quiero falta", got)
	}
	if s, _ := a.pedir("DELETE", "/api/ia/clave", ""); s != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /api/ia/clave = %d; quiero 405 (se borra con POST y PIN)", s)
	}
	if s, _ := a.pedir("GET", "/api/ia/clave", ""); s != http.StatusMethodNotAllowed {
		t.Errorf("GET /api/ia/clave = %d; quiero 405 (la clave no se lee nunca)", s)
	}
}

// RNF-04: recorriendo todas las rutas de la parte (a), con éxitos y
// errores (incluso con la clave en lugares inválidos), ninguna respuesta ni
// el log tienen la clave.
func TestAPI_ClaveNuncaEnRespuestas(t *testing.T) {
	a := nuevaAPI(t, true)
	pasos := []struct{ metodo, ruta, cuerpo string }{
		{"GET", "/api/ia/estado", ""},
		{"PUT", "/api/ia/clave", `{"clave":"` + centinela + `","pin":"0000"}`},
		{"PUT", "/api/ia/clave", `{"clave":"` + centinela + `","pin":"x"}`},
		{"PUT", "/api/ia/clave", `{"clave":"` + centinela + ` ","pin":"` + pinBueno + `"}`},
		{"PUT", "/api/ia/clave", `{"clave":"` + centinela + `","pin":"` + pinBueno + `","` + centinela + `":1}`},
		{"PUT", "/api/ia/clave", `{"clave":"` + centinela + `","pin":` + centinela + `}`},
		{"PUT", "/api/ia/clave", `{"clave":"` + centinela + `","pin":"` + pinBueno + `"}`},
		{"GET", "/api/ia/estado", ""},
		{"PUT", "/api/ia/clave", `{"clave":"` + centinela + `","pin":"` + pinBueno + `"}`},
		{"POST", "/api/ia/clave/borrar", `{"pin":"` + centinela + `"}`},
		{"POST", "/api/ia/clave/borrar", `{"pin":"` + pinBueno + `"}`},
		{"GET", "/api/ia/estado", ""},
	}
	for _, p := range pasos {
		a.pedir(p.metodo, p.ruta, p.cuerpo)
	}
	if strings.Contains(a.respuestas.String(), centinela) {
		t.Errorf("alguna respuesta tiene la clave:\n%s", a.respuestas.String())
	}
	if strings.Contains(a.log.String(), centinela) {
		t.Error("el registro (slog) tiene la clave")
	}
	var detalles sql.NullString
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT group_concat(detalle_json, '|') FROM log_auditoria").Scan(&detalles); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(detalles.String, centinela) {
		t.Error("log_auditoria tiene la clave")
	}
	if n := a.auditoriasConfig(); n != 3 {
		t.Errorf("filas CONFIGURACION_CAMBIADA = %d; quiero 3 (cargada, reemplazada, borrada)", n)
	}
}
