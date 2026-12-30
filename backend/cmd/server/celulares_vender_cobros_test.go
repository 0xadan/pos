// T-AND1-02, tanda 4 (RN-03, CP-21, RF-77, R4; ajustes 3 y 7): cuenta ocupada, cobro en espera, transferencia a mano y
// fiado con PIN desde el celular. Siempre con el Mercado Pago falso: «TEST-qr-vence-» y «TEST-transf-nada-» no pagan.
package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func pedidoIntegrado(v ventaHTTP, cuenta int64) map[string]any {
	return map[string]any{"venta_id": v.ID, "total_centavos": v.TotalFinalCentavos, "cuenta_cobro_id": cuenta,
		"monto_centavos": v.TotalFinalCentavos, "imprimir": true}
}

const abiertosSQL = "SELECT count(*) FROM intento_cobro WHERE estado IN ('Creado','EsperandoPago','Timeout')"

func TestCelular_CuentaOcupada_CP21(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("qr", "TEST-qr-vence-cel-1")
	if s, b := p.post("/api/caja/ticket/escanear", map[string]any{"codigo": codigoVenta, "origen": "lector", "multiplicador": 1}); s != http.StatusOK {
		t.Fatalf("escanear en la PC = %d %s", s, b)
	}
	if s, b := p.post("/api/caja/ticket/cobro-qr", map[string]any{"cuenta_cobro_id": cuenta, "monto_centavos": precioVenta, "imprimir": false}); s != http.StatusOK {
		t.Fatalf("QR de la PC = %d %s", s, b)
	}
	venta := p.anaTel.escanear(1)
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-qr", pedidoIntegrado(venta, cuenta))
	quiereError(t, "QR del celular con la cuenta ocupada", s, b, http.StatusConflict, "cobro_en_curso", "")
	if n := consultar(t, p.dir, abiertosSQL); n != 1 {
		t.Errorf("intentos abiertos = %d; quiero 1", n)
	}
	if e := p.anaTel.estadoVenta(venta.ID); e.Estado != "EnCurso" {
		t.Errorf("la venta del celular quedó %s", e.Estado)
	}

	// Al revés: con la cuenta libre la toma el celular, y la PC no puede.
	if s, b := p.post("/api/caja/ticket/cobro-qr/cancelar", map[string]any{}); s != http.StatusOK {
		t.Fatalf("cancelar el de la PC = %d %s", s, b)
	}
	if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-qr", pedidoIntegrado(venta, cuenta)); s != http.StatusOK {
		t.Fatalf("QR del celular = %d %s", s, b)
	}
	s, b = p.post("/api/caja/ticket/cobro-qr", map[string]any{"cuenta_cobro_id": cuenta, "monto_centavos": precioVenta, "imprimir": false})
	quiereError(t, "QR de la PC con la cuenta del celular", s, b, http.StatusConflict, "cobro_en_curso", "")
	if n := consultar(t, p.dir, abiertosSQL); n != 1 {
		t.Errorf("intentos abiertos = %d; quiero 1", n)
	}
}

func TestCelular_QREnEspera(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("qr", "TEST-qr-vence-cel-2")
	venta := p.anaTel.escanear(1)

	parcial := pedidoIntegrado(venta, cuenta)
	parcial["monto_centavos"] = precioVenta - 100_000
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-qr", parcial)
	quiereError(t, "QR por una parte", s, b, http.StatusConflict, "un_solo_medio", "")
	for _, falta := range []string{"venta_id", "total_centavos"} {
		sin := pedidoIntegrado(venta, cuenta)
		delete(sin, falta)
		if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-qr", sin); s != http.StatusBadRequest && s != http.StatusConflict {
			t.Errorf("sin %s = %d %s", falta, s, b)
		}
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM intento_cobro"); n != 0 {
		t.Fatalf("intentos = %d; quiero 0", n)
	}

	if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-qr", pedidoIntegrado(venta, cuenta)); s != http.StatusOK {
		t.Fatalf("QR = %d %s", s, b)
	}
	if n := consultar(t, p.dir, "SELECT imprimir FROM intento_cobro"); n != 0 {
		t.Error("el intento del celular quedó para imprimir")
	}
	if e := p.anaTel.estadoVenta(venta.ID); e.Estado != "EsperandoPago" || e.TotalCentavos != precioVenta {
		t.Errorf("estado = %+v", e)
	}
	for _, ruta := range []string{"/api/caja/ticket/cobro-qr", "/api/caja/ticket"} {
		if s, b := p.anaTel.pedir("GET", ruta, nil); s != http.StatusOK {
			t.Errorf("GET %s = %d %s", ruta, s, b)
		}
	}
	if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-qr/verificar", map[string]any{}); s != http.StatusOK {
		t.Errorf("verificar = %d %s", s, b)
	}
	// Con el QR en espera no se cobra por otro lado.
	s, b = p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cobro(venta, efectivo(precioVenta, precioVenta)))
	quiereError(t, "efectivo con el QR en espera", s, b, http.StatusConflict, "cobro_en_curso", "")
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 0 {
		t.Fatalf("pagos = %d", n)
	}
	if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-qr/cancelar", map[string]any{}); s != http.StatusOK {
		t.Fatalf("cancelar el cobro = %d %s", s, b)
	}
	if e := p.anaTel.estadoVenta(venta.ID); e.Estado != "EnCurso" {
		t.Errorf("tras cancelar el cobro = %+v", e)
	}
	p.anaTel.cobrar(cobro(venta, efectivo(precioVenta, precioVenta)))
}

