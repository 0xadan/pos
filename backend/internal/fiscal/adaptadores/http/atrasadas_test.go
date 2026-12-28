// RF-09 RN-21 (T-NUE-110, I41): el 409 facturas_atrasadas lleva la lista y el total; con confirmar_atrasadas se guarda.
//
//	PUT  /api/fiscal/cuits/{cuit}             {…,confirmar_atrasadas}  -> 409 {"error":{"codigo":"facturas_atrasadas","mensaje",
//	POST /api/fiscal/cuits/{cuit}/certificado {…,confirmar_atrasadas}      "facturas":[{"venta_id","pago_id","cobrado","monto_centavos"}],"total_centavos"}}
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

func TestFacturasAtrasadas_RF09(t *testing.T) {
	a := nuevaAPIC(t)
	a.Sembrar(fiscaltest.CuitB, true)
	v := a.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 140_000, Cuit: fiscaltest.CuitB})
	f := db.Fecha(a.Reloj.Ahora())
	a.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES (?, ?, 'PENDIENTE', 0, ?, ?)`,
		servicio.EventoVentaFacturacionPedida, fmt.Sprintf(`{"venta_id":%d,"politica":"digitales"}`, v.ID), f, f)

	par := fiscaltest.Par(t, fiscaltest.CuitB, 200)
	ruta := "/api/fiscal/cuits/" + fiscaltest.CuitB
	cert, _ := json.Marshal(map[string]any{"cert_pem": string(par.CertPEM), "clave_pem": string(par.ClavePEM), "pin": string(fiscaltest.PIN)})
	certSi, _ := json.Marshal(map[string]any{"cert_pem": string(par.CertPEM), "clave_pem": string(par.ClavePEM), "pin": string(fiscaltest.PIN), "confirmar_atrasadas": true})
	avisa := func(r respuesta) {
		t.Helper()
		if c := r.quiere(t, http.StatusConflict).codigoError(t); c != "facturas_atrasadas" {
			t.Fatalf("código = %s", c)
		}
		var e struct {
			Error struct {
				Facturas []struct {
					VentaID       *int64 `json:"venta_id"`
					PagoID        *int64 `json:"pago_id"`
					Cobrado       string `json:"cobrado"`
					MontoCentavos int64  `json:"monto_centavos"`
				} `json:"facturas"`
				Total int64 `json:"total_centavos"`
			} `json:"error"`
		}
		if err := json.Unmarshal(r.cuerpo, &e); err != nil {
			t.Fatal(err)
		}
		if fs := e.Error.Facturas; e.Error.Total != 140_000 || len(fs) != 1 || fs[0].VentaID == nil || *fs[0].VentaID != v.ID ||
			fs[0].PagoID == nil || *fs[0].PagoID != v.Pagos[0] || fs[0].MontoCentavos != 140_000 || fs[0].Cobrado != f {
			t.Errorf("cuerpo = %s", r.cuerpo)
		}
	}
	avisa(a.put(ruta, `{"punto_venta":3,"pin":"7391"}`))
	a.put(ruta, `{"punto_venta":3,"pin":"7391","confirmar_atrasadas":true}`).quiere(t, http.StatusOK)
	avisa(a.post(ruta+"/certificado", string(cert)))
	a.post(ruta+"/certificado", string(certSi)).quiere(t, http.StatusOK)
}
