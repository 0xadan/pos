// T-AND1-02, ronda 1 de revisión (S1, S2; RNF-04, RF-21): a un celular no le llegan el documento ni el teléfono de un
// cliente, y una deuda con tarjeta se cobra en la caja. La PC no cambia.
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const (
	docCliente = "30123456"
	telCliente = "11 5555-1234"
)

// deudorConDatos es un deudor con documento y teléfono cargados desde la PC.
func (v venderPC) deudorConDatos(nombre string) int64 {
	v.t.Helper()
	s, b := v.post("/api/clientes", map[string]any{"nombre": nombre, "doc_nro": docCliente, "telefono": telCliente,
		"limite_centavos": 2_000_000, "saldo_inicial_centavos": deudaInicial})
	var r deudaHTTP
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil {
		v.t.Fatalf("alta de deudor = %d %s", s, b)
	}
	return r.Cliente.ID
}

func datosPersonales(b []byte) bool {
	s := string(b)
	return strings.Contains(s, docCliente) || strings.Contains(s, telCliente)
}

func TestCelular_ClienteSinDatosPersonales(t *testing.T) {
	p := nuevoVenderPC(t, false)
	id := p.deudorConDatos("Marta Giménez")
	rutas := []string{"/api/clientes", "/api/clientes/deudores", rutaCliente(id, ""),
		// Pagando de más con un medio digital hay algo para facturar, y la previa trae el receptor de la ficha.
		rutaCliente(id, "/cobro-previa?monto=1500000&medio=TRANSFERENCIA"), rutaCliente(id, "/movimientos")}
	for _, tel := range []*telefono{p.anaTel, p.duenoTel} {
		for _, ruta := range rutas {
			s, b := tel.pedir("GET", ruta, nil)
			if s != http.StatusOK || datosPersonales(b) {
				t.Errorf("GET %s = %d %s; quiero 200 sin documento ni teléfono", ruta, s, b)
			}
		}
	}
	s, b := p.anaTel.pedir("POST", rutaCliente(id, "/pagos"), enEfectivo(clave1))
	if s != http.StatusCreated || datosPersonales(b) {
		t.Errorf("cobrar = %d %s; quiero 201 sin documento ni teléfono", s, b)
	}
	// El ticket con ese cliente elegido tampoco los trae, ni al elegirlo ni al releerlo.
	p.anaTel.escanear(1)
	elegir := map[string]any{"cliente_id": id}
	if s, b := p.anaTel.pedir("POST", "/api/caja/ticket/cliente", elegir); s != http.StatusOK || datosPersonales(b) {
		t.Errorf("elegir cliente = %d %s; quiero 200 sin documento ni teléfono", s, b)
	}
	if s, b := p.anaTel.pedir("GET", "/api/caja/ticket", nil); s != http.StatusOK || datosPersonales(b) || !strings.Contains(string(b), "Marta Giménez") {
		t.Errorf("ticket = %d %s; quiero al cliente sin documento ni teléfono", s, b)
	}
	// La PC los sigue viendo.
	if s, b := p.post("/api/caja/ticket/escanear", map[string]any{"codigo": codigoVenta, "origen": "lector", "multiplicador": 1}); s != http.StatusOK {
		t.Fatalf("escanear en la PC = %d %s", s, b)
	}
	if s, b := p.post("/api/caja/ticket/cliente", elegir); s != http.StatusOK || !datosPersonales(b) {
		t.Errorf("PC: elegir cliente = %d %s; quiero el teléfono", s, b)
	}
	for _, ruta := range rutas {
		s, b := p.pedir("GET", ruta, nil, nil)
		if s != http.StatusOK || !datosPersonales(b) {
			t.Errorf("PC: GET %s = %d %s; quiero los datos", ruta, s, b)
		}
	}
}

func TestCelular_DeudaConTarjetaEnLaCaja(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("transferencia", "TEST-transf-nada-tarjeta")
	id := p.deudor("Marta Giménez")
	for _, tel := range []*telefono{p.anaTel, p.duenoTel} {
		s, b := tel.pedir("POST", rutaCliente(id, "/pagos"), map[string]any{"medio": "TARJETA", "monto_centavos": pagoDeuda,
			"cuenta_cobro_id": cuenta, "marca_tarjeta": "VISA", "cuotas": 1, "lote": "1", "cupon": "2", "pin": pinBueno,
			"clave_solicitud": clave1})
		quiereError(t, "tarjeta desde un celular", s, b, http.StatusConflict, "tarjeta_en_la_caja", "")
	}
	for _, tabla := range []string{"pago", "movimiento_cc WHERE tipo = 'PAGO'", "pago_celular"} {
		if n := consultar(t, p.dir, "SELECT count(*) FROM "+tabla); n != 0 {
			t.Errorf("%s = %d; quiero 0", tabla, n)
		}
	}
}
