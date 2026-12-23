// RF-21 RF-47 (T-NUE-43): comprobante del cobro de cuenta, factura en la respuesta y reimpresión.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

type respCobroJSON struct {
	Pago struct {
		ID int64 `json:"id"`
	} `json:"pago"`
	Factura *struct {
		Estado string  `json:"estado"`
		Numero *int64  `json:"numero"`
		Monto  int64   `json:"monto_centavos"`
		CAE    *string `json:"cae"`
	} `json:"factura"`
}

func TestHTTP_CobroCC_ComprobanteYReimpresion(t *testing.T) {
	a := nuevaAPIDigital(t)
	leer := func(r respuesta) (out respCobroJSON) {
		t.Helper()
		if err := json.Unmarshal(r.cuerpo, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	impresiones := func(extra string) int {
		return a.contar(`SELECT count(*) FROM outbox WHERE evento = 'CajaImpresionPedida' AND json_extract(payload_json, '$.tipo') = 'COBRO_CC'` + extra)
	}
	cuerpo := fmt.Sprintf(`{"monto_centavos":300000,"medio":"QR","cuenta_cobro_id":%d,"imprimir":true,"clave_solicitud":"c-1"}`, a.cuenta)
	r := leer(a.post(a.pagos(), cuerpo).quiere(t, http.StatusCreated))
	if r.Factura == nil || r.Factura.Estado != "en_tramite" || r.Factura.Monto != 300000 || r.Factura.Numero != nil {
		t.Fatalf("factura = %+v; quiero en trámite por $3.000", r.Factura)
	}
	if n := impresiones(` AND json_extract(payload_json, '$.facturacion_evento_id') > 0 AND json_extract(payload_json, '$.reimpresion') = 0`); n != 1 {
		t.Errorf("impresiones = %d; quiero 1 que espera la factura", n)
	}
	a.post(a.pagos(), cuerpo).quiere(t, http.StatusOK)
	if n := impresiones(""); n != 1 {
		t.Errorf("repetir el envío no imprime de nuevo: %d", n)
	}
	ruta := fmt.Sprintf("%s/%d", a.pagos(), r.Pago.ID)
	if d := leer(a.get(ruta).quiere(t, http.StatusOK)); d.Factura == nil || d.Factura.Estado != "en_tramite" {
		t.Errorf("detalle = %+v", d.Factura)
	}
	a.post(ruta+"/imprimir", `{}`).quiere(t, http.StatusAccepted)
	if n := impresiones(` AND json_extract(payload_json, '$.reimpresion') = 1`); n != 1 {
		t.Errorf("reimpresiones = %d; quiero 1", n)
	}
	a.get(fmt.Sprintf("/api/clientes/%d/pagos/%d", a.cliente+999, r.Pago.ID)).quiere(t, http.StatusNotFound)
	a.post(a.pagos()+"/99999/imprimir", `{}`).quiere(t, http.StatusNotFound)

	// En efectivo sin factura: sin factura en la respuesta, y el comprobante no espera nada.
	s := leer(a.post(a.pagos(), `{"monto_centavos":1000,"imprimir":true,"clave_solicitud":"c-2"}`).quiere(t, http.StatusCreated))
	if s.Factura != nil {
		t.Errorf("efectivo sin factura = %+v", s.Factura)
	}
	if n := impresiones(` AND json_extract(payload_json, '$.facturacion_evento_id') IS NULL AND json_extract(payload_json, '$.reimpresion') = 0`); n != 1 {
		t.Errorf("impresiones sin espera = %d; quiero 1", n)
	}
}
