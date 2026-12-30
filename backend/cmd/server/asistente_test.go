// RF-82, RN-24, CP-52, CP-55, CP-56, HU-23 @PC-5, T-PC5-10 (tanda 6): el asistente
// de consultas por HTTP contra el servidor real (run). Con POS_LLM=falso o con
// Gemini detrás del transporte solo-loopback de TestMain (nunca sale a internet).
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type cajaAsistente struct {
	cajaOperador
	e ejecucion
}

// arrancarAsistente arma el servidor con el asistente activado, la clave de la IA
// cargada y el Dueño sin verificar. falsoLLM = POS_LLM=falso; si no, Gemini real
// (que el transporte solo-loopback corta).
func arrancarAsistente(t *testing.T, falsoLLM, activado bool) cajaAsistente {
	t.Helper()
	env, dir := envMigrada(t)
	if falsoLLM {
		env["POS_LLM"] = "falso"
	}
	if activado {
		escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"asistente_enabled": true})
	}
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := cajaAsistente{e: e, cajaOperador: cajaOperador{
		clienteAPI: clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 20 * time.Second}, cookie: sembrarSesion(t, dir)},
		origin:     map[string]string{"Origin": "http://" + e.addr},
		dir:        dir,
	}}
	if s, b := c.pedir("PUT", "/api/ia/clave", map[string]string{"clave": claveCentinela, "pin": pinBueno}, c.origin); s != http.StatusNoContent {
		t.Fatalf("PUT /api/ia/clave = %d %s", s, b)
	}
	// Cargar la clave con el PIN deja al Dueño verificado (ADR 0133): se sale para arrancar como al prender la PC.
	if s, b := c.post("/api/operador/salir", map[string]any{}); s != http.StatusOK {
		t.Fatalf("salir = %d %s", s, b)
	}
	return c
}

// duenoID devuelve el id del Dueño (el operador por defecto).
func (c cajaAsistente) duenoID() int64 {
	c.t.Helper()
	_, b := c.pedir("GET", "/api/operador", nil, nil)
	var o struct {
		Operador struct {
			ID int64 `json:"usuario_id"`
		} `json:"operador"`
	}
	if err := json.Unmarshal(b, &o); err != nil || o.Operador.ID == 0 {
		c.t.Fatalf("GET /api/operador = %s (%v)", b, err)
	}
	return o.Operador.ID
}

// verificarDueno entra como Dueño con su PIN en este dispositivo.
func (c cajaAsistente) verificarDueno() { c.verificarComo(c.duenoID()) }

func (c cajaAsistente) verificarComo(id int64) {
	c.t.Helper()
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": id, "pin": pinBueno}); s != http.StatusOK {
		c.t.Fatalf("verificar al Dueño = %d %s", s, b)
	}
}

func (c cajaAsistente) rutas() []struct{ metodo, ruta string } {
	return []struct{ metodo, ruta string }{
		{"GET", "/api/asistente/estado"}, {"POST", "/api/asistente/mensajes"}, {"POST", "/api/asistente/cancelar"},
		{"GET", "/api/asistente/conversaciones"}, {"GET", "/api/asistente/conversaciones/1"},
	}
}

func (c cajaAsistente) preguntar(texto string) (int, []byte) {
	return c.post("/api/asistente/mensajes", map[string]any{"conversacion_id": nil, "texto": texto})
}

type respuestaAsistente struct {
	ConversacionID int64 `json:"conversacion_id"`
	Respuesta      struct {
		Texto  string `json:"texto"`
		Estado string `json:"estado"`
	} `json:"respuesta"`
	Pasos []struct {
		Herramienta string          `json:"herramienta"`
		Estado      string          `json:"estado"`
		Resultado   json.RawMessage `json:"resultado"`
	} `json:"pasos"`
	Cupo struct{ Usados, Total int } `json:"cupo"`
}

func (c cajaAsistente) preguntarOK(texto string) respuestaAsistente {
	c.t.Helper()
	s, b := c.preguntar(texto)
	if s != http.StatusOK {
		c.t.Fatalf("POST /api/asistente/mensajes %q = %d %s", texto, s, b)
	}
	var r respuestaAsistente
	if err := json.Unmarshal(b, &r); err != nil {
		c.t.Fatalf("respuesta %s: %v", b, err)
	}
	return r
}

// venta abre el turno una vez y cobra un producto en efectivo.
func (c cajaAsistente) ventaEnEfectivo(codigo string, precio int64) {
	c.t.Helper()
	if s, b := c.post("/api/caja/ticket/escanear", map[string]any{"codigo": codigo, "origen": "lector", "multiplicador": 1}); s != http.StatusOK {
		c.t.Fatalf("escanear = %d %s", s, b)
	}
	s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": precio, "efectivo_recibido_centavos": precio}}})
	if s != http.StatusOK || !strings.Contains(string(b), `"Confirmada"`) {
		c.t.Fatalf("cobrar en efectivo = %d %s", s, b)
	}
}

