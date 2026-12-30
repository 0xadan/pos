// T-AND1-02, F4 (T2 y T10; RN-03, RN-24, CP-105): servidor entero con adaptadores falsos.
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// T2: la transferencia desde el celular es por el total y dice qué venta y cuánto se cobra.
func TestCelular_TransferenciaSoloPorElTotal(t *testing.T) {
	p := nuevoVenderPC(t, true)
	cuenta := p.cuentaMP("transferencia", "TEST-transf-nada-total")
	venta := p.anaTel.escanear(1)
	const ruta = "/api/caja/ticket/cobro-transferencia"

	parcial := pedidoIntegrado(venta, cuenta)
	parcial["monto_centavos"] = precioVenta - 100_000
	s, b := p.anaTel.pedir("POST", ruta, parcial)
	quiereError(t, "transferencia por una parte", s, b, http.StatusConflict, "un_solo_medio", "")
	for _, falta := range []string{"venta_id", "total_centavos"} {
		sin := pedidoIntegrado(venta, cuenta)
		delete(sin, falta)
		s, b := p.anaTel.pedir("POST", ruta, sin)
		quiereError(t, "transferencia sin "+falta, s, b, http.StatusBadRequest, "datos_invalidos", "")
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM intento_cobro"); n != 0 {
		t.Fatalf("intentos = %d; quiero 0", n)
	}
	if s, b := p.anaTel.pedir("POST", ruta, pedidoIntegrado(venta, cuenta)); s != http.StatusOK {
		t.Fatalf("transferencia por el total = %d %s", s, b)
	}
}

// clavesDeCuenta devuelve las claves de CUIT, CVU o token que haya a cualquier nivel.
func clavesDeCuenta(v any) []string {
	var out []string
	switch x := v.(type) {
	case map[string]any:
		for k, hijo := range x {
			for _, mal := range []string{"cuit", "cvu", "token"} {
				if strings.Contains(strings.ToLower(k), mal) {
					out = append(out, k)
				}
			}
			out = append(out, clavesDeCuenta(hijo)...)
		}
	case []any:
		for _, hijo := range x {
			out = append(out, clavesDeCuenta(hijo)...)
		}
	}
	return out
}

// T10: con cuentas, cobros recibidos, QR y transferencias en espera de verdad, ninguna respuesta buena al Cajero trae
// costo, margen, ganancia, CUIT, CVU ni token.
func TestCelular_CajeroSinPlata_ConDatos_CP105(t *testing.T) {
	p := nuevoVenderPC(t, true)
	const (
		tokenQR = "TEST-qr-vence-plata"
		tokenT  = "TEST-usuario-222-recibidos-plata"
	)
	qr := p.cuentaMP("qr", tokenQR)
	transf := p.cuentaMP("transferencia", tokenT)
	if s, b := p.pedir("PUT", "/api/cuentas-cobro/"+itoa(transf)+"/cobros",
		map[string]any{"ver_cobros": true, "sonido_cobros": true, "pin": pinBueno}, p.origin); s != http.StatusOK {
		t.Fatalf("ver_cobros = %d %s", s, b)
	}
	cli := p.deudor("Marta Giménez")

	prohibido := []string{"20123456786", tokenQR, tokenT}
	if cvu := texto(t, p.dir, "SELECT coalesce(max(cvu), '') FROM cuenta_cobro"); cvu != "" {
		prohibido = append(prohibido, cvu)
	}
	mirar := func(metodo, ruta string, cuerpo any) []byte {
		t.Helper()
		s, b := p.anaTel.pedir(metodo, ruta, cuerpo)
		if s < 200 || s > 299 {
			t.Fatalf("%s %s = %d %s; quiero una respuesta buena", metodo, ruta, s, b)
		}
		var v any
		if json.Unmarshal(b, &v) == nil {
			if mal := append(clavesConPlata(v), clavesDeCuenta(v)...); len(mal) != 0 {
				t.Errorf("%s %s: el Cajero recibe %v: %s", metodo, ruta, mal, b)
			}
		}
		for _, mal := range prohibido {
			if strings.Contains(string(b), mal) {
				t.Errorf("%s %s: el Cajero recibe %q: %s", metodo, ruta, mal, b)
			}
		}
		return b
	}
	vacio := map[string]any{}

	mirar("GET", "/api/celular/cuentas-cobro", nil)
	mirar("POST", "/api/cobros-recibidos/actualizar", vacio)
	esperarQue(t, "llegan los cobros recibidos", func() bool {
		return consultar(t, p.dir, "SELECT count(*) FROM cobro_recibido") > 0
	})
	var recibidos struct {
		Cobros []any `json:"cobros"`
	}
	if b := mirar("GET", "/api/cobros-recibidos", nil); json.Unmarshal(b, &recibidos) != nil || len(recibidos.Cobros) == 0 {
		t.Fatalf("cobros recibidos = %s; quiero datos", b)
	}

	venta := p.anaTel.escanear(1)
	mirar("GET", "/api/celular/caja", nil)
	mirar("POST", "/api/caja/ticket/cobro-qr", pedidoIntegrado(venta, qr))
	mirar("GET", "/api/caja/ticket/cobro-qr", nil)
	mirar("GET", "/api/caja/ticket", nil)
	mirar("POST", "/api/caja/ticket/cobro-qr/verificar", vacio)
	mirar("POST", "/api/caja/ticket/cobro-qr/cancelar", vacio)
	mirar("POST", "/api/caja/ticket/cobro-transferencia", pedidoIntegrado(venta, transf))
	mirar("GET", "/api/caja/ticket/cobro-qr", nil)
	mirar("POST", "/api/caja/ticket/cobro-qr/cancelar", vacio)
	mirar("GET", "/api/celular/ventas/"+itoa(venta.ID), nil)

	mirar("GET", "/api/clientes", nil)
	mirar("GET", "/api/clientes/deudores", nil)
	mirar("GET", rutaCliente(cli, ""), nil)
	mirar("GET", rutaCliente(cli, "/movimientos"), nil)
	mirar("GET", rutaCliente(cli, "/cobro-previa?monto=100000"), nil)

	b := mirar("POST", rutaCliente(cli, "/cobro-integrado"), pedidoDeudaIntegrada("QR", qr, clave1))
	cobroID := itoa(leerEspera(t, b).Cobro.ID)
	mirar("GET", rutaCliente(cli, "/cobro-integrado"), nil)
	mirar("POST", rutaCliente(cli, "/cobro-integrado/"+cobroID+"/verificar"), vacio)
	mirar("POST", rutaCliente(cli, "/cobro-integrado/"+cobroID+"/cancelar"), vacio)

	b = mirar("POST", rutaCliente(cli, "/transferencia"), pedidoDeudaIntegrada("TRANSFERENCIA", transf, clave2))
	espera := itoa(leerEspera(t, b).Espera.ID)
	mirar("GET", rutaCliente(cli, "/transferencia"), nil)
	mirar("POST", rutaCliente(cli, "/transferencia/"+espera+"/cancelar"), vacio)
}
