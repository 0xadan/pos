// S5 / 10.1 (backend → interfaz por WebSocket), RNF-04 (/ws exige sesión;
// Origin exacto, ADR 0003/0006), RN-21 (reemparejar corta el WS del token
// viejo) y el riesgo "plazos heredados" del ReadTimeout. Plan T-PC1-08 (a),
// "WebSocket (/ws)": saludo hola, ping periódico con espera, límite de
// lectura 1024 y CloseRead; sin InsecureSkipVerify ni OriginPatterns.
// Pila real: ProtegerOrigen(Exigir(mux con sesión + /ws)) sobre httptest,
// SQLite en t.TempDir(), reloj falso; cliente github.com/coder/websocket.
// T-PC1-08 (a).
//
// Contrato que asumen estas pruebas (además del de difusor_test.go):
//
//	const LimiteLectura = 1024
//	type Opciones struct{ IntervaloPing, EsperaPing time.Duration } // cero → 25 s y 10 s
//	type Sesiones interface {
//		Verificar(ctx context.Context, token registro.Secreto) (sesion.Dispositivo, error)
//		MarcarUso(ctx context.Context, dispositivoID int64) error
//	}
//	// GET /ws: toma el dispositivo de sesion.DispositivoDe(ctx), registra la
//	// conexión en el difusor, vuelve a verificar la cookie (si ya no vale,
//	// cierra con 1008) y llama a MarcarUso ANTES de mandar hola.
//	func Rutas(d *Difusor, s Sesiones, version string, op Opciones, logger *slog.Logger) servidor.Registrador
package tiemporeal_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/tiemporeal"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const pinBueno = registro.Secreto("7391")

var inicio = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

// pila es el servidor de prueba con sesión, difusor y /ws.
type pila struct {
	t      *testing.T
	ts     *httptest.Server
	addr   string
	base   *db.Base
	reloj  *reloj.Falso
	svc    *sesion.Servicio
	dif    *tiemporeal.Difusor
	caja   int64
	log    *escritorSeguro
	origen bool // con ProtegerOrigen
}

type ajustesPila struct {
	op          tiemporeal.Opciones
	readTimeout time.Duration // 0 = el de servidor.Nuevo (15 s)
	sinProteger bool          // sin ProtegerOrigen: prueba que Accept no acepta Origin ajeno
	version     string
	// envolver reemplaza las Sesiones que recibe /ws (Exigir sigue con el servicio real).
	envolver func(p *pila) tiemporeal.Sesiones
}

func nuevaPila(t *testing.T, aj ajustesPila) *pila {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(r, b, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	usu := usuarios.NuevoServicio(b, r,
		usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}), aud)
	var caja int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	if _, _, err := usu.AsegurarDueno(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := usu.FijarPINDueno(t.Context(), pinBueno, caja); err != nil {
		t.Fatal(err)
	}
	p := &pila{t: t, base: b, reloj: r, caja: caja, log: &escritorSeguro{buf: &bytes.Buffer{}}, origen: !aj.sinProteger}
	logger := slog.New(slog.NewTextHandler(p.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	p.svc = sesion.NuevoServicio(b, r, usu, aud)
	p.dif = tiemporeal.NuevoDifusor()
	if aj.version == "" {
		aj.version = "v-prueba"
	}
	var ses tiemporeal.Sesiones = p.svc
	if aj.envolver != nil {
		ses = aj.envolver(p)
	}
	mux := servidor.NuevoMux(aj.version,
		sesion.Rutas(p.svc, p.dif, logger),
		tiemporeal.Rutas(p.dif, ses, aj.version, aj.op, logger))

	p.ts = httptest.NewUnstartedServer(nil)
	p.addr = p.ts.Listener.Addr().String()
	var h http.Handler = sesion.Exigir(p.svc, mux, logger)
	if !aj.sinProteger {
		h = servidor.ProtegerOrigen(p.addr, h, logger)
	}
	// Mismo http.Server que producción (timeouts de servidor.Nuevo).
	srv := servidor.Nuevo(h, logger)
	if aj.readTimeout > 0 {
		srv.ReadTimeout = aj.readTimeout
	}
	p.ts.Config = srv
	p.ts.Start()
	t.Cleanup(func() {
		p.dif.Cerrar() // RegisterOnShutdown en producción
		p.ts.Close()
	})
	return p
}

// escritorSeguro evita carreras en el buffer del log.
type escritorSeguro struct {
	mu  sync.Mutex
	buf *bytes.Buffer
}

func (e *escritorSeguro) Write(p []byte) (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.buf.Write(p)
}

func (e *escritorSeguro) String() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.buf.String()
}

func (p *pila) emparejar() registro.Secreto {
	p.t.Helper()
	em, err := p.svc.Emparejar(p.t.Context(), pinBueno)
	if err != nil {
		p.t.Fatalf("Emparejar = %v", err)
	}
	return em.Token
}

// conectar abre /ws con la cookie y el Origin dados (origin "" = el propio).
func (p *pila) conectar(ctx context.Context, token registro.Secreto, origin string) (*websocket.Conn, *http.Response, error) {
	if origin == "" {
		origin = "http://" + p.addr
	}
	h := http.Header{}
	h.Set("Origin", origin)
	if token != "" {
		h.Set("Cookie", sesion.NombreCookie+"="+string(token))
	}
	return websocket.Dial(ctx, "ws://"+p.addr+"/ws", &websocket.DialOptions{HTTPHeader: h})
}

func (p *pila) conectarBien(token registro.Secreto) *websocket.Conn {
	p.t.Helper()
	c, resp, err := p.conectar(p.t.Context(), token, "")
	if err != nil {
		cod := 0
		if resp != nil {
			cod = resp.StatusCode
		}
		p.t.Fatalf("Dial /ws = %v (HTTP %d)", err, cod)
	}
	p.t.Cleanup(func() { _ = c.CloseNow() })
	return c
}

func leer(t *testing.T, c *websocket.Conn) (map[string]any, error) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelar()
	_, b, err := c.Read(ctx)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("mensaje no JSON %q: %v", b, err)
	}
	return m, nil
}

