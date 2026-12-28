// RF-08 RF-21 RN-03 RN-12 RN-21 HU-07 (T-NUE-124, propuesta 0131): cobrar una deuda con el QR de la caja. Corre con el
// servicio de pagos real y un Mercado Pago de guion: ninguna prueba sale a la red.
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/integrados"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// mpGuion es Mercado Pago según lo que diga la prueba. Las órdenes se guardan por clave, como el real.
type mpGuion struct {
	mu                       sync.Mutex
	ordenes                  map[string]pagosdominio.OrdenMP // por ID
	pedidos                  []pagosdominio.PedidoOrdenQR
	consultas, cancelaciones int
	errCrear, errConsultar   error
	errCancelar              error
	perderRespuesta          bool   // la orden queda creada y la respuesta no llega
	alCancelar               string // estado en que queda la orden al cancelar ("" = canceled)
}

func (m *mpGuion) CrearOrdenQR(_ context.Context, _ registro.Secreto, p pagosdominio.PedidoOrdenQR) (pagosdominio.OrdenMP, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pedidos = append(m.pedidos, p)
	if m.errCrear != nil && !m.perderRespuesta {
		return pagosdominio.OrdenMP{}, m.errCrear
	}
	id := "ORD-" + p.ReferenciaExterna
	o, ok := m.ordenes[id]
	if !ok {
		o = pagosdominio.OrdenMP{ID: id, ReferenciaExterna: p.ReferenciaExterna, Status: "created", Monto: p.Monto}
		m.ordenes[id] = o
	}
	if m.perderRespuesta {
		return pagosdominio.OrdenMP{}, pagosdominio.ErrMPSinConexion
	}
	return o, nil
}

func (m *mpGuion) ConsultarOrden(_ context.Context, _ registro.Secreto, id string) (pagosdominio.OrdenMP, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.consultas++
	if m.errConsultar != nil {
		return pagosdominio.OrdenMP{}, m.errConsultar
	}
	return m.ordenes[id], nil
}

func (m *mpGuion) CancelarOrden(_ context.Context, _ registro.Secreto, id, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cancelaciones++
	if m.errCancelar != nil {
		return m.errCancelar
	}
	o := m.ordenes[id]
	if o.Status == "created" {
		if m.alCancelar != "" {
			o.Status, o.PagoID = m.alCancelar, "PAY-TARDE"
		} else {
			o.Status = "canceled"
		}
		m.ordenes[id] = o
	}
	return nil
}

func (m *mpGuion) poner(intento int64, status string, monto int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id := fmt.Sprintf("ORD-cuenta-%d", intento)
	o := m.ordenes[id]
	o.Status = status
	if status == "processed" {
		o.PagoID = fmt.Sprintf("PAY-%d", intento)
	}
	if monto > 0 {
		o.Monto = dinero.Centavos(monto)
	}
	m.ordenes[id] = o
}

func (m *mpGuion) fallar(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errCrear, m.errConsultar, m.errCancelar = err, err, err
}

type avisosQR struct {
	mu    sync.Mutex
	tipos []string
}

func (a *avisosQR) Publicar(tipo string, datos any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	b, err := json.Marshal(datos)
	a.tipos = append(a.tipos, tipo+string(b))
	return err
}

type apiQR struct {
	*apiDigital
	mp     *mpGuion
	repo   *pagossqlite.Repositorio
	av     *avisosQR
	limite *pagos.ControlLimiteMP
	prende bool
}

func conQR(t *testing.T) *apiQR { return conQRYTope(t, 1_000_000_000) }

func conQRYTope(t *testing.T, tope int64) *apiQR {
	t.Helper()
	a := &apiQR{apiDigital: nuevaAPIDigitalConTope(t, tope), mp: &mpGuion{ordenes: map[string]pagosdominio.OrdenMP{}}, prende: true}
	a.svc.ConPIN(pinFijoHTTP{a.dueno})
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	repo := pagossqlite.NuevoRepositorio(a.base).ConCifrador(cif)
	caja, sucursal, usuarioMP := "CAJA1", "1", "777"
	if err := a.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		_, err := repo.ConectarMP(t.Context(), tx, a.cuenta, pagosdominio.DatosCuentaCobro{MPUserID: &usuarioMP, MPStoreID: &sucursal,
			MPExternalPosID: &caja}, "APP-guion", a.rel.Ahora())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	a.repo = repo
	a.reiniciar()
	return a
}

// reiniciar arma de nuevo lo que vive en memoria, como al arrancar.
func (a *apiQR) reiniciar() {
	a.limite = pagos.NuevoControlLimiteMP()
	svcPagos := pagos.Nuevo(a.base, a.repo, nil, a.rel, auditoria.NuevoServicio(a.rel, a.base, pagos.Acciones()...)).
		ConOrdenesMP(a.mp).ConControlLimiteMP(a.limite)
	a.av = &avisosQR{}
	a.svc.ConCobrosIntegrados(integrados.Nuevo(svcPagos), a.limite, func() servicio.ConfigIntegrado {
		return servicio.ConfigIntegrado{QR: a.prende, Vencimiento: 10 * time.Minute}
	}, a.av)
}

func (a *apiQR) qr(resto string) string {
	return fmt.Sprintf("/api/clientes/%d/cobro-integrado%s", a.cliente, resto)
}

func (a *apiQR) abrir(clave string, monto int64) respuesta {
	return a.post(a.qr(""), fmt.Sprintf(`{"medio":"QR","clave_solicitud":%q,"monto_centavos":%d,"cuenta_cobro_id":%d}`, clave, monto, a.cuenta))
}

type cobroQRJSON struct {
	ID            int64  `json:"id"`
	Medio         string `json:"medio"`
	Estado        string `json:"estado"`
	Mensaje       string `json:"mensaje"`
	SinConexion   bool   `json:"sin_conexion"`
	Limitado      bool   `json:"limitado"`
	RevisarPago   bool   `json:"revisar_pago"`
	PasadoManual  bool   `json:"pasado_manual"`
	Tardio        string `json:"tardio"`
	PagoID        *int64 `json:"pago_id"`
	Saldo         int64  `json:"saldo_centavos"`
	ClienteNombre string `json:"cliente_nombre"`
	AnotadosA     []struct {
		PagoID        int64  `json:"pago_id"`
		ClienteNombre string `json:"cliente_nombre"`
	} `json:"anotados_a"`
	Resultado *struct {
		SaldoActual int64 `json:"saldo_actual_centavos"`
	} `json:"resultado"`
}

