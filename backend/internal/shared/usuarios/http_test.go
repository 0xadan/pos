// T-PC4-02 tanda 2: rutas /api/operador y /api/usuarios* (RF-32, RF-26 PC-4,
// RN-21, HU-03 @PC-4; contrato de 02-plan.md).
package usuarios_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/usuarios"
)

// servidorHTTP arma el mux con las rutas y un middleware mínimo que pone el
// operador del dispositivo «Caja PC» en el contexto (lo que hace permisos).
func (e *entorno) servidorHTTP() http.Handler {
	e.t.Helper()
	mux := servidor.NuevoMux("t", usuarios.Rutas(e.svc, nil))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		op, err := e.svc.OperadorDe(r.Context(), e.caja)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		mux.ServeHTTP(w, r.WithContext(operador.Con(r.Context(), op)))
	})
}

type respuesta struct {
	codigo int
	cuerpo string
	header http.Header
}

func (e *entorno) pedir(h http.Handler, metodo, ruta, cuerpo string) respuesta {
	e.t.Helper()
	r := httptest.NewRequestWithContext(e.t.Context(), metodo, ruta, strings.NewReader(cuerpo))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return respuesta{w.Code, w.Body.String(), w.Header()}
}

func (r respuesta) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(r.cuerpo), &m); err != nil {
		t.Fatalf("cuerpo no es JSON: %q", r.cuerpo)
	}
	return m
}

func (r respuesta) error(t *testing.T) (string, string) {
	t.Helper()
	m, _ := r.json(t)["error"].(map[string]any)
	c, _ := m["codigo"].(string)
	msj, _ := m["mensaje"].(string)
	return c, msj
}

func exigirError(t *testing.T, r respuesta, codigo int, cod, msj string) {
	t.Helper()
	c, m := r.error(t)
	if r.codigo != codigo || c != cod || (msj != "" && m != msj) {
		t.Errorf("respuesta = %d %s %q; quiero %d %s %q (cuerpo %s)", r.codigo, c, m, codigo, cod, msj, r.cuerpo)
	}
}

func objetoOperador(t *testing.T, r respuesta) map[string]any {
	t.Helper()
	o, _ := r.json(t)["operador"].(map[string]any)
	if o == nil {
		t.Fatalf("sin operador en %s", r.cuerpo)
	}
	return o
}

// RF-32 supuesto 9: por defecto, Dueño sin verificar.
func TestHTTPOperador_GetPorDefecto(t *testing.T) {
	e := nuevoEntorno(t)
	id := e.duenoConPIN()
	r := e.pedir(e.servidorHTTP(), "GET", "/api/operador", "")
	if r.codigo != 200 {
		t.Fatalf("código %d: %s", r.codigo, r.cuerpo)
	}
	o := objetoOperador(t, r)
	if o["usuario_id"] != float64(id) || o["nombre"] != "Dueño" || o["rol"] != "DUENO" || o["dueno_verificado"] != false {
		t.Errorf("operador = %v", o)
	}
}

// HU-03: cambiar a Cajero con su PIN; después a Dueño con el suyo (verificado) y salir.
func TestHTTPOperador_CambiarYSalir(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	h := e.servidorHTTP()
	r := e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+itoa(c.ID)+`,"pin":"4321"}`)
	if r.codigo != 200 {
		t.Fatalf("código %d: %s", r.codigo, r.cuerpo)
	}
	o := objetoOperador(t, r)
	if o["usuario_id"] != float64(c.ID) || o["nombre"] != "Ana" || o["rol"] != "CAJERO" || o["dueno_verificado"] != false {
		t.Errorf("operador = %v", o)
	}
	// Con Cajero, salir no cambia nada.
	if o := objetoOperador(t, e.pedir(h, "POST", "/api/operador/salir", "")); o["usuario_id"] != float64(c.ID) {
		t.Errorf("salir con Cajero cambió el operador: %v", o)
	}
	r = e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+itoa(dueno)+`,"pin":"7391"}`)
	if o := objetoOperador(t, r); o["rol"] != "DUENO" || o["dueno_verificado"] != true {
		t.Errorf("operador = %v; quiero Dueño verificado", o)
	}
	if o := objetoOperador(t, e.pedir(h, "GET", "/api/operador", "")); o["dueno_verificado"] != true {
		t.Errorf("GET = %v", o)
	}
	r = e.pedir(h, "POST", "/api/operador/salir", "")
	if r.codigo != 200 {
		t.Fatalf("salir: %d %s", r.codigo, r.cuerpo)
	}
	if o := objetoOperador(t, r); o["rol"] != "DUENO" || o["dueno_verificado"] != false {
		t.Errorf("tras salir: %v", o)
	}
}

