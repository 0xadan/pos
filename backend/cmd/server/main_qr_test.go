// RNF-08, ADR 0030, pregunta 10 @PC-2 (T-PC2-04, tanda 2): al reiniciar, el
// poller retoma los cobros QR abiertos aunque mp_integracion_enabled esté
// apagado. Siempre con el Mercado Pago falso (POS_MP=falso): el falso pierde
// sus órdenes al reiniciar y contesta "expired", así que el cobro abierto
// tiene que resolverse solo en la primera vuelta, sin Mercado Pago real.
package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
)

func TestSeguidor_Reinicio_RetomaAbiertos_ConIntegracionApagada(t *testing.T) {
	const token = "TEST-qr-vence-proceso-4d2b" // nunca paga
	env, _, sesionCaja := envConfig(t)
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"mp_integracion_enabled": true})
	c := arrancarConfig(t, env, sesionCaja)

	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), c.origin); s != http.StatusCreated {
		t.Fatalf("apertura de turno = %d %s", s, b)
	}
	sembrarNormalPorAPI(t, c.clienteAPI, "Jamón QR", 495_000, "7799002000011", 1, nil)
	if s, b := c.pedir("POST", "/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno}, c.origin); s != http.StatusCreated {
		t.Fatalf("POST cuit = %d %s", s, b)
	}
	s, b := c.pedir("POST", "/api/cuentas-cobro", map[string]any{
		"cuit": "20123456786", "tipo": "MANUAL", "nombre": "MP QR", "admite_qr": true, "pin": pinBueno,
	}, c.origin)
	var alta struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &alta) != nil {
		t.Fatalf("POST cuenta = %d %s", s, b)
	}
	ruta := "/api/cuentas-cobro/" + strconv.FormatInt(alta.Cuenta.ID, 10) + "/mp"
	if s, b := c.pedir("POST", ruta, map[string]any{"token": token, "pin": pinBueno}, c.origin); s != http.StatusOK {
		t.Fatalf("conectar MP = %d %s", s, b)
	}
	if s, b := c.pedir("PUT", ruta+"/caja", map[string]any{"sucursal_id": "S1", "external_pos_id": "CAJA1", "pin": pinBueno}, c.origin); s != http.StatusOK {
		t.Fatalf("elegir caja = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{"codigo": "7799002000011", "origen": "lector", "multiplicador": 1}, c.origin); s != http.StatusOK {
		t.Fatalf("escanear = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/cobro-qr", map[string]any{
		"cuenta_cobro_id": alta.Cuenta.ID, "monto_centavos": 495_000, "imprimir": false,
	}, c.origin); s != http.StatusOK {
		t.Fatalf("iniciar cobro QR = %d %s", s, b)
	}
	apagar(t, c.e) // el cobro queda abierto en la base

	// Reinicia con la integración APAGADA: el seguimiento retoma igual.
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"mp_integracion_enabled": false})
	c = arrancarConfig(t, env, sesionCaja)
	defer apagar(t, c.e)
	esperarQue(t, "el poller resuelve el cobro abierto tras reiniciar con la integración apagada", func() bool {
		s, b := c.pedir("GET", "/api/caja/ticket/cobro-qr", nil, nil)
		var r struct {
			Cobro         *struct{ Estado string } `json:"cobro"`
			UltimoFallido *struct{ Estado string } `json:"ultimo_fallido"`
		}
		return s == http.StatusOK && json.Unmarshal(b, &r) == nil && r.Cobro == nil &&
			r.UltimoFallido != nil && r.UltimoFallido.Estado == "Vencido"
	})
}
