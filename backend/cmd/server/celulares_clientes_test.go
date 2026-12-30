// T-AND1-02, tanda 5 (CP-105, RF-21, RF-23, RF-77, riesgos R1, R3 y R4; ajustes 3 y 15): cobrar una deuda desde un
// celular. Un corte no la cobra dos veces, no abre el cajón y no imprime sola.
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type deudaHTTP struct {
	Cliente struct {
		ID            int64 `json:"id"`
		SaldoCentavos int64 `json:"saldo_centavos"`
	} `json:"cliente"`
	Pago struct {
		ID int64 `json:"id"`
	} `json:"pago"`
}

const (
	deudaInicial = int64(1_000_000)
	pagoDeuda    = int64(400_000)
)

// deudor crea en la PC un cliente que debe $10.000.
func (v venderPC) deudor(nombre string) int64 {
	v.t.Helper()
	s, b := v.post("/api/clientes", map[string]any{"nombre": nombre, "limite_centavos": 2_000_000, "saldo_inicial_centavos": deudaInicial})
	var r deudaHTTP
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil || r.Cliente.SaldoCentavos != deudaInicial {
		v.t.Fatalf("alta de deudor = %d %s", s, b)
	}
	return r.Cliente.ID
}

func rutaCliente(id int64, resto string) string { return "/api/clientes/" + itoa(id) + resto }

// enEfectivo pide imprimir: desde un celular no tiene que hacerle caso.
func enEfectivo(clave string) map[string]any {
	return map[string]any{"monto_centavos": pagoDeuda, "efectivo_recibido_centavos": pagoDeuda, "clave_solicitud": clave, "imprimir": true}
}

const (
	clave1 = "d1111111-1111-4111-8111-111111111111"
	clave2 = "d2222222-2222-4222-8222-222222222222"
)

// unSoloCobro exige un pago, un movimiento y la deuda bajada una vez.
func (v venderPC) unSoloCobro(cliente int64) {
	v.t.Helper()
	if n := consultar(v.t, v.dir, "SELECT count(*) FROM pago"); n != 1 {
		v.t.Errorf("pagos = %d; quiero 1", n)
	}
	if n := consultar(v.t, v.dir, "SELECT count(*) FROM movimiento_cc WHERE tipo = 'PAGO'"); n != 1 {
		v.t.Errorf("movimientos PAGO = %d; quiero 1", n)
	}
	s, b := v.duenoTel.pedir("GET", rutaCliente(cliente, ""), nil)
	var r deudaHTTP
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Cliente.SaldoCentavos != deudaInicial-pagoDeuda {
		v.t.Errorf("deuda = %d %s; quiero %d", s, b, deudaInicial-pagoDeuda)
	}
}

func (v venderPC) eventos(evento string) int {
	v.t.Helper()
	return consultar(v.t, v.dir, "SELECT count(*) FROM outbox WHERE evento = ?", evento)
}

func (v venderPC) sinCajonNiPapel() {
	v.t.Helper()
	for _, e := range []string{"CajonAperturaPedida", "CajaImpresionPedida", "TicketImpresionPedida"} {
		if n := v.eventos(e); n != 0 {
			v.t.Errorf("%s = %d; quiero 0", e, n)
		}
	}
}

func TestCelular_CobroDeDeudaConCorte_CP105(t *testing.T) {
	p := nuevoVenderPC(t, false)
	id := p.deudor("Marta Giménez")
	// El primero entra pero el celular no ve la respuesta; el segundo es el reintento con la misma clave.
	var ids [2]int64
	for i, quiero := range []int{http.StatusCreated, http.StatusOK} {
		s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo(clave1))
		var r deudaHTTP
		if s != quiero || json.Unmarshal(b, &r) != nil {
			t.Fatalf("envío %d = %d %s; quiero %d", i+1, s, b, quiero)
		}
		ids[i] = r.Pago.ID
	}
	if ids[0] == 0 || ids[0] != ids[1] {
		t.Errorf("pagos devueltos = %v; quiero el mismo", ids)
	}
	p.unSoloCobro(id)
	p.sinCajonNiPapel()

	// La misma clave con otro importe no cobra nada.
	otro := enEfectivo(clave1)
	otro["monto_centavos"], otro["efectivo_recibido_centavos"] = 100_000, 100_000
	if s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), otro); s != http.StatusConflict {
		t.Errorf("misma clave con otro importe = %d %s; quiero 409", s, b)
	}
	// Sin clave tampoco.
	sin := enEfectivo(clave2)
	delete(sin, "clave_solicitud")
	if s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), sin); s != http.StatusBadRequest {
		t.Errorf("sin clave = %d %s; quiero 400", s, b)
	}
	p.unSoloCobro(id)
}

