// T-PC1-24, RN-21, RNF-04, RNF-10, RF-27, RF-47, CP-46: API de configuración.
//
// Contrato (backend/internal/shared/configuracion/http.go):
//
//	// alCambiar se llama después de cada guardado con cambios (no en sin_cambios
//	// ni en errores); puede ser nil. Las secciones son las registradas en s.
//	func Rutas(s *Servicio, alCambiar func(seccion string), logger *slog.Logger) servidor.Registrador
//
//	GET  /api/configuracion
//	     200 {"flags":{"huella","pendiente_reinicio","valores":{features.json},
//	                   "catalogo":[{"clave","etapa","editable","aplica"}]},
//	          "comercio":{"huella","pendiente_reinicio","valores":{…}},
//	          "impresora":{…},"atajos":{…,"valores":{"version":1,"teclas":{…}}}}
//	PUT  /api/configuracion/{seccion}    {"huella","pin","valores":{archivo completo}}
//	     200 {"huella","sin_cambios","pendiente_reinicio"}
//	POST /api/configuracion/atajos/restaurar {"huella","pin"} -> igual que PUT
//	POST /api/configuracion/pin-dueno    {"pin_actual","pin_nuevo"} -> 204
//
//	Errores {"error":{"codigo","mensaje"}}: 400 datos_invalidos | pin_formato,
//	403 pin_incorrecto, 404 no_existe, 409 configuracion_cambiada (huella).
package configuracion_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	hwdominio "pos/backend/internal/hardware/dominio"
	hwservicio "pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/atajos"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

const (
	hostAPI  = "example.com"
	tokenAPI = "token-de-caja-pc"
	pinNuevo = "482615"
)

type verificadorAPI struct{}

func (verificadorAPI) Verificar(_ context.Context, tok registro.Secreto) (sesion.Dispositivo, error) {
	if tok == tokenAPI {
		return sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}, nil
	}
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

type apiConfig struct {
	*entorno
	h       http.Handler
	avisos  []string
	logs    bytes.Buffer
	cuerpos bytes.Buffer
}

// seccionesHardware arma secciones de comercio e impresora con las reglas
// reales; el cableado de cmd/server lo prueban las pruebas de proceso.
func seccionesHardware(t *testing.T) []configuracion.Seccion {
	t.Helper()
	comercio, err := hwservicio.SerializarComercio(hwdominio.Comercio{})
	if err != nil {
		t.Fatal(err)
	}
	impresora, err := hwservicio.SerializarConfigImpresora(hwdominio.ConfigImpresoraPorDefecto())
	if err != nil {
		t.Fatal(err)
	}
	return []configuracion.Seccion{
		{Nombre: "comercio", Archivo: "comercio.json", PorDefecto: comercio,
			Validar: func(_, n []byte) ([]byte, error) {
				c, err := hwservicio.DecodificarComercio(n)
				if err != nil {
					return nil, err
				}
				return hwservicio.SerializarComercio(c)
			},
			Aplicar: func([]byte) error { return nil }},
		{Nombre: "impresora", Archivo: "impresora.json", PorDefecto: impresora,
			Validar: func(_, n []byte) ([]byte, error) {
				c, err := hwservicio.DecodificarConfigImpresora(n)
				if err != nil {
					return nil, err
				}
				return hwservicio.SerializarConfigImpresora(c)
			},
			Aplicar: func([]byte) error { return nil }},
	}
}