func TestHTTPOperador_Errores(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	c := e.cajero("Ana")
	h := e.servidorHTTP()
	id := itoa(c.ID)
	exigirError(t, e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+id+`,"pin":"12"}`),
		400, "pin_formato", "El PIN tiene que tener de 4 a 8 números.")
	exigirError(t, e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+id+`,"pin":"4322"}`),
		403, "pin_incorrecto", "PIN incorrecto.")
	exigirError(t, e.pedir(h, "POST", "/api/operador", `{"usuario_id":999,"pin":"4321"}`),
		403, "pin_incorrecto", "PIN incorrecto.")
	exigirError(t, e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+id+`,"pin":"4321","otro":1}`),
		400, "datos_invalidos", "Los datos enviados no son válidos.")
	exigirError(t, e.pedir(h, "POST", "/api/operador", `no es json`), 400, "datos_invalidos", "")
}

// RN-21: 5 fallos bloquean; 429 con Retry-After en segundos y mensaje con minutos.
func TestHTTPOperador_Bloqueo429(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	c := e.cajero("Ana")
	h := e.servidorHTTP()
	cuerpo := `{"usuario_id":` + itoa(c.ID) + `,"pin":"4322"}`
	for i := 0; i < 5; i++ {
		e.pedir(h, "POST", "/api/operador", cuerpo)
	}
	r := e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+itoa(c.ID)+`,"pin":"4321"}`)
	exigirError(t, r, 429, "pin_bloqueado", "Demasiados intentos. Probá de nuevo en 5 min.")
	if got := r.header.Get("Retry-After"); got != "300" {
		t.Errorf("Retry-After = %q; quiero 300", got)
	}
	e.reloj.Avanzar(90*time.Second + 500*time.Millisecond)
	r = e.pedir(h, "POST", "/api/operador", cuerpo)
	exigirError(t, r, 429, "pin_bloqueado", "Demasiados intentos. Probá de nuevo en 4 min.")
	if got := r.header.Get("Retry-After"); got != "210" {
		t.Errorf("Retry-After = %q; quiero 210 (redondeo hacia arriba)", got)
	}
	// Venció: vuelve a andar.
	e.reloj.Avanzar(5 * time.Minute)
	if r := e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+itoa(c.ID)+`,"pin":"4321"}`); r.codigo != 200 {
		t.Errorf("tras vencer: %d %s", r.codigo, r.cuerpo)
	}
}

func TestHTTPUsuarios_ListarYAlta(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	h := e.servidorHTTP()
	r := e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Zoe","pin_cajero":"1111","pin":"7391"}`)
	if r.codigo != 201 {
		t.Fatalf("alta: %d %s", r.codigo, r.cuerpo)
	}
	u, _ := r.json(t)["usuario"].(map[string]any)
	if u["nombre"] != "Zoe" || u["rol"] != "CAJERO" || u["bloqueado_hasta"] != nil || u["id"] == nil {
		t.Errorf("usuario = %v", u)
	}
	if strings.Contains(r.cuerpo, "1111") || strings.Contains(r.cuerpo, "pin_hash") {
		t.Errorf("la respuesta filtra el PIN: %s", r.cuerpo)
	}
	e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Ana","pin_cajero":"2222","pin":"7391"}`)
	r = e.pedir(h, "GET", "/api/usuarios", "")
	lista, _ := r.json(t)["usuarios"].([]any)
	if len(lista) != 3 {
		t.Fatalf("usuarios = %s", r.cuerpo)
	}
	var nombres []string
	for _, x := range lista {
		nombres = append(nombres, x.(map[string]any)["nombre"].(string))
	}
	if nombres[0] != "Dueño" || nombres[1] != "Ana" || nombres[2] != "Zoe" {
		t.Errorf("orden = %v; quiero Dueño, Ana, Zoe", nombres)
	}
	if e.cuentaAud(usuarios.AccionUsuarioCreado, "") != 2 {
		t.Errorf("USUARIO_CREADO = %d; quiero 2", e.cuentaAud(usuarios.AccionUsuarioCreado, ""))
	}
}

