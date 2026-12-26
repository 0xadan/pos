// RF-55 RF-38 (ADR 0124): rehecha la factura anulada de un pago, con la venta se imprime la nueva; la vieja, de a una.
package fiscal_test

import (
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
)

func TestFuente_FacturaRehecha(t *testing.T) {
	x := nuevoFx(t)
	vieja, venta := x.comprobante(fiscaltest.DatosComprobante{Monto: 495000})
	x.facturar(vieja, 1)
	nc := x.NuevaNC(vieja, 495000)
	x.SQL(`UPDATE comprobante_fiscal SET numero = 1, fecha_cbte = '2026-12-05' WHERE id = ?`, nc)
	x.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '70123456789013', cae_vto = '2026-12-15' WHERE id = ?`, nc)
	x.SQL(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE id = ?`, vieja)
	quiero := func(pendientes int, ids ...int64) {
		t.Helper()
		r, err := x.f.FacturasDeVenta(t.Context(), venta, 0)
		if err != nil || len(r.Facturas) != len(ids) || r.Pendientes != pendientes {
			t.Fatalf("facturas = %+v, %v; quiero %v y %d en trámite", r, err, ids, pendientes)
		}
		for i, id := range ids {
			if r.Facturas[i].ComprobanteID != id {
				t.Fatalf("factura %d = %d; quiero %d", i, r.Facturas[i].ComprobanteID, id)
			}
		}
	}
	quiero(0, vieja) // sin rehacer, como hoy
	x.SQL(`INSERT INTO comprobante_fiscal (venta_id, pago_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at)
		SELECT venta_id, pago_id, cuit, punto_venta, 11, 99, '0', 5, monto_centavos, 'PendienteCAE', 0, created_at, updated_at
		FROM comprobante_fiscal WHERE id = ?`, vieja)
	var nueva int64
	if err := x.Base.Lector().QueryRowContext(t.Context(), `SELECT max(id) FROM comprobante_fiscal`).Scan(&nueva); err != nil {
		t.Fatal(err)
	}
	quiero(1)
	x.facturar(nueva, 2)
	quiero(0, nueva)
	if f, err := x.f.Factura(t.Context(), vieja); err != nil || f.ComprobanteID != vieja {
		t.Fatalf("la vieja, de a una = %+v, %v", f, err)
	}
}