func nuevaAPIConfig(t *testing.T) *apiConfig {
	t.Helper()
	a := &apiConfig{entorno: nuevoEntorno(t, []string{auditoria.AccionConfiguracionCambiada}, seccionesHardware(t)...)}
	logger, err := registro.Nuevo(&a.logs, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	mux := servidor.NuevoMux("v-prueba", configuracion.Rutas(a.svc, func(s string) { a.avisos = append(a.avisos, s) }, logger))
	a.h = servidor.ProtegerOrigen(hostAPI, sesion.Exigir(verificadorAPI{}, mux, logger), logger)
	return a
}

type pedidoAPI struct {
	sinCookie    bool
	origen, host string
}

func (a *apiConfig) pedir(metodo, ruta string, cuerpo any, op pedidoAPI) (int, []byte) {
	a.t.Helper()
	var b []byte
	if cuerpo != nil {
		var err error
		if b, err = json.Marshal(cuerpo); err != nil {
			a.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(metodo, ruta, bytes.NewReader(b))
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if !op.sinCookie {
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenAPI})
	}
	if op.origen == "" {
		op.origen = "http://" + hostAPI
	}
	req.Header.Set("Origin", op.origen)
	if op.host != "" {
		req.Host = op.host
	}
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, req)
	a.cuerpos.Write(w.Body.Bytes())
	return w.Code, w.Body.Bytes()
}

type seccionAPI struct {
	Huella            string         `json:"huella"`
	PendienteReinicio bool           `json:"pendiente_reinicio"`
	Valores           map[string]any `json:"valores"`
	Catalogo          []flagCatalogo `json:"catalogo"`
}

type flagCatalogo struct {
	Clave    string `json:"clave"`
	Etapa    string `json:"etapa"`
	Editable bool   `json:"editable"`
	Aplica   string `json:"aplica"`
}

type resultadoAPI struct {
	Huella            string `json:"huella"`
	SinCambios        bool   `json:"sin_cambios"`
	PendienteReinicio bool   `json:"pendiente_reinicio"`
}

func (a *apiConfig) secciones() map[string]seccionAPI {
	a.t.Helper()
	s, b := a.pedir("GET", "/api/configuracion", nil, pedidoAPI{})
	if s != http.StatusOK {
		a.t.Fatalf("GET /api/configuracion = %d %s", s, b)
	}
	var m map[string]seccionAPI
	if err := json.Unmarshal(b, &m); err != nil {
		a.t.Fatalf("%s: %v", b, err)
	}
	return m
}

// cuerpo arma el PUT de una sección: lo vigente con los cambios.
func (a *apiConfig) cuerpo(seccion, clave string, cambios map[string]any) map[string]any {
	a.t.Helper()
	sec := a.secciones()[seccion]
	for k, v := range cambios {
		sec.Valores[k] = v
	}
	m := map[string]any{"huella": sec.Huella, "valores": sec.Valores}
	if clave != "" {
		m["pin"] = clave
	}
	return m
}

func (a *apiConfig) resultado(s int, b []byte) resultadoAPI {
	a.t.Helper()
	if s != http.StatusOK {
		a.t.Fatalf("status %d; quiero 200: %s", s, b)
	}
	var r resultadoAPI
	if err := json.Unmarshal(b, &r); err != nil {
		a.t.Fatal(err)
	}
	return r
}

func (a *apiConfig) quiereError(s int, b []byte, status int, codigo string) {
	a.t.Helper()
	var e struct {
		Error struct{ Codigo, Mensaje string }
	}
	_ = json.Unmarshal(b, &e)
	if s != status || e.Error.Codigo != codigo || e.Error.Mensaje == "" {
		a.t.Errorf("= %d %s; quiero %d %s con mensaje", s, b, status, codigo)
	}
}

func (a *apiConfig) sinPINEnSalidas() {
	a.t.Helper()
	for _, secreto := range []string{pin, pinMalo, pinNuevo} {
		if registro.PINEnSalida(a.cuerpos.String(), secreto) || registro.PINEnSalida(a.logs.String(), secreto) {
			a.t.Errorf("RNF-04: un PIN quedó en una respuesta o en el registro")
		}
	}
}

