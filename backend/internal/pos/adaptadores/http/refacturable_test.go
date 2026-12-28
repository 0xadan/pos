package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// B-060: GET /api/ventas/{id} dice cuánto se puede volver a facturar, con la misma cuenta que «Facturar de nuevo»
// (ADR 0109 y 0124).
func TestHTTPDetalleVenta_Refacturable(t *testing.T) {
	a := nuevaAPINC(t)
	leer := func(venta int64) int64 {
		t.Helper()
		s, b := a.get(fmt.Sprintf("/api/ventas/%d", venta))
		if s != http.StatusOK {
			t.Fatalf("detalle = %d %s", s, b)
		}
		var out struct {
			Refacturable *int64 `json:"refacturable_centavos"`
		}
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		if out.Refacturable == nil {
			t.Fatalf("falta refacturable_centavos: %s", b)
		}
		return *out.Refacturable
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := a.base.Escritor().ExecContext(t.Context(), q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	// anular deja una Nota de Crédito autorizada sobre la factura.
	numeroNC := 0
	anular := func(factura, monto int64) int64 {
		t.Helper()
		numeroNC++
		exec(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
			monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at)
			SELECT venta_id, NULL, cuit, punto_venta, 13, doc_tipo, doc_nro, condicion_iva_receptor, ?, id, 'PendienteCAE', 0, created_at, created_at
			FROM comprobante_fiscal WHERE id = ?`, monto, factura)
		nc := a.ids(`SELECT max(id) FROM comprobante_fiscal`)[0]
		exec(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-01' WHERE id = ?`, numeroNC, nc)
		exec(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = ?, cae_vto = '2026-12-11' WHERE id = ?`, fmt.Sprintf("7200000000000%d", numeroNC), nc)
		return nc
	}

	// La «C» de una venta en efectivo, anulada en parte y después facturada de nuevo por eso.
	v := a.vender(map[string]int64{"Queso": 800_000}, []string{"Queso"}, `{"medio":"EFECTIVO","monto_centavos":800000,"efectivo_recibido_centavos":800000}`)
	c := a.factura(v.ID, 0, 800_000, "FacturadaCAE", 1)
	if got := leer(v.ID); got != 0 {
		t.Errorf("sin anular: %d; quiero 0", got)
	}
	nc := anular(c, 300_050)
	exec(`INSERT INTO nota_credito_venta (venta_id, comprobante_id, nota_credito_id, monto_centavos, total, motivo, clave_solicitud,
		usuario_id, autorizado_por, created_at)
		SELECT ?, ?, ?, 300050, 0, 'Error', 'clave-c', id, id, '2026-12-01T12:00:00.000Z' FROM usuario WHERE rol = 'DUENO'`, v.ID, c, nc)
	exec(`UPDATE comprobante_fiscal SET estado = 'ConNCParcial' WHERE id = ?`, c)
	if got := leer(v.ID); got != 300_050 {
		t.Errorf("anulada en parte: %d; quiero 300050", got)
	}
	a.factura(v.ID, 0, 300_050, "FacturadaCAE", 2)
	if got := leer(v.ID); got != 0 {
		t.Errorf("ya facturada de nuevo: %d; quiero 0", got)
	}

	// La factura de un pago digital: se rehace entera (ADR 0124), y con la nota en trámite todavía no.
	d := a.vender(map[string]int64{"Jamón": 1_000_000}, []string{"Jamón"},
		`{"medio":"TRANSFERENCIA","monto_centavos":1000000,"cuenta_cobro_id":`+strconvI(a.cuenta1)+`}`)
	f := a.factura(d.ID, d.Pagos[0], 1_000_000, "FacturadaCAE", 4)
	anular(f, 1_000_000)
	exec(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE id = ?`, f)
	if got := leer(d.ID); got != 1_000_000 {
		t.Errorf("pago anulado: %d; quiero 1000000", got)
	}
	a.factura(d.ID, d.Pagos[0], 1_000_000, "FacturadaCAE", 5)
	if got := leer(d.ID); got != 0 {
		t.Errorf("pago ya facturado de nuevo: %d; quiero 0", got)
	}
}