// esperarHasta revisa cond hasta que se cumpla (espera por condición, sin
// Sleep). El tope de 10 s cubre la espera del cierre ordenado de
// coder/websocket (hasta 5 s por el saludo de cierre).
func esperarHasta(t *testing.T, que string, cond func() bool) {
	t.Helper()
	limite := time.NewTimer(10 * time.Second)
	defer limite.Stop()
	tic := time.NewTicker(5 * time.Millisecond)
	defer tic.Stop()
	for !cond() {
		select {
		case <-limite.C:
			t.Fatalf("no se cumplió en 10 s: %s", que)
		case <-tic.C:
		}
	}
}

func (p *pila) ultimoUso() string {
	p.t.Helper()
	var s *string
	if err := p.base.Lector().QueryRowContext(p.t.Context(),
		"SELECT ultimo_uso FROM dispositivo WHERE id = ?", p.caja).Scan(&s); err != nil {
		p.t.Fatal(err)
	}
	if s == nil {
		return ""
	}
	return *s
}

func codigoHTTP(resp *http.Response) int {
	if resp == nil {
		return 0
	}
	return resp.StatusCode
}

// S5: con sesión, el primer mensaje es hola con versión y dispositivo; abre
// marca ultimo_uso; Publicar llega al cliente.
func TestWS_Hola(t *testing.T) {
	p := nuevaPila(t, ajustesPila{version: "1.2.3"})
	tok := p.emparejar()
	p.reloj.Avanzar(2 * time.Hour)

	c := p.conectarBien(tok)
	m, err := leer(t, c)
	if err != nil {
		t.Fatalf("leer hola: %v", err)
	}
	quiero := map[string]any{
		"tipo":        "hola",
		"version":     "1.2.3",
		"dispositivo": map[string]any{"id": float64(p.caja), "nombre": "Caja PC"},
	}
	if !reflect.DeepEqual(m, quiero) {
		t.Errorf("hola = %v; quiero %v", m, quiero)
	}
	if got := p.ultimoUso(); got != db.Fecha(p.reloj.Ahora()) {
		t.Errorf("ultimo_uso = %q; quiero %s (MarcarUso al abrir)", got, db.Fecha(p.reloj.Ahora()))
	}
	esperarHasta(t, "conexión registrada en el difusor", func() bool { return p.dif.Cantidad() == 1 })

	if err := p.dif.Publicar("prueba", map[string]int{"n": 7}); err != nil {
		t.Fatal(err)
	}
	m, err = leer(t, c)
	if err != nil {
		t.Fatalf("leer publicado: %v", err)
	}
	if !reflect.DeepEqual(m, map[string]any{"tipo": "prueba", "datos": map[string]any{"n": float64(7)}}) {
		t.Errorf("publicado = %v", m)
	}

	// El cliente cierra: el difusor lo da de baja.
	_ = c.Close(websocket.StatusNormalClosure, "")
	esperarHasta(t, "baja al cerrar el cliente", func() bool { return p.dif.Cantidad() == 0 })

	// Sin cookie o con cookie inválida: 401 y nada registrado.
	for _, tok := range []registro.Secreto{"", "token-invalido"} {
		_, resp, err := p.conectar(t.Context(), tok, "")
		if err == nil || codigoHTTP(resp) != http.StatusUnauthorized {
			t.Errorf("Dial sin sesión = %v (HTTP %d); quiero 401", err, codigoHTTP(resp))
		}
	}
	if p.dif.Cantidad() != 0 {
		t.Error("un Dial sin sesión quedó registrado")
	}
	if strings.Contains(p.log.String(), string(tok)) {
		t.Error("el token aparece en el log")
	}
}