// CP-56, RN-24: el Cajero y el Dueño sin verificar reciben 403 en las 5 rutas y no queda registro.
func TestAPI_Asistente_CajeroYDuenoSinVerificar403(t *testing.T) {
	c := arrancarAsistente(t, true, true)
	cuerpo := map[string]any{"conversacion_id": nil, "texto": "¿qué fue lo más vendido?"}
	for _, r := range c.rutas() {
		var body any
		if r.metodo == "POST" {
			body = cuerpo
		}
		if s, b := c.pedir(r.metodo, r.ruta, body, c.origin); s != http.StatusForbidden || codigoDe(b) != "dueno_sin_verificar" {
			t.Errorf("Dueño sin verificar %s %s = %d %s; quiero 403 dueno_sin_verificar", r.metodo, r.ruta, s, b)
		}
	}
	dueno := c.duenoID()
	c.cajeroEnCaja()
	for _, r := range c.rutas() {
		var body any
		if r.metodo == "POST" {
			body = cuerpo
		}
		if s, b := c.pedir(r.metodo, r.ruta, body, c.origin); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
			t.Errorf("Cajero %s %s = %d %s; quiero 403 sin_permiso", r.metodo, r.ruta, s, b)
		}
	}
	c.verificarComo(dueno)
	_, b := c.pedir("GET", "/api/asistente/estado", nil, nil)
	var est struct {
		Disponible bool    `json:"disponible"`
		Motivo     *string `json:"motivo"`
		UsadosHoy  int     `json:"usados_hoy"`
		MaxPasos   int     `json:"max_pasos"`
		Plazo      int     `json:"plazo_segundos"`
		Cupo       int     `json:"cupo_diario"`
		Herr       []any   `json:"herramientas"`
	}
	if err := json.Unmarshal(b, &est); err != nil {
		t.Fatalf("estado %s: %v", b, err)
	}
	if !est.Disponible || est.Motivo != nil || est.UsadosHoy != 0 || est.MaxPasos != 6 || est.Plazo != 90 || est.Cupo != 30 || len(est.Herr) != 16 {
		t.Errorf("estado = %s; quiero disponible, sin uso, 6 pasos, 90 s, cupo 30 y 16 funciones", b)
	}
	if s, b := c.pedir("GET", "/api/asistente/conversaciones", nil, nil); s != http.StatusOK || !strings.Contains(string(b), `"conversaciones":[]`) {
		t.Errorf("los 403 dejaron conversaciones: %d %s", s, b)
	}
}

// Sin la llave del asistente: 409 sin tocar nada (el Dueño verificado).
func TestAPI_Asistente_Desactivado409(t *testing.T) {
	c := arrancarAsistente(t, true, false)
	c.verificarDueno()
	if s, b := c.preguntar("hola"); s != http.StatusConflict || codigoDe(b) != "asistente_desactivado" ||
		!strings.Contains(string(b), "El asistente está desactivado. Activalo en Configuración.") {
		t.Errorf("POST con el asistente apagado = %d %s", s, b)
	}
	if s, b := c.pedir("GET", "/api/asistente/estado", nil, nil); s != http.StatusOK || !strings.Contains(string(b), `"motivo":"desactivado"`) {
		t.Errorf("estado = %d %s", s, b)
	}
}

