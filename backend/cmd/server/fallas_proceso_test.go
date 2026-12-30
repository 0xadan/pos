//go:build linux

// T-PC6-11 (pruebas de fallas, ADR 0018, RNF-08, RNF-13, RNF-14): corte real con SIGKILL del binario de make build.
// El subproceso recibe un entorno armado desde cero (nada heredado de os.Environ), con todos los adaptadores en
// «falso» y los proxies apuntando a un puerto cerrado. Cada subproceso se mata en t.Cleanup aunque la prueba falle.
// Las esperas son «hasta que se cumpla la condición, con tope»; el único retardo es el de la semilla (0 a 20 ms).
package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type subproceso struct {
	t    *testing.T
	cmd  *exec.Cmd
	log  *bufferSeguro
	fin  chan struct{}
	addr string
}

// envProceso arma la carpeta, deja el PIN del Dueño y devuelve el entorno del servidor.
func envProceso(t *testing.T) (map[string]string, string) {
	t.Helper()
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	if err := os.MkdirAll(filepath.Join(dir, "backups"), 0o700); err != nil {
		t.Fatal(err)
	}
	return env, dir
}

// entornoDesdeCero arma el entorno del subproceso: solo lo que se nombra acá.
//
// S1: el entorno del llamador no puede pisar los adaptadores en «falso»: si trae POS_ARCA, POS_MP, POS_DRIVE, POS_EAN,
// POS_LLM o POS_TERMINAL con otro valor, la prueba corta (nunca se llega a internet ni a una terminal real).
func entornoDesdeCero(t *testing.T, env map[string]string) []string {
	t.Helper()
	for _, k := range []string{"POS_ARCA", "POS_MP", "POS_DRIVE", "POS_EAN", "POS_LLM", "POS_TERMINAL"} {
		if v, ok := env[k]; ok && v != "falso" {
			t.Fatalf("el entorno del llamador trae %s=%q; el subproceso solo corre con adaptadores en «falso»", k, v)
		}
	}
	dir := env["POS_DIR_DATOS"]
	m := map[string]string{
		"POS_DIR_DATOS":    dir,
		"POS_DIR_CONFIG":   env["POS_DIR_CONFIG"],
		"POS_DIR_SECRETOS": filepath.Join(dir, "secretos"),
		"POS_DIR_BACKUPS":  filepath.Join(dir, "backups"),
		"POS_DIRECCION":    "127.0.0.1:0",
		"POS_LOG_FORMATO":  "json",
		"POS_IMPRESORA":    "falso",
		"POS_EAN":          "falso",
		"POS_MP":           "falso",
		"POS_ARCA":         "falso",
		"POS_DRIVE":        "falso",
		"POS_LLM":          "falso",
		"HOME":             dir,
		"TMPDIR":           dir,
		// Cinturón: cualquier salida externa cae en un puerto cerrado de loopback.
		"HTTP_PROXY": "http://127.0.0.1:1", "HTTPS_PROXY": "http://127.0.0.1:1",
		"http_proxy": "http://127.0.0.1:1", "https_proxy": "http://127.0.0.1:1",
	}
	for k, v := range env {
		if strings.HasPrefix(k, "POS_") && k != "POS_DIR_DATOS" {
			m[k] = v
		}
	}
	var salida []string
	for k, v := range m {
		salida = append(salida, k+"="+v)
	}
	sort.Strings(salida)
	return salida
}

// lanzar arranca el binario compartido, espera la línea «servidor escuchando» y afirma los adaptadores en falso.
func lanzar(t *testing.T, env map[string]string) *subproceso {
	t.Helper()
	bin := binarioCompartido(t)
	cmd := exec.Command(bin)
	cmd.Env = entornoDesdeCero(t, env)
	log := &bufferSeguro{}
	cmd.Stdout, cmd.Stderr = log, log
	if err := cmd.Start(); err != nil {
		t.Fatalf("arrancar %s: %v", bin, err)
	}
	p := &subproceso{t: t, cmd: cmd, log: log, fin: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(p.fin) }()
	t.Cleanup(func() {
		p.matar()
		// S2: ni el PIN del Dueño ni la frase salen en el log del subproceso (el PIN son 4 dígitos: se busca en las
		// formas en que un log lo mostraría, no el número suelto).
		verificarSinSecretosEnSalida(t, "log del subproceso", p.log.String(),
			`"pin":"`+pinBueno+`"`, `"pin": "`+pinBueno+`"`, "pin="+pinBueno, "PIN="+pinBueno, "CENTINELA")
	})
	p.esperarEscucha()
	p.afirmarAdaptadoresFalsos(env)
	return p
}