// ADR 0003/0006: Origin ajeno → 403, con ProtegerOrigen y también sin él
// (Accept sin InsecureSkipVerify ni OriginPatterns).
func TestWS_OrigenAjeno(t *testing.T) {
	for _, conProteger := range []bool{true, false} {
		nombre := "con ProtegerOrigen"
		if !conProteger {
			nombre = "solo Accept"
		}
		t.Run(nombre, func(t *testing.T) {
			p := nuevaPila(t, ajustesPila{sinProteger: !conProteger})
			tok := p.emparejar()
			_, puerto, _ := strings.Cut(p.addr, ":")
			for _, o := range []string{"http://evil.example", "tauri://localhost", "http://localhost:" + puerto, "null"} {
				_, resp, err := p.conectar(t.Context(), tok, o)
				if err == nil || codigoHTTP(resp) != http.StatusForbidden {
					t.Errorf("Origin %q = %v (HTTP %d); quiero 403", o, err, codigoHTTP(resp))
				}
			}
			if p.dif.Cantidad() != 0 {
				t.Error("una conexión con Origin ajeno quedó registrada")
			}
			// El propio sí.
			c := p.conectarBien(tok)
			if _, err := leer(t, c); err != nil {
				t.Errorf("Origin propio: %v", err)
			}
		})
	}
}

// S5, seguridad: un mensaje del cliente > 1024 bytes hace que el servidor
// cierre. El plan dice 1009 (StatusMessageTooBig); con CloseRead,
// coder/websocket cierra con 1008 (StatusPolicyViolation) ante cualquier
// mensaje de datos: se acepta cualquiera de los dos (ver 03-implementacion).
func TestWS_MensajeGrandeCierra(t *testing.T) {
	if tiemporeal.LimiteLectura != 1024 {
		t.Fatalf("LimiteLectura = %d; el plan dice 1024", tiemporeal.LimiteLectura)
	}
	p := nuevaPila(t, ajustesPila{})
	c := p.conectarBien(p.emparejar())
	if _, err := leer(t, c); err != nil {
		t.Fatal(err)
	}
	esperarHasta(t, "conexión registrada", func() bool { return p.dif.Cantidad() == 1 })
	ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancelar()
	_ = c.Write(ctx, websocket.MessageText, bytes.Repeat([]byte("x"), 2000))
	_, _, err := c.Read(ctx)
	if err == nil {
		t.Fatal("el servidor no cerró tras un mensaje de 2000 bytes")
	}
	if s := websocket.CloseStatus(err); s != websocket.StatusMessageTooBig && s != websocket.StatusPolicyViolation {
		t.Errorf("cierre = %v (estado %d); quiero 1009 o 1008", err, s)
	}
	esperarHasta(t, "baja tras el cierre", func() bool { return p.dif.Cantidad() == 0 })
}

// S5: si el cliente no contesta el ping dentro de la espera, el servidor
// cierra y da de baja la conexión. Intervalos inyectados cortos.
func TestWS_PingSinRespuestaCierra(t *testing.T) {
	p := nuevaPila(t, ajustesPila{op: tiemporeal.Opciones{IntervaloPing: 20 * time.Millisecond, EsperaPing: 20 * time.Millisecond}})
	c := p.conectarBien(p.emparejar())
	if _, err := leer(t, c); err != nil { // después de hola el cliente no lee: no contesta pings
		t.Fatal(err)
	}
	esperarHasta(t, "conexión registrada", func() bool { return p.dif.Cantidad() == 1 })
	esperarHasta(t, "el servidor corta al cliente que no contesta el ping", func() bool { return p.dif.Cantidad() == 0 })
	if _, err := leer(t, c); err == nil {
		t.Error("la conexión sigue viva tras no contestar el ping")
	}
}