// RNF-10: lectura de las cuatro secciones y el catálogo de flags.
func TestAPIConfig_Leer_RNF10(t *testing.T) {
	a := nuevaAPIConfig(t)
	m := a.secciones()
	for _, n := range []string{"flags", "comercio", "impresora", "atajos"} {
		if m[n].Huella == "" || m[n].PendienteReinicio || len(m[n].Valores) == 0 {
			t.Errorf("sección %s = %+v", n, m[n])
		}
	}
	if m["flags"].Valores["impresion_modo"] != "preguntar" || m["impresora"].Valores["columnas"] == nil {
		t.Errorf("valores = %v / %v", m["flags"].Valores, m["impresora"].Valores)
	}
	var quiero []flagCatalogo
	for _, f := range flags.Catalogo() {
		quiero = append(quiero, flagCatalogo{f.Clave, f.Etapa, f.Editable, string(f.Aplica)})
	}
	if !slices.Equal(m["flags"].Catalogo, quiero) {
		t.Errorf("catálogo = %+v", m["flags"].Catalogo)
	}
}

// RN-21 ADR 0003: sin sesión 401, origen o host ajeno 403, y no cambia nada.
func TestAPIConfig_Protegida(t *testing.T) {
	a := nuevaAPIConfig(t)
	cuerpo := a.cuerpo("flags", pin, map[string]any{"impresion_modo": "siempre"})
	rutas := []struct{ metodo, ruta string }{
		{"GET", "/api/configuracion"},
		{"PUT", "/api/configuracion/flags"},
		{"POST", "/api/configuracion/atajos/restaurar"},
		{"POST", "/api/configuracion/pin-dueno"},
	}
	for _, r := range rutas {
		if s, b := a.pedir(r.metodo, r.ruta, cuerpo, pedidoAPI{sinCookie: true}); s != http.StatusUnauthorized {
			t.Errorf("%s %s sin sesión = %d %s", r.metodo, r.ruta, s, b)
		}
		if s, b := a.pedir(r.metodo, r.ruta, cuerpo, pedidoAPI{host: "evil.example"}); s != http.StatusForbidden {
			t.Errorf("%s %s host ajeno = %d %s", r.metodo, r.ruta, s, b)
		}
		if r.metodo == "GET" {
			continue
		}
		if s, b := a.pedir(r.metodo, r.ruta, cuerpo, pedidoAPI{origen: "http://evil.example"}); s != http.StatusForbidden {
			t.Errorf("%s %s origen ajeno = %d %s", r.metodo, r.ruta, s, b)
		}
	}
	a.sinCambios()
}

// RF-47 RN-21: guardar con PIN, sin_cambios sin PIN y 409 con huella vieja.
func TestAPIConfig_GuardarFlags_RF47_RN21(t *testing.T) {
	a := nuevaAPIConfig(t)
	r := a.resultado(a.pedir("PUT", "/api/configuracion/flags", a.cuerpo("flags", "", nil), pedidoAPI{}))
	if !r.SinCambios || len(a.avisos) != 0 {
		t.Errorf("sin cambios = %+v, avisos %v", r, a.avisos)
	}
	viejo := a.cuerpo("flags", pin, map[string]any{"impresion_modo": "nunca"})
	r = a.resultado(a.pedir("PUT", "/api/configuracion/flags",
		a.cuerpo("flags", pin, map[string]any{"impresion_modo": "siempre"}), pedidoAPI{}))
	if r.SinCambios || r.PendienteReinicio || r.Huella != a.secciones()["flags"].Huella {
		t.Errorf("resultado = %+v", r)
	}
	if !slices.Equal(a.avisos, []string{"flags"}) {
		t.Errorf("avisos = %v", a.avisos)
	}
	s, b := a.pedir("PUT", "/api/configuracion/flags", viejo, pedidoAPI{})
	a.quiereError(s, b, http.StatusConflict, "configuracion_cambiada")
	if got := a.secciones()["flags"].Valores["impresion_modo"]; got != "siempre" {
		t.Errorf("impresion_modo = %v", got)
	}
	r = a.resultado(a.pedir("PUT", "/api/configuracion/flags",
		a.cuerpo("flags", pin, map[string]any{"fiado_enabled": false}), pedidoAPI{}))
	if !r.PendienteReinicio || !a.secciones()["flags"].PendienteReinicio {
		t.Errorf("fiado: quiero pendiente_reinicio, %+v", r)
	}
	if n := a.contar("CONFIGURACION_CAMBIADA"); n != 2 {
		t.Errorf("auditoría = %d; quiero 2", n)
	}
	a.sinPINEnSalidas()
}