// matar es SIGKILL y espera a que el proceso termine; se puede llamar de nuevo sin efecto.
func (p *subproceso) matar() {
	_ = p.cmd.Process.Kill()
	<-p.fin
}

func (p *subproceso) lineas() []map[string]any {
	var res []map[string]any
	for _, l := range strings.Split(p.log.String(), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) == nil {
			res = append(res, m)
		}
	}
	return res
}

func (p *subproceso) esperarEscucha() {
	p.t.Helper()
	limite := time.After(60 * time.Second)
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for {
		for _, m := range p.lineas() {
			if m["msg"] == "servidor escuchando" {
				p.addr, _ = m["direccion"].(string)
				return
			}
		}
		select {
		case <-p.fin:
			p.t.Fatalf("el subproceso terminó sin escuchar:\n%s", p.log.String())
		case <-limite:
			p.matar()
			p.t.Fatalf("el subproceso no escuchó en 60 s:\n%s", p.log.String())
		case <-tick.C:
		}
	}
}

// afirmarAdaptadoresFalsos: el subproceso no queda bajo el TestMain solo-loopback, así que se exige por el log de
// arranque que ningún adaptador salga a internet. POS_LLM no tiene línea: lo cubren el entorno y el proxy cerrado.
func (p *subproceso) afirmarAdaptadoresFalsos(env map[string]string) {
	p.t.Helper()
	visto := map[string]map[string]any{}
	for _, m := range p.lineas() {
		if s, ok := m["msg"].(string); ok {
			visto[s] = m
		}
	}
	fallo := func(f string, a ...any) {
		p.matar()
		p.t.Fatalf("el subproceso no arrancó en falso: "+f+"\n%s", append(a, p.log.String())...)
	}
	for _, c := range []struct{ msg, campo, quiero string }{
		{"consulta EAN", "modo", "falso"},
		{"Drive", "modo", "falso"},
		{"Mercado Pago", "modo", "falso"},
		{"ARCA", "modo", "falso"},
		{"ARCA", "wsaa", "(falso, sin red)"},
		{"ARCA", "wsfe", "(falso, sin red)"},
	} {
		if m := visto[c.msg]; m == nil || m[c.campo] != c.quiero {
			fallo("%s.%s = %v; quiero %q", c.msg, c.campo, visto[c.msg], c.quiero)
		}
	}
	if m := visto["terminal tarjeta"]; m == nil || (m["modo"] != "manual" && m["modo"] != "falso") {
		fallo("terminal tarjeta = %v", m)
	}
	imp := visto["impresora"]
	ruta, _ := imp["ruta"].(string)
	dir := env["POS_DIR_DATOS"]
	if imp == nil || (!strings.HasPrefix(ruta, dir) && ruta != env["POS_IMPRESORA"]) {
		fallo("impresora = %v; quiero una ruta dentro de %s", imp, dir)
	}
}

// afirmarFiscalFalso: GET /api/fiscal/cuits dice entorno «falso».
func afirmarFiscalFalso(t *testing.T, l llamador) {
	t.Helper()
	var r struct {
		Entorno string `json:"entorno"`
	}
	if err := json.Unmarshal(l.debe(t, http.StatusOK, "GET", "/api/fiscal/cuits", nil), &r); err != nil || r.Entorno != "falso" {
		t.Fatalf("entorno fiscal = %q (%v); quiero falso", r.Entorno, err)
	}
}

// esperarConTope sondea cond cada 20 ms hasta el tope.
func esperarConTope(t *testing.T, tope time.Duration, que string, cond func() bool) {
	t.Helper()
	limite := time.After(tope)
	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()
	for !cond() {
		select {
		case <-tick.C:
		case <-limite:
			t.Fatalf("no pasó en %v: %s", tope, que)
		}
	}
}

