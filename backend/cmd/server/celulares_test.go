// T-AND1-01 tanda 2: vincular, operar y dar de baja un celular contra el servidor real (RF-23, RF-26, RN-21, CP-103,
// CP-104, HU-09 @AND-1).
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const ticketCodigo = "7799001000011"

// ticketEnCurso abre el turno y deja un ítem en el ticket de la caja.
func (p pcConCelulares) ticketEnCurso() {
	p.t.Helper()
	if s, b := p.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		p.t.Fatalf("apertura = %d %s", s, b)
	}
	sembrarNormalPorAPI(p.t, p.clienteAPI, "Aceite", 113_000, ticketCodigo, 1, nil)
	if s, b := p.post("/api/caja/ticket/escanear", map[string]any{"codigo": ticketCodigo, "origen": "lector", "multiplicador": 1}); s != http.StatusOK {
		p.t.Fatalf("escanear = %d %s", s, b)
	}
}

func (p pcConCelulares) ver(ruta string) string {
	p.t.Helper()
	s, b := p.pedir("GET", ruta, nil, nil)
	if s != http.StatusOK {
		p.t.Fatalf("GET %s = %d %s", ruta, s, b)
	}
	return string(b)
}

// @AND-1 HU-09 «Vincular un celular sin desconectar la caja», CP-103, H6, H7.
func TestCelular_VincularSinDesconectarLaCaja_CP103(t *testing.T) {
	p := nuevaPCConCelulares(t)
	p.ticketEnCurso()
	ticket, operador, sesionCaja := p.ver("/api/caja/ticket"), p.ver("/api/operador"), p.ver("/api/sesion")
	turnos := consultar(t, p.dir, "SELECT count(*) FROM caja_turno WHERE estado = 'ABIERTO'")

	ws, _, err := abrirWS(t.Context(), p.addr, p.cookie)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	var vistos []string
	// hasta lee los avisos de la caja hasta el pedido; anota todos.
	hasta := func(tipo string) aviso {
		t.Helper()
		for {
			m, err := leerAviso(t, ws)
			if err != nil {
				t.Fatalf("la caja no recibió %q (vio %v): %v", tipo, vistos, err)
			}
			if m.Tipo == tipo {
				return m
			}
			vistos = append(vistos, m.Tipo)
		}
	}
	hasta("hola")

	codigo := p.codigo()
	hasta("dispositivos_cambio") // el aviso de haber pedido el código: el que sigue tiene que ser el del alta
	tel := p.telefono()
	ck := tel.vincular(codigo, "Celu de Ana")
	if m := hasta("dispositivos_cambio"); string(m.Datos) != "{}" {
		t.Errorf("datos de dispositivos_cambio = %s; quiero {}", m.Datos)
	}
	vistos = nil // lo anterior al alta puede incluir el estado inicial de la caja

	if !ck.Secure || !ck.HttpOnly || ck.SameSite != http.SameSiteStrictMode || ck.MaxAge != 34_560_000 || ck.Path != "/" || ck.Domain != "" {
		t.Errorf("cookie = %+v", *ck)
	}
	s, _, resp := tel.pedirCon("GET", "/api/celular/sesion", nil, nil)
	if s != http.StatusOK || len(resp.Cookies()) != 1 {
		t.Fatalf("sesión = %d, cookies %v", s, resp.Header["Set-Cookie"])
	}
	if r := resp.Cookies()[0]; r.Name != cookieCel || r.Value != tel.cookie || !r.Secure || !r.HttpOnly ||
		r.SameSite != http.SameSiteStrictMode || r.MaxAge != 34_560_000 || r.Path != "/" {
		t.Errorf("cookie renovada = %+v", *r)
	}
	tel.entrar(p.dueno(), pinBueno)
	if s, b := tel.pedir("GET", "/api/celular/personas", nil); s != http.StatusOK {
		t.Fatalf("personas = %d %s", s, b)
	}
	if s, b := tel.pedir("POST", "/api/celular/operador/salir", nil); s != http.StatusNoContent {
		t.Fatalf("salir = %d %s", s, b)
	}

	// Aviso testigo: todo lo que haya mandado el celular llegó antes.
	p.codigo()
	if s, b := p.post("/api/dispositivos/codigo/anular", nil); s != http.StatusNoContent {
		t.Fatalf("anular = %d %s", s, b)
	}
	hasta("dispositivos_cambio")
	for _, v := range vistos {
		if strings.Contains(v, "visor") || strings.HasPrefix(v, "cobro") {
			t.Errorf("lo del celular llegó al visor o a la caja: %v", vistos)
		}
	}

	if got := p.ver("/api/caja/ticket"); got != ticket {
		t.Errorf("cambió el ticket:\n%s\n%s", ticket, got)
	}
	if got := p.ver("/api/operador"); got != operador {
		t.Errorf("cambió el operador de la caja: %s → %s", operador, got)
	}
	if got := p.ver("/api/sesion"); got != sesionCaja {
		t.Errorf("cambió la sesión de la caja: %s → %s", sesionCaja, got)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM caja_turno WHERE estado = 'ABIERTO'"); n != turnos || n != 1 {
		t.Errorf("turnos abiertos = %d", n)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM dispositivo WHERE tipo = 'PWA' AND activo = 1 AND nombre = 'Celu de Ana'"); n != 1 {
		t.Errorf("filas PWA = %d", n)
	}
}

