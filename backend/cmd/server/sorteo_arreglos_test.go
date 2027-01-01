// T-NUE-161, arreglos de la revisión (F4 ronda 1): reimpresión con PIN (decisión 81) e intentos de PIN que quedan.
package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// soIntentos saca intentos_restantes de un 403 pin_incorrecto (-1 = no vino).
func soIntentos(t *testing.T, donde string, s int, b []byte) int {
	t.Helper()
	soQuiere(t, donde, s, b, http.StatusForbidden, "pin_incorrecto", "PIN incorrecto.")
	var r struct {
		Error struct {
			Quedan *int `json:"intentos_restantes"`
		} `json:"error"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.Error.Quedan == nil {
		return -1
	}
	return *r.Error.Quedan
}

// Decisión 81, RN-21: reimprimir un cupón que ya salió pide el PIN del Dueño aunque ya esté verificado, y se audita.
func TestSorteo_ReimprimirImpresoPidePIN_Decision81(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	id := c.enCurso(nil)
	c.vender(1_000_000, soCodDiez, 1)
	c.esperarCupones(1)
	esperarQue(t, "el cupón quede marcado como impreso", func() bool { return c.pendientes() == 0 })
	l, _ := c.cupones(id)
	if len(l) != 1 {
		t.Fatalf("cupones = %+v", l)
	}
	dueno := consultar(t, c.dir, "SELECT min(id) FROM usuario WHERE rol = 'DUENO'")
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": dueno, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("verificar al Dueño = %d %s", s, b)
	}
	s, b := c.reimprimir(l[0].ID, "a1", "")
	soQuiere(t, "reimprimir impreso sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	s, b = c.reimprimir(l[0].ID, "a1", pinMalo)
	soQuiere(t, "reimprimir impreso con PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	if n := c.auditadas("SORTEO_CUPON_REIMPRESO"); n != 0 {
		t.Fatalf("se auditó sin reimprimir: %d", n)
	}
	s, b = c.reimprimir(l[0].ID, "a1", pinBueno)
	soOK(t, "reimprimir con PIN", s, b, nil)
	s, b = c.reimprimir(l[0].ID, "a1", "")
	soOK(t, "la misma clave no vuelve a pedir PIN", s, b, nil)
	c.esperarCupones(2)
	if n := c.auditadas("SORTEO_CUPON_REIMPRESO"); n != 1 {
		t.Errorf("SORTEO_CUPON_REIMPRESO = %d; quiero 1", n)
	}
}

// RN-32: el descuento por monto que se pierde al devolver no trae recargo: quien conserva $20.000 conserva 2 números.
func TestSorteo_DescuentoPerdidoConRecargo_RN32(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.enCurso(nil)
	c.crearMonto(3_000_000, 1000, nil)
	configurarFacturaC(t, c.cajaOfertas)
	if s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "Posnet",
		"admite_tarjeta": true, "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cuenta = %d %s", s, b)
	}
	cuenta := consultar(t, c.dir, "SELECT max(id) FROM cuenta_cobro")
	c.escanear(soCodDiez, 2)
	v := c.escanear(soCodCinco, 2)
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{{"medio": "TARJETA",
		"monto_centavos": 2_700_000, "cuenta_cobro_id": cuenta, "marca_tarjeta": "Visa", "ultimos4": "1234", "cuotas": 3,
		"recargo_pb": 1000, "lote": "001", "cupon": "0042"}}}); s != http.StatusOK {
		t.Fatalf("cobro con tarjeta = %d %s", s, b)
	}
	c.exigirNumeros("con descuento y recargo", v.ID, "1,2", "1,2")
	mtEsperarNC(t, c.cajaOfertas, v.ID, 11, 1)
	b := consultar(t, c.dir, "SELECT id FROM item_venta WHERE venta_id = ? AND tipo <> 'AJUSTE' AND importe_centavos = 1000000", v.ID)
	dev := mtCuerpoDev("d1", false, mtItems(int64(b), 2000))
	dev["tramos"] = []map[string]any{{"medio": "TARJETA", "monto_centavos": 790_000}}
	c.devolverMt(int64(v.ID), dev, 790_000)
	c.exigirNumeros("conserva $20.000", v.ID, "1,2", "1,2")
}

// RN-21: un PIN errado en el sorteo dice cuántos intentos quedan antes de la espera.
func TestSorteo_PINErradoDiceCuantosQuedan_RN21(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, impresoraCaida(t))
	id := c.enCurso(nil)
	c.vender(1_000_000, soCodDiez, 1)
	s, b := c.elegir(id, map[string]any{"clave_solicitud": "w1", "pin": pinMalo})
	if n := soIntentos(t, "ganador", s, b); n != 4 {
		t.Errorf("ganador: intentos_restantes = %d; quiero 4: %s", n, b)
	}
	s, b = c.pedir("POST", "/api/sorteos/"+itoa(id)+"/suspender",
		map[string]any{"motivo": "lluvia", "pin": pinMalo}, c.origin)
	if n := soIntentos(t, "suspender", s, b); n != 3 {
		t.Errorf("suspender: intentos_restantes = %d; quiero 3: %s", n, b)
	}
}
