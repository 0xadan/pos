// RN-09 RN-11 CP-08 CP-47 @PC-3 HU-08 (T-PC3-12): contrato HTTP del receptor en Alt+W (contabilidad). Importes en centavos.
//
//	POST /api/clientes/{id}/pagos suma "receptor": {"doc_tipo":96|80|86,"doc_nro":"...","condicion_iva":int} (opcional)
//	  - digital con facturable >= tope y sin receptor: 400 {"error":{"codigo":"falta_receptor"}} y nada escrito
//	  - receptor con forma inválida (donde se guarda): 400 datos_invalidos
//	GET /api/clientes/{id}/aptitud-cobro-cc?medio=QR&monto=500000 (solo lectura)
//	  -> 200 {"exige_receptor":bool,"facturable_centavos":int,"tope_centavos":int}
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

const (
	topeHTTP = 500_000 // $5.000
	dniHTTP  = "30123456"
)

func (a *apiDigital) cuerpoQR(monto int64, receptor string) string {
	r := ""
	if receptor != "" {
		r = `,"receptor":` + receptor
	}
	return fmt.Sprintf(`{"clave_solicitud":"k-test","monto_centavos":%d,"medio":"QR","cuenta_cobro_id":%d%s}`, monto, a.cuenta, r)
}

func (a *apiDigital) rastro() [4]int {
	return [4]int{
		a.contar(`SELECT count(*) FROM movimiento_cc WHERE tipo = 'PAGO'`),
		a.contar(`SELECT count(*) FROM pago WHERE movimiento_cc_id IS NOT NULL`),
		a.contar(`SELECT count(*) FROM imputacion_cc`),
		a.contar(`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`),
	}
}

// RN-09 CP-08: $5.000 facturables igual al tope sin receptor = 400 falta_receptor, sin rastro.
func TestPOSTPagosCC_FaltaReceptor_400Codigo(t *testing.T) {
	a := nuevaAPIDigitalConTope(t, topeHTTP)
	antes := a.rastro()
	r := a.post(a.pagos(), a.cuerpoQR(topeHTTP, "")).quiere(t, http.StatusBadRequest)
	if cod := r.codigoError(t); cod != "falta_receptor" {
		t.Errorf("código = %s; quiero falta_receptor", cod)
	}
	if a.rastro() != antes {
		t.Errorf("rastro %v -> %v; quiero idéntico", antes, a.rastro())
	}
	// Un centavo menos que el tope: sin pedir nada (CP-47: sigue como hoy).
	a.post(a.pagos(), a.cuerpoQR(topeHTTP-1, "")).quiere(t, http.StatusCreated)
}

// RN-11: el receptor enviado tiene que tener forma válida; 1/4/6 exigen CUIT.
func TestPOSTPagosCC_ReceptorInvalido_400(t *testing.T) {
	a := nuevaAPIDigitalConTope(t, topeHTTP)
	antes := a.rastro()
	for nombre, rec := range map[string]string{
		"DNI corto":            `{"doc_tipo":96,"doc_nro":"123","condicion_iva":5}`,
		"CUIT con DV malo":     `{"doc_tipo":80,"doc_nro":"20123456787","condicion_iva":6}`,
		"DNI con monotributo":  `{"doc_tipo":96,"doc_nro":"30123456","condicion_iva":6}`,
		"tipo de documento 99": `{"doc_tipo":99,"doc_nro":"0","condicion_iva":5}`,
	} {
		r := a.post(a.pagos(), a.cuerpoQR(topeHTTP, rec)).quiere(t, http.StatusBadRequest)
		if cod := r.codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s: código = %s; quiero datos_invalidos", nombre, cod)
		}
		if strings.Contains(string(r.cuerpo), "20123456787") {
			t.Errorf("%s: el mensaje de error repite el documento", nombre)
		}
	}
	if a.rastro() != antes {
		t.Errorf("rastro %v -> %v; quiero idéntico", antes, a.rastro())
	}
}