func leerQR(t *testing.T, r respuesta) cobroQRJSON {
	t.Helper()
	var e struct {
		Cobro *cobroQRJSON `json:"cobro"`
	}
	if err := json.Unmarshal(r.cuerpo, &e); err != nil || e.Cobro == nil {
		t.Fatalf("JSON %s: %v", r.cuerpo, err)
	}
	return *e.Cobro
}

func (a *apiQR) abierto(clave string, monto int64) cobroQRJSON {
	a.t.Helper()
	return leerQR(a.t, a.abrir(clave, monto).quiere(a.t, http.StatusCreated))
}

func (a *apiQR) actual() cobroQRJSON {
	a.t.Helper()
	return leerQR(a.t, a.get(a.qr("")).quiere(a.t, http.StatusOK))
}

func (a *apiQR) accion(id int64, que, cuerpo string) respuesta {
	return a.post(a.qr(fmt.Sprintf("/%d/%s", id, que)), cuerpo)
}

func (a *apiQR) vueltas(n int) {
	a.t.Helper()
	for range n {
		a.rel.Avanzar(2 * time.Second)
		if err := a.svc.VueltaCobrosIntegrados(a.t.Context()); err != nil {
			a.t.Fatal(err)
		}
	}
}

func (a *apiQR) numeros(quiero map[string]int) {
	a.t.Helper()
	for q, n := range quiero {
		if got := a.contar(q); got != n {
			a.t.Errorf("%s = %d; quiero %d", q, got, n)
		}
	}
}

const (
	nPagos     = `SELECT count(*) FROM pago`
	saldoCC    = `SELECT SUM(monto_centavos) FROM movimiento_cc`
	nFacturas  = `SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`
	nCajon     = `SELECT count(*) FROM outbox WHERE evento = 'CajonAperturaPedida'`
	nIntegrado = `SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_CC_INTEGRADO'`
	nTardio    = `SELECT count(*) FROM log_auditoria WHERE accion = 'PAGO_CC_TARDIO_RESUELTO'`
)

// HU-07 «Cobrar una deuda con el QR de la caja»: se registra solo, sin PIN ni cajón, y una sola vez.
func TestCobroQR_CobrarUnaDeuda(t *testing.T) {
	a := conQR(t)
	a.vueltas(1)
	c := a.abierto("q-1", 500_000)
	if c.Estado != "EsperandoPago" || c.Medio != "QR" || c.ClienteNombre != "Juan Pérez" || c.Saldo != 800_000 {
		t.Fatalf("cobro = %+v", c)
	}
	p := a.mp.pedidos
	if len(p) != 1 || p[0].ReferenciaExterna != fmt.Sprintf("cuenta-%d", c.ID) || p[0].ClaveIdempotencia == "" || p[0].ExternalPosID != "CAJA1" ||
		p[0].Vencimiento != 10*time.Minute {
		t.Fatalf("pedidos = %+v", p)
	}
	a.vueltas(1)
	a.numeros(map[string]int{nPagos: 0, saldoCC: 800_000})

	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(3)
	c = a.actual()
	if c.Estado != "Aprobado" || c.PagoID == nil || c.Saldo != 300_000 || c.Resultado == nil || c.Resultado.SaldoActual != 300_000 {
		t.Fatalf("cobro = %+v", c)
	}
	a.numeros(map[string]int{nPagos: 1, saldoCC: 300_000, nFacturas: 1, nCajon: 0, nIntegrado: 1,
		`SELECT count(*) FROM pago WHERE medio = 'QR' AND aprobado_manual = 0 AND autorizado_por IS NULL AND id_externo = 'mp:PAY-1'
			AND clave_solicitud = 'q-1'`: 1})
	consultas := a.mp.consultas
	a.vueltas(2)
	if a.mp.consultas != consultas {
		t.Error("resuelto, sigue saliendo a la red")
	}
	// Repetir el pedido o revisar de nuevo no cobra otra vez.
	if r := leerQR(t, a.abrir("q-1", 500_000).quiere(t, http.StatusOK)); r.ID != c.ID || r.Estado != "Aprobado" {
		t.Errorf("repetido = %+v", r)
	}
	a.accion(c.ID, "verificar", "").quiere(t, http.StatusOK)
	a.accion(c.ID, "cancelar", "").quiere(t, http.StatusOK)
	a.numeros(map[string]int{nPagos: 1, nFacturas: 1})
	if len(a.av.tipos) == 0 || a.av.tipos[len(a.av.tipos)-1] != servicio.AvisoCobroIntegrado+"{}" {
		t.Errorf("avisos = %v", a.av.tipos)
	}
}