func TestCelular_CobroDeDeudaDosALaVez(t *testing.T) {
	p := nuevoVenderPC(t, false)
	id := p.deudor("Marta Giménez")
	var wg sync.WaitGroup
	var estados [2]int
	for i := range estados {
		wg.Go(func() {
			estados[i], _ = p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo(clave1))
		})
	}
	wg.Wait()
	if estados[0]+estados[1] != http.StatusCreated+http.StatusOK {
		t.Errorf("estados = %v; quiero un 201 y un 200", estados)
	}
	p.unSoloCobro(id)
}

type pagoCuentaHTTP struct {
	PagoID                int64 `json:"pago_id"`
	ClienteID             int64 `json:"cliente_id"`
	MontoCentavos         int64 `json:"monto_centavos"`
	QuedaDebiendoCentavos int64 `json:"queda_debiendo_centavos"`
}

// R3: tras un corte el celular pregunta por su clave antes de dejar reintentar.
func TestCelular_PagoDeCuentaPorClave(t *testing.T) {
	p := nuevoVenderPC(t, false)
	id := p.deudor("Marta Giménez")
	const ruta = "/api/celular/pagos-cuenta/"
	noEsta := func(tel *telefono, que, clave string) {
		t.Helper()
		s, b := tel.pedir("GET", ruta+clave, nil)
		quiereError(t, que, s, b, http.StatusNotFound, "pago_no_encontrado", "")
	}
	noEsta(p.anaTel, "antes de que llegue", clave1)
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 0 {
		t.Fatalf("consultar cobró: pagos = %d", n)
	}

	// El pedido demorado entra después de la consulta.
	s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo(clave1))
	var r deudaHTTP
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil {
		t.Fatalf("cobro = %d %s", s, b)
	}
	quiero := pagoCuentaHTTP{PagoID: r.Pago.ID, ClienteID: id, MontoCentavos: pagoDeuda, QuedaDebiendoCentavos: deudaInicial - pagoDeuda}
	s, b = p.anaTel.pedir("GET", ruta+clave1, nil)
	var visto pagoCuentaHTTP
	if s != http.StatusOK || json.Unmarshal(b, &visto) != nil || visto != quiero {
		t.Errorf("consulta = %d %s; quiero 200 %+v", s, b, quiero)
	}
	noEsta(p.duenoTel, "desde otro celular", clave1)
	noEsta(p.anaTel, "clave inexistente", clave2)

	// Reintentar con la misma clave no duplica.
	if s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo(clave1)); s != http.StatusOK {
		t.Errorf("reintento = %d %s; quiero 200", s, b)
	}
	p.unSoloCobro(id)

	// El Dueño también consulta lo que mandó su celular.
	if s, b := p.duenoTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo(clave2)); s != http.StatusCreated {
		t.Fatalf("cobro del Dueño = %d %s", s, b)
	}
	if s, b := p.duenoTel.pedir("GET", ruta+clave2, nil); s != http.StatusOK {
		t.Errorf("consulta del Dueño = %d %s", s, b)
	}
}

// RF-23 y ajuste 3: el comprobante sale solo si se pide.
func TestCelular_ComprobanteDeDeudaAPedido(t *testing.T) {
	p := nuevoVenderPC(t, false)
	id := p.deudor("Marta Giménez")
	s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo(clave1))
	var r deudaHTTP
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil {
		t.Fatalf("cobro = %d %s", s, b)
	}
	p.sinCajonNiPapel()
	antes := len(p.impresora())
	if s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos/"+itoa(r.Pago.ID)+"/imprimir"), nil); s != http.StatusAccepted {
		t.Fatalf("imprimir el comprobante = %d %s; quiero 202", s, b)
	}
	if n := p.eventos("CajaImpresionPedida"); n != 1 {
		t.Errorf("CajaImpresionPedida = %d; quiero 1", n)
	}
	esperarQue(t, "el comprobante sale por la impresora de la caja", func() bool { return len(p.impresora()) > antes })
	if n := p.eventos("CajonAperturaPedida"); n != 0 {
		t.Errorf("CajonAperturaPedida = %d", n)
	}
}

