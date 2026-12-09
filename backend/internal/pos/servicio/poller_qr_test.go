// S3, RN-03, Acepta 1 y 2, CLAUDE "Red" @PC-2 (T-PC2-04, tanda 2): un poller por
// cuenta de Mercado Pago, que existe solo mientras la cuenta tiene un cobro
// abierto. SQLite en t.TempDir(), reloj falso, sin time.Sleep y sin Mercado
// Pago real.
//
// Contrato esperado de producción (ver 03-implementacion.md):
//
//	func (s *Servicio) PollersQRActivos() []int64 // cuentas con poller vivo, ordenadas
//	PagosQR suma LeerIntento(ctx, q db.Ejecutor, id int64) (IntentoQR, bool, error)
//	CobroQR suma Limitado bool `json:"limitado"` y ReintentoEn *time.Time `json:"reintento_en"`
//	servicio.EsperaMP{Espera time.Duration} (error que envuelve el código "mp_limite")
//	SeguirCobrosQR(ctx) = una vuelta del poller (consulta como mucho una vez por cuenta)
package servicio_test

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

const (
	tokenA = registro.Secreto("TEST-centinela-qr")      // cuenta del entorno
	tokenB = registro.Secreto("TEST-usuario-2-cuentab") // segunda cuenta
)

// mpEspia envuelve el Mercado Pago programable: cuenta las llamadas por
// operación y token, y deja inyectar un error por (operación, token).
type mpEspia struct {
	base        pagosdominio.OrdenesMP
	mu          sync.Mutex
	ops         []string // "operación|token", en orden
	pedidos     []pagosdominio.PedidoOrdenQR
	errores     map[string]error
	alConsultar func() // se ejecuta dentro de ConsultarOrden, sin tomar mu
}

func (m *mpEspia) entrar(op string, token registro.Secreto) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ops = append(m.ops, op+"|"+string(token))
	return m.errores[op+"|"+string(token)]
}

func (m *mpEspia) CrearOrdenQR(ctx context.Context, token registro.Secreto, p pagosdominio.PedidoOrdenQR) (pagosdominio.OrdenMP, error) {
	m.mu.Lock()
	m.pedidos = append(m.pedidos, p)
	m.mu.Unlock()
	if err := m.entrar("crear", token); err != nil {
		return pagosdominio.OrdenMP{}, err
	}
	return m.base.CrearOrdenQR(ctx, token, p)
}

func (m *mpEspia) ConsultarOrden(ctx context.Context, token registro.Secreto, id string) (pagosdominio.OrdenMP, error) {
	err := m.entrar("consultar", token)
	m.mu.Lock()
	hook := m.alConsultar
	m.mu.Unlock()
	if hook != nil {
		hook()
	}
	if err != nil {
		return pagosdominio.OrdenMP{}, err
	}
	return m.base.ConsultarOrden(ctx, token, id)
}

func (m *mpEspia) CancelarOrden(ctx context.Context, token registro.Secreto, id, clave string) error {
	if err := m.entrar("cancelar", token); err != nil {
		return err
	}
	return m.base.CancelarOrden(ctx, token, id, clave)
}

func (m *mpEspia) contar(op string, token registro.Secreto) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(slices.DeleteFunc(slices.Clone(m.ops), func(s string) bool { return s != op+"|"+string(token) }))
}

// fallar hace que toda llamada (op, token) devuelva err; nil lo quita.
func (m *mpEspia) fallar(op string, token registro.Secreto, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err == nil {
		delete(m.errores, op+"|"+string(token))
		return
	}
	m.errores[op+"|"+string(token)] = err
}

func (m *mpEspia) secuencia(token registro.Secreto) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for _, s := range m.ops {
		if op, tk, _ := cortar(s); tk == string(token) {
			out = append(out, op)
		}
	}
	return out
}

func cortar(s string) (op, token string, ok bool) {
	for i := range len(s) {
		if s[i] == '|' {
			return s[:i], s[i+1:], true
		}
	}
	return s, "", false
}