func TestCobroQR_ClaveYCuentaOcupada(t *testing.T) {
	a := conQR(t)
	a.abierto("q-1", 500_000)
	a.abrir("q-1", 500_000).quiere(t, http.StatusOK)
	if c := a.abrir("q-1", 400_000).quiere(t, http.StatusConflict).codigoError(t); c != "clave_repetida" {
		t.Errorf("código = %s", c)
	}
	// La clave de un cobro sin resolver tampoco sirve para anotarlo a mano.
	manual := func(clave, medio string) respuesta {
		if medio == "EFECTIVO" {
			return a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":%q,"monto_centavos":100000}`, clave))
		}
		return a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":%q,"monto_centavos":500000,"medio":%q,"cuenta_cobro_id":%d}`, clave, medio, a.cuenta))
	}
	if c := manual("q-1", "QR").quiere(t, http.StatusConflict).codigoError(t); c != "clave_repetida" {
		t.Errorf("código = %s", c)
	}
	for _, m := range []string{"EFECTIVO", "QR"} {
		if c := manual("m-"+m, m).quiere(t, http.StatusConflict).codigoError(t); c != "cobro_en_curso" {
			t.Errorf("%s: código = %s", m, c)
		}
	}
	if c := a.abrir("q-2", 100_000).quiere(t, http.StatusConflict).codigoError(t); c != "cobro_en_curso" {
		t.Errorf("código = %s", c)
	}
	// Otro cliente en la misma cuenta: el QR de la caja es uno solo.
	otro := a.post("/api/clientes", `{"nombre":"Marta","limite_centavos":10000000,"saldo_inicial_centavos":100000}`).quiere(t, http.StatusCreated)
	var cli struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	_ = json.Unmarshal(otro.cuerpo, &cli)
	a.post(fmt.Sprintf("/api/clientes/%d/cobro-integrado", cli.Cliente.ID),
		fmt.Sprintf(`{"medio":"QR","clave_solicitud":"q-3","monto_centavos":100000,"cuenta_cobro_id":%d}`, a.cuenta)).
		quiereError(t, http.StatusConflict, "cobro_en_curso", "Esa cuenta está esperando otro cobro. Terminá ese primero.")
	a.numeros(map[string]int{nPagos: 0, `SELECT count(*) FROM intento_cobro_cc`: 1})
	if len(a.mp.pedidos) != 1 {
		t.Errorf("órdenes enviadas = %d; quiero 1", len(a.mp.pedidos))
	}
}