// RN-21 RNF-04 RNF-10: errores sin cambios, sin aviso y sin repetir el PIN.
func TestAPIConfig_Errores_RN21(t *testing.T) {
	a := nuevaAPIConfig(t)
	siempre := map[string]any{"impresion_modo": "siempre"}
	casos := []struct {
		nombre, ruta string
		cuerpo       any
		status       int
		codigo       string
	}{
		{"PIN malo", "flags", a.cuerpo("flags", pinMalo, siempre), 403, "pin_incorrecto"},
		{"PIN corto", "flags", a.cuerpo("flags", "1", siempre), 400, "pin_formato"},
		{"modo inválido", "flags", a.cuerpo("flags", pin, map[string]any{"impresion_modo": "x"}), 400, "datos_invalidos"},
		{"flag de PC-2", "flags", a.cuerpo("flags", pin, map[string]any{"transferencia_ventana": map[string]any{"antes_min": 99, "despues_min": 99}}), 400, "datos_invalidos"},
		{"sin valores", "flags", map[string]any{"pin": pin}, 400, "datos_invalidos"},
		{"campo de más", "comercio", a.cuerpo("comercio", pin, map[string]any{"cuit": "x"}), 400, "datos_invalidos"},
		{"columnas", "impresora", a.cuerpo("impresora", pin, map[string]any{"columnas": 40}), 400, "datos_invalidos"},
		{"sección", "otra", map[string]any{"huella": "x", "pin": pin, "valores": map[string]any{}}, 404, "no_existe"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a.entorno.t = t
			s, b := a.pedir("PUT", "/api/configuracion/"+c.ruta, c.cuerpo, pedidoAPI{})
			a.quiereError(s, b, c.status, c.codigo)
		})
	}
	a.entorno.t = t
	if len(a.avisos) != 0 {
		t.Errorf("avisos = %v", a.avisos)
	}
	a.sinCambios()
	a.sinPINEnSalidas()
}

// RF-39 RF-15 RN-21: comercio e impresora se guardan aunque no haya archivo.
func TestAPIConfig_ComercioEImpresora_RF39(t *testing.T) {
	a := nuevaAPIConfig(t)
	for sec, cambios := range map[string]map[string]any{
		"comercio":  {"nombre_fantasia": "El Molino"},
		"impresora": {"columnas": 42, "cajon_pin": 5},
	} {
		r := a.resultado(a.pedir("PUT", "/api/configuracion/"+sec, a.cuerpo(sec, pin, cambios), pedidoAPI{}))
		if r.SinCambios || r.PendienteReinicio {
			t.Errorf("%s = %+v", sec, r)
		}
		if _, err := os.Stat(filepath.Join(a.dir, sec+".json")); err != nil {
			t.Errorf("%s: %v", sec, err)
		}
	}
	m := a.secciones()
	if m["comercio"].Valores["nombre_fantasia"] != "El Molino" || m["impresora"].Valores["columnas"] != float64(42) {
		t.Errorf("valores = %v %v", m["comercio"].Valores, m["impresora"].Valores)
	}
	slices.Sort(a.avisos)
	if !slices.Equal(a.avisos, []string{"comercio", "impresora"}) {
		t.Errorf("avisos = %v", a.avisos)
	}
}