// auditoria devuelve cuántas hay de Ana autorizadas por el Dueño en su celular.
func (p venderPC) autorizadas(accion string) int {
	p.t.Helper()
	return consultar(p.t, p.dir, `SELECT count(*) FROM log_auditoria l JOIN dispositivo d ON d.id = l.dispositivo_id
		WHERE l.accion = ? AND l.usuario_id = ? AND l.autorizado_por = ? AND d.tipo = 'PWA'`, accion, p.anaID, p.dueno())
}

func conPIN(cuerpo map[string]any, pin string) map[string]any {
	cuerpo["pin"] = pin
	return cuerpo
}

// «Ya pagó: cargar a mano»: se cancela la espera y se cobra a mano (el celular no tiene cobro-qr/manual).
func TestCelular_TransferenciaAManoConPIN(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("transferencia", "TEST-transf-nada-cel")
	venta := p.anaTel.escanear(1)
	if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-transferencia", pedidoIntegrado(venta, cuenta)); s != http.StatusOK {
		t.Fatalf("transferencia = %d %s", s, b)
	}
	if n := consultar(t, p.dir, "SELECT imprimir FROM intento_cobro"); n != 0 {
		t.Error("el intento del celular quedó para imprimir")
	}
	if e := p.anaTel.estadoVenta(venta.ID); e.Estado != "EsperandoPago" {
		t.Errorf("estado = %+v", e)
	}
	if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobro-qr/cancelar", map[string]any{}); s != http.StatusOK {
		t.Fatalf("cancelar la espera = %d %s", s, b)
	}
	aMano := func() map[string]any {
		return cobro(venta, map[string]any{"medio": "TRANSFERENCIA", "monto_centavos": precioVenta, "cuenta_cobro_id": cuenta})
	}
	s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", aMano())
	quiereError(t, "a mano sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	s, b = p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", conPIN(aMano(), pinMalo))
	quiereError(t, "a mano con PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	quiereQuedan(t, b, 4)
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 0 {
		t.Fatalf("pagos = %d; quiero 0", n)
	}
	p.anaTel.cobrar(conPIN(aMano(), pinBueno))
	if n := p.autorizadas("COBRO_DIGITAL_MANUAL"); n != 1 {
		t.Errorf("auditorías COBRO_DIGITAL_MANUAL = %d", n)
	}
	if e := p.anaTel.estadoVenta(venta.ID); e.Estado != "Confirmada" || e.Medio != "TRANSFERENCIA" {
		t.Errorf("estado = %+v", e)
	}
	// El PIN no queda guardado: la siguiente lo vuelve a pedir. El Dueño no lo necesita.
	otra := p.anaTel.escanear(1)
	cuerpo := cobro(otra, map[string]any{"medio": "TRANSFERENCIA", "monto_centavos": precioVenta, "cuenta_cobro_id": cuenta})
	// RN-03, T-NUE-154: es igual a la anterior. Primero se pregunta; el PIN, después de decir que es otra.
	s, b = p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cuerpo)
	quiereError(t, "la siguiente, igual a la anterior", s, b, http.StatusConflict, "transferencia_repetida",
		"Ya hay un cobro por transferencia igual. Fijate si es la misma.")
	vistas := parecidasDe(t, b, numeroTicket(t, p.dir, venta.ID))
	cuerpo["transferencias_vistas"] = vistas
	s, b = p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cuerpo)
	quiereError(t, "la siguiente sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	delDueno := p.duenoTel.escanear(1)
	suya := cobro(delDueno, map[string]any{"medio": "TRANSFERENCIA", "monto_centavos": precioVenta, "cuenta_cobro_id": cuenta})
	suya["transferencias_vistas"] = vistas
	p.duenoTel.cobrar(suya)
	if n := consultar(t, p.dir, `SELECT count(*) FROM log_auditoria l JOIN dispositivo d ON d.id = l.dispositivo_id
		WHERE l.accion = 'COBRO_OTRA_TRANSFERENCIA' AND l.usuario_id = ? AND l.entidad_id = ? AND d.tipo = 'PWA'`, p.dueno(), delDueno.ID); n != 1 {
		t.Errorf("auditorías COBRO_OTRA_TRANSFERENCIA = %d; quiero 1", n)
	}
}