// CP-103: código usado, anulado por 5 errores o nunca pedido dan la misma respuesta; los demás errores, sus textos.
func TestCelular_VincularErrores_CP103(t *testing.T) {
	p := nuevaPCConCelulares(t)
	alta := func(tel *telefono, codigo, nombre string) (int, []byte) {
		t.Helper()
		return tel.pedir("POST", "/api/celular/vincular", map[string]any{"codigo": codigo, "nombre": nombre})
	}
	_, sinCodigo := alta(p.telefono(), "000000", "Nadie")

	codigo := p.codigo()
	uno := p.telefono()
	uno.vincular(codigo, "Depósito")
	s, usado := alta(p.telefono(), codigo, "Otro")
	quiereError(t, "código usado", s, usado, http.StatusForbidden, "codigo_invalido", txtCodigoMal)

	codigo = p.codigo()
	s, b := alta(p.telefono(), codigo, "depósito")
	quiereError(t, "nombre repetido", s, b, http.StatusConflict, "nombre_repetido", "Ya hay un celular con ese nombre. Poné otro.")
	s, b = alta(p.telefono(), codigo, strings.Repeat("a", 41))
	quiereError(t, "nombre largo", s, b, http.StatusBadRequest, "nombre_invalido", "Escribí un nombre de hasta 40 letras.")
	s, b = alta(uno, codigo, "Segundo")
	quiereError(t, "ya vinculado", s, b, http.StatusConflict, "ya_vinculado", "Este celular ya está vinculado.")
	if n := consultar(t, p.dir, "SELECT count(*) FROM dispositivo WHERE tipo = 'PWA'"); n != 1 {
		t.Fatalf("filas PWA = %d", n)
	}
	malo := "111111"
	if malo == codigo {
		malo = "222222"
	}
	for range 5 {
		alta(p.telefono(), malo, "Nadie")
	}
	s, anulado := alta(p.telefono(), codigo, "Nuevo")
	quiereError(t, "anulado por 5 errores", s, anulado, http.StatusForbidden, "codigo_invalido", txtCodigoMal)
	if string(anulado) != string(usado) || string(anulado) != string(sinCodigo) {
		t.Errorf("las respuestas se distinguen: %s / %s / %s", sinCodigo, usado, anulado)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM dispositivo WHERE tipo = 'PWA'"); n != 1 {
		t.Errorf("filas PWA = %d", n)
	}
}

// CP-104 RN-21: la baja corta el WebSocket abierto, el pedido siguiente da 401 y se puede vincular de nuevo.
func TestCelular_Baja_CP104(t *testing.T) {
	p := nuevaPCConCelulares(t)
	tel := p.telefono()
	tel.vincular(p.codigo(), "Celu")
	ws := tel.abrirWS()
	id := consultar(t, p.dir, "SELECT id FROM dispositivo WHERE tipo = 'PWA'")

	if s, b := p.post("/api/dispositivos/"+itoa(int64(id))+"/baja", map[string]any{"pin": pinBueno}); s != http.StatusNoContent {
		t.Fatalf("baja = %d %s", s, b)
	}
	debeCortarse(t, ws, "baja")
	s, b := tel.pedir("GET", "/api/celular/sesion", nil)
	quiereError(t, "después de la baja", s, b, http.StatusUnauthorized, "celular_no_vinculado", txtSinVinc)
	if n := consultar(t, p.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'DISPOSITIVO_REVOCADO' AND entidad_id = ?", id); n != 1 {
		t.Errorf("DISPOSITIVO_REVOCADO = %d", n)
	}
	_, b = p.pedir("GET", "/api/auditoria?"+periodoAuditoria()+"&accion=DISPOSITIVO_REVOCADO", nil, nil)
	if !contiene(b, `"resumen":"Celu"`) {
		t.Errorf("la auditoría no resume la baja con el nombre: %s", b)
	}
	vieja := tel.cookie
	tel.vincular(p.codigo(), "Celu") // con la cookie vieja puesta
	if tel.cookie == vieja {
		t.Error("el token no cambió")
	}
	if tel.operador() != nil {
		t.Error("recién vinculado ya tiene operador")
	}
}

