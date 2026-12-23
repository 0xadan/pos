// RF-21 (T-NUE-48): los movimientos dicen con qué pagó, su comprobante y el último pago.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestHTTP_Movimientos_Medio(t *testing.T) {
	a := nuevaAPIDigital(t)
	a.post(a.pagos(), `{"monto_centavos":100000,"clave_solicitud":"m-1"}`).quiere(t, http.StatusCreated)
	a.post(a.pagos(), fmt.Sprintf(`{"monto_centavos":200000,"medio":"TRANSFERENCIA","cuenta_cobro_id":%d,"clave_solicitud":"m-2"}`, a.cuenta)).quiere(t, http.StatusCreated)
	var out struct {
		UltimoPago *struct {
			Monto int64 `json:"monto_centavos"`
		} `json:"ultimo_pago"`
		Movimientos []struct {
			Tipo    string  `json:"tipo"`
			Medio   *string `json:"medio"`
			PagoID  *int64  `json:"pago_id"`
			Factura *struct {
				Estado string `json:"estado"`
			} `json:"factura"`
		} `json:"movimientos"`
	}
	r := a.get(fmt.Sprintf("/api/clientes/%d/movimientos", a.cliente)).quiere(t, http.StatusOK)
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		t.Fatal(err)
	}
	m := out.Movimientos
	if len(m) != 3 || out.UltimoPago == nil || out.UltimoPago.Monto != 200000 {
		t.Fatalf("respuesta = %s", r.cuerpo)
	}
	if m[0].Medio == nil || *m[0].Medio != "TRANSFERENCIA" || m[0].PagoID == nil || m[0].Factura == nil || m[0].Factura.Estado != "en_tramite" {
		t.Errorf("transferencia = %s", r.cuerpo)
	}
	if m[1].Medio == nil || *m[1].Medio != "EFECTIVO" || m[1].Factura != nil {
		t.Errorf("efectivo = %s", r.cuerpo)
	}
	if m[2].Medio != nil || m[2].PagoID != nil {
		t.Errorf("cargo = %s", r.cuerpo)
	}
}