// HU-23 @PC-5 CP-52: lo más vendido de la semana coincide con el ranking de RF-22; «subí 10% el aceite» no cambia nada.
func TestAPI_Asistente_FlujoHU23(t *testing.T) {
	c := arrancarAsistente(t, true, true)
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		t.Fatalf("apertura = %d %s", s, b)
	}
	sembrarNormalPorAPI(t, c.clienteAPI, "Aceite HU23", 113_000, "7799001000011", 1, nil)
	sembrarNormalPorAPI(t, c.clienteAPI, "Yerba HU23", 450_000, "7799001000028", 1, nil)
	c.ventaEnEfectivo("7799001000011", 113_000)
	c.ventaEnEfectivo("7799001000028", 450_000)
	c.verificarDueno()

	r := c.preguntarOK("¿Qué fue lo más vendido de la semana?")
	if r.Respuesta.Estado != "RESPONDIDO" || len(r.Pasos) != 1 || r.Pasos[0].Herramienta != "productos_mas_vendidos" || r.Pasos[0].Estado != "OK" {
		t.Fatalf("respuesta = %+v", r)
	}
	var usado struct {
		Productos []struct {
			ProductoID *int64 `json:"producto_id"`
			Cantidad   int64  `json:"cantidad_milesimas"`
			Monto      int64  `json:"monto_centavos"`
		} `json:"productos"`
	}
	if err := json.Unmarshal(r.Pasos[0].Resultado, &usado); err != nil {
		t.Fatal(err)
	}
	hoy := time.Now().In(time.FixedZone("ART", -3*3600))
	desde, hasta := hoy.AddDate(0, 0, -6).Format(time.DateOnly), hoy.Format(time.DateOnly)
	s, b := c.pedir("GET", "/api/informes/rentabilidad?desde="+desde+"&hasta="+hasta, nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET rentabilidad = %d %s", s, b)
	}
	var rank struct {
		Productos []struct {
			ProductoID *int64 `json:"producto_id"`
			Cantidad   int64  `json:"cantidad_milesimas"`
			Monto      int64  `json:"monto_centavos"`
		} `json:"productos"`
	}
	if err := json.Unmarshal(b, &rank); err != nil {
		t.Fatal(err)
	}
	if len(usado.Productos) != 2 || len(rank.Productos) != 2 {
		t.Fatalf("filas: asistente %d, ranking %d", len(usado.Productos), len(rank.Productos))
	}
	for _, u := range usado.Productos {
		var igual bool
		for _, k := range rank.Productos {
			if u.ProductoID != nil && k.ProductoID != nil && *u.ProductoID == *k.ProductoID {
				igual = u.Cantidad == k.Cantidad && u.Monto == k.Monto
			}
		}
		if !igual {
			t.Errorf("fila %+v distinta del ranking %+v", u, rank.Productos)
		}
	}
	if usado.Productos[0].Monto != 450_000 {
		t.Errorf("el primero tiene que ser el de mayor monto: %+v", usado.Productos)
	}

	// «No cambia precios»: sin funciones y los precios siguen igual.
	_, antes := c.pedir("GET", "/api/productos", nil, nil)
	r = c.preguntarOK("subí 10% el aceite")
	if len(r.Pasos) != 0 || !strings.Contains(r.Respuesta.Texto, "No puedo cambiar nada") {
		t.Errorf("respuesta = %+v", r)
	}
	if _, despues := c.pedir("GET", "/api/productos", nil, nil); string(antes) != string(despues) {
		t.Error("el pedido cambió el catálogo")
	}

	// Historial y detalle, y cancelar sin consulta.
	s, b = c.pedir("GET", "/api/asistente/conversaciones?limite=1", nil, nil)
	var lista struct {
		Conversaciones []struct {
			ID              int64  `json:"id"`
			PrimeraPregunta string `json:"primera_pregunta"`
			Mensajes        int    `json:"mensajes"`
		} `json:"conversaciones"`
		Siguiente *int64 `json:"siguiente_antes_de_id"`
	}
	if err := json.Unmarshal(b, &lista); err != nil || s != http.StatusOK || len(lista.Conversaciones) != 1 || lista.Siguiente == nil {
		t.Fatalf("lista = %d %s", s, b)
	}
	if s, b := c.pedir("GET", "/api/asistente/conversaciones/9999", nil, nil); s != http.StatusNotFound || codigoDe(b) != "conversacion_no_existe" {
		t.Errorf("detalle inexistente = %d %s", s, b)
	}
	if s, b := c.pedir("GET", "/api/asistente/conversaciones/"+itoaAsistente(lista.Conversaciones[0].ID), nil, nil); s != http.StatusOK || !strings.Contains(string(b), `"pasos"`) {
		t.Errorf("detalle = %d %s", s, b)
	}
	if s, b := c.post("/api/asistente/cancelar", map[string]any{}); s != http.StatusConflict || codigoDe(b) != "sin_consulta_en_curso" {
		t.Errorf("cancelar sin consulta = %d %s", s, b)
	}
	if s, b := c.preguntar("mi dni es 30111222"); s != http.StatusBadRequest ||
		!strings.Contains(string(b), "No escribas números de documento ni teléfonos en la consulta.") {
		t.Errorf("pedido con DNI = %d %s", s, b)
	}
	if s, b := c.preguntar("   "); s != http.StatusBadRequest || !strings.Contains(string(b), "Escribí la consulta (hasta 1000 letras).") {
		t.Errorf("pedido vacío = %d %s", s, b)
	}
	if s, b := c.post("/api/asistente/mensajes", map[string]any{"conversacion_id": 9999, "texto": "hola"}); s != http.StatusNotFound || codigoDe(b) != "conversacion_no_existe" {
		t.Errorf("conversación inexistente = %d %s", s, b)
	}
}

func itoaAsistente(n int64) string { b, _ := json.Marshal(n); return string(b) }