func TestCobroQR_CuentaConVentaEsperando(t *testing.T) {
	a := conQR(t)
	f := db.Fecha(a.rel.Ahora())
	for _, q := range []string{
		`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, total_bruto_centavos, total_final_centavos, created_at)
			SELECT 900, 900, id, usuario_id, 1, '` + f + `', 'EsperandoPago', 1000, 1000, '` + f + `' FROM caja_turno`,
		fmt.Sprintf(`INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference, estado, vence_en, imprimir, created_at)
			VALUES (900, 1, 'QR', %d, 1000, 'x', 'venta-900-1', 'EsperandoPago', '%s', 0, '%s')`, a.cuenta, f, f),
	} {
		if _, err := a.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	a.abrir("q-1", 500_000).quiereError(t, http.StatusConflict, "cobro_en_curso", "Esa cuenta está esperando otro cobro. Terminá ese primero.")
	a.numeros(map[string]int{`SELECT count(*) FROM intento_cobro_cc`: 0})
}

func TestCobroQR_Validaciones(t *testing.T) {
	a := conQR(t)
	for _, c := range []struct {
		cuerpo string
		estado int
		codigo string
	}{
		{`{"medio":"QR","monto_centavos":100,"cuenta_cobro_id":1}`, http.StatusBadRequest, "datos_invalidos"}, // sin clave
		{`{"medio":"EFECTIVO","clave_solicitud":"z","monto_centavos":100,"cuenta_cobro_id":1}`, http.StatusBadRequest, "datos_invalidos"},
		{`{"medio":"POINT","clave_solicitud":"z","monto_centavos":100,"cuenta_cobro_id":1}`, http.StatusConflict, "no_disponible"},
		{`{"medio":"QR","clave_solicitud":"z","monto_centavos":900000,"cuenta_cobro_id":1}`, http.StatusConflict, "abono_supera_deuda"},
		{`{"medio":"QR","clave_solicitud":"z","monto_centavos":0,"cuenta_cobro_id":1}`, http.StatusBadRequest, "datos_invalidos"},
	} {
		if got := a.post(a.qr(""), c.cuerpo).quiere(t, c.estado).codigoError(t); got != c.codigo {
			t.Errorf("%s: código = %s; quiero %s", c.cuerpo, got, c.codigo)
		}
	}
	a.prende = false
	if c := a.abrir("q", 100).quiere(t, http.StatusConflict).codigoError(t); c != "no_disponible" {
		t.Errorf("apagado: %s", c)
	}
	if len(a.mp.pedidos) != 0 || a.contar(`SELECT count(*) FROM intento_cobro_cc`) != 0 {
		t.Error("una validación fallida no manda ni guarda nada")
	}
	if r := a.get(a.qr("")).quiere(t, http.StatusOK); string(r.cuerpo) != `{"cobro":null}`+"\n" && string(r.cuerpo) != `{"cobro":null}` {
		t.Errorf("sin cobros = %s", r.cuerpo)
	}
}

// RN-09: el documento se pide al abrir; el tope y el receptor quedan congelados.
func TestCobroQR_Tope(t *testing.T) {
	a := conQRYTope(t, 400_000)
	if c := a.abrir("q-1", 500_000).quiere(t, http.StatusBadRequest).codigoError(t); c != contabilidaddominio.ErrFaltaReceptor.Codigo {
		t.Errorf("código = %s", c)
	}
	r := a.post(a.qr(""), fmt.Sprintf(`{"medio":"QR","clave_solicitud":"q-1","monto_centavos":500000,"cuenta_cobro_id":%d,
		"receptor":{"doc_tipo":96,"doc_nro":"30111222","condicion_iva":5}}`, a.cuenta)).quiere(t, http.StatusCreated)
	c := leerQR(t, r)
	a.svc.ConReceptorCC(func() dinero.Centavos { return 1 }, func(m, tope dinero.Centavos) bool { return tope > 0 && m >= tope },
		func(context.Context, db.Ejecutor, contabilidaddominio.ReceptorCC) error { return nil })
	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(1)
	a.numeros(map[string]int{nPagos: 1,
		`SELECT count(*) FROM movimiento_cc WHERE tipo = 'PAGO' AND receptor_doc_nro = '30111222'`:                                     1,
		`SELECT json_extract(payload_json, '$.tope_centavos') FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`:                   400_000,
		`SELECT count(*) FROM intento_cobro_cc WHERE receptor_doc_nro = '30111222' AND tope_centavos = 400000 AND pago_id IS NOT NULL`: 1})
}

// La respuesta se pierde: se repite el mismo pedido, con la misma clave y el mismo cuerpo, y nunca se cobra dos veces.
func TestCobroQR_RespuestaPerdidaYReinicio(t *testing.T) {
	a := conQR(t)
	a.mp.perderRespuesta = true
	c := a.abierto("q-1", 500_000)
	if c.Estado != "Creado" {
		t.Fatalf("estado = %s", c.Estado)
	}
	a.mp.perderRespuesta = false
	a.reiniciar()
	a.vueltas(1)
	if got := a.actual(); got.Estado != "EsperandoPago" {
		t.Fatalf("tras reiniciar = %+v", got)
	}
	if len(a.mp.pedidos) != 2 || a.mp.pedidos[0] != a.mp.pedidos[1] {
		t.Fatalf("el reenvío no es igual: %+v", a.mp.pedidos)
	}
	a.mp.poner(c.ID, "processed", 0)
	a.reiniciar()
	a.vueltas(2)
	a.reiniciar()
	a.vueltas(2)
	a.numeros(map[string]int{nPagos: 1, saldoCC: 300_000, nFacturas: 1})
}

func TestCobroQR_CancelarYVencer(t *testing.T) {
	t.Run("cancelar", func(t *testing.T) {
		a := conQR(t)
		c := a.abierto("q-1", 500_000)
		r := leerQR(t, a.accion(c.ID, "cancelar", "").quiere(t, http.StatusOK))
		if r.Estado != "Cancelado" || a.mp.cancelaciones != 1 || a.mp.consultas == 0 {
			t.Fatalf("cobro = %+v, cancelaciones %d, consultas %d", r, a.mp.cancelaciones, a.mp.consultas)
		}
		a.numeros(map[string]int{nPagos: 0, saldoCC: 800_000})
		n := a.abierto("q-2", 500_000)
		if n.ID == c.ID || a.mp.pedidos[0].ClaveIdempotencia == a.mp.pedidos[1].ClaveIdempotencia ||
			a.mp.pedidos[0].ReferenciaExterna == a.mp.pedidos[1].ReferenciaExterna {
			t.Error("el cobro siguiente tiene que llevar clave y referencia nuevas")
		}
	})
	t.Run("ya había pagado", func(t *testing.T) { // HU-07 «Cancelar cuando el cliente ya pagó»
		a := conQR(t)
		c := a.abierto("q-1", 500_000)
		a.mp.alCancelar = "processed"
		r := leerQR(t, a.accion(c.ID, "cancelar", "").quiere(t, http.StatusOK))
		if r.Estado != "Aprobado" || r.Saldo != 300_000 {
			t.Fatalf("cobro = %+v", r)
		}
		a.numeros(map[string]int{nPagos: 1, nFacturas: 1})
	})
	t.Run("venció", func(t *testing.T) {
		a := conQR(t)
		c := a.abierto("q-1", 500_000)
		a.mp.poner(c.ID, "expired", 0)
		a.vueltas(1)
		if r := a.actual(); r.Estado != "Vencido" || r.Mensaje != "El QR venció. No se cobró nada." || r.Saldo != 800_000 {
			t.Fatalf("cobro = %+v", r)
		}
	})
	t.Run("rechazado", func(t *testing.T) {
		a := conQR(t)
		c := a.abierto("q-1", 500_000)
		a.mp.poner(c.ID, "failed", 0)
		a.vueltas(1)
		if r := a.actual(); r.Estado != "Rechazado" || r.Mensaje != "Mercado Pago rechazó el pago. No se cobró nada." {
			t.Fatalf("cobro = %+v", r)
		}
	})
	t.Run("sigue pendiente vencida la orden", func(t *testing.T) {
		a := conQR(t)
		a.abierto("q-1", 500_000)
		a.rel.Avanzar(11 * time.Minute)
		a.vueltas(1)
		if r := a.actual(); r.Estado != "Cancelado" || a.mp.cancelaciones != 1 {
			t.Fatalf("cobro = %+v", r)
		}
	})
}

// La deuda bajó mientras se esperaba el pago: la plata ya entró, el resto queda a favor.
func TestCobroQR_LaDeudaBajo(t *testing.T) {
	a := conQR(t)
	c := a.abierto("q-1", 800_000)
	f := db.Fecha(a.rel.Ahora())
	if _, err := a.base.Escritor().ExecContext(t.Context(), `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		SELECT ?, id, usuario_id, 'AJUSTE', -300000, 0, ?, ? FROM caja_turno`, a.cliente, f, f); err != nil {
		t.Fatal(err)
	}
	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(1)
	if r := a.actual(); r.Estado != "Aprobado" || r.Saldo != -300_000 {
		t.Fatalf("cobro = %+v", r)
	}
	a.numeros(map[string]int{nPagos: 1})
}

func TestCobroQR_MontoDistinto(t *testing.T) {
	a := conQR(t)
	c := a.abierto("q-1", 500_000)
	a.mp.poner(c.ID, "processed", 123_400)
	a.vueltas(3)
	r := a.actual()
	if r.Estado != "Timeout" || !r.RevisarPago || !strings.Contains(r.Mensaje, "$1.234") {
		t.Fatalf("cobro = %+v", r)
	}
	for _, que := range []string{"verificar", "cancelar"} {
		if c := a.accion(c.ID, que, "").quiere(t, http.StatusConflict).codigoError(t); c != "pago_no_coincide" {
			t.Errorf("%s: %s", que, c)
		}
	}
	a.numeros(map[string]int{nPagos: 0, saldoCC: 800_000, `SELECT count(*) FROM log_auditoria WHERE accion = 'PAGO_QR_NO_COINCIDE'`: 1})
	// Pasado a mano, la plata que entró queda como pago sin anotar, por lo que entró de verdad.
	a.accion(c.ID, "manual", "").quiere(t, http.StatusOK)
	a.vueltas(1)
	if r := a.actual(); r.Tardio != "PENDIENTE" || !strings.Contains(r.Mensaje, "$1.234") {
		t.Fatalf("cobro = %+v", r)
	}
	a.accion(c.ID, "anotar", "").quiere(t, http.StatusOK)
	a.numeros(map[string]int{nPagos: 1, saldoCC: 800_000 - 123_400})
}

func TestCobroQR_LimiteYTokenRechazado(t *testing.T) {
	t.Run("429", func(t *testing.T) {
		a := conQR(t)
		c := a.abierto("q-1", 500_000)
		a.mp.fallar(&pagosdominio.LimiteMP{Espera: 20 * time.Second})
		a.vueltas(1)
		consultas := a.mp.consultas
		a.vueltas(5)
		if a.mp.consultas != consultas {
			t.Error("salió a la red durante la espera")
		}
		if r := a.actual(); !r.Limitado || r.SinConexion || r.Estado != "EsperandoPago" {
			t.Fatalf("cobro = %+v", r)
		}
		for _, que := range []string{"verificar", "cancelar"} {
			if c := a.accion(c.ID, que, "").quiere(t, http.StatusConflict).codigoError(t); c != "mp_limite" {
				t.Errorf("%s: %s", que, c)
			}
		}
		a.mp.fallar(nil)
		a.mp.poner(c.ID, "processed", 0)
		a.vueltas(8)
		a.numeros(map[string]int{nPagos: 1})
	})
	t.Run("token rechazado", func(t *testing.T) {
		a := conQR(t)
		c := a.abierto("q-1", 500_000)
		a.mp.fallar(pagosdominio.ErrMPTokenRechazado)
		a.vueltas(1)
		consultas := a.mp.consultas
		a.vueltas(5)
		if r := a.actual(); a.mp.consultas != consultas || !r.SinConexion || !strings.Contains(r.Mensaje, "Cuentas de cobro") {
			t.Fatalf("consultas %d → %d, cobro = %+v", consultas, a.mp.consultas, r)
		}
		a.mp.fallar(nil)
		a.mp.poner(c.ID, "processed", 0)
		a.vueltas(1)
		a.numeros(map[string]int{nPagos: 0})
		a.svc.CuentaReconectada(a.cuenta)
		a.vueltas(1)
		a.numeros(map[string]int{nPagos: 1})
	})
	t.Run("token rechazado hasta vencer", func(t *testing.T) {
		a := conQR(t)
		c := a.abierto("q-1", 500_000)
		a.mp.fallar(pagosdominio.ErrMPTokenRechazado)
		a.vueltas(1)
		a.rel.Avanzar(11 * time.Minute)
		a.vueltas(1)
		r := a.actual()
		if r.Estado != "Cancelado" || r.Mensaje != "No pudimos confirmar el cobro QR de $5.000: revisá en Mercado Pago." {
			t.Fatalf("cobro = %+v", r)
		}
		a.numeros(map[string]int{nPagos: 0, `SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_QR_SIN_CONFIRMAR'`: 1})
		avisos := func() int {
			return strings.Count(string(a.get("/api/clientes/cobros-integrados").quiere(t, http.StatusOK).cuerpo), `"id":`)
		}
		if avisos() != 1 {
			t.Fatal("falta el aviso de la caja")
		}
		a.accion(c.ID, "visto", "").quiere(t, http.StatusOK)
		a.accion(c.ID, "visto", "").quiere(t, http.StatusOK)
		if avisos() != 0 {
			t.Error("el aviso visto sigue")
		}
	})
	t.Run("rechazo al abrir", func(t *testing.T) {
		a := conQR(t)
		a.mp.fallar(pagosdominio.ErrOrdenMPRechazada)
		if r := a.abierto("q-1", 500_000); r.Estado != "Rechazado" || r.Mensaje != "Mercado Pago rechazó la orden." {
			t.Fatalf("cobro = %+v", r)
		}
	})
}

// pasadoAMano deja un cobro sin respuesta y pasado a modo Manual, con la orden ya cargada.
func pasadoAMano(t *testing.T, monto int64) (*apiQR, cobroQRJSON) {
	t.Helper()
	a := conQR(t)
	c := a.abierto("q-1", monto)
	if e := a.accion(c.ID, "manual", "").quiere(t, http.StatusConflict).codigoError(t); e != "mp_responde" {
		t.Fatalf("código = %s", e)
	}
	a.mp.fallar(pagosdominio.ErrMPSinConexion)
	a.vueltas(3)
	if r := a.actual(); !r.SinConexion {
		t.Fatalf("cobro = %+v", r)
	}
	for range 2 {
		if r := leerQR(t, a.accion(c.ID, "manual", "").quiere(t, http.StatusOK)); !r.PasadoManual || r.Estado != "Timeout" {
			t.Fatalf("cobro = %+v", r)
		}
	}
	a.numeros(map[string]int{`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_CC_PASADO_MANUAL'`: 1})
	return a, c
}

// CP «Pago tardío de un cobro de cuenta»: anotado a mano igual, se une.
func TestCobroQR_TardioSeUneALoAnotado(t *testing.T) {
	a, c := pasadoAMano(t, 500_000)
	manual := func(clave string, monto int64) {
		a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":%q,"monto_centavos":%d,"medio":"QR","cuenta_cobro_id":%d}`, clave, monto, a.cuenta)).
			quiere(t, http.StatusCreated)
	}
	manual("m-0", 100_000) // otro monto: no es ese
	manual("m-1", 500_000)
	a.mp.fallar(nil)
	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(2)
	if r := a.actual(); r.Estado != "Aprobado" || r.Tardio != "" || r.PagoID == nil {
		t.Fatalf("cobro = %+v", r)
	}
	a.numeros(map[string]int{nPagos: 2, saldoCC: 200_000, nFacturas: 2, nIntegrado: 1,
		`SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY-1' AND clave_solicitud = 'm-1' AND aprobado_manual = 1`: 1})
}

// RN-03, ADR 0126: un cobro anulado no es ese pago. Si se uniera, la plata quedaría en un cobro que ya no cuenta.
func TestCobroQR_TardioNoSeUneAUnoAnulado(t *testing.T) {
	a, c := pasadoAMano(t, 500_000)
	a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":"m-1","monto_centavos":500000,"medio":"QR","cuenta_cobro_id":%d}`, a.cuenta)).quiere(t, http.StatusCreated)
	// Su factura se descartó: sin eso no se anula.
	if _, err := a.base.Escritor().ExecContext(t.Context(), `UPDATE outbox SET estado = 'PROCESADO', procesado_en = created_at
		WHERE evento = 'CobroCCFacturacionPedida'`); err != nil {
		t.Fatal(err)
	}
	pago := a.contar(`SELECT id FROM pago WHERE clave_solicitud = 'm-1'`)
	a.post(fmt.Sprintf("%s/%d/anular", a.pagos(), pago), `{"motivo":"Cliente equivocado","clave_solicitud":"an-1","pin":"1234"}`).quiere(t, http.StatusCreated)
	a.mp.fallar(nil)
	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(2)
	if r := a.actual(); r.Estado != "Aprobado" || r.Tardio != "PENDIENTE" || r.PagoID != nil {
		t.Fatalf("cobro = %+v", r)
	}
	a.numeros(map[string]int{nPagos: 1, saldoCC: 800_000, nFacturas: 1, `SELECT count(*) FROM pago WHERE id_externo IS NOT NULL`: 0})
	if r := a.actual(); len(r.AnotadosA) != 0 {
		t.Errorf("anotados_a = %+v; el único cobro parecido está anulado", r.AnotadosA)
	}
}

// otroCliente crea un cliente que debe $5.000 y le anota a mano un cobro QR de monto; devuelve el cliente y el pago.
func (a *apiQR) otroCliente(t *testing.T, nombre, clave string, monto int64) (cliente, pago int64) {
	t.Helper()
	const f = "2026-01-01T00:00:00.000Z"
	for _, q := range []string{
		`INSERT INTO cliente (nombre, limite_centavos, created_at, updated_at) VALUES ('` + nombre + `', 1000000, '` + f + `', '` + f + `')`,
		`INSERT INTO movimiento_cc (cliente_id, tipo, monto_centavos, usuario_id, fecha_hora, created_at) SELECT max(id), 'SALDO_INICIAL', 500000, 1, '` + f + `', '` + f + `' FROM cliente`,
	} {
		if _, err := a.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	cliente = int64(a.contar(`SELECT max(id) FROM cliente`))
	a.post(fmt.Sprintf("/api/clientes/%d/pagos", cliente), fmt.Sprintf(`{"clave_solicitud":%q,"monto_centavos":%d,"medio":"QR","cuenta_cobro_id":%d}`, clave, monto, a.cuenta)).
		quiere(t, http.StatusCreated)
	return cliente, int64(a.contar(`SELECT id FROM pago WHERE clave_solicitud = '` + clave + `'`))
}

// RN-03 HU-07 CP-91 (propuesta 0139): el pago tardío era de otro cliente y ya se le cobró a mano. El aviso lo nombra y se une a ese
// cobro: ni un pago, ni una deuda, ni una factura de más.
func TestCobroQR_TardioSeUneAlDeOtroCliente(t *testing.T) {
	a, c := pasadoAMano(t, 500_000)
	a.mp.fallar(nil)
	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(2)
	unir := func(cuerpo string) respuesta { return a.accion(c.ID, "unir", cuerpo) }
	gomez, pago := a.otroCliente(t, "Gómez", "m-g", 500_000)
	_, lopez := a.otroCliente(t, "López", "m-l", 500_000)
	_, menos := a.otroCliente(t, "Otro monto", "m-x", 400_000)
	r := a.actual()
	if r.Tardio != "PENDIENTE" || len(r.AnotadosA) != 2 || r.AnotadosA[0].PagoID != pago || r.AnotadosA[0].ClienteNombre != "Gómez" || r.AnotadosA[1].PagoID != lopez {
		t.Fatalf("cobro = %+v", r)
	}
	antes := map[string]int{}
	for _, q := range []string{nPagos, saldoCC, nFacturas, `SELECT sum(monto_centavos) FROM movimiento_cc`, `SELECT count(*) FROM movimiento_cc`} {
		antes[q] = int(a.contar(q))
	}
	// Uno que no es igual, uno que no existe y un pedido vacío no unen nada.
	for _, cuerpo := range []string{fmt.Sprintf(`{"pago_id":%d}`, menos), `{"pago_id":9999}`} {
		unir(cuerpo).quiereError(t, http.StatusConflict, "pago_no_coincide", "Ese cobro ya no coincide con este pago. Fijate de nuevo.")
	}
	unir("").quiereError(t, http.StatusBadRequest, "datos_invalidos", "Elegí a qué cobro corresponde.")
	for range 2 { // repetir no cambia nada
		unir(fmt.Sprintf(`{"pago_id":%d}`, pago)).quiere(t, http.StatusOK)
	}
	unir(fmt.Sprintf(`{"pago_id":%d}`, lopez)).quiereError(t, http.StatusConflict, "pago_resuelto", "Ese pago ya se resolvió.")
	// Otra caja con el aviso viejo: no contesta que se anotó en la cuenta de Pérez.
	a.accion(c.ID, "anotar", "").quiereError(t, http.StatusConflict, "pago_resuelto", "Ese pago ya se resolvió.")
	// Al primer cliente no se le cobró nada: su último cobro no muestra el resultado de Gómez.
	if r := a.actual(); r.Tardio != "ANOTADO" || r.PagoID == nil || *r.PagoID != pago || r.Resultado != nil || len(r.AnotadosA) != 0 {
		t.Fatalf("unido = %+v", r)
	}
	if l := a.get("/api/clientes/cobros-integrados").quiere(t, http.StatusOK); strings.Contains(string(l.cuerpo), "PENDIENTE") {
		t.Errorf("el aviso sigue en la caja: %s", l.cuerpo)
	}
	antes[fmt.Sprintf(`SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY-1' AND id = %d`, pago)] = 1
	antes[`SELECT count(*) FROM pago WHERE id_externo IS NOT NULL`] = 1
	antes[fmt.Sprintf(`SELECT count(*) FROM log_auditoria WHERE accion = 'PAGO_CC_TARDIO_RESUELTO' AND json_extract(detalle_json, '$.unido') = 1
		AND json_extract(detalle_json, '$.cliente_del_pago_id') = %d`, gomez)] = 1
	a.numeros(antes)
}

// Los anteriores al pase y los de otra forma no son ese pago.
func TestCobroQR_TardioNoSeUneACualquiera(t *testing.T) {
	a := conQR(t)
	a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":"antes","monto_centavos":200000,"medio":"QR","cuenta_cobro_id":%d}`, a.cuenta)).quiere(t, http.StatusCreated)
	a.rel.Avanzar(time.Second)
	c := a.abierto("q-1", 200_000)
	a.mp.fallar(pagosdominio.ErrMPSinConexion)
	a.vueltas(3)
	a.accion(c.ID, "manual", "").quiere(t, http.StatusOK)
	a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":"transf","monto_centavos":200000,"medio":"TRANSFERENCIA","cuenta_cobro_id":%d}`, a.cuenta)).quiere(t, http.StatusCreated)
	a.mp.fallar(nil)
	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(1)
	if r := a.actual(); r.Tardio != "PENDIENTE" {
		t.Fatalf("cobro = %+v", r)
	}
	a.numeros(map[string]int{nPagos: 2, `SELECT count(*) FROM pago WHERE id_externo IS NOT NULL`: 0})
}

// HU-07 «Un pago que llega tarde y nadie anotó».
func TestCobroQR_TardioSinAnotar(t *testing.T) {
	preparar := func(t *testing.T) (*apiQR, cobroQRJSON) {
		a, c := pasadoAMano(t, 500_000)
		a.mp.fallar(nil)
		a.mp.poner(c.ID, "processed", 0)
		a.vueltas(2)
		r := a.actual()
		if r.Estado != "Aprobado" || r.Tardio != "PENDIENTE" || r.Mensaje != "Entró un pago QR de $5.000 de Juan Pérez sin anotar." {
			t.Fatalf("cobro = %+v", r)
		}
		a.numeros(map[string]int{nPagos: 0, saldoCC: 800_000, nFacturas: 0})
		a.reiniciar()
		if l := string(a.get("/api/clientes/cobros-integrados").quiere(t, http.StatusOK).cuerpo); !strings.Contains(l, `"tardio":"PENDIENTE"`) {
			t.Fatalf("lista = %s", l)
		}
		return a, r
	}
	t.Run("anotarlo", func(t *testing.T) {
		a, c := preparar(t)
		for range 2 {
			if r := leerQR(t, a.accion(c.ID, "anotar", "").quiere(t, http.StatusOK)); r.Tardio != "ANOTADO" || r.Saldo != 300_000 || r.PagoID == nil {
				t.Fatalf("cobro = %+v", r)
			}
		}
		if e := a.accion(c.ID, "devuelto", "").quiere(t, http.StatusConflict).codigoError(t); e != "pago_resuelto" {
			t.Errorf("código = %s", e)
		}
		a.numeros(map[string]int{nPagos: 1, nFacturas: 1, nTardio: 1, `SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY-1'`: 1})
	})
	t.Run("devuelto", func(t *testing.T) {
		a, c := preparar(t)
		for range 2 {
			if r := leerQR(t, a.accion(c.ID, "devuelto", "").quiere(t, http.StatusOK)); r.Tardio != "DEVUELTO" || r.Saldo != 800_000 {
				t.Fatalf("cobro = %+v", r)
			}
		}
		if e := a.accion(c.ID, "anotar", "").quiere(t, http.StatusConflict).codigoError(t); e != "pago_resuelto" {
			t.Errorf("código = %s", e)
		}
		a.numeros(map[string]int{nPagos: 0, nFacturas: 0, nTardio: 1})
	})
	t.Run("lo anotó a mano después del aviso", func(t *testing.T) {
		a, c := preparar(t)
		a.h = comoCajero(a.h, a.dueno)
		manual := func(clave, medio string, monto, estado int) {
			a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":%q,"monto_centavos":%d,"medio":%q,"cuenta_cobro_id":%d,"pin":"1234"}`, clave, monto, medio, a.cuenta)).
				quiere(t, estado)
		}
		// Otro monto u otro medio no son ese pago.
		manual("m-0", "QR", 100_000, http.StatusCreated)
		manual("m-t", "TRANSFERENCIA", 500_000, http.StatusCreated)
		if r := a.actual(); r.Tardio != "PENDIENTE" {
			t.Fatalf("cobro = %+v", r)
		}
		a.av.tipos = nil
		a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":"m-1","monto_centavos":500000,"medio":"QR","cuenta_cobro_id":%d,"a_favor":true,"pin":"1234"}`, a.cuenta)).
			quiere(t, http.StatusCreated)
		// Queda unido solo: el aviso se va y no se puede marcar devuelto un pago que ya está en la cuenta.
		if r := a.actual(); r.Tardio != "ANOTADO" || r.PagoID == nil {
			t.Fatalf("cobro = %+v", r)
		}
		if !slices.Contains(a.av.tipos, servicio.AvisoCobroIntegrado+"{}") {
			t.Errorf("avisos = %v", a.av.tipos)
		}
		if l := string(a.get("/api/clientes/cobros-integrados").quiere(t, http.StatusOK).cuerpo); strings.Contains(l, `"id":`) {
			t.Errorf("lista = %s", l)
		}
		if e := a.accion(c.ID, "devuelto", `{"pin":"1234"}`).quiere(t, http.StatusConflict).codigoError(t); e != "pago_resuelto" {
			t.Errorf("código = %s", e)
		}
		a.accion(c.ID, "anotar", `{"pin":"1234"}`).quiere(t, http.StatusOK)
		a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":"m-1","monto_centavos":500000,"medio":"QR","cuenta_cobro_id":%d,"a_favor":true,"pin":"1234"}`, a.cuenta)).
			quiere(t, http.StatusOK)
		a.numeros(map[string]int{nPagos: 3, saldoCC: -300_000, nFacturas: 3, nTardio: 1,
			`SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY-1' AND clave_solicitud = 'm-1' AND aprobado_manual = 1`: 1,
			`SELECT count(*) FROM log_auditoria WHERE accion = 'PAGO_CC_TARDIO_RESUELTO' AND autorizado_por IS NOT NULL
				AND json_extract(detalle_json, '$.unido') = 1 AND json_extract(detalle_json, '$.decision') = 'ANOTADO'`: 1})
	})
	t.Run("con un Cajero pide PIN", func(t *testing.T) {
		a, c := preparar(t)
		a.h = comoCajero(a.h, a.dueno)
		for que, cuerpo := range map[string]string{"anotar": "", "devuelto": "", "unir": `{"pago_id":1}`} {
			a.accion(c.ID, que, cuerpo).quiereError(t, http.StatusConflict, "pin_requerido", "Ingresá el PIN del Dueño para resolver este pago.")
		}
		a.accion(c.ID, "anotar", `{"pin":"9999"}`).quiere(t, http.StatusForbidden)
		a.accion(c.ID, "anotar", `{"pin":"1234"}`).quiere(t, http.StatusOK)
		a.numeros(map[string]int{nPagos: 1, `SELECT count(*) FROM log_auditoria WHERE accion = 'PAGO_CC_TARDIO_RESUELTO' AND autorizado_por IS NOT NULL`: 1})
	})
	t.Run("sin caja abierta espera", func(t *testing.T) {
		a, c := preparar(t)
		a.cerrarCaja(t)
		if e := a.accion(c.ID, "anotar", "").quiere(t, http.StatusConflict).codigoError(t); e != "sin_turno" {
			t.Errorf("código = %s", e)
		}
		a.numeros(map[string]int{nPagos: 0})
	})
}

func conCaja(t *testing.T) context.Context { return sesion.ConDispositivo(t.Context(), cajaPC) }

func (a *apiQR) cerrarCaja(t *testing.T) {
	t.Helper()
	p, err := a.svc.PreviaZ(conCaja(t), 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.svc.CerrarZ(conCaja(t), 0, p.EsperadoCentavos); err != nil {
		t.Fatal(err)
	}
}

// RF-20: no se cierra la caja con un cobro de cuenta esperando el pago; pasado a mano, sí.
func TestCobroQR_CierreZ(t *testing.T) {
	a := conQR(t)
	c := a.abierto("q-1", 500_000)
	p, err := a.svc.PreviaZ(conCaja(t), 0)
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.svc.CerrarZ(conCaja(t), 0, p.EsperadoCentavos)
	if e, ok := err.(*contabilidaddominio.Error); !ok || e.Codigo != "cobro_cuenta_en_curso" || !strings.Contains(e.Mensaje, "Juan Pérez") {
		t.Fatalf("cierre = %v", err)
	}
	a.mp.fallar(pagosdominio.ErrMPSinConexion)
	a.vueltas(3)
	a.accion(c.ID, "manual", "").quiere(t, http.StatusOK)
	a.cerrarCaja(t)
	// Sin caja abierta el pago espera al próximo turno.
	a.mp.fallar(nil)
	a.mp.poner(c.ID, "processed", 0)
	a.vueltas(1)
	if r := a.actual(); r.Tardio != "PENDIENTE" {
		t.Fatalf("cobro = %+v", r)
	}
}

// Una espera de transferencia del mismo cliente y un cobro con QR no conviven.
func TestCobroQR_YEsperaDeTransferencia(t *testing.T) {
	a := conQR(t)
	a.svc.ConTransferencias(&transfFalsas{a: a.apiDigital}, a.limite, func() servicio.ConfigTransferencia {
		return servicio.ConfigTransferencia{Integrado: true, Antes: 3 * time.Minute, Despues: 5 * time.Minute}
	})
	a.esperar("e-1", 500_000).quiere(t, http.StatusCreated)
	if e := a.abrir("q-1", 500_000).quiere(t, http.StatusConflict).codigoError(t); e != "espera_abierta" {
		t.Errorf("código = %s", e)
	}
	if e := a.abrir("e-1", 500_000).quiere(t, http.StatusConflict).codigoError(t); e != "clave_repetida" {
		t.Errorf("código = %s", e)
	}
	a.rel.Avanzar(6 * time.Minute)
	a.abierto("q-1", 500_000)
	if n := a.contar(`SELECT count(*) FROM espera_transferencia_cc WHERE estado = 'EsperandoPago'`); n != 0 {
		t.Error("la espera vencida sigue abierta")
	}
	if e := a.esperar("e-2", 500_000).quiere(t, http.StatusConflict).codigoError(t); e != "cobro_en_curso" {
		t.Errorf("código = %s", e)
	}
	if e := a.esperar("q-1", 500_000).quiere(t, http.StatusConflict).codigoError(t); e != "clave_repetida" {
		t.Errorf("código = %s", e)
	}
}

// Dos toques, el poller y el «Revisar ahora» a la vez registran un solo cobro.
func TestCobroQR_ALaVez(t *testing.T) {
	a := conQR(t)
	var wg sync.WaitGroup
	estados := make([]int, 4)
	for i := range estados {
		wg.Add(1)
		go func() { defer wg.Done(); estados[i] = a.abrir("q-1", 500_000).codigo }()
	}
	wg.Wait()
	slices.Sort(estados)
	if !slices.Equal(estados, []int{200, 200, 200, 201}) {
		t.Fatalf("estados = %v", estados)
	}
	c := a.actual()
	a.mp.poner(c.ID, "processed", 0)
	for range 3 {
		wg.Add(2)
		go func() { defer wg.Done(); _ = a.svc.VueltaCobrosIntegrados(t.Context()) }()
		go func() { defer wg.Done(); a.accion(c.ID, "verificar", "") }()
	}
	wg.Wait()
	a.numeros(map[string]int{nPagos: 1, nFacturas: 1, saldoCC: 300_000, `SELECT count(*) FROM intento_cobro_cc`: 1})
	if len(a.mp.pedidos) != 1 {
		t.Errorf("órdenes = %d", len(a.mp.pedidos))
	}
}
