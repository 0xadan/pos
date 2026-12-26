// RF-21 RN-01 RN-04 ADR 0097 (T-NUE-44): pagar de más deja saldo a favor, que se usa con el próximo fiado sin facturar
// dos veces.
package http_test

import (
	"fmt"
	"net/http"
	"testing"
)

func TestHTTP_CobroCC_DeMas(t *testing.T) {
	a := nuevaAPIDigital(t) // cargo sin facturar de $8.000
	cuerpo := fmt.Sprintf(`{"monto_centavos":1000000,"medio":"QR","cuenta_cobro_id":%d,"clave_solicitud":"d-1"`, a.cuenta)
	if cod := a.post(a.pagos(), cuerpo+`}`).quiere(t, http.StatusConflict).codigoError(t); cod != "abono_supera_deuda" {
		t.Fatalf("sin a_favor = %s", cod)
	}
	r := a.post(a.pagos(), cuerpo+`,"a_favor":true}`).quiere(t, http.StatusCreated)
	a.post(a.pagos(), cuerpo+`,"a_favor":true}`).quiere(t, http.StatusOK)
	if n := a.contar(`SELECT count(*) FROM cobro_cc_excedente WHERE excedente_centavos = 200000 AND facturado = 1`); n != 1 {
		t.Errorf("excedente = %d; quiero 1", n)
	}
	if n := a.contar(`SELECT coalesce(sum(monto_centavos), 0) FROM movimiento_cc`); n != -200000 {
		t.Errorf("saldo = %d; quiero -200000 (a favor)", n)
	}
	if !contiene(r.cuerpo, `"factura":{"estado":"en_tramite","comprobante_id":null,"punto_venta":null,"numero":null,"cae":null,"monto_centavos":1000000}`) {
		t.Errorf("la factura es por todo lo pagado: %s", r.cuerpo)
	}
	// Sin deuda no se puede pagar por adelantado.
	if cod := a.post(a.pagos(), `{"monto_centavos":100,"a_favor":true,"clave_solicitud":"d-2"}`).quiere(t, http.StatusConflict).codigoError(t); cod != "sin_deuda" {
		t.Errorf("sin deuda = %s", cod)
	}
}
