// RNF-04 (token por dispositivo, cookie HttpOnly; nunca en el cuerpo ni en
// logs), RN-21 (emparejar con PIN del Dueño) y hueco 12 (todas las rutas
// /api y /ws exigen sesión salvo GET /api/sesion y POST /api/sesion/emparejar;
// /salud y los archivos estáticos son públicos). Plan T-PC1-08 (a), "Sesión
// por dispositivo". Mux real + httptest, SQLite en t.TempDir(). T-PC1-08 (a).
//
// Contrato que asumen estas pruebas, además del de ayudas_test.go:
//
//	const NombreCookie = "pos_sesion"
//	type Desconectador interface{ CerrarDispositivo(id int64) }
//	type Verificador interface{ Verificar(ctx, registro.Secreto) (Dispositivo, error) }
//	func Rutas(s *Servicio, d Desconectador, logger *slog.Logger) servidor.Registrador
//	func Exigir(v Verificador, h http.Handler, logger *slog.Logger) http.Handler
package sesion_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

const cuerpoSinSesion = `{"error":{"codigo":"sin_sesion","mensaje":"Esta pantalla no está emparejada. Pedile al Dueño que la empareje."}}`

// desconectadorFalso anota a qué dispositivos se les cortó el WebSocket.
type desconectadorFalso struct {
	mu  sync.Mutex
	ids []int64
}

func (d *desconectadorFalso) CerrarDispositivo(id int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ids = append(d.ids, id)
}

func (d *desconectadorFalso) cerrados() []int64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]int64(nil), d.ids...)
}

// api es el manejador completo: Exigir(mux con sesión + rutas de prueba).
type api struct {
	*entorno
	h       http.Handler
	desc    *desconectadorFalso
	log     *bytes.Buffer
	mu      sync.Mutex
	vistos  []sesion.Dispositivo // dispositivos que vio /api/x
	llamado int                  // veces que se llamó a /api/x
}

func nuevaAPI(t *testing.T, m modo) *api {
	t.Helper()
	a := &api{entorno: armar(t, m), desc: &desconectadorFalso{}, log: &bytes.Buffer{}}
	// Logger sin filtro de secretos: más estricto que el del servidor.
	logger := slog.New(slog.NewTextHandler(a.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	eco := func(w http.ResponseWriter, r *http.Request) {
		d, ok := sesion.DispositivoDe(r.Context())
		a.mu.Lock()
		a.llamado++
		if ok {
			a.vistos = append(a.vistos, d)
		}
		a.mu.Unlock()
		servidor.ResponderJSON(w, http.StatusOK, map[string]any{"con_dispositivo": ok})
	}
	publico := func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok") }
	mux := servidor.NuevoMux("v-prueba",
		sesion.Rutas(a.svc, a.desc, logger),
		func(m *http.ServeMux) {
			m.HandleFunc("GET /api/x", eco)
			m.HandleFunc("POST /api/x", eco)
			m.HandleFunc("GET /ws", eco)
			m.HandleFunc("GET /{$}", publico)
			m.HandleFunc("GET /assets/", publico)
		})
	a.h = sesion.Exigir(a.svc, mux, logger)
	return a
}

type resp struct {
	codigo int
	cuerpo string
	cab    http.Header
	cookie *http.Cookie // pos_sesion en Set-Cookie, si vino
	crudo  []string     // Set-Cookie tal cual
}

func (a *api) pedir(metodo, ruta, cuerpo string, cookie registro.Secreto) resp {
	a.t.Helper()
	var r *http.Request
	if cuerpo == "" {
		r = httptest.NewRequestWithContext(a.t.Context(), metodo, ruta, nil)
	} else {
		r = httptest.NewRequestWithContext(a.t.Context(), metodo, ruta, strings.NewReader(cuerpo))
		r.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: string(cookie)})
	}
	w := httptest.NewRecorder()
	a.h.ServeHTTP(w, r)
	res := w.Result()
	out := resp{codigo: w.Code, cuerpo: w.Body.String(), cab: res.Header, crudo: res.Header.Values("Set-Cookie")}
	for _, c := range res.Cookies() {
		if c.Name == sesion.NombreCookie {
			out.cookie = c
		}
	}
	return out
}

func (a *api) emparejarAPI(pin registro.Secreto) resp {
	a.t.Helper()
	b, _ := json.Marshal(map[string]string{"pin": string(pin)})
	return a.pedir(http.MethodPost, "/api/sesion/emparejar", string(b), "")
}

// cuerpoIgual compara dos JSON sin importar espacios ni el salto final.
func cuerpoIgual(t *testing.T, got, quiero string) {
	t.Helper()
	var g, q any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("cuerpo no JSON %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(quiero), &q); err != nil {
		t.Fatal(err)
	}
	gb, _ := json.Marshal(g)
	qb, _ := json.Marshal(q)
	if string(gb) != string(qb) {
		t.Errorf("cuerpo = %s; quiero %s", gb, qb)
	}
}

