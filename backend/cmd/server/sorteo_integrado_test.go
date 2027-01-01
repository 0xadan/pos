// T-NUE-161: los cobros integrados (QR y Point de Mercado Pago, falsos) también dan números. RN-32, CP-138.
package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestSorteo_CobroQRIntegrado_CP138(t *testing.T) {
	soCobroIntegrado(t, "/api/caja/ticket/cobro-qr", "TEST-sorteo-qr", "/caja",
		map[string]any{"sucursal_id": "S1", "external_pos_id": "CAJA1"}, nil)
}

func TestSorteo_CobroPoint_CP138(t *testing.T) {
	soCobroIntegrado(t, "/api/caja/ticket/cobro-point", "TEST-point-sorteo", "/terminal",
		map[string]any{"terminal_id": "TERM-1"}, map[string]any{"cuotas": 1, "recargo_pb": 0})
}

// soCobroIntegrado vende $30.000 y después $10.000 con el mismo medio y espera que el falso apruebe cada cobro (tarda
// 10 s): los números siguen de una venta a la otra y el cobro queda por el total, una sola vez.
func soCobroIntegrado(t *testing.T, ruta, token, destino string, elegido, extra map[string]any) {
	t.Helper()
	c := arrancarSorteo(t, time.Now().UTC(), map[string]any{
		"mp_integracion_enabled": true, "terminales": []string{"manual", "mp_point"},
	}, "")
	c.enCurso(nil)
	configurarFacturaC(t, c.cajaOfertas)
	if s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "MP",
		"admite_qr": true, "admite_tarjeta": true, "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cuenta = %d %s", s, b)
	}
	cuenta := consultar(t, c.dir, "SELECT max(id) FROM cuenta_cobro")
	mp := fmt.Sprintf("/api/cuentas-cobro/%d/mp", cuenta)
	if s, b := c.post(mp, map[string]any{"token": token, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("conectar MP = %d %s", s, b)
	}
	elegido["pin"] = pinBueno
	if s, b := c.pedir("PUT", mp+destino, elegido, c.origin); s != http.StatusOK {
		t.Fatalf("elegir = %d %s", s, b)
	}
	cobrar := func(unidades int) int64 {
		v := c.escanear(soCodDiez, unidades)
		cuerpo := map[string]any{"cuenta_cobro_id": cuenta, "monto_centavos": v.TotalFinalCentavos, "imprimir": false}
		for k, x := range extra {
			cuerpo[k] = x
		}
		if s, b := c.post(ruta, cuerpo); s != http.StatusOK {
			t.Fatalf("cobro = %d %s", s, b)
		}
		tick := time.NewTicker(200 * time.Millisecond)
		defer tick.Stop()
		limite := time.After(30 * time.Second)
		for consultar(t, c.dir, "SELECT count(*) FROM venta WHERE id = ? AND estado = 'Confirmada'", v.ID) == 0 {
			select {
			case <-tick.C:
			case <-limite:
				t.Fatalf("la venta %d no se confirmó en 30 s", v.ID)
			}
		}
		if got := texto(t, c.dir, `SELECT count(*) || '|' || sum(monto_centavos) || '|' || min(estado) FROM pago
			WHERE venta_id = ?`, v.ID); got != fmt.Sprintf("1|%d|APROBADO", v.TotalFinalCentavos) {
			t.Errorf("pagos de %d = %s", v.ID, got)
		}
		if n := consultar(t, c.dir, "SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); int64(n) != v.TotalFinalCentavos {
			t.Errorf("total de %d = %d; quiero %d", v.ID, n, v.TotalFinalCentavos)
		}
		// La factura del pago digital sale igual, por el total y con su CAE.
		mtEsperarNC(t, c.cajaOfertas, v.ID, 11, 1)
		if n := consultar(t, c.dir, "SELECT sum(monto_centavos) FROM comprobante_fiscal WHERE venta_id = ?", v.ID); int64(n) != v.TotalFinalCentavos {
			t.Errorf("facturado de %d = %d; quiero %d", v.ID, n, v.TotalFinalCentavos)
		}
		return v.ID
	}
	c.exigirNumeros("primera", cobrar(3), "1,2,3", "1,2,3")
	c.exigirNumeros("segunda", cobrar(1), "4", "4")
	if n := consultar(t, c.dir, "SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'"); n != 2 {
		t.Errorf("VentaConfirmada = %d; quiero 2", n)
	}
}