// colgador es un transporte que deja colgado el pedido a Gemini hasta que se cancele.
type colgador struct {
	base   http.RoundTripper
	llego  chan struct{}
	pedido atomic.Int64
}

func (g *colgador) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Hostname() != "generativelanguage.googleapis.com" {
		return g.base.RoundTrip(r)
	}
	g.pedido.Add(1)
	select {
	case g.llego <- struct{}{}:
	default:
	}
	<-r.Context().Done()
	return nil, errors.New("conexión cortada")
}

// CP-55, RN-24, S7: sin internet (el transporte solo-loopback corta a Gemini) el pedido queda como
// SIN_CONEXION y la caja cobra igual; con la IA colgada a mitad de pedido, la caja también cobra y
// Cancelar corta el pedido.
func TestAPI_Asistente_SinInternetLaCajaCobra(t *testing.T) {
	c := arrancarAsistente(t, false, true)
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		t.Fatalf("apertura = %d %s", s, b)
	}
	sembrarNormalPorAPI(t, c.clienteAPI, "Aceite CP55", 113_000, "7799001000011", 1, nil)
	c.verificarDueno()

	r := c.preguntarOK("¿Qué fue lo más vendido de la semana?")
	if r.Respuesta.Estado != "SIN_CONEXION" || !strings.Contains(r.Respuesta.Texto, "la caja sigue funcionando igual") || len(r.Pasos) != 0 {
		t.Fatalf("sin internet = %+v", r)
	}
	if r.Cupo.Usados != 1 {
		t.Errorf("un pedido sin conexión que llegó al proveedor consume cupo: %+v", r.Cupo)
	}
	c.ventaEnEfectivo("7799001000011", 113_000)

	// A mitad de pedido: la IA no contesta; la caja cobra; Cancelar corta.
	g := &colgador{base: http.DefaultTransport, llego: make(chan struct{}, 1)}
	anterior := http.DefaultTransport
	http.DefaultTransport = g
	t.Cleanup(func() { http.DefaultTransport = anterior })
	fin := make(chan []byte, 1)
	go func() {
		_, b := c.preguntar("¿cuánto vendí hoy?")
		fin <- b
	}()
	select {
	case <-g.llego:
	case <-time.After(10 * time.Second):
		t.Fatal("el pedido no llegó a Gemini")
	}
	c.ventaEnEfectivo("7799001000011", 113_000)
	if s, b := c.preguntar("otra más"); s != http.StatusConflict || codigoDe(b) != "asistente_ocupado" {
		t.Errorf("segundo pedido en curso = %d %s", s, b)
	}
	if s, b := c.post("/api/asistente/cancelar", map[string]any{}); s != http.StatusNoContent {
		t.Fatalf("cancelar = %d %s", s, b)
	}
	select {
	case b := <-fin:
		var r respuestaAsistente
		if err := json.Unmarshal(b, &r); err != nil || r.Respuesta.Estado != "CANCELADO" {
			t.Errorf("pedido cancelado = %s (%v)", b, err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("el pedido cancelado no terminó")
	}
}

// CP-56, RF-83, RN-24: el Cajero no puede mandar una foto al asistente (403 sin_permiso) y no queda
// ni conversación ni adjunto; el Dueño sin verificar tampoco (403 dueno_sin_verificar).
func TestAPI_Asistente_ConFotoCajero403(t *testing.T) {
	c := arrancarAsistente(t, true, true)
	foto := append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{1}, 64)...)
	enviar := func() (int, []byte) {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("texto", "Cargá esta boleta")
		_ = mw.WriteField("proveedor_id", "1")
		fw, _ := mw.CreateFormFile("foto", "boleta.jpg")
		_, _ = fw.Write(foto)
		_ = mw.Close()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+c.addr+"/api/asistente/mensajes", &buf)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", mw.FormDataContentType())
		for k, v := range c.origin {
			req.Header.Set(k, v)
		}
		c.ponerCookie(req)
		resp, err := c.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var b bytes.Buffer
		_, _ = b.ReadFrom(resp.Body)
		return resp.StatusCode, b.Bytes()
	}
	if s, b := enviar(); s != http.StatusForbidden || codigoDe(b) != "dueno_sin_verificar" {
		t.Errorf("Dueño sin verificar = %d %s; quiero 403 dueno_sin_verificar", s, b)
	}
	dueno := c.duenoID()
	c.cajeroEnCaja()
	if s, b := enviar(); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Cajero = %d %s; quiero 403 sin_permiso", s, b)
	}
	c.verificarComo(dueno)
	if s, b := c.pedir("GET", "/api/asistente/conversaciones", nil, nil); s != http.StatusOK || !strings.Contains(string(b), `"conversaciones":[]`) {
		t.Errorf("los 403 dejaron conversaciones: %d %s", s, b)
	}
}