// RF-27 CP-46 RN-21: "Restaurar" guarda el mapa por defecto, con PIN.
func TestAPIConfig_RestaurarAtajos_CP46(t *testing.T) {
	a := nuevaAPIConfig(t)
	teclas := a.secciones()["atajos"].Valores["teclas"].(map[string]any)
	teclas["retiro"] = "Alt+R"
	r := a.resultado(a.pedir("PUT", "/api/configuracion/atajos",
		a.cuerpo("atajos", pin, map[string]any{"teclas": teclas}), pedidoAPI{}))
	if !r.PendienteReinicio {
		t.Errorf("atajos = %+v; se aplica al reiniciar", r)
	}
	restaurar := func(clave string) (int, []byte) {
		return a.pedir("POST", "/api/configuracion/atajos/restaurar",
			map[string]any{"huella": a.secciones()["atajos"].Huella, "pin": clave}, pedidoAPI{})
	}
	s, b := restaurar(pinMalo)
	a.quiereError(s, b, http.StatusForbidden, "pin_incorrecto")
	if r = a.resultado(restaurar(pin)); r.SinCambios || r.PendienteReinicio {
		t.Errorf("restaurar = %+v", r)
	}
	m, err := atajos.Cargar(filepath.Join(a.dir, "atajos.json"))
	if err != nil || m.Tecla("retiro") != atajos.PorDefecto().Tecla("retiro") {
		t.Errorf("retiro = %q, %v", m.Tecla("retiro"), err)
	}
	if !slices.Equal(a.avisos, []string{"atajos", "atajos"}) {
		t.Errorf("avisos = %v", a.avisos)
	}
	a.sinPINEnSalidas()
}