func TestHTTPUsuarios_AltaErrores(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	e.cajero("Ana")
	h := e.servidorHTTP()
	// RN-21, ADR 0133: los rechazos del PIN van antes del primer PIN bueno, que deja al Dueño verificado.
	exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111"}`),
		409, "pin_requerido", "Ingresá el PIN del Dueño.")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111","pin":"73915"}`),
		403, "pin_incorrecto", "PIN incorrecto.")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111","pin":"73"}`),
		400, "pin_formato", "El PIN tiene que tener de 4 a 8 números.")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"nombre":"","pin_cajero":"1111","pin":"7391"}`),
		400, "nombre_invalido", "Escribí un nombre de 1 a 40 letras.")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"11","pin":"7391"}`),
		400, "pin_formato", "El PIN del cajero tiene que tener de 4 a 8 números.")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"nombre":"ana","pin_cajero":"1111","pin":"7391"}`),
		409, "nombre_repetido", "Ya hay un usuario activo con ese nombre.")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"x":1}`), 400, "datos_invalidos", "")
	// ADR 0133: con un alta ya autorizada con su PIN, la siguiente no lo vuelve a pedir.
	if r := e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Caro","pin_cajero":"3333","pin":"7391"}`); r.codigo != 201 {
		t.Fatalf("alta con PIN: %d %s", r.codigo, r.cuerpo)
	}
	if r := e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111"}`); r.codigo != 201 {
		t.Errorf("alta sin PIN con el Dueño ya verificado: %d %s; quiero 201", r.codigo, r.cuerpo)
	}
}

func TestHTTPUsuarios_SinDueno(t *testing.T) {
	e := nuevoEntorno(t)
	e.dueno() // sin PIN
	h := e.servidorHTTP()
	exigirError(t, e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111","pin":"7391"}`),
		409, "falta_dueno", "Primero configurá el PIN del Dueño.")
}

// Con el Dueño verificado no se pide su PIN.
func TestHTTPUsuarios_DuenoVerificadoSinPIN(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	h := e.servidorHTTP()
	e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+itoa(dueno)+`,"pin":"7391"}`)
	if r := e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111"}`); r.codigo != 201 {
		t.Errorf("alta sin PIN con Dueño verificado: %d %s", r.codigo, r.cuerpo)
	}
}

// Sup. 13: con un Cajero operando se puede con el PIN del Dueño; la auditoría lleva al Cajero y al Dueño.
func TestHTTPUsuarios_DesdeCajeroConPINDueno(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	h := e.servidorHTTP()
	e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+itoa(c.ID)+`,"pin":"4321"}`)
	r := e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111"}`)
	exigirError(t, r, 409, "pin_requerido", "Ingresá el PIN del Dueño.")
	r = e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111","pin":"7391"}`)
	if r.codigo != 201 {
		t.Fatalf("alta: %d %s", r.codigo, r.cuerpo)
	}
	var usuario, aut int64
	if err := e.base.Lector().QueryRowContext(t.Context(),
		"SELECT usuario_id, autorizado_por FROM log_auditoria WHERE accion = ? ORDER BY id DESC LIMIT 1", usuarios.AccionUsuarioCreado).Scan(&usuario, &aut); err != nil {
		t.Fatal(err)
	}
	if usuario != c.ID || aut != dueno {
		t.Errorf("auditoría usuario=%d autorizado_por=%d; quiero %d y %d", usuario, aut, c.ID, dueno)
	}
}