// entornoPoller es el entorno del QR con el espía puesto delante de Mercado Pago.
type entornoPoller struct {
	*entornoQR
	espia   *mpEspia
	cuentaB int64
}

func nuevoEntornoPoller(t *testing.T) *entornoPoller {
	t.Helper()
	e := nuevoEntornoQR(t)
	esp := &mpEspia{base: e.mp, errores: map[string]error{}}
	e.pagos.ConOrdenesMP(esp)
	return &entornoPoller{entornoQR: e, espia: esp}
}

// limite hace que Mercado Pago responda 429 a (op, token); espera 0 = sin Retry-After.
func (e *entornoPoller) limite(op string, token registro.Secreto, espera time.Duration) {
	e.espia.fallar(op, token, &pagosdominio.LimiteMP{Espera: espera})
}

// irA lleva el reloj falso hasta t (nunca hacia atrás).
func (e *entornoPoller) irA(t time.Time) {
	e.t.Helper()
	if d := t.Sub(e.reloj.Ahora()); d > 0 {
		e.reloj.Avanzar(d)
	}
}

// cuentaOtra da de alta una segunda cuenta de cobro con QR (otro token, otro usuario de MP).
func (e *entornoPoller) agregarCuentaB() {
	e.t.Helper()
	ctx, pinD := conCaja(e.t), registro.Secreto(pinDuenoPrueba)
	alias := "otra.mp"
	c, err := e.pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
		Nombre: "MP 2", Alias: &alias, AdmiteQR: true}, pinD)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pagos.ConectarMP(ctx, c.ID, tokenB, pinD); err != nil {
		e.t.Fatal(err)
	}
	if _, err := e.pagos.ElegirCajaMP(ctx, c.ID, "S1", "CAJA1", pinD); err != nil {
		e.t.Fatal(err)
	}
	e.cuentaB = c.ID
}

// venderEnCelular abre, desde el celular, un cobro QR por la cuenta B.
func (e *entornoPoller) venderEnCelular() servicio.CobroQR {
	e.t.Helper()
	e.agregarCelular()
	ctx := sesion.ConDispositivo(e.t.Context(), celular)
	if _, err := e.pos.EscanearCodigo(ctx, servicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
		e.t.Fatalf("escanear en el celular: %v", err)
	}
	c, err := e.pos.IniciarCobroQR(ctx, servicio.PedidoCobroQR{CuentaCobroID: e.cuentaB, MontoCentavos: totalQR, Imprimir: ptr(false)})
	if err != nil {
		e.t.Fatalf("IniciarCobroQR en el celular: %v", err)
	}
	return c
}

func (e *entornoPoller) activos() []int64 {
	e.t.Helper()
	a := e.pos.PollersQRActivos()
	slices.Sort(a)
	return a
}

func (e *entornoPoller) actual() *servicio.CobroQR {
	e.t.Helper()
	c, err := e.pos.CobroQRActual(conCaja(e.t))
	if err != nil || c == nil {
		e.t.Fatalf("CobroQRActual = %+v, %v", c, err)
	}
	return c
}

// completa corre f y falla si no termina: un poller que espera un lock se cuelga.
func completa(t *testing.T, que string, f func()) {
	t.Helper()
	fin := make(chan struct{})
	go func() { defer close(fin); f() }()
	select {
	case <-fin:
	case <-time.After(5 * time.Second):
		t.Fatalf("se colgó: %s", que)
	}
}

// qrDosIntentos agrega a la lista de abiertos un segundo intento de la MISMA
// cuenta (el índice de SQLite todavía lo impide: queda para T-PC2-06) y anota
// qué intentos se consultan.
type qrDosIntentos struct {
	servicio.PagosQR
	mu        sync.Mutex
	extra     servicio.IntentoQR
	consultas []int64
}

func (q *qrDosIntentos) IntentosAbiertos(ctx context.Context, e db.Ejecutor) ([]servicio.IntentoQR, error) {
	l, err := q.PagosQR.IntentosAbiertos(ctx, e)
	return append(l, q.extra), err
}

