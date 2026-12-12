// RN-23.6 RN-02 RF-11 RF-81 @PC-3 HU-08 (T-PC3-11, tanda 1): la Factura C de un cobro recibido (sin venta_id, con
// cobro_recibido_id) suma al acumulado del CUIT para el tope anual y su NC con CAE resta.
package sqlite_test

import (
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
)

func (e *entornoTope) facturaDeCobro(cuit string, monto int64, fecha string, n int) int64 {
	e.T.Helper()
	f := db.Fecha(e.Reloj.Ahora())
	e.SQL(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, created_at, updated_at) VALUES (?, 'MANUAL', ?, 1, ?, ?)`,
		cuit, "Cuenta cobro "+f+cuit, f, f)
	e.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES ((SELECT max(id) FROM cuenta_cobro), ?, ?, ?, 'TRANSFERENCIA_CVU', 'AFacturar', ?)`, "mp:t"+f+cuit, monto, f, f)
	e.SQL(`INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES ((SELECT max(id) FROM cobro_recibido), ?, 2, 11, 99, '0', 5, ?, 'PendienteCAE', 0, ?, ?)`,
		cuit, monto, f, f)
	var id int64
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT max(id) FROM comprobante_fiscal`).Scan(&id); err != nil {
		e.T.Fatal(err)
	}
	e.emitir(id, fecha)
	return id
}

func TestFacturadoPorCuit_IncluyeCobrosRecibidos_RN23_6(t *testing.T) {
	e := nuevoEntornoTope(t)
	e.factura(fiscaltest.CuitA, 100_000, "2026-06-01") // de una venta: $1.000
	cobro := e.facturaDeCobro(fiscaltest.CuitA, 250_000, "2026-06-02", 1)
	if a := e.acumulado("2025-12-11", "2026-12-11")[fiscaltest.CuitA]; a.Facturado != 350_000 {
		t.Fatalf("facturado = %d; quiero 350000 (la de venta y la del cobro recibido suman)", a.Facturado)
	}
	// Su NC con CAE resta; la NC lleva el cobro_recibido_id de la factura y no tiene venta.
	e.SQL(`INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, cbte_asociado_id, estado, intentos, created_at, updated_at)
		SELECT cobro_recibido_id, cuit, punto_venta, 13, doc_tipo, doc_nro, condicion_iva_receptor, 50000, id, 'PendienteCAE', 0, created_at, created_at
		FROM comprobante_fiscal WHERE id = ?`, cobro)
	var nc int64
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT max(id) FROM comprobante_fiscal`).Scan(&nc); err != nil {
		t.Fatal(err)
	}
	if a := e.acumulado("2025-12-11", "2026-12-11")[fiscaltest.CuitA]; a.Facturado != 350_000 {
		t.Errorf("NC pendiente: facturado = %d; quiero 350000 (todavía no resta)", a.Facturado)
	}
	e.emitir(nc, "2026-06-03")
	if a := e.acumulado("2025-12-11", "2026-12-11")[fiscaltest.CuitA]; a.Facturado != 300_000 {
		t.Errorf("NC con CAE: facturado = %d; quiero 300000", a.Facturado)
	}
}