// RNF-04 hueco 12: sin cookie o con cookie inválida, /api/* y /ws dan 401
// sin_sesion y no llegan al manejador; lo público pasa; con cookie válida el
// manejador ve el dispositivo en el contexto.
func TestExigir_RutasPublicasYProtegidas(t *testing.T) {
	a := nuevaAPI(t, conPIN)

	protegidas := []struct{ metodo, ruta string }{
		{"GET", "/api/x"}, {"POST", "/api/x"}, {"GET", "/ws"},
		{"POST", "/api/sesion"},            // solo GET es público
		{"GET", "/api/sesion/emparejar"},   // solo POST es público
		{"GET", "/api/sesion/x"},           // no es la ruta pública
		{"POST", "/api/sesion/emparejar/"}, // con barra final no es la pública
		{"GET", "/api/inexistente"},
	}
	for _, cookie := range []registro.Secreto{"", "token-que-no-existe"} {
		for _, p := range protegidas {
			t.Run("sin sesión "+p.metodo+" "+p.ruta+" cookie="+string(cookie), func(t *testing.T) {
				r := a.pedir(p.metodo, p.ruta, "", cookie)
				if r.codigo != http.StatusUnauthorized {
					t.Fatalf("%s %s = %d %s; quiero 401", p.metodo, p.ruta, r.codigo, r.cuerpo)
				}
				cuerpoIgual(t, r.cuerpo, cuerpoSinSesion)
				if ct := r.cab.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
					t.Errorf("Content-Type = %q; quiero application/json", ct)
				}
			})
		}
	}
	if a.llamado != 0 {
		t.Fatalf("el manejador protegido se llamó %d veces sin sesión", a.llamado)
	}

	// Rutas raras que el mux limpia: nunca llegan al manejador sin sesión.
	for _, ruta := range []string{"//api/x", "/assets/../api/x", "/./api/x", "/salud/../api/x"} {
		r := a.pedir("GET", ruta, "", "")
		if r.codigo == http.StatusOK && strings.Contains(r.cuerpo, "con_dispositivo") {
			t.Errorf("GET %s sin sesión llegó al manejador protegido (%d %s)", ruta, r.codigo, r.cuerpo)
		}
	}
	if a.llamado != 0 {
		t.Fatalf("el manejador protegido se llamó %d veces con rutas raras", a.llamado)
	}

	// Públicas sin cookie.
	publicas := []struct {
		metodo, ruta string
		codigo       int
	}{
		{"GET", "/salud", 200}, {"GET", "/", 200}, {"GET", "/assets/index-abc.js", 200},
		{"GET", "/api/sesion", 200},
		{"POST", "/api/sesion/emparejar", 400}, // pasa Exigir; sin cuerpo → datos_invalidos
	}
	for _, p := range publicas {
		if r := a.pedir(p.metodo, p.ruta, "", ""); r.codigo != p.codigo {
			t.Errorf("%s %s sin cookie = %d %s; quiero %d", p.metodo, p.ruta, r.codigo, r.cuerpo, p.codigo)
		}
	}

	// Con cookie válida.
	em := a.emparejar()
	for _, p := range []struct{ metodo, ruta string }{{"GET", "/api/x"}, {"POST", "/api/x"}, {"GET", "/ws"}} {
		if r := a.pedir(p.metodo, p.ruta, "", em.Token); r.codigo != 200 || !strings.Contains(r.cuerpo, `"con_dispositivo":true`) {
			t.Errorf("%s %s con sesión = %d %s; quiero 200 con dispositivo", p.metodo, p.ruta, r.codigo, r.cuerpo)
		}
	}
	quiero := sesion.Dispositivo{ID: a.caja, Nombre: "Caja PC", Tipo: "CAJA"}
	if len(a.vistos) != 3 {
		t.Fatalf("el manejador vio %d dispositivos; quiero 3", len(a.vistos))
	}
	for _, d := range a.vistos {
		if d != quiero {
			t.Errorf("DispositivoDe en el manejador = %+v; quiero %+v", d, quiero)
		}
	}

	// Ni el token ni su hash en el log.
	if strings.Contains(a.log.String(), string(em.Token)) || strings.Contains(a.log.String(), sesion.HashToken(em.Token)) {
		t.Error("el token o su hash aparecen en el log")
	}
}