func (q *qrDosIntentos) LeerIntento(ctx context.Context, e db.Ejecutor, id int64) (servicio.IntentoQR, bool, error) {
	if id == q.extra.ID {
		return q.extra, true, nil
	}
	return q.PagosQR.LeerIntento(ctx, e, id)
}

func (q *qrDosIntentos) ConsultarOrden(_ context.Context, id int64) (servicio.OrdenQR, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.consultas = append(q.consultas, id)
	return servicio.OrdenQR{}, nil // sigue pendiente
}

// S3, Acepta 1, RN-03: dos intentos abiertos de la misma cuenta tienen UN solo
// poller, con una consulta por vuelta, alternando los intentos.
func TestPoller_DosCobrosMismaCuenta_UnSoloPoller(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.vender()
	q := &qrDosIntentos{PagosQR: pospagos.Nuevo(e.pagos), extra: servicio.IntentoQR{ID: 9001, VentaID: 9001, Numero: 1,
		CuentaCobroID: e.cuenta, MontoCentavos: totalQR, OrdenID: "ORD-EXTRA", Estado: "EsperandoPago",
		VenceEn: e.reloj.Ahora().Add(time.Hour)}}
	e.pos.ConCobroQR(q, func() servicio.ConfigQR { return e.cfg }, e.avisos)

	for range 3 {
		e.seguir()
		e.reloj.Avanzar(2 * time.Second)
	}
	if a := e.activos(); !slices.Equal(a, []int64{e.cuenta}) {
		t.Fatalf("pollers activos = %v; quiero uno solo, de la cuenta %d", a, e.cuenta)
	}
	if len(q.consultas) != 3 {
		t.Fatalf("consultas en 3 vueltas = %v; quiero una por vuelta", q.consultas)
	}
	if q.consultas[1] != 9001 || q.consultas[0] == 9001 || q.consultas[0] != q.consultas[2] {
		t.Errorf("orden de consulta = %v; quiero alternar: propio, 9001, propio", q.consultas)
	}
}

// S3, Acepta 2: al resolverse el último cobro de la cuenta, el poller se detiene.
func TestPoller_AlCerrarUltimoCobro_SeDetiene(t *testing.T) {
	e := nuevoEntornoPoller(t)
	v, _ := e.vender()
	e.seguir()
	if a := e.activos(); !slices.Equal(a, []int64{e.cuenta}) {
		t.Fatalf("con un cobro abierto: pollers = %v", a)
	}
	e.mp.fijar(func() { e.mp.status = "expired" })
	e.reloj.Avanzar(2 * time.Second)
	e.seguir() // resuelve el intento
	e.quieroEstados(v.ID, "EnCurso/Vencido")
	e.reloj.Avanzar(2 * time.Second)
	e.seguir()
	if a := e.activos(); len(a) != 0 {
		t.Fatalf("sin cobros abiertos: pollers = %v; quiero ninguno", a)
	}
	antes := e.espia.contar("consultar", tokenA)
	for range 3 {
		e.reloj.Avanzar(2 * time.Second)
		e.seguir()
	}
	if despues := e.espia.contar("consultar", tokenA); despues != antes {
		t.Errorf("con el poller detenido hubo %d consultas más", despues-antes)
	}
}

// CLAUDE "Red", S3: sin intentos abiertos no hay ninguna llamada a Mercado Pago.
func TestPoller_SinIntentos_CeroLlamadasAMP(t *testing.T) {
	e := nuevoEntornoPoller(t)
	for range 4 {
		e.seguir()
		e.reloj.Avanzar(2 * time.Second)
	}
	if n := len(e.espia.ops); n != 0 {
		t.Errorf("llamadas a Mercado Pago sin cobros = %d; quiero 0", n)
	}
	if a := e.activos(); len(a) != 0 {
		t.Errorf("pollers = %v; quiero ninguno", a)
	}
}