// H1 H4 RF-26: quién opera. La llave solo al Dueño; cambiar, salir y la baja de la persona cortan el WebSocket.
func TestCelular_OperadorYLlave(t *testing.T) {
	env, dir := envCelulares(t)
	env["POS_LOG_NIVEL"] = "debug"
	p := arrancarCelulares(t, env, dir)
	ana, dueno := p.ana(), p.dueno()
	tel, otro := p.telefono(), p.telefono()
	codigo := p.codigo()
	tel.vincular(codigo, "Celu")
	otro.vincular(p.codigo(), "Otro")
	if op := tel.operador(); op != nil {
		t.Fatalf("H1: recién vinculado opera %v", op)
	}

	_, b := tel.pedir("GET", "/api/celular/personas", nil)
	var per struct {
		Personas []map[string]any `json:"personas"`
	}
	if err := json.Unmarshal(b, &per); err != nil || len(per.Personas) != 2 {
		t.Fatalf("personas = %s", b)
	}
	for _, persona := range per.Personas {
		if len(persona) != 3 || persona["id"] == nil || persona["nombre"] == nil || persona["rol"] == nil {
			t.Errorf("persona con otros datos: %v", persona)
		}
	}

	s, b := tel.pedir("POST", "/api/celular/operador", map[string]any{"usuario_id": dueno, "pin": "0000"})
	quiereError(t, "PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	if op := tel.operador(); op != nil {
		t.Fatalf("tras un PIN malo opera %v", op)
	}

	ws := tel.abrirWS()
	r := tel.entrar(ana, "4321")
	if _, hay := r["llave"]; hay {
		t.Error("la cajera recibió llave")
	}
	debeCortarse(t, ws, "cambiar de operador")
	if op := tel.operador(); op == nil || op["rol"] != "CAJERO" || op["nombre"] != "Ana" || op["usuario_id"] != float64(ana) {
		t.Fatalf("sesión de Ana = %v", op)
	}

	ws = tel.abrirWS()
	if s, b := tel.pedir("POST", "/api/celular/operador/salir", nil); s != http.StatusNoContent {
		t.Fatalf("salir = %d %s", s, b)
	}
	debeCortarse(t, ws, "salir")
	if op := tel.operador(); op != nil {
		t.Errorf("después de salir opera %v", op)
	}

	tel.entrar(ana, "4321")
	ws = tel.abrirWS()
	if s, b := p.post("/api/usuarios/"+itoa(ana)+"/baja", map[string]any{"pin": pinBueno}); s >= 300 {
		t.Fatalf("baja de Ana = %d %s", s, b)
	}
	debeCortarse(t, ws, "baja de la persona")
	if op := tel.operador(); op != nil {
		t.Errorf("con Ana dada de baja opera %v", op)
	}

	tel.entrar(dueno, pinBueno)
	llave := tel.llave
	otro.entrar(dueno, pinBueno)
	if llave == "" || otro.llave == "" || llave == otro.llave {
		t.Fatal("el Dueño no recibió una llave propia en cada celular")
	}
	if op := tel.operador(); op == nil || op["rol"] != "DUENO" {
		t.Fatalf("sesión del Dueño con llave = %v", op)
	}
	otro.llave = llave
	if op := otro.operador(); op != nil {
		t.Errorf("la llave de otro celular valió: %v", op)
	}
	tel.llave = "" // la app se cerró
	if op := tel.operador(); op != nil {
		t.Errorf("sin llave opera %v", op)
	}
	tel.llave = llave
	if op := tel.operador(); op != nil {
		t.Errorf("la llave vieja volvió a valer: %v", op)
	}

	apagar(t, p.e)
	salida := p.e.stderr.String()
	base := abrirBase(t, p.dir)
	var auditoria string
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT coalesce(group_concat(coalesce(detalle_json, '') || '|' || accion, char(10)), '') FROM log_auditoria").Scan(&auditoria); err != nil {
		t.Fatal(err)
	}
	for que, secreto := range map[string]string{"código": codigo, "token": tel.cookie, "llave": llave, "PIN del Dueño": pinBueno} {
		if exponeSecreto(salida, secreto) {
			t.Errorf("el registro trae el %s", que)
		}
		if que != "PIN del Dueño" && strings.Contains(auditoria, secreto) {
			t.Errorf("la auditoría trae el %s", que)
		}
	}
	if n := filasAuditoria(t, base, "DISPOSITIVO_VINCULADO"); n != 2 {
		t.Errorf("DISPOSITIVO_VINCULADO = %d", n)
	}
}