// RNF-04, riesgo de los 400 días de Chromium: GET /api/sesion dice si la
// pantalla está emparejada y, con sesión, renueva la cookie con el mismo token.
func TestGetSesion_EstadosYRenueva(t *testing.T) {
	a := nuevaAPI(t, conPIN)

	r := a.pedir("GET", "/api/sesion", "", "")
	if r.codigo != 200 {
		t.Fatalf("GET /api/sesion sin cookie = %d %s", r.codigo, r.cuerpo)
	}
	cuerpoIgual(t, r.cuerpo, `{"emparejado":false}`)
	if len(r.crudo) != 0 {
		t.Errorf("sin sesión mandó Set-Cookie %q", sinValor(r.crudo))
	}

	r = a.pedir("GET", "/api/sesion", "", "token-invalido")
	if r.codigo != 200 {
		t.Fatalf("GET /api/sesion con cookie inválida = %d %s", r.codigo, r.cuerpo)
	}
	cuerpoIgual(t, r.cuerpo, `{"emparejado":false}`)

	em := a.emparejar()
	r = a.pedir("GET", "/api/sesion", "", em.Token)
	if r.codigo != 200 {
		t.Fatalf("GET /api/sesion con sesión = %d %s", r.codigo, r.cuerpo)
	}
	cuerpoIgual(t, r.cuerpo, `{"emparejado":true,"dispositivo":{"id":`+itoa(a.caja)+`,"nombre":"Caja PC","tipo":"CAJA"}}`)
	if r.cookie == nil || r.cookie.Value != string(em.Token) {
		t.Fatalf("Set-Cookie = %q; quiero pos_sesion renovada con el mismo token", sinValor(r.crudo))
	}
	revisarAtributosCookie(t, r.crudo)
	if strings.Contains(r.cuerpo, string(em.Token)) {
		t.Error("el token aparece en el cuerpo de GET /api/sesion")
	}
}

// revisarAtributosCookie: Path=/; HttpOnly; SameSite=Strict; Max-Age=34560000; sin Secure.
func revisarAtributosCookie(t *testing.T, crudo []string) {
	t.Helper()
	var c string
	for _, v := range crudo {
		if strings.HasPrefix(v, sesion.NombreCookie+"=") {
			c = v
		}
	}
	if c == "" {
		t.Fatalf("Set-Cookie sin pos_sesion: %q", sinValor(crudo))
	}
	partes := map[string]bool{}
	for _, p := range strings.Split(c, ";")[1:] {
		partes[strings.TrimSpace(p)] = true
	}
	for _, q := range []string{"Path=/", "HttpOnly", "SameSite=Strict", "Max-Age=34560000"} {
		if !partes[q] {
			t.Errorf("Set-Cookie %q sin %s", sinValor([]string{c}), q)
		}
	}
	for p := range partes {
		if strings.EqualFold(p, "Secure") || strings.HasPrefix(strings.ToLower(p), "domain=") ||
			strings.HasPrefix(strings.ToLower(p), "expires=") {
			t.Errorf("Set-Cookie %q no tiene que llevar %s", sinValor([]string{c}), p)
		}
	}
}

// RNF-04: emparejar por la API deja la cookie con los atributos del plan y
// el token no viaja en el cuerpo. Corta los WebSocket del dispositivo.
func TestPostEmparejar_Cookie(t *testing.T) {
	a := nuevaAPI(t, conPIN)
	r := a.emparejarAPI(pinBueno)
	if r.codigo < 200 || r.codigo > 299 {
		t.Fatalf("POST /api/sesion/emparejar = %d %s; quiero 2xx", r.codigo, r.cuerpo)
	}
	if r.cookie == nil || len(r.cookie.Value) != 43 {
		t.Fatalf("Set-Cookie = %q; quiero pos_sesion con un token de 43 caracteres", sinValor(r.crudo))
	}
	revisarAtributosCookie(t, r.crudo)
	tok := registro.Secreto(r.cookie.Value)
	if strings.Contains(r.cuerpo, string(tok)) || strings.Contains(r.cuerpo, sesion.HashToken(tok)) {
		t.Error("el token o su hash aparecen en el cuerpo")
	}
	if d, err := a.svc.Verificar(t.Context(), tok); err != nil || d.ID != a.caja {
		t.Errorf("la cookie no verifica: %+v, %v", d, err)
	}
	if got := a.desc.cerrados(); len(got) != 1 || got[0] != a.caja {
		t.Errorf("CerrarDispositivo = %v; quiero [«Caja PC»] tras emparejar", got)
	}
	if fs := a.auditorias(auditoria.AccionConfiguracionCambiada); len(fs) != 1 {
		t.Errorf("CONFIGURACION_CAMBIADA = %d; quiero 1", len(fs))
	}

	// Con la cookie nueva, la API protegida anda; volver a emparejar desde
	// una pantalla ya emparejada también (reemparejar).
	if r := a.pedir("GET", "/api/x", "", tok); r.codigo != 200 {
		t.Errorf("GET /api/x con la cookie nueva = %d", r.codigo)
	}
	r2 := a.emparejarAPI(pinBueno)
	if r2.cookie == nil || r2.cookie.Value == string(tok) {
		t.Fatalf("reemparejar: Set-Cookie = %q; quiero un token nuevo", sinValor(r2.crudo))
	}
	if r := a.pedir("GET", "/api/x", "", tok); r.codigo != http.StatusUnauthorized {
		t.Errorf("GET /api/x con el token viejo = %d; quiero 401", r.codigo)
	}
	if strings.Contains(a.log.String(), string(tok)) || strings.Contains(a.log.String(), r2.cookie.Value) {
		t.Error("un token aparece en el log")
	}
}