// outboxDrenado: nada EN_PROCESO de ningún evento (tampoco la emisión fiscal: un huérfano fiscal se tiene que
// recuperar) y nada PENDIENTE salvo ComprobanteEmisionPedida (el WSFE falso olvida la numeración al reiniciarse y el
// número siguiente puede chocar; eso lo cubren las pruebas de fiscal/servicio en el mismo proceso).
func outboxDrenado(t *testing.T, rutaDB string) bool {
	d := abrirPlano(t, rutaDB)
	var n int
	if err := d.QueryRowContext(t.Context(), `SELECT count(*) FROM outbox
		WHERE estado = 'EN_PROCESO' OR (estado = 'PENDIENTE' AND evento <> 'ComprobanteEmisionPedida')`).Scan(&n); err != nil {
		return false
	}
	return n == 0
}

// kill9 / sesión y datos de partida

type pedidoFalla struct {
	tipo   string // efectivo | fiado | mixto
	precio int64
}

func (p pedidoFalla) pagos(cuenta int64) []map[string]any {
	switch p.tipo {
	case "fiado":
		return []map[string]any{{"medio": "FIADO", "monto_centavos": p.precio}}
	case "mixto":
		return []map[string]any{
			{"medio": "EFECTIVO", "monto_centavos": 50_000, "efectivo_recibido_centavos": 50_000},
			{"medio": "QR", "monto_centavos": p.precio - 50_000, "cuenta_cobro_id": cuenta},
		}
	}
	return []map[string]any{{"medio": "EFECTIVO", "monto_centavos": p.precio, "efectivo_recibido_centavos": p.precio}}
}

// RNF-14 RNF-08 RN-10 RN-12 CP-30 @PC-1: se mata el programa (SIGKILL) a mitad de una carga de ventas en
// efectivo, fiado y mixtas con un pago digital que factura. Con el proceso muerto y después de rearrancar, la base
// cumple todas las invariantes; nunca se reintenta a ciegas.
func TestFallas_Kill9_AMitadDeVenta(t *testing.T) {
	for _, semilla := range []int64{1, 2, 3} {
		t.Run(fmt.Sprintf("semilla_%d", semilla), func(t *testing.T) {
			t.Parallel()
			kill9AMitadDeVenta(t, semilla)
		})
	}
}