// RN-09 RN-11: con receptor válido el cobro se crea (201) y el documento queda en el movimiento, no en el evento.
func TestPOSTPagosCC_ConReceptor_201(t *testing.T) {
	a := nuevaAPIDigitalConTope(t, topeHTTP)
	r := a.post(a.pagos(), a.cuerpoQR(topeHTTP, `{"doc_tipo":96,"doc_nro":"`+dniHTTP+`","condicion_iva":5}`)).quiere(t, http.StatusCreated)
	if strings.Contains(string(r.cuerpo), dniHTTP) {
		t.Errorf("la respuesta repite el documento: %s", r.cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM movimiento_cc WHERE receptor_doc_tipo = 96 AND receptor_doc_nro = ? AND receptor_condicion_iva = 5`, dniHTTP); n != 1 {
		t.Errorf("movimientos con receptor = %d; quiero 1", n)
	}
	var payload string
	if err := a.base.Lector().QueryRowContext(t.Context(), `SELECT payload_json FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(payload, dniHTTP) || !strings.Contains(payload, `"tope_centavos":500000`) {
		t.Errorf("payload = %s; quiero tope_centavos 500000 y sin documento", payload)
	}
}

// Efectivo con receptor enviado y facturable 0 con tope normal: sin pedir ni guardar.
func TestPOSTPagosCC_Efectivo_NoPideReceptor(t *testing.T) {
	a := nuevaAPIDigitalConTope(t, topeHTTP)
	a.post(a.pagos(), `{"clave_solicitud":"k-test","monto_centavos":800000}`).quiere(t, http.StatusCreated)
}

// Aptitud (solo lectura): exige sobre el tope, no exige debajo, tope 0 no exige, efectivo no exige; no escribe.
func TestGETAptitudCobroCC(t *testing.T) {
	type aptitud struct {
		Exige      bool  `json:"exige_receptor"`
		Facturable int64 `json:"facturable_centavos"`
		Tope       int64 `json:"tope_centavos"`
	}
	casos := []struct {
		nombre, query string
		tope          int64
		quiero        aptitud
	}{
		{"exige igual al tope", "medio=QR&monto=500000", topeHTTP, aptitud{true, 500_000, topeHTTP}},
		{"no exige un centavo menos", "medio=QR&monto=499999", topeHTTP, aptitud{false, 499_999, topeHTTP}},
		{"tope 0 nunca exige", "medio=QR&monto=800000", 0, aptitud{false, 800_000, 0}},
		{"efectivo no exige", "medio=EFECTIVO&monto=800000", topeHTTP, aptitud{false, 0, topeHTTP}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a := nuevaAPIDigitalConTope(t, c.tope)
			antes := a.rastro()
			r := a.get(fmt.Sprintf("/api/clientes/%d/aptitud-cobro-cc?%s", a.cliente, c.query)).quiere(t, http.StatusOK)
			var got aptitud
			if err := json.Unmarshal(r.cuerpo, &got); err != nil {
				t.Fatal(err)
			}
			if got != c.quiero {
				t.Errorf("aptitud = %+v; quiero %+v (cuerpo %s)", got, c.quiero, r.cuerpo)
			}
			if conDecimalesHTTP.Match(r.cuerpo) {
				t.Errorf("respuesta con decimales: %s", r.cuerpo)
			}
			if a.rastro() != antes {
				t.Errorf("la consulta escribió filas: %v -> %v", antes, a.rastro())
			}
		})
	}
	a := nuevaAPIDigitalConTope(t, topeHTTP)
	for _, q := range []string{"medio=QR&monto=0", "medio=QR&monto=abc", "medio=CHEQUE&monto=100", "medio=QR"} {
		if cod := a.get(fmt.Sprintf("/api/clientes/%d/aptitud-cobro-cc?%s", a.cliente, q)).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s: código = %s; quiero datos_invalidos", q, cod)
		}
	}
}