// RN-21: errores de emparejar con los códigos de la IA y sin Set-Cookie.
func TestPostEmparejar_Errores(t *testing.T) {
	enorme := `{"pin":"` + strings.Repeat("1", servidor.MaxCuerpo+10) + `"}`
	casos := []struct {
		nombre string
		modo   modo
		cuerpo string
		codigo int
		error  string
	}{
		{"JSON malo", conPIN, `{"pin":`, 400, "datos_invalidos"},
		{"campo desconocido", conPIN, `{"pin":"7391","dispositivo":"VISOR"}`, 400, "datos_invalidos"},
		{"pin no string", conPIN, `{"pin":7391}`, 400, "datos_invalidos"},
		{"dos valores", conPIN, `{"pin":"7391"}{"pin":"7391"}`, 400, "datos_invalidos"},
		{"cuerpo enorme", conPIN, enorme, 400, "datos_invalidos"},
		{"sin cuerpo", conPIN, "", 400, "datos_invalidos"},
		{"pin con letras", conPIN, `{"pin":"12ab"}`, 400, "pin_formato"},
		{"pin corto", conPIN, `{"pin":"12"}`, 400, "pin_formato"},
		{"pin incorrecto", conPIN, `{"pin":"0000"}`, 403, "pin_incorrecto"},
		{"sin Dueño", sinDueno, `{"pin":"7391"}`, 409, "falta_dueno"},
		{"Dueño sin PIN", sinPIN, `{"pin":"7391"}`, 409, "falta_dueno"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a := nuevaAPI(t, c.modo)
			r := a.pedir(http.MethodPost, "/api/sesion/emparejar", c.cuerpo, "")
			if r.codigo != c.codigo {
				t.Fatalf("= %d %s; quiero %d %s", r.codigo, r.cuerpo, c.codigo, c.error)
			}
			var e struct {
				Error struct{ Codigo, Mensaje string } `json:"error"`
			}
			if err := json.Unmarshal([]byte(r.cuerpo), &e); err != nil || e.Error.Codigo != c.error || e.Error.Mensaje == "" {
				t.Errorf("cuerpo = %s; quiero codigo %q con mensaje", r.cuerpo, c.error)
			}
			if len(r.crudo) != 0 {
				t.Errorf("con error mandó Set-Cookie %q", sinValor(r.crudo))
			}
			if n := a.contar("SELECT count(*) FROM dispositivo WHERE token_hash IS NOT NULL"); n != 0 {
				t.Errorf("quedaron %d dispositivos con token", n)
			}
			if got := a.desc.cerrados(); len(got) != 0 {
				t.Errorf("con error cortó WebSocket de %v", got)
			}
			if registro.PINEnSalida(a.log.String(), "7391") || registro.PINEnSalida(r.cuerpo, "7391") {
				t.Error("el PIN aparece en el log o en el cuerpo")
			}
		})
	}

	t.Run("error interno", func(t *testing.T) {
		a := nuevaAPI(t, conPIN)
		a.ejecutar(`CREATE TRIGGER prueba_falla BEFORE INSERT ON log_auditoria
			WHEN NEW.accion = 'CONFIGURACION_CAMBIADA' BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`)
		r := a.emparejarAPI(pinBueno)
		if r.codigo != 500 || !strings.Contains(r.cuerpo, `"error_interno"`) || len(r.crudo) != 0 {
			t.Errorf("con la auditoría rota = %d %s %q; quiero 500 error_interno sin Set-Cookie", r.codigo, r.cuerpo, sinValor(r.crudo))
		}
		if strings.Contains(r.cuerpo, "falla de prueba") {
			t.Error("el detalle técnico llegó al cuerpo")
		}
	})
}

// sinValor saca el valor de cada Set-Cookie (el token no va a la salida de
// las pruebas): "pos_sesion=…; Path=/" → "pos_sesion=<43>; Path=/".
func sinValor(crudo []string) []string {
	out := make([]string, 0, len(crudo))
	for _, c := range crudo {
		nombre, resto, _ := strings.Cut(c, "=")
		valor, attrs, _ := strings.Cut(resto, ";")
		out = append(out, nombre+"=<"+itoa(int64(len(valor)))+">;"+attrs)
	}
	return out
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