// RF-27 M179: con un atajos.json de una versión anterior, la pantalla recibe la
// acción nueva ya completada, sin cambios pendientes, y se puede guardar otra
// tecla; guardar sin una acción se sigue rechazando.
func TestAPIConfig_AtajosDeVersionAnterior_M179(t *testing.T) {
	a := nuevaAPIConfig(t)
	teclas := a.secciones()["atajos"].Valores["teclas"].(map[string]any)
	delete(teclas, "abrir_cajon")
	b, err := json.Marshal(map[string]any{"version": 1, "teclas": teclas})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a.dir, "atajos.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	sec := a.secciones()["atajos"]
	teclas = sec.Valores["teclas"].(map[string]any)
	if teclas["abrir_cajon"] != "G" || sec.PendienteReinicio {
		t.Fatalf("abrir_cajon = %v, pendiente = %v; quiero G y sin pendiente", teclas["abrir_cajon"], sec.PendienteReinicio)
	}
	delete(teclas, "abrir_cajon")
	s, cuerpo := a.pedir("PUT", "/api/configuracion/atajos", a.cuerpo("atajos", pin, map[string]any{"teclas": teclas}), pedidoAPI{})
	a.quiereError(s, cuerpo, http.StatusBadRequest, "datos_invalidos")
	teclas["abrir_cajon"], teclas["retiro"] = "G", "Alt+R"
	a.resultado(a.pedir("PUT", "/api/configuracion/atajos", a.cuerpo("atajos", pin, map[string]any{"teclas": teclas}), pedidoAPI{}))
	guardado, err := os.ReadFile(filepath.Join(a.dir, "atajos.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := atajos.Decodificar(guardado); err != nil {
		t.Errorf("el archivo guardado no está completo: %v", err)
	}
}

// RF-26 RN-21 RNF-04: cambio del PIN del Dueño por API.
func TestAPIConfig_PINDueno_RF26(t *testing.T) {
	a := nuevaAPIConfig(t)
	cambiar := func(actual, nuevo string) (int, []byte) {
		return a.pedir("POST", "/api/configuracion/pin-dueno",
			map[string]string{"pin_actual": actual, "pin_nuevo": nuevo}, pedidoAPI{})
	}
	s, b := cambiar(pinMalo, pinNuevo)
	a.quiereError(s, b, http.StatusForbidden, "pin_incorrecto")
	s, b = cambiar(pin, "12")
	a.quiereError(s, b, http.StatusBadRequest, "pin_formato")
	if s, b := cambiar(pin, pinNuevo); s != http.StatusNoContent {
		t.Fatalf("cambiar = %d %s", s, b)
	}
	s, b = cambiar(pin, pinNuevo)
	a.quiereError(s, b, http.StatusForbidden, "pin_incorrecto")
	if n := a.contar("PIN_DUENO_CAMBIADO"); n != 1 {
		t.Errorf("PIN_DUENO_CAMBIADO = %d", n)
	}
	a.sinPINEnSalidas()
}

// RF-45 RN-21 @PC-6 (T-PC6-05): X de «precios desactualizados» se cambia con PIN, aplica al
// instante, queda auditado (CONFIGURACION_CAMBIADA) y se valida de 1 a 365.
func TestConfiguracion_PrecioDesactualizadoDias(t *testing.T) {
	a := nuevaAPIConfig(t)
	const clave = "precio_desactualizado_dias"
	if v := a.secciones()["flags"].Valores[clave]; v != float64(30) {
		t.Fatalf("%s inicial = %v; quiero 30", clave, v)
	}

	// PIN incorrecto: 403 y nada cambia.
	s, b := a.pedir("PUT", "/api/configuracion/flags", a.cuerpo("flags", pinMalo, map[string]any{clave: 45}), pedidoAPI{})
	a.quiereError(s, b, http.StatusForbidden, "pin_incorrecto")
	if v := a.secciones()["flags"].Valores[clave]; v != float64(30) || a.contar("CONFIGURACION_CAMBIADA") != 0 {
		t.Errorf("tras PIN malo: valor %v, auditoría %d; quiero 30 y 0", v, a.contar("CONFIGURACION_CAMBIADA"))
	}

	// Fuera de rango: 400 con el PIN correcto, sin guardar ni auditar.
	for _, malo := range []int{0, 366, -1} {
		s, b := a.pedir("PUT", "/api/configuracion/flags", a.cuerpo("flags", pin, map[string]any{clave: malo}), pedidoAPI{})
		a.quiereError(s, b, http.StatusBadRequest, "datos_invalidos")
	}
	if v := a.secciones()["flags"].Valores[clave]; v != float64(30) || a.contar("CONFIGURACION_CAMBIADA") != 0 {
		t.Errorf("tras fuera de rango: valor %v, auditoría %d; quiero 30 y 0", v, a.contar("CONFIGURACION_CAMBIADA"))
	}

	// Con PIN: guarda, aplica al instante y audita una vez; los bordes 1 y 365 entran.
	r := a.resultado(a.pedir("PUT", "/api/configuracion/flags", a.cuerpo("flags", pin, map[string]any{clave: 45}), pedidoAPI{}))
	if r.SinCambios || r.PendienteReinicio {
		t.Errorf("resultado = %+v; quiero guardado sin reinicio (aplica instante)", r)
	}
	if v := a.secciones()["flags"].Valores[clave]; v != float64(45) {
		t.Errorf("%s = %v; quiero 45", clave, v)
	}
	if n := len(a.aplicados); n == 0 || a.aplicados[n-1].PrecioDesactualizadoDias != 45 {
		t.Errorf("aplicados = %+v; quiero el último con 45", a.aplicados)
	}
	if n := a.contar("CONFIGURACION_CAMBIADA"); n != 1 {
		t.Errorf("auditoría = %d; quiero 1", n)
	}
	for _, borde := range []int{1, 365} {
		a.resultado(a.pedir("PUT", "/api/configuracion/flags", a.cuerpo("flags", pin, map[string]any{clave: borde}), pedidoAPI{}))
		if v := a.secciones()["flags"].Valores[clave]; v != float64(borde) {
			t.Errorf("%s = %v; quiero %d", clave, v, borde)
		}
	}
	if n := a.contar("CONFIGURACION_CAMBIADA"); n != 3 {
		t.Errorf("auditoría = %d; quiero 3", n)
	}
	a.sinPINEnSalidas()
}
