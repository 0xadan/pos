// RF-47 RN-21 @PC-1: API de la reimpresión del último ticket con P (T-PC1-17).
//
//	POST /api/caja/ticket/reimprimir-ultimo (sin cuerpo)
//		202: {"numero_ticket": int}
//		404: {"error":{"codigo":"sin_ticket","mensaje":"No hay ticket para reimprimir."}}
//		401 sin_sesion, 403 Origin/Host ajeno, 405 otro método.
//
// La impresión es asíncrona (outbox): 202 = pedida, no impresa.
package http_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

// RF-47 @PC-1
func TestHTTP_ReimprimirUltimo(t *testing.T) {
	const ruta = "/api/caja/ticket/reimprimir-ultimo"

	t.Run("sesión, Origin y método", func(t *testing.T) {
		a := nuevaAPICobro(t)
		vacio := ""
		if s, b := a.hacer("POST", ruta, &vacio, map[string]string{"Origin": "http://" + hostPropio}, false); s != http.StatusUnauthorized || a.codigoErr(b) != "sin_sesion" {
			t.Fatalf("sin sesión = %d %s; quiero 401 sin_sesion", s, b)
		}
		if s, _ := a.hacer("POST", ruta, &vacio, map[string]string{"Origin": "http://evil.example"}, true); s != http.StatusForbidden {
			t.Fatalf("Origin ajeno = %d; quiero 403", s)
		}
		if s, _ := a.get(ruta); s != http.StatusMethodNotAllowed {
			t.Fatalf("GET = %d; quiero 405", s)
		}
	})

	t.Run("sin ventas: 404 sin_ticket con el mensaje para el cajero", func(t *testing.T) {
		a := nuevaAPICobro(t)
		s, b := a.post(ruta, "")
		if s != http.StatusNotFound {
			t.Fatalf("status = %d %s; quiero 404", s, b)
		}
		var env struct {
			Error struct {
				Codigo  string `json:"codigo"`
				Mensaje string `json:"mensaje"`
			} `json:"error"`
		}
		if err := json.Unmarshal(b, &env); err != nil {
			t.Fatalf("cuerpo %q: %v", b, err)
		}
		if env.Error.Codigo != "sin_ticket" || env.Error.Mensaje != "No hay ticket para reimprimir." {
			t.Fatalf("error = %+v", env.Error)
		}
	})

	t.Run("CP-04 cobrado: 202 con el número y un TicketImpresionPedida de reimpresión", func(t *testing.T) {
		a := nuevaAPICobro(t)
		a.sembrarProducto("Aceite", 495_000, "7791000000001")
		a.escanear("7791000000001")
		s, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"EFECTIVO","monto_centavos":495000,"efectivo_recibido_centavos":500000}]}`)
		if s != http.StatusOK {
			t.Fatalf("cobrar = %d %s", s, b)
		}
		var cobro struct {
			Venta struct {
				NumeroTicket int64 `json:"numero_ticket"`
			} `json:"venta"`
		}
		if err := json.Unmarshal(b, &cobro); err != nil || cobro.Venta.NumeroTicket == 0 {
			t.Fatalf("cobro %s: %v", b, err)
		}

		s, b = a.post(ruta, "")
		if s != http.StatusAccepted {
			t.Fatalf("reimprimir = %d %s; quiero 202", s, b)
		}
		var resp map[string]json.RawMessage
		if err := json.Unmarshal(b, &resp); err != nil {
			t.Fatal(err)
		}
		var numero int64
		if err := json.Unmarshal(resp["numero_ticket"], &numero); err != nil || numero != cobro.Venta.NumeroTicket || len(resp) != 1 {
			t.Fatalf("respuesta = %s; quiero solo numero_ticket=%d", b, cobro.Venta.NumeroTicket)
		}

		// Se cobró sin imprimir: ese pedido fue el original y recién el segundo es reimpresión.
		if s, b = a.post(ruta, ""); s != http.StatusAccepted {
			t.Fatalf("segundo pedido = %d %s; quiero 202", s, b)
		}
		var n int
		if err := a.base.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM outbox
			WHERE evento = 'TicketImpresionPedida' AND json_extract(payload_json, '$.reimpresion') = 1`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("TicketImpresionPedida de reimpresión = %d; quiero 1", n)
		}
		if err := a.base.Lector().QueryRowContext(t.Context(),
			"SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_REIMPRESO' AND autorizado_por IS NULL").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("TICKET_REIMPRESO = %d; quiero 1 (sin PIN)", n)
		}
	})
}