// Tras 5 PIN del Dueño malos desde un Cajero, el 429 es del Cajero.
func TestHTTPUsuarios_Bloqueo429(t *testing.T) {
	e := nuevoEntorno(t)
	e.duenoConPIN()
	c := e.cajero("Ana")
	h := e.servidorHTTP()
	e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+itoa(c.ID)+`,"pin":"4321"}`)
	for i := 0; i < 5; i++ {
		e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111","pin":"73915"}`)
	}
	r := e.pedir(h, "POST", "/api/usuarios", `{"nombre":"Beto","pin_cajero":"1111","pin":"7391"}`)
	exigirError(t, r, 429, "pin_bloqueado", "")
	if r.header.Get("Retry-After") == "" {
		t.Error("falta Retry-After")
	}
}

func TestHTTPUsuarios_BajaYPIN(t *testing.T) {
	e := nuevoEntorno(t)
	dueno := e.duenoConPIN()
	c := e.cajero("Ana")
	h := e.servidorHTTP()
	id := itoa(c.ID)
	// Cambio de PIN. El pedido sin PIN va primero: después del primer PIN bueno el Dueño queda verificado (ADR 0133).
	exigirError(t, e.pedir(h, "POST", "/api/usuarios/"+id+"/pin", `{"pin_nuevo":"5678"}`),
		409, "pin_requerido", "Ingresá el PIN del Dueño.")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios/"+id+"/pin", `{"pin_nuevo":"12","pin":"7391"}`),
		400, "pin_formato", "")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios/999/pin", `{"pin_nuevo":"5678","pin":"7391"}`),
		404, "no_existe", "Ese cajero no existe o ya está dado de baja.")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios/"+itoa(dueno)+"/pin", `{"pin_nuevo":"5678","pin":"7391"}`),
		409, "es_dueno", "El PIN del Dueño se cambia en Configuración.")
	if r := e.pedir(h, "POST", "/api/usuarios/"+id+"/pin", `{"pin_nuevo":"5678","pin":"7391"}`); r.codigo != 204 {
		t.Fatalf("cambio de PIN: %d %s", r.codigo, r.cuerpo)
	}
	if r := e.pedir(h, "POST", "/api/operador", `{"usuario_id":`+id+`,"pin":"5678"}`); r.codigo != 200 {
		t.Errorf("entrar con el PIN nuevo: %d %s", r.codigo, r.cuerpo)
	}
	// Baja: el dispositivo vuelve al Dueño. Ahora opera el Cajero, así que el PIN se pide en cada acción.
	exigirError(t, e.pedir(h, "POST", "/api/usuarios/"+itoa(dueno)+"/baja", `{"pin":"7391"}`),
		409, "es_dueno", "Al Dueño no se lo da de baja.")
	exigirError(t, e.pedir(h, "POST", "/api/usuarios/"+id+"/baja", `{}`), 409, "pin_requerido", "")
	if r := e.pedir(h, "POST", "/api/usuarios/"+id+"/baja", `{"pin":"7391"}`); r.codigo != 204 {
		t.Fatalf("baja: %d %s", r.codigo, r.cuerpo)
	}
	exigirError(t, e.pedir(h, "POST", "/api/usuarios/"+id+"/baja", `{"pin":"7391"}`),
		404, "no_existe", "")
	if o := objetoOperador(t, e.pedir(h, "GET", "/api/operador", "")); o["rol"] != "DUENO" {
		t.Errorf("tras la baja opera %v", o)
	}
	exigirError(t, e.pedir(h, "POST", "/api/usuarios/abc/baja", `{"pin":"7391"}`), 404, "no_existe", "")
	if e.cuentaAud(usuarios.AccionUsuarioPINCambiado, "") != 1 || e.cuentaAud(usuarios.AccionUsuarioDesactivado, "") != 1 {
		t.Error("faltan USUARIO_PIN_CAMBIADO o USUARIO_DESACTIVADO")
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
