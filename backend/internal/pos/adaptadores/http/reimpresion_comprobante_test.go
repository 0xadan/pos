// RF-55 RN-13 RN-21 11.1 (T-PC3-06): POST /api/ventas/{id}/comprobantes/{cid}/imprimir (botón
// "Imprimir factura" de Alt+T).
//
//	202 {"numero_ticket": int}; audita TICKET_REIMPRESO sin PIN y publica TicketImpresionPedida con
//	comprobante_id. 404 no_existe (otra venta o inexistente), 409 sin_cae "Esa factura todavía no tiene CAE.",
//	400 datos_invalidos (ids mal formados), 401 sin sesión, 403 Origin ajeno, 405 GET.
package http_test

import (
	"context"
	"net/http"
	"strconv"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
)

type comprobantesPorVenta map[int64]struct {
	venta  int64
	conCAE bool
}

func (c comprobantesPorVenta) ComprobanteImprimible(_ context.Context, _ db.Ejecutor, ventaID, cid int64) error {
	x, ok := c[cid]
	switch {
	case !ok || x.venta != ventaID:
		return dominio.ErrNoExiste
	case !x.conCAE:
		return dominio.ErrComprobanteSinCAE
	}
	return nil
}

func TestHTTP_ImprimirComprobante(t *testing.T) {
	a := nuevaAPICobro(t, conAPIComprobantes(comprobantesPorVenta{501: {venta: 1, conCAE: true}, 502: {venta: 1, conCAE: false}}))
	a.sembrarProducto("Aceite", 495_000, "7791000000001")
	a.escanear("7791000000001")
	if s, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"EFECTIVO","monto_centavos":495000,"efectivo_recibido_centavos":500000}]}`); s != http.StatusOK {
		t.Fatalf("cobrar = %d %s", s, b)
	}
	var venta int64
	if err := a.base.Lector().QueryRowContext(t.Context(), `SELECT id FROM venta ORDER BY id DESC LIMIT 1`).Scan(&venta); err != nil {
		t.Fatal(err)
	}
	if venta != 1 {
		t.Fatalf("la primera venta de una base nueva tiene id 1, tiene %d", venta)
	}
	ruta := func(v, c int64) string {
		return "/api/ventas/" + strconv.FormatInt(v, 10) + "/comprobantes/" + strconv.FormatInt(c, 10) + "/imprimir"
	}

	t.Run("venta o comprobante mal formados: 400", func(t *testing.T) {
		for _, r := range []string{"/api/ventas/x/comprobantes/1/imprimir", "/api/ventas/1/comprobantes/0/imprimir"} {
			s, b := a.post(r, "")
			if s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
				t.Errorf("%s = %d %s; quiero 400 datos_invalidos", r, s, b)
			}
		}
	})
	t.Run("comprobante inexistente: 404 y sin rastro", func(t *testing.T) {
		s, b := a.post(ruta(venta, 9999), "")
		if s != http.StatusNotFound || a.codigoErr(b) != "no_existe" {
			t.Errorf("= %d %s; quiero 404 no_existe", s, b)
		}
		var n int
		_ = a.base.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_REIMPRESO'`).Scan(&n)
		if n != 0 {
			t.Errorf("TICKET_REIMPRESO = %d; quiero 0", n)
		}
	})
	t.Run("sin CAE: 409 sin_cae", func(t *testing.T) {
		s, b := a.post(ruta(venta, 502), "")
		if s != http.StatusConflict || a.codigoErr(b) != "sin_cae" {
			t.Errorf("= %d %s; quiero 409 sin_cae", s, b)
		}
	})
	t.Run("con CAE: 202, auditoría sin PIN y ticket solo-factura", func(t *testing.T) {
		s, b := a.post(ruta(venta, 501), "")
		if s != http.StatusAccepted {
			t.Fatalf("= %d %s; quiero 202", s, b)
		}
		var n int
		if err := a.base.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM outbox WHERE evento = 'TicketImpresionPedida'
			AND json_extract(payload_json, '$.comprobante_id') = 501 AND json_extract(payload_json, '$.reimpresion') = 1`).Scan(&n); err != nil || n != 1 {
			t.Errorf("TicketImpresionPedida con comprobante_id = %d (%v); quiero 1", n, err)
		}
		if err := a.base.Lector().QueryRowContext(t.Context(),
			`SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_REIMPRESO' AND autorizado_por IS NULL`).Scan(&n); err != nil || n != 1 {
			t.Errorf("TICKET_REIMPRESO sin PIN = %d (%v); quiero 1", n, err)
		}
	})
	t.Run("GET no vale", func(t *testing.T) {
		if s, _ := a.get(ruta(venta, 1)); s != http.StatusMethodNotAllowed {
			t.Errorf("GET = %d; quiero 405", s)
		}
	})
}