// RF-77, R4: la transferencia a mano de una deuda pide el PIN del Dueño al Cajero, y el PIN no queda guardado.
func TestCelular_DeudaAManoConPIN(t *testing.T) {
	p := nuevoVenderPC(t, false)
	id := p.deudor("Marta Giménez")
	cuenta := p.cuentaManual("Mercado Pago · Local", "transferencia")
	aMano := func(clave string) map[string]any {
		return map[string]any{"monto_centavos": pagoDeuda, "medio": "TRANSFERENCIA", "cuenta_cobro_id": cuenta, "clave_solicitud": clave, "imprimir": true}
	}
	s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), aMano(clave1))
	quiereError(t, "sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	s, b = p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), conPIN(aMano(clave1), pinMalo))
	quiereError(t, "PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	quiereQuedan(t, b, 4)
	if n := consultar(t, p.dir, "SELECT count(*) FROM pago"); n != 0 {
		t.Fatalf("pagos = %d; quiero 0", n)
	}
	if s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), conPIN(aMano(clave1), pinBueno)); s != http.StatusCreated {
		t.Fatalf("con PIN = %d %s", s, b)
	}
	p.unSoloCobro(id)
	p.sinCajonNiPapel()
	if n := consultar(t, p.dir, "SELECT count(*) FROM log_auditoria WHERE usuario_id = ? AND autorizado_por = ?", p.anaID, p.dueno()); n < 1 {
		t.Error("el cobro a mano no quedó auditado a nombre de Ana y autorizado por el Dueño")
	}
	// RN-03, T-NUE-155: es igual al anterior. Primero se pregunta; el PIN, después de decir que es otra.
	siguiente := aMano(clave2)
	s, b = p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), siguiente)
	quiereError(t, "el siguiente, igual al anterior", s, b, http.StatusConflict, "transferencia_repetida", "")
	siguiente["transferencias_vistas"] = []string{"pago-" + itoa(int64(consultar(t, p.dir, "SELECT id FROM pago")))}
	s, b = p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), siguiente)
	quiereError(t, "el siguiente sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
}

// Las pantallas de clientes: lo que se lee, y lo que sigue siendo solo de la PC.
func TestCelular_ClientesLecturaYCerrado(t *testing.T) {
	p := nuevoVenderPC(t, false)
	id := p.deudor("Marta Giménez")
	for _, tel := range []*telefono{p.anaTel, p.duenoTel} {
		for _, resto := range []string{"", "/movimientos", "/cobro-previa?monto=400000"} {
			if s, b := tel.pedir("GET", rutaCliente(id, resto), nil); s != http.StatusOK {
				t.Errorf("GET %s = %d %s", resto, s, b)
			}
		}
		s, b := tel.pedir("GET", "/api/clientes/deudores", nil)
		if s != http.StatusOK || !strings.Contains(string(b), "Marta Giménez") {
			t.Errorf("deudores = %d %s", s, b)
		}
		for _, r := range [][2]string{
			{"POST", "/api/clientes"}, {"PUT", rutaCliente(id, "")}, {"POST", rutaCliente(id, "/baja")},
			{"POST", rutaCliente(id, "/reactivar")}, {"POST", rutaCliente(id, "/deuda-inicial")},
			{"POST", rutaCliente(id, "/pagos/1/anular")}, {"POST", "/api/clientes/deudores/imprimir"},
			{"POST", rutaCliente(id, "/cobro-integrado/1/manual")},
			{"POST", rutaCliente(id, "/cobro-integrado/1/anotar")}, {"POST", rutaCliente(id, "/cobro-integrado/1/unir")},
			{"POST", rutaCliente(id, "/cobro-integrado/1/devuelto")},
		} {
			s, b := tel.pedir(r[0], r[1], map[string]any{"nombre": "Otro", "limite_centavos": 1})
			quiereError(t, r[0]+" "+r[1], s, b, http.StatusForbidden, "no_desde_celular", "")
		}
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM cliente"); n != 1 {
		t.Errorf("clientes = %d; quiero 1", n)
	}
}
