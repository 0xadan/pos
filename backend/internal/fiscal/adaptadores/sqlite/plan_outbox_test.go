package sqlite_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db/dbtest"
)

// RNF-01 (auditoría 2026-12-26, B-018): las búsquedas por comprobante, por pago o por venta no recorren enteros el
// outbox ni los comprobantes, que crecen para siempre. Los resultados no cambian.
func TestConsultasFiscales_NoRecorrenLasTablas_B018(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	fac := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 495_000})
	var venta int64
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT venta_id FROM comprobante_fiscal WHERE id = ?`, fac).Scan(&venta); err != nil {
		t.Fatal(err)
	}
	q := e.Base.Lector()

	t.Run("el evento de emisión abierto de un comprobante", func(t *testing.T) {
		espia := &dbtest.Espia{Ejecutor: q}
		if _, _, err := e.Repo.EventoEmisionAbierto(t.Context(), espia, fac); err != nil {
			t.Fatal(err)
		}
		espia.ExigirSinRecorrer(t, q, "outbox")
	})
	t.Run("el tope de la factura de un cobro de cuenta", func(t *testing.T) {
		espia := &dbtest.Espia{Ejecutor: q}
		if _, err := e.Repo.TopeDeComprobante(t.Context(), espia, dominio.Comprobante{ID: fac, PagoID: 99}); err != nil {
			t.Fatal(err)
		}
		espia.ExigirSinRecorrer(t, q, "outbox")
	})
	t.Run("el tope de la factura de un cobro recibido", func(t *testing.T) {
		espia := &dbtest.Espia{Ejecutor: q}
		if _, err := e.Repo.TopeDeComprobante(t.Context(), espia, dominio.Comprobante{ID: fac}); err != nil {
			t.Fatal(err)
		}
		espia.ExigirSinRecorrer(t, q, "outbox")
	})
	t.Run("las facturas de una venta para la devolución", func(t *testing.T) {
		espia := &dbtest.Espia{Ejecutor: q}
		d, err := e.Repo.LeerNC(t.Context(), espia, venta)
		if err != nil || len(d.Facturas) != 1 {
			t.Fatalf("LeerNC = %d facturas, %v; quiero 1", len(d.Facturas), err)
		}
		espia.ExigirSinRecorrer(t, q, "c", "comprobante_fiscal")
	})
}

// RF-10 RN-09 (B-018): el tope que viajó en el pedido de factura se sigue encontrando, y es el del último pedido.
func TestTopeDeComprobante_LeeElDelUltimoPedido_B018(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	const ahora = "2026-12-02T00:30:00.000Z"
	for _, ev := range []struct {
		evento, campo string
		id, tope      int64
	}{
		{"CobroCCFacturacionPedida", "pago_id", 41, 100},
		{"CobroCCFacturacionPedida", "pago_id", 41, 200},
		{"CobroCCFacturacionPedida", "pago_id", 42, 300},
	} {
		e.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, procesado_en, created_at)
			VALUES (?, json_object(?, ?, 'tope_centavos', ?), 'PROCESADO', 1, ?, ?, ?)`, ev.evento, ev.campo, ev.id, ev.tope, ahora, ahora, ahora)
	}
	for pago, quiero := range map[int64]int64{41: 200, 42: 300} {
		tope, err := e.Repo.TopeDeComprobante(t.Context(), e.Base.Lector(), dominio.Comprobante{ID: 1, PagoID: pago})
		if err != nil || tope == nil || *tope != quiero {
			t.Errorf("tope del pago %d = %v, %v; quiero %d", pago, tope, err, quiero)
		}
	}
	if tope, err := e.Repo.TopeDeComprobante(t.Context(), e.Base.Lector(), dominio.Comprobante{ID: 1, PagoID: 43}); err != nil || tope != nil {
		t.Errorf("tope de un pago sin pedido = %v, %v; quiero nil", tope, err)
	}
}