// S3: dos cuentas con cobro abierto, un poller cada una, una consulta por cuenta y vuelta.
func TestPoller_DosCuentas_UnPollerCadaUna(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.agregarCuentaB()
	e.vender()
	e.venderEnCelular()
	e.seguir()
	if a := e.activos(); !slices.Equal(a, []int64{e.cuenta, e.cuentaB}) {
		t.Fatalf("pollers = %v; quiero las dos cuentas", a)
	}
	if a, b := e.espia.contar("consultar", tokenA), e.espia.contar("consultar", tokenB); a != 1 || b != 1 {
		t.Errorf("consultas por cuenta en una vuelta = %d y %d; quiero 1 y 1", a, b)
	}
}

// RN-03: tras un 429, ni un milisegundo antes de la próxima consulta; en el
// instante exacto, sí.
func TestPoller_Vuelta_NoConsultaAntesDeProxima(t *testing.T) {
	e := nuevoEntornoPoller(t)
	e.vender()
	e.limite("consultar", tokenA, 0) // primer 429 de la racha: espera 4 s
	t0 := e.reloj.Ahora()
	e.seguir()
	for _, d := range []time.Duration{time.Millisecond, 2 * time.Second, 4*time.Second - time.Millisecond} {
		e.irA(t0.Add(d))
		e.seguir()
		if n := e.espia.contar("consultar", tokenA); n != 1 {
			t.Fatalf("a %v del 429 hubo %d consultas; quiero 1", d, n)
		}
	}
	e.irA(t0.Add(4 * time.Second))
	e.seguir()
	if n := e.espia.contar("consultar", tokenA); n != 2 {
		t.Fatalf("en el instante exacto de la próxima consulta hubo %d; quiero 2", n)
	}
}

type coordinadorMPDoble struct {
	mu     sync.Mutex
	locks  map[int64]*sync.Mutex
	desde  map[int64]time.Time
	hasta  map[int64]time.Time
	racha  map[int64]bool
	regs   []time.Duration
	exitos int
}

func nuevoCoordinadorMPDoble() *coordinadorMPDoble {
	return &coordinadorMPDoble{
		locks: map[int64]*sync.Mutex{},
		desde: map[int64]time.Time{},
		hasta: map[int64]time.Time{},
		racha: map[int64]bool{},
	}
}

func (c *coordinadorMPDoble) LockCuenta(id int64) *sync.Mutex {
	c.mu.Lock()
	defer c.mu.Unlock()
	m := c.locks[id]
	if m == nil {
		m = &sync.Mutex{}
		c.locks[id] = m
	}
	return m
}

func (c *coordinadorMPDoble) Estado(id int64, ahora time.Time) (bool, time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	manual := c.racha[id] && !c.desde[id].IsZero() && ahora.Sub(c.desde[id]) >= 60*time.Second
	return c.racha[id], c.hasta[id], manual
}

func (c *coordinadorMPDoble) PuedeConsultar(id int64, ahora time.Time) (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	h := c.hasta[id]
	if !h.IsZero() && ahora.Before(h) {
		return h, false
	}
	return time.Time{}, true
}

func (c *coordinadorMPDoble) Registrar429(id int64, ahora time.Time, retryAfter time.Duration) (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.regs = append(c.regs, retryAfter)
	esp := retryAfter
	if esp <= 0 {
		esp = 4 * time.Second
	}
	if !c.racha[id] {
		c.desde[id] = ahora
	}
	h := ahora.Add(esp)
	cambio := !c.racha[id] || !c.hasta[id].Equal(h)
	c.racha[id] = true
	c.hasta[id] = h
	return h, cambio
}

func (c *coordinadorMPDoble) RegistrarExito(id int64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	salio := c.racha[id]
	c.racha[id] = false
	delete(c.desde, id)
	delete(c.hasta, id)
	c.exitos++
	return salio
}

