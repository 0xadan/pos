// T-NUE-161: el recargo de tarjeta no suma números ni hace anular de más al devolver. RN-32.
package main

import (
	"net/http"
	"testing"
	"time"
)

// RN-32: $30.000 con 10 % de recargo dan 3 números; devolver $10.000 de mercadería ($11.000 con recargo) anula 1, no 2.
func TestSorteo_RecargoDeTarjeta_RN32(t *testing.T) {
	c := arrancarSorteo(t, time.Now().UTC(), nil, "")
	c.enCurso(nil)
	configurarFacturaC(t, c.cajaOfertas) // la devolución de un pago digital pide la factura ya emitida
	if s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "Posnet",
		"admite_tarjeta": true, "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cuenta = %d %s", s, b)
	}
	cuenta := consultar(t, c.dir, "SELECT max(id) FROM cuenta_cobro")
	v := c.escanear(soCodDiez, 3)
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{{"medio": "TARJETA",
		"monto_centavos": 3_000_000, "cuenta_cobro_id": cuenta, "marca_tarjeta": "Visa", "ultimos4": "1234", "cuotas": 3,
		"recargo_pb": 1000, "lote": "001", "cupon": "0042"}}}); s != http.StatusOK {
		t.Fatalf("cobro con tarjeta = %d %s", s, b)
	}
	if n := consultar(t, c.dir, "SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); n != 3_300_000 {
		t.Fatalf("total = %d; quiero 3300000", n)
	}
	c.exigirNumeros("con recargo", v.ID, "1,2,3", "1,2,3")
	if n := consultar(t, c.dir, "SELECT base_centavos FROM sorteo_cupon WHERE venta_id = ?", v.ID); n != 3_000_000 {
		t.Errorf("base = %d; quiero 3000000", n)
	}
	mtEsperarNC(t, c.cajaOfertas, v.ID, 11, 1) // la factura, por el total con el recargo
	if n := consultar(t, c.dir, "SELECT sum(monto_centavos) FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = 11", v.ID); n != 3_300_000 {
		t.Fatalf("facturado = %d; quiero 3300000", n)
	}
	dev := mtCuerpoDev("d1", false, mtItems(v.Items[0].ID, 1000))
	dev["tramos"] = []map[string]any{{"medio": "TARJETA", "monto_centavos": 1_100_000}}
	c.devolverMt(v.ID, dev, 1_100_000)
	c.exigirNumeros("devuelve un renglón de $10.000", v.ID, "1,2,3", "1,2")
}
