// T-PC4-02 tanda 3: atribución al operador, PIN con el Dueño verificado, cobro
// manual del Cajero y 429 en los módulos (RF-32, RF-77, RN-21, HU-03 @PC-4, CP-20).
package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

const codigoOperador = "7791234000011"

// ticketConItems escanea n veces el producto de la prueba.
func (c cajaOperador) ticketConItems(n int) {
	c.t.Helper()
	for i := 0; i < n; i++ {
		if s, b := c.post("/api/caja/ticket/escanear", map[string]any{"codigo": codigoOperador, "origen": "lector", "multiplicador": 1}); s != http.StatusOK {
			c.t.Fatalf("escanear = %d %s", s, b)
		}
	}
}

func (c cajaOperador) conTurnoYProducto() {
	c.t.Helper()
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		c.t.Fatalf("apertura = %d %s", s, b)
	}
	sembrarNormalPorAPI(c.t, c.clienteAPI, "Yerba OP", 300_000, codigoOperador, 1, nil)
}

func (c cajaOperador) itemsDelTicket() int {
	c.t.Helper()
	s, b := c.pedir("GET", "/api/caja/ticket", nil, nil)
	if s != http.StatusOK {
		c.t.Fatalf("GET ticket = %d %s", s, b)
	}
	var r struct {
		Venta *struct {
			Items []struct {
				Cantidad int64 `json:"cantidad_milesimas"`
			} `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.Venta == nil {
		c.t.Fatalf("ticket = %s (%v)", b, err)
	}
	var total int64
	for _, it := range r.Venta.Items {
		total += it.Cantidad
	}
	return int(total / 1000)
}

// HU-03 @PC-4 «Cambiar operador sin perder el ticket».
func TestOperadorModulos_CambiarOperadorConservaTicket(t *testing.T) {
	c := arrancarOperador(t)
	c.conTurnoYProducto()
	c.ticketConItems(4)
	c.cajeroEnCaja()
	if n := c.itemsDelTicket(); n != 4 {
		t.Fatalf("tras U el ticket tiene %d ítems; quiero 4", n)
	}
	s, b := c.post("/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 1_200_000, "efectivo_recibido_centavos": 1_200_000}},
	})
	if s != http.StatusOK {
		t.Fatalf("cobrar como Cajero = %d %s", s, b)
	}
}

// HU-03 @PC-4 «Acción sensible bloqueada para Cajero» + CP-20: D, G y devolución
// piden el PIN del Dueño; la auditoría lleva al Cajero y al Dueño como autorizante.
func TestOperadorModulos_AccionesSensiblesDelCajero(t *testing.T) {
	c := arrancarOperador(t)
	c.conTurnoYProducto()
	c.ticketConItems(1)
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 300_000, "efectivo_recibido_centavos": 300_000}},
	}); s != http.StatusOK {
		t.Fatalf("venta previa = %d %s", s, b)
	}
	var venta struct {
		Venta struct {
			ID int64 `json:"id"`
		} `json:"venta"`
	}
	_, b := c.pedir("GET", "/api/ventas", nil, nil)
	_ = b
	ana := c.cajeroEnCaja()
	c.ticketConItems(1)

	desc := map[string]any{"tipo": "DESCUENTO", "alcance": "TOTAL", "modo": "IMPORTE", "valor": 20_000, "descripcion": "Desc"}
	if s, b := c.post("/api/caja/ticket/ajustes", desc); s != http.StatusConflict || codigoDe(b) != "pin_requerido" {
		t.Fatalf("D sin PIN = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/cajon/abrir", map[string]any{}); s != http.StatusConflict || codigoDe(b) != "pin_requerido" {
		t.Fatalf("G sin PIN = %d %s", s, b)
	}
	desc["pin"] = pinBueno
	if s, b := c.post("/api/caja/ticket/ajustes", desc); s != http.StatusOK {
		t.Fatalf("D con PIN = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/cajon/abrir", map[string]any{"pin": pinBueno}); s != http.StatusOK && s != http.StatusAccepted && s != http.StatusNoContent {
		t.Fatalf("G con PIN = %d %s", s, b)
	}
	_ = venta

	base := abrirBase(t, c.dir)
	defer func() { _ = base.Cerrar() }()
	for _, accion := range []string{"DESCUENTO_MANUAL", "CAJON_ABIERTO"} {
		var usuario int64
		var aut sql.NullInt64
		err := base.Lector().QueryRowContext(t.Context(),
			"SELECT usuario_id, autorizado_por FROM log_auditoria WHERE accion = ? ORDER BY id DESC LIMIT 1", accion).Scan(&usuario, &aut)
		if err != nil {
			t.Fatalf("%s: %v", accion, err)
		}
		if usuario != ana || !aut.Valid || aut.Int64 == ana {
			t.Errorf("%s: usuario=%d autorizado_por=%v; quiero Ana (%d) y el Dueño", accion, usuario, aut, ana)
		}
	}
}

// RN-21: con el Dueño verificado ninguna acción pide PIN y la auditoría igual lo registra como autorizante.
func TestOperadorModulos_DuenoVerificadoNoPidePIN(t *testing.T) {
	c := arrancarOperador(t)
	c.conTurnoYProducto()
	c.ticketConItems(1)
	desc := map[string]any{"tipo": "DESCUENTO", "alcance": "TOTAL", "modo": "IMPORTE", "valor": 10_000, "descripcion": "Desc"}
	if s, b := c.post("/api/caja/ticket/ajustes", desc); s != http.StatusConflict {
		t.Fatalf("Dueño sin verificar, D sin PIN = %d %s", s, b)
	}
	_, b := c.pedir("GET", "/api/operador", nil, nil)
	var o struct {
		Operador struct {
			ID int64 `json:"usuario_id"`
		} `json:"operador"`
	}
	_ = json.Unmarshal(b, &o)
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": o.Operador.ID, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("verificar = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/ticket/ajustes", desc); s != http.StatusOK {
		t.Fatalf("Dueño verificado, D sin PIN = %d %s", s, b)
	}
	if s, b := c.post("/api/configuracion/pin-dueno", map[string]any{"pin_actual": "", "pin_nuevo": "4455"}); s == http.StatusOK || s == http.StatusNoContent {
		t.Fatalf("cambiar el PIN del Dueño sin PIN no puede andar: %d %s", s, b)
	}
}

// RN-21 supuesto 11: 5 PIN malos de un Cajero lo bloquean a él y el 6.º recibe 429 en cualquier módulo.
func TestOperadorModulos_BloqueoDelCajero429(t *testing.T) {
	c := arrancarOperador(t)
	c.conTurnoYProducto()
	c.cajeroEnCaja()
	c.ticketConItems(1)
	desc := map[string]any{"tipo": "DESCUENTO", "alcance": "TOTAL", "modo": "IMPORTE", "valor": 10_000, "descripcion": "Desc", "pin": pinMalo}
	for i := 0; i < 5; i++ {
		c.post("/api/caja/ticket/ajustes", desc)
	}
	desc["pin"] = pinBueno
	if s, b := c.post("/api/caja/ticket/ajustes", desc); s != http.StatusTooManyRequests || codigoDe(b) != "pin_bloqueado" {
		t.Fatalf("pos: bloqueado = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/cajon/abrir", map[string]any{"pin": pinBueno}); s != http.StatusTooManyRequests || codigoDe(b) != "pin_bloqueado" {
		t.Fatalf("cajón: bloqueado = %d %s", s, b)
	}
	if s, b := c.post("/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "X", "pin": pinBueno}); s != http.StatusForbidden || strings.Contains(string(b), "pin_bloqueado") {
		t.Fatalf("fiscal vedado al Cajero = %d %s", s, b)
	}
}

// RF-77: un Cajero que confirma a mano un cobro digital necesita el PIN del Dueño; el Dueño no.
func TestOperadorModulos_CobroManualDelCajeroPidePIN(t *testing.T) {
	c := arrancarOperador(t)
	c.conTurnoYProducto()
	// El alta de CUIT y cuenta es del Dueño: se hace antes de pasar a Cajero.
	if s, b := c.post("/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cuit = %d %s", s, b)
	}
	s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "MP", "admite_qr": true, "pin": pinBueno})
	var alta struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &alta) != nil {
		t.Fatalf("cuenta = %d %s", s, b)
	}
	ana := c.cajeroEnCaja()
	c.ticketConItems(1)
	pagos := func(pin string) map[string]any {
		m := map[string]any{"pagos": []map[string]any{{"medio": "QR", "monto_centavos": 300_000, "cuenta_cobro_id": alta.Cuenta.ID}}}
		if pin != "" {
			m["pin"] = pin
		}
		return m
	}
	if s, b := c.post("/api/caja/ticket/cobrar", pagos("")); s != http.StatusConflict || codigoDe(b) != "pin_requerido" {
		t.Fatalf("QR manual de Cajero sin PIN = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/ticket/cobrar", pagos(pinMalo)); s != http.StatusForbidden {
		t.Fatalf("QR manual con PIN malo = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/ticket/cobrar", pagos(pinBueno)); s != http.StatusOK {
		t.Fatalf("QR manual con PIN del Dueño = %d %s", s, b)
	}
	base := abrirBase(t, c.dir)
	defer func() { _ = base.Cerrar() }()
	var usuario int64
	var aut sql.NullInt64
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT usuario_id, autorizado_por FROM log_auditoria WHERE accion = 'COBRO_DIGITAL_MANUAL' ORDER BY id DESC LIMIT 1").Scan(&usuario, &aut); err != nil {
		t.Fatal(err)
	}
	if usuario != ana || !aut.Valid || aut.Int64 == ana {
		t.Errorf("COBRO_DIGITAL_MANUAL: usuario=%d autorizado_por=%v; quiero Ana y el Dueño", usuario, aut)
	}
}

// RF-32 / RN-21: la reimpresión (P) queda a nombre del Cajero que la pidió, no del Dueño.
func TestOperadorModulos_ReimpresionALaVozDelCajero(t *testing.T) {
	c := arrancarOperador(t)
	c.conTurnoYProducto()
	c.ticketConItems(1)
	ana := c.cajeroEnCaja()
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 300_000, "efectivo_recibido_centavos": 300_000}},
	}); s != http.StatusOK {
		t.Fatalf("cobrar = %d %s", s, b)
	}
	for range 2 { // el primer pedido es el ticket original; la reimpresión es el segundo
		if s, b := c.post("/api/caja/ticket/reimprimir-ultimo", map[string]any{}); s != http.StatusAccepted {
			t.Fatalf("reimprimir = %d %s", s, b)
		}
	}
	base := abrirBase(t, c.dir)
	defer func() { _ = base.Cerrar() }()
	var usuario int64
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT usuario_id FROM log_auditoria WHERE accion = 'TICKET_REIMPRESO' ORDER BY id DESC LIMIT 1").Scan(&usuario); err != nil {
		t.Fatal(err)
	}
	if usuario != ana {
		t.Errorf("TICKET_REIMPRESO a nombre de %d; quiero Ana (%d)", usuario, ana)
	}
}

// RN-21 / RF-26: un Cajero no sube el límite de fiado sin el PIN del Dueño, y queda auditado (H3 de PC-4).
func TestOperadorModulos_LimiteFiadoDelCajeroPidePIN(t *testing.T) {
	c := arrancarOperador(t)
	sD, bD := c.post("/api/clientes", map[string]any{"nombre": "Cli Límite", "limite_centavos": 100_000})
	var cli struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	if sD != http.StatusCreated || json.Unmarshal(bD, &cli) != nil {
		t.Fatalf("alta del Dueño = %d %s", sD, bD)
	}
	ana := c.cajeroEnCaja()
	ruta := "/api/clientes/" + strconv.FormatInt(cli.Cliente.ID, 10)
	cuerpo := func(limite int64, pin string) map[string]any {
		m := map[string]any{"nombre": "Cli Límite", "limite_centavos": limite}
		if pin != "" {
			m["pin"] = pin
		}
		return m
	}
	if s, b := c.pedir("PUT", ruta, cuerpo(900_000, ""), nil); s != http.StatusConflict || codigoDe(b) != "pin_requerido" {
		t.Fatalf("subir el límite sin PIN = %d %s", s, b)
	}
	if s, b := c.pedir("PUT", ruta, cuerpo(900_000, pinMalo), nil); s != http.StatusForbidden {
		t.Fatalf("subir el límite con PIN malo = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/clientes", cuerpo(500_000, ""), nil); s != http.StatusConflict || codigoDe(b) != "pin_requerido" {
		t.Fatalf("alta con límite sin PIN = %d %s", s, b)
	}
	// Sin cambiar el límite no pide PIN.
	if s, b := c.pedir("PUT", ruta, cuerpo(100_000, ""), nil); s != http.StatusOK {
		t.Fatalf("editar sin cambiar el límite = %d %s", s, b)
	}
	if s, b := c.pedir("PUT", ruta, cuerpo(900_000, pinBueno), nil); s != http.StatusOK {
		t.Fatalf("subir el límite con PIN del Dueño = %d %s", s, b)
	}
	base := abrirBase(t, c.dir)
	defer func() { _ = base.Cerrar() }()
	var usuario int64
	var aut sql.NullInt64
	var n int
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = 'LIMITE_FIADO_CAMBIADO'").Scan(&n); err != nil || n != 1 {
		t.Fatalf("auditorías LIMITE_FIADO_CAMBIADO = %d (%v); quiero 1 (solo la suba del Cajero)", n, err)
	}
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT usuario_id, autorizado_por FROM log_auditoria WHERE accion = 'LIMITE_FIADO_CAMBIADO' ORDER BY id DESC LIMIT 1").Scan(&usuario, &aut); err != nil {
		t.Fatal(err)
	}
	if usuario != ana || !aut.Valid || aut.Int64 == ana {
		t.Errorf("LIMITE_FIADO_CAMBIADO: usuario=%d autorizado_por=%v; quiero Ana y el Dueño", usuario, aut)
	}
}

// RF-32, RF-92: el Cajero elige un proveedor de la lista sin ver cómo pasa los precios.
func TestOperadorModulos_ProveedoresSinImpuestosParaElCajero(t *testing.T) {
	c := arrancarOperador(t)
	if s, b := c.post("/api/proveedores", map[string]any{"nombre": "Distribuidora OP", "cuit": nil, "telefono": nil, "contacto": nil, "dias_visita": nil,
		"notas": nil, "costo_sin_impuestos": true, "iva_pb": 1050, "otros_impuestos_pb": 300, "pedido_minimo_centavos": 5_000_000}); s != http.StatusCreated {
		t.Fatalf("alta = %d %s", s, b)
	}
	campos := []string{"costo_sin_impuestos", "iva_pb", "otros_impuestos_pb", "pedido_minimo_centavos"}
	leer := func() map[string]any {
		s, b := c.pedir("GET", "/api/proveedores", nil, nil)
		var l []map[string]any
		if err := json.Unmarshal(b, &l); s != http.StatusOK || err != nil || len(l) != 1 || l[0]["nombre"] != "Distribuidora OP" {
			t.Fatalf("lista = %d %s (%v)", s, b, err)
		}
		return l[0]
	}
	for _, k := range campos {
		if leer()[k] == nil {
			t.Errorf("Dueño: falta %s", k)
		}
	}
	c.cajeroEnCaja()
	for _, k := range campos {
		if v := leer()[k]; v != nil {
			t.Errorf("Cajero: ve %s = %v", k, v)
		}
	}
}