// RF-80, RNF-03, ADR 0031 @PC-2: pollerQR con CoordinadorCuentaMP respeta un 429
// registrado externamente (no consulta antes de hasta) y reporta su propio 429.
func TestPoller_CoordinadorCuentaMP_429Compartido(t *testing.T) {
	t.Run("respeta 429 externo hasta vencer", func(t *testing.T) {
		e := nuevoEntornoPoller(t)
		coord := nuevoCoordinadorMPDoble()
		e.pos.ConCoordinadorCuentaMP(coord)
		e.vender()

		t0 := e.reloj.Ahora()
		coord.Registrar429(e.cuenta, t0, 10*time.Second)

		for _, d := range []time.Duration{2 * time.Second, 9*time.Second + 999*time.Millisecond} {
			e.irA(t0.Add(d))
			e.seguir()
			if n := e.espia.contar("consultar", tokenA); n != 0 {
				t.Fatalf("a %v con 429 externo hubo %d consultas; quiero 0", d, n)
			}
		}

		e.irA(t0.Add(10 * time.Second))
		e.seguir()
		if n := e.espia.contar("consultar", tokenA); n != 1 {
			t.Fatalf("al vencer 429 externo hubo %d consultas; quiero 1", n)
		}
		if coord.exitos == 0 {
			t.Error("tras respuesta válida debe avisar RegistrarExito al coordinador")
		}
	})

	t.Run("reporta su propio 429 al coordinador", func(t *testing.T) {
		e := nuevoEntornoPoller(t)
		coord := nuevoCoordinadorMPDoble()
		e.pos.ConCoordinadorCuentaMP(coord)
		e.vender()

		t0 := e.reloj.Ahora()
		e.limite("consultar", tokenA, 7*time.Second)
		e.seguir()

		if len(coord.regs) != 1 || coord.regs[0] != 7*time.Second {
			t.Fatalf("429 reportados al coordinador = %v; quiero [7s]", coord.regs)
		}
		if h, ok := coord.PuedeConsultar(e.cuenta, t0.Add(6*time.Second)); ok || !h.Equal(t0.Add(7*time.Second)) {
			t.Errorf("coordinador debe bloquear hasta +7s: ok=%v hasta=%v", ok, h)
		}
	})
}

// RF-77, RF-80, RNF-03 @PC-2: si otro poller cierra la racha 429 en el coordinador
// compartido con RegistrarExito, pollerQR debe restablecer manualAvisado y volver a
// avisar Manual cuando una segunda racha 429 supera los 60 s sobre el mismo cobro.
func TestPoller_CoordinadorCuentaMP_SegundaRacha429_VuelveAAvisarManual(t *testing.T) {
	e := nuevoEntornoPoller(t)
	coord := nuevoCoordinadorMPDoble()
	e.pos.ConCoordinadorCuentaMP(coord)
	e.vender()

	contarManual := func() int {
		n := 0
		for _, av := range e.avisos.de("cobro_qr") {
			sinCon, _ := av["sin_conexion"].(bool)
			msg, _ := av["mensaje"].(string)
			if sinCon && strings.Contains(msg, "sigue pidiendo esperar") {
				n++
			}
		}
		return n
	}

	// Primera racha 429 (>60 s): avisa Manual una vez.
	e.limite("consultar", tokenA, 70*time.Second)
	t0 := e.reloj.Ahora()
	e.seguir()
	if got := contarManual(); got != 0 {
		t.Fatalf("antes de 60 s: avisos manual = %d; quiero 0", got)
	}
	e.irA(t0.Add(60 * time.Second))
	e.seguir()
	if got := contarManual(); got != 1 {
		t.Fatalf("primera racha >=60 s: avisos manual = %d; quiero 1", got)
	}

	// Otro poller (cobros recibidos) cierra la racha en el coordinador compartido.
	if !coord.RegistrarExito(e.cuenta) {
		t.Fatal("esperaba que RegistrarExito cierre la racha activa")
	}

	// Segunda racha 429 sobre el mismo cobro abierto: al iniciar (<60 s) limpia
	// manualAvisado y al superar 60 s vuelve a publicar el aviso Manual.
	e.irA(t0.Add(62 * time.Second))
	e.seguir()
	if got := contarManual(); got != 1 {
		t.Fatalf("al abrir segunda racha (<60 s): avisos manual = %d; quiero 1", got)
	}
	e.irA(t0.Add(122 * time.Second))
	e.seguir()
	if got := contarManual(); got != 2 {
		t.Fatalf("segunda racha >=60 s: avisos manual = %d; quiero 2", got)
	}
}