// S5: un cliente que contesta (lee) sigue conectado pasados varios pings.
func TestWS_PingConRespuestaSigue(t *testing.T) {
	p := nuevaPila(t, ajustesPila{op: tiemporeal.Opciones{IntervaloPing: 20 * time.Millisecond, EsperaPing: 2 * time.Second}})
	c := p.conectarBien(p.emparejar())
	if _, err := leer(t, c); err != nil {
		t.Fatal(err)
	}
	// Lector en segundo plano: contesta los pings.
	recibido := make(chan map[string]any, 1)
	go func() {
		_, b, err := c.Read(context.Background())
		if err != nil {
			close(recibido)
			return
		}
		var m map[string]any
		_ = json.Unmarshal(b, &m)
		recibido <- m
	}()
	// Espera real: tienen que pasar varios intervalos de ping (no hay reloj
	// falso para los plazos de red).
	<-time.After(200 * time.Millisecond)
	if p.dif.Cantidad() != 1 {
		t.Fatal("el servidor cortó a un cliente que contesta los pings")
	}
	if err := p.dif.Publicar("prueba", map[string]int{"n": 1}); err != nil {
		t.Fatal(err)
	}
	select {
	case m, ok := <-recibido:
		if !ok || m["tipo"] != "prueba" {
			t.Errorf("tras los pings recibió %v (ok=%v)", m, ok)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no llegó el mensaje publicado")
	}
}

// Riesgo "plazos heredados": con ReadTimeout corto en el http.Server, pasado
// ese plazo el WS sigue vivo y recibe un Publicar.
func TestWS_SobreviveReadTimeout(t *testing.T) {
	const plazo = 100 * time.Millisecond
	p := nuevaPila(t, ajustesPila{readTimeout: plazo, op: tiemporeal.Opciones{IntervaloPing: time.Hour, EsperaPing: time.Hour}})
	c := p.conectarBien(p.emparejar())
	if _, err := leer(t, c); err != nil {
		t.Fatal(err)
	}
	esperarHasta(t, "conexión registrada", func() bool { return p.dif.Cantidad() == 1 })
	// Espera real: el plazo de lectura de red tiene que vencer (no hay reloj
	// falso para net.Conn). No sincroniza nada.
	<-time.After(4 * plazo)
	if p.dif.Cantidad() != 1 {
		t.Fatal("el WS se cortó al vencer el ReadTimeout del http.Server")
	}
	if err := p.dif.Publicar("prueba", map[string]int{"n": 1}); err != nil {
		t.Fatal(err)
	}
	m, err := leer(t, c)
	if err != nil || m["tipo"] != "prueba" {
		t.Fatalf("tras el ReadTimeout: %v, %v; quiero el mensaje publicado", m, err)
	}
}

// RN-21 RNF-04: con un WS abierto, emparejar de nuevo (POST
// /api/sesion/emparejar) lo cierra; reconectar con el token viejo → 401 y
// con el nuevo anda. (El plan la ubica en sesion/http_test.go; va acá para
// no sumar la dependencia de websocket a las pruebas de sesion.)
func TestWS_ReemparejarCortaConexion(t *testing.T) {
	p := nuevaPila(t, ajustesPila{})
	viejo := p.emparejar()
	c := p.conectarBien(viejo)
	if _, err := leer(t, c); err != nil {
		t.Fatal(err)
	}
	esperarHasta(t, "conexión registrada", func() bool { return p.dif.Cantidad() == 1 })

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+p.addr+"/api/sesion/emparejar",
		strings.NewReader(`{"pin":"7391"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+p.addr)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		t.Fatalf("POST /api/sesion/emparejar = %d", resp.StatusCode)
	}
	var nuevo registro.Secreto
	for _, ck := range resp.Cookies() {
		if ck.Name == sesion.NombreCookie {
			nuevo = registro.Secreto(ck.Value)
		}
	}
	if nuevo == "" || nuevo == viejo {
		t.Fatal("reemparejar no devolvió un token nuevo en la cookie")
	}

	if _, err := leer(t, c); err == nil {
		t.Error("el WS del token viejo sigue abierto tras reemparejar")
	}
	esperarHasta(t, "baja del WS viejo", func() bool { return p.dif.Cantidad() == 0 })

	if _, resp, err := p.conectar(t.Context(), viejo, ""); err == nil || codigoHTTP(resp) != http.StatusUnauthorized {
		t.Errorf("Dial con el token viejo = %v (HTTP %d); quiero 401", err, codigoHTTP(resp))
	}
	c2 := p.conectarBien(nuevo)
	if m, err := leer(t, c2); err != nil || m["tipo"] != "hola" {
		t.Errorf("con el token nuevo: %v, %v; quiero hola", m, err)
	}
}

// RNF-08: Cerrar del difusor (RegisterOnShutdown) corta a los clientes.
func TestWS_CerrarDifusorCortaClientes(t *testing.T) {
	p := nuevaPila(t, ajustesPila{})
	c := p.conectarBien(p.emparejar())
	if _, err := leer(t, c); err != nil {
		t.Fatal(err)
	}
	esperarHasta(t, "conexión registrada", func() bool { return p.dif.Cantidad() == 1 })
	p.dif.Cerrar()
	_, err := leer(t, c)
	if err == nil {
		t.Fatal("el cliente sigue conectado tras Cerrar")
	}
	if s := websocket.CloseStatus(err); s != websocket.StatusGoingAway && s != websocket.StatusNormalClosure {
		t.Logf("cierre al apagar con estado %d (%v); se espera 1001 Going Away", s, err)
	}
	// Una conexión nueva después de Cerrar no queda abierta: o falla el
	// Dial o el servidor la cierra enseguida.
	c2, _, err := p.conectar(t.Context(), p.emparejar(), "")
	if err == nil {
		defer c2.CloseNow()
		if m, err := leer(t, c2); err == nil && m["tipo"] != "hola" {
			t.Errorf("tras Cerrar llegó %v", m)
		}
		if _, err := leer(t, c2); err == nil {
			t.Error("tras Cerrar quedó abierta una conexión nueva")
		}
	}
	if p.dif.Cantidad() != 0 {
		t.Error("tras Cerrar quedó registrada una conexión nueva")
	}
}

// reemparejoEnCarrera simula un reemparejo que ocurre entre Exigir y
// Registrar: justo antes de la re-verificación de /ws, empareja de nuevo.
type reemparejoEnCarrera struct {
	p    *pila
	una  sync.Once
	real *sesion.Servicio
}

func (r *reemparejoEnCarrera) Verificar(ctx context.Context, tok registro.Secreto) (sesion.Dispositivo, error) {
	r.una.Do(func() {
		// No se llama a CerrarDispositivo: el corte ya "pasó" antes de que
		// esta conexión entrara al difusor. Solo la re-verificación la corta.
		if _, err := r.real.Emparejar(ctx, pinBueno); err != nil {
			r.p.t.Errorf("Emparejar en la carrera = %v", err)
		}
	})
	return r.real.Verificar(ctx, tok)
}

func (r *reemparejoEnCarrera) MarcarUso(ctx context.Context, id int64) error {
	return r.real.MarcarUso(ctx, id)
}

// RN-21 / seguridad (revisión ronda 1, ítem 7): si el token se reemplaza
// entre Exigir y Registrar, /ws vuelve a verificar ya registrado, cierra con
// 1008 sin mandar hola y se da de baja del difusor.
func TestWS_ReemparejoEnCarreraCierra1008(t *testing.T) {
	p := nuevaPila(t, ajustesPila{envolver: func(p *pila) tiemporeal.Sesiones {
		return &reemparejoEnCarrera{p: p, real: p.svc}
	}})
	tok := p.emparejar()
	antes := p.ultimoUso()

	c := p.conectarBien(tok)
	m, err := leer(t, c)
	if err == nil {
		t.Fatalf("recibió %v; quiero cierre 1008 sin hola", m)
	}
	if got := websocket.CloseStatus(err); got != websocket.StatusPolicyViolation {
		t.Errorf("cierre = %v (%v); quiero 1008", got, err)
	}
	esperarHasta(t, "baja del difusor", func() bool { return p.dif.Cantidad() == 0 })
	if got := p.ultimoUso(); got != antes {
		t.Errorf("ultimo_uso = %q; quiero %q (no marca uso con el token viejo)", got, antes)
	}
}