func numeroTicket(t *testing.T, dir string, venta int64) int {
	t.Helper()
	return consultar(t, dir, "SELECT numero_ticket FROM venta WHERE id = ?", venta)
}

// parecidasDe comprueba la forma del 409 (un cobro a mano de ese ticket y nada más) y devuelve las claves.
func parecidasDe(t *testing.T, b []byte, ticket int) []string {
	t.Helper()
	var r struct {
		Error struct {
			Parecidas []map[string]any `json:"parecidas"`
		} `json:"error"`
	}
	if err := json.Unmarshal(b, &r); err != nil || len(r.Error.Parecidas) != 1 {
		t.Fatalf("parecidas = %s (%v); quiero 1", b, err)
	}
	p := r.Error.Parecidas[0]
	clave, _ := p["clave"].(string)
	creado, _ := p["creado"].(string)
	if _, err := time.Parse(time.RFC3339, creado); err != nil || clave == "" || len(p) != 4 || p["numero_ticket"] != float64(ticket) || p["a_mano"] != true {
		t.Fatalf("parecida = %v; quiero clave, ticket %d, creado y a_mano", p, ticket)
	}
	return []string{clave}
}

// RF-77, R4: fiado sobre el límite desde el celular (ajuste 7: clientes se abre en esta tanda).
func TestCelular_FiadoConPIN(t *testing.T) {
	p := nuevoVenderPC(t, false)
	s, b := p.post("/api/clientes", map[string]any{"nombre": "Marta Giménez", "limite_centavos": 500_000})
	var cli struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &cli) != nil {
		t.Fatalf("alta de cliente = %d %s", s, b)
	}
	for _, ruta := range []string{"/api/clientes", "/api/clientes/" + itoa(cli.Cliente.ID)} {
		if s, b := p.anaTel.pedir("GET", ruta, nil); s != http.StatusOK {
			t.Errorf("GET %s desde el celular = %d %s", ruta, s, b)
		}
	}
	fiar := func() ventaHTTP {
		v := p.anaTel.escanear(1)
		if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cliente", map[string]any{"cliente_id": cli.Cliente.ID}); s != http.StatusOK {
			t.Fatalf("elegir cliente = %d %s", s, b)
		}
		return v
	}
	cuerpo := func(v ventaHTTP) map[string]any {
		return cobro(v, map[string]any{"medio": "FIADO", "monto_centavos": precioVenta})
	}
	// Dentro del límite no pide PIN.
	p.anaTel.cobrar(cuerpo(fiar()))

	venta := fiar() // $3.000 + $3.000 pasa los $5.000
	s, b = p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cuerpo(venta))
	quiereError(t, "sobre el límite sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	s, b = p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", conPIN(cuerpo(venta), pinMalo))
	quiereError(t, "con PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 1 {
		t.Fatalf("pagos = %d; quiero 1", n)
	}
	p.anaTel.cobrar(conPIN(cuerpo(venta), pinBueno))
	if n := p.autorizadas("FIADO_SOBRE_LIMITE"); n != 1 {
		t.Errorf("auditorías FIADO_SOBRE_LIMITE = %d", n)
	}
	s, b = p.anaTel.pedir("POST", "/api/caja/ticket/cobrar", cuerpo(fiar()))
	quiereError(t, "la siguiente sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
}

// El celular no ve las cuentas de cobro enteras: lista positiva.
func TestCelular_CuentasDeCobro(t *testing.T) {
	p := nuevoVenderPC(t, false)
	id := p.cuentaManual("Mercado Pago · Local", "transferencia")
	s, b := p.anaTel.pedir("GET", "/api/celular/cuentas-cobro", nil)
	if s != http.StatusOK {
		t.Fatalf("cuentas = %d %s", s, b)
	}
	// Puede venir como lista o dentro de «cuentas».
	var lista []map[string]any
	if json.Unmarshal(b, &lista) != nil {
		var r struct {
			Cuentas []map[string]any `json:"cuentas"`
		}
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatalf("cuentas = %s", b)
		}
		lista = r.Cuentas
	}
	if len(lista) != 1 || lista[0]["id"] != float64(id) || lista[0]["nombre"] != "Mercado Pago · Local" || lista[0]["alias"] != "elmolino.mp" {
		t.Fatalf("cuentas = %s", b)
	}
	for _, mal := range []string{"cuit", "cvu", "terminal_id", "token", "comision", "rubro_id", "ultimos4"} {
		if _, hay := lista[0][mal]; hay {
			t.Errorf("la cuenta trae %q: %s", mal, b)
		}
	}
}