func kill9AMitadDeVenta(t *testing.T, semilla int64) {
	env, dir := envProceso(t)
	rutaDB := filepath.Join(dir, "pos.db")
	p := lanzar(t, env)
	cookie := sembrarSesion(t, dir)
	l := nuevoLlamador(p.addr, cookie)
	afirmarFiscalFalso(t, l)
	cuenta := prepararCuentaFiscal(t, l)
	clienteID := crearClienteFallas(t, l, "Cliente Fallas")
	l.debe(t, http.StatusCreated, "POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo))

	rng := rand.New(rand.NewSource(semilla))
	const nPedidos = 14
	tipos := []string{"efectivo", "fiado", "mixto"}
	pedidos := make([]pedidoFalla, nPedidos)
	for i := range pedidos {
		pedidos[i] = pedidoFalla{tipo: tipos[rng.Intn(len(tipos))], precio: 100_000 + 1_000*int64(i)} // un precio por pedido
		sembrarNormalPorAPI(t, l.cliente(t), fmt.Sprintf("Prod Falla %02d", i), pedidos[i].precio, codigoProducto(i), 1, nil)
	}
	k := 3 + rng.Intn(6)
	retardo := time.Duration(rng.Intn(21)) * time.Millisecond

	var enviados, exitosos atomic.Int32
	respuesta := make(chan struct{}, nPedidos)
	fin := make(chan struct{})
	go func() {
		defer close(fin)
		for i, pd := range pedidos {
			if s, _, err := l.hacer("POST", "/api/caja/ticket/escanear", map[string]any{"codigo": codigoProducto(i), "origen": "lector", "multiplicador": 1}); err != nil || s != http.StatusOK {
				return
			}
			if pd.tipo == "fiado" {
				if s, _, err := l.hacer("POST", "/api/caja/ticket/cliente", map[string]any{"cliente_id": clienteID}); err != nil || s != http.StatusOK {
					return
				}
			}
			enviados.Add(1)
			s, _, err := l.hacer("POST", "/api/caja/ticket/cobrar", map[string]any{"pagos": pd.pagos(cuenta)})
			if err != nil || s != http.StatusOK {
				return
			}
			exitosos.Add(1)
			respuesta <- struct{}{}
		}
	}()
	for range k {
		select {
		case <-respuesta:
		case <-fin:
			t.Fatalf("la carga terminó antes del corte (%d respuestas)", exitosos.Load())
		case <-time.After(30 * time.Second):
			t.Fatal("no llegaron las respuestas previas al corte")
		}
	}
	time.Sleep(retardo) // retardo de la semilla: el pedido siguiente queda en vuelo
	p.matar()
	select {
	case <-fin:
	case <-time.After(30 * time.Second):
		t.Fatal("la carga no terminó después del corte")
	}

	// Con el proceso muerto: invariantes y cuenta de ventas.
	verificarInvariantes(t, rutaDB)
	d := abrirPlano(t, rutaDB)
	confirmadas := int32(contarSQL(t, d, `SELECT count(*) FROM venta WHERE estado IN `+estadosConfirmada))
	if confirmadas < exitosos.Load() || confirmadas > enviados.Load() {
		t.Errorf("ventas confirmadas = %d; quiero entre %d (respuestas 2xx) y %d (cobros enviados)", confirmadas, exitosos.Load(), enviados.Load())
	}

	// Rearranque: se consulta el ticket en curso antes de seguir (nunca a ciegas).
	p2 := lanzar(t, env)
	l2 := nuevoLlamador(p2.addr, cookie)
	if tk := verTicket(t, l2); tk.Venta != nil {
		if tk.Venta.Estado != "EnCurso" || len(tk.Venta.Items) != 1 {
			t.Errorf("ticket en curso tras el corte = %+v; quiero EnCurso con el ítem escaneado", tk.Venta)
		}
		l2.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cancelar", map[string]any{"motivo": "corte de prueba"})
	}
	esperarConTope(t, 60*time.Second, "el outbox se vacía después del rearranque", func() bool { return outboxDrenado(t, rutaDB) })
	verificarInvariantes(t, rutaDB, invComprobantes)
}

// RNF-13 RN-12 CP-22 CP-36 @PC-2: SIGKILL con un cobro QR o Point abierto. Con el proceso muerto la venta está
// EsperandoPago con un intento abierto y 0 PAGO. Al rearrancar, cobrar en efectivo mientras el intento sigue
// abierto se rechaza sin crear nada; el seguidor resuelve el intento viejo; el intento nuevo lleva clave y
// referencia distintas (CP-36); la venta se termina en efectivo con 1 PAGO y 1 VentaConfirmada.
func TestFallas_Kill9_CobroAbierto(t *testing.T) {
	for _, medio := range []string{"QR", "Point"} {
		t.Run(medio, func(t *testing.T) {
			t.Parallel()
			kill9CobroAbierto(t, medio)
		})
	}
}

const intentoAbierto = `('Creado','EsperandoPago','Timeout')`

func kill9CobroAbierto(t *testing.T, medio string) {
	env, dir := envProceso(t)
	rutaDB := filepath.Join(dir, "pos.db")
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{
		"mp_integracion_enabled": true,
		"terminales":             []string{"manual", "mp_point"},
	})
	p := lanzar(t, env)
	cookie := sembrarSesion(t, dir)
	l := nuevoLlamador(p.addr, cookie)
	l.debe(t, http.StatusCreated, "POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo))
	sembrarNormalPorAPI(t, l.cliente(t), "Jamón Cobro Abierto", 495_000, "7799003000011", 1, nil)
	l.debe(t, http.StatusCreated, "POST", "/api/cuits", map[string]any{"cuit": cuitFallas, "razon_social": "Almacén", "pin": pinBueno})
	cuenta := crearCuentaManual(t, l, "MP "+medio)
	ruta := fmt.Sprintf("/api/cuentas-cobro/%d/mp", cuenta)
	rutaCobro := "/api/caja/ticket/cobro-qr"
	token := "TEST-qr-vence-fallas-" + strings.ToLower(medio) // nunca aprueba
	if medio == "Point" {
		token = "TEST-point-action-fallas-1" // queda siempre pendiente
		rutaCobro = "/api/caja/ticket/cobro-point"
	}
	cuerpoCobro := func(cuenta int64) map[string]any {
		c := map[string]any{"cuenta_cobro_id": cuenta, "monto_centavos": 495_000, "imprimir": false}
		if medio == "Point" {
			c["cuotas"], c["recargo_pb"] = 1, 0
		}
		return c
	}
	l.debe(t, http.StatusOK, "POST", ruta, map[string]any{"token": token, "pin": pinBueno})
	if medio == "Point" {
		l.debe(t, http.StatusOK, "PUT", ruta+"/terminal", map[string]any{"terminal_id": "TERM-1", "pin": pinBueno})
	} else {
		l.debe(t, http.StatusOK, "PUT", ruta+"/caja", map[string]any{"sucursal_id": "S1", "external_pos_id": "CAJA1", "pin": pinBueno})
	}
	l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/escanear", map[string]any{"codigo": "7799003000011", "origen": "lector", "multiplicador": 1})
	l.debe(t, http.StatusOK, "POST", rutaCobro, cuerpoCobro(cuenta))
	p.matar()

	// Con el proceso muerto: EsperandoPago (no EnCurso), un intento abierto y 0 PAGO.
	d := abrirPlano(t, rutaDB)
	if n := contarSQL(t, d, `SELECT count(*) FROM venta WHERE estado = 'EsperandoPago'`); n != 1 {
		t.Fatalf("ventas EsperandoPago = %d; quiero 1", n)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM intento_cobro WHERE estado IN `+intentoAbierto); n != 1 {
		t.Fatalf("intentos abiertos = %d; quiero 1", n)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM pago`); n != 0 {
		t.Fatalf("PAGO con el cobro abierto = %d; quiero 0", n)
	}
	verificarInvariantes(t, rutaDB)

	// Rearranque.
	p2 := lanzar(t, env)
	l2 := nuevoLlamador(p2.addr, cookie)
	// 1. Efectivo con el intento abierto: se rechaza sin crear nada.
	s, b, err := l2.hacer("POST", "/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 495_000, "efectivo_recibido_centavos": 495_000}}})
	if err != nil {
		t.Fatal(err)
	}
	switch {
	case s == http.StatusConflict && codigoError(b) == "cobro_en_curso":
		if n := contarSQL(t, d, `SELECT count(*) FROM pago`); n != 0 {
			t.Errorf("el cobro rechazado dejó %d PAGO; quiero 0", n)
		}
	case s == http.StatusOK && contarSQL(t, d, `SELECT count(*) FROM intento_cobro WHERE estado IN `+intentoAbierto) == 0:
		// El seguidor ya había resuelto el intento viejo antes del pedido (corre desde el arranque). En QR vence por
		// TEST-qr-vence-; en Point, el TerminalPoint falso vive en memoria y tras el SIGKILL no conoce la orden, así que
		// la informa «expired» (falso/point.go, Consultar con o == nil); MP real la recordaría. El cobro era
		// legítimo, pero el intento viejo tiene que haber quedado Vencido/Cancelado, sin PAGO propio, y la venta se
		// confirmó con un solo PAGO en efectivo. La base no guarda cuándo se cerró el intento: el orden «cierre antes
		// de la confirmación» se afirma por el estado final y por la ausencia de PAGO de ese intento.
		if n := contarSQL(t, d, `SELECT count(*) FROM intento_cobro WHERE estado IN ('Vencido','Cancelado')`); n != 1 {
			t.Errorf("tras el 200 en efectivo: intentos Vencido/Cancelado = %d; quiero 1 (el viejo)", n)
		}
		if n := contarSQL(t, d, `SELECT count(*) FROM pago WHERE intento_cobro_id IS NOT NULL`); n != 0 {
			t.Errorf("tras el 200 en efectivo: PAGO de un intento = %d; quiero 0", n)
		}
		if n := contarSQL(t, d, `SELECT count(*) FROM pago WHERE medio = 'EFECTIVO'`); n != 1 {
			t.Errorf("tras el 200 en efectivo: PAGO en efectivo = %d; quiero 1", n)
		}
		esperarConTope(t, 60*time.Second, "outbox vacío", func() bool { return outboxDrenado(t, rutaDB) })
		verificarInvariantes(t, rutaDB, invDrenado)
		// CP-36 también con 200: otra venta y otro intento llevan clave y referencia nuevas.
		sembrarNormalPorAPI(t, l2.cliente(t), "Yogur Cobro Abierto", 120_000, "7799003000028", 1, nil)
		l2.debe(t, http.StatusOK, "POST", "/api/caja/ticket/escanear", map[string]any{"codigo": "7799003000028", "origen": "lector", "multiplicador": 1})
		c2 := cuerpoCobro(cuenta)
		c2["monto_centavos"] = 120_000
		l2.debe(t, http.StatusOK, "POST", rutaCobro, c2)
		exigirClavesNuevas(t, d)
		l2.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cobro-qr/cancelar", map[string]any{})
		esperarConTope(t, 60*time.Second, "se cancela el intento de la otra venta", func() bool {
			return contarSQL(t, d, `SELECT count(*) FROM intento_cobro WHERE estado IN `+intentoAbierto) == 0
		})
		l2.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cancelar", map[string]any{"motivo": "fin de prueba"})
		verificarInvariantes(t, rutaDB)
		return
	default:
		t.Fatalf("cobrar en efectivo con el intento abierto = %d %s; quiero 409 cobro_en_curso", s, b)
	}

	// 2. El seguidor resuelve el intento viejo: estado final de 7.4, sin PAGO, ninguno abierto.
	esperarConTope(t, 30*time.Second, "el seguidor resuelve el intento viejo", func() bool {
		return contarSQL(t, d, `SELECT count(*) FROM intento_cobro WHERE estado IN `+intentoAbierto) == 0
	})
	if n := contarSQL(t, d, `SELECT count(*) FROM intento_cobro WHERE estado IN ('Rechazado','Vencido','Cancelado')`); n != 1 {
		t.Errorf("intentos en estado final no aprobado = %d; quiero 1", n)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM pago`); n != 0 {
		t.Errorf("PAGO al resolverse el intento viejo = %d; quiero 0", n)
	}
	verificarInvariantes(t, rutaDB)

	// 3. Intento nuevo: clave y referencia distintas (CP-36). Se cancela y la venta se termina en efectivo.
	l2.debe(t, http.StatusOK, "POST", rutaCobro, cuerpoCobro(cuenta))
	exigirClavesNuevas(t, d)
	l2.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cobro-qr/cancelar", map[string]any{})
	esperarConTope(t, 30*time.Second, "se cancela el intento nuevo", func() bool {
		return contarSQL(t, d, `SELECT count(*) FROM intento_cobro WHERE estado IN `+intentoAbierto) == 0
	})
	l2.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 495_000, "efectivo_recibido_centavos": 495_000}}})
	if n := contarSQL(t, d, `SELECT count(*) FROM venta WHERE estado = 'Confirmada'`); n != 1 {
		t.Errorf("ventas confirmadas = %d; quiero 1", n)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM pago`); n != 1 {
		t.Errorf("PAGO = %d; quiero 1", n)
	}
	esperarConTope(t, 60*time.Second, "outbox vacío", func() bool { return outboxDrenado(t, rutaDB) })
	verificarInvariantes(t, rutaDB, invDrenado)
}

// exigirClavesNuevas: cada intento tiene su propia clave de idempotencia y su propia referencia externa (CP-36), y
// hay al menos 2 intentos (el viejo y el nuevo).
func exigirClavesNuevas(t *testing.T, d *sql.DB) {
	t.Helper()
	n := contarSQL(t, d, `SELECT count(*) FROM intento_cobro`)
	claves := contarSQL(t, d, `SELECT count(DISTINCT idempotency_key) FROM intento_cobro`)
	refs := contarSQL(t, d, `SELECT count(DISTINCT external_reference) FROM intento_cobro`)
	if n < 2 || claves != n || refs != n {
		t.Errorf("intentos = %d, claves distintas = %d, referencias distintas = %d; quiero ≥ 2 y todas distintas (CP-36)", n, claves, refs)
	}
}

// RNF-08 RN-13 ADR 0018 @PC-1: SIGKILL con la impresión EN_PROCESO. La impresora es una FIFO del t.TempDir() (el
// adaptador usblp acepta FIFO; nunca el dispositivo real) cuyo buffer la prueba llena sin leerlo, así la escritura
// queda trabada de forma determinista. Al rearrancar (antes de los 120 s) el ticket de cada venta sale al menos una
// vez; el outbox no repite efectos de otras ventas.
func TestFallas_Kill9_OutboxEntregando(t *testing.T) {
	env, dir := envProceso(t)
	rutaDB := filepath.Join(dir, "pos.db")
	fifo := filepath.Join(t.TempDir(), "impresora.fifo")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skipf("mkfifo: %v", err)
	}
	lector, err := os.OpenFile(fifo, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lector.Close() })
	llenarFIFO(t, fifo)
	env["POS_IMPRESORA"] = fifo

	p := lanzar(t, env)
	cookie := sembrarSesion(t, dir)
	l := nuevoLlamador(p.addr, cookie)
	l.debe(t, http.StatusCreated, "POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo))
	nombres := []string{"CafeFifoUno", "CafeFifoDos"}
	for i, n := range nombres {
		sembrarNormalPorAPI(t, l.cliente(t), n, 100_000+1_000*int64(i), codigoProducto(500+i), 1, nil)
		l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/escanear", map[string]any{"codigo": codigoProducto(500 + i), "origen": "lector", "multiplicador": 1})
		precio := 100_000 + 1_000*int64(i)
		l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": precio, "efectivo_recibido_centavos": precio}}, "imprimir": true})
	}
	d := abrirPlano(t, rutaDB)
	esperarConTope(t, 30*time.Second, "un evento de hardware queda EN_PROCESO (FIFO llena)", func() bool {
		return contarSQL(t, d, `SELECT count(*) FROM outbox WHERE estado = 'EN_PROCESO' AND evento IN ('CajonAperturaPedida','TicketImpresionPedida')`) > 0
	})
	p.matar()
	verificarInvariantes(t, rutaDB)
	if b := vaciarFIFO(lector); len(b) == 0 {
		t.Fatal("la FIFO llena no tenía bytes")
	}

	p2 := lanzar(t, env)
	_ = p2
	var impreso []byte
	esperarConTope(t, 90*time.Second, "el outbox se resuelve y la FIFO recibe los tickets", func() bool {
		impreso = append(impreso, vaciarFIFO(lector)...)
		return outboxDrenado(t, rutaDB)
	})
	impreso = append(impreso, vaciarFIFO(lector)...)
	for _, n := range nombres {
		if c := bytes.Count(impreso, []byte(n)); c < 1 || c > 2 {
			t.Errorf("%s aparece %d veces en lo impreso; quiero 1 (2 solo si estaba EN_PROCESO al cortar)", n, c)
		}
	}
	verificarInvariantes(t, rutaDB, invDrenado)
}

// llenarFIFO escribe hasta que el buffer de la tubería no acepta ni un byte más (el lector ya está abierto).
func llenarFIFO(t *testing.T, ruta string) {
	t.Helper()
	fd, err := syscall.Open(ruta, syscall.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		t.Fatalf("abrir la FIFO para escribir: %v", err)
	}
	defer syscall.Close(fd)
	for _, trozo := range []int{4096, 1} {
		buf := bytes.Repeat([]byte{'F'}, trozo)
		for {
			if _, err := syscall.Write(fd, buf); err != nil {
				if err == syscall.EAGAIN {
					break
				}
				t.Fatalf("llenar la FIFO: %v", err)
			}
		}
	}
}

// vaciarFIFO lee lo que haya, sin bloquear más de 100 ms.
func vaciarFIFO(f *os.File) []byte {
	var salida bytes.Buffer
	_ = f.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	_, _ = io.Copy(&salida, f)
	return salida.Bytes()
}
