package sqlite_test

import (
	"testing"

	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/shared/db/dbtest"
)

// RNF-01 (auditoría 2026-12-26, B-018): al abrir el detalle de un cobro de cuenta, el tope de su pedido de factura
// se busca por el pago, sin recorrer todo el outbox. El resultado no cambia: el del último pedido.
func TestReceptorDePagoCC_NoRecorreElOutbox_B018(t *testing.T) {
	b, _, _ := abrirBase(t)
	const ahora = "2026-12-02T00:30:00.000Z"
	ej := func(q string, args ...any) int64 {
		t.Helper()
		r, err := b.Escritor().ExecContext(t.Context(), q, args...)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := r.LastInsertId()
		return id
	}
	ej(`PRAGMA foreign_keys = OFF`)
	mov := ej(`INSERT INTO movimiento_cc (cliente_id, usuario_id, tipo, monto_centavos, turno_id, fecha_hora, facturado, receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva, created_at)
		VALUES (1, 1, 'PAGO', -5000, 1, ?, 0, 96, 30123456, 5, ?)`, ahora, ahora)
	pago := ej(`INSERT INTO pago (movimiento_cc_id, turno_id, medio, monto_centavos, estado, created_at)
		VALUES (?, 1, 'EFECTIVO', 5000, 'APROBADO', ?)`, mov, ahora)
	for _, tope := range []int64{100, 200} {
		ej(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, procesado_en, created_at)
			VALUES ('CobroCCFacturacionPedida', json_object('pago_id', ?, 'tope_centavos', ?), 'PROCESADO', 1, ?, ?, ?)`, pago, tope, ahora, ahora, ahora)
	}
	ej(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, procesado_en, created_at)
		VALUES ('CobroCCFacturacionPedida', json_object('pago_id', ?, 'tope_centavos', 999), 'PROCESADO', 1, ?, ?, ?)`, pago+1, ahora, ahora, ahora)

	repo := sqlite.NuevoRepositorio(b)
	espia := &dbtest.Espia{Ejecutor: b.Lector()}
	con, tope, err := repo.ReceptorDePagoCC(t.Context(), espia, pago)
	if err != nil || !con || tope == nil || *tope != 200 {
		t.Fatalf("ReceptorDePagoCC = %v, %v, %v; quiero con receptor y tope 200", con, tope, err)
	}
	espia.ExigirSinRecorrer(t, b.Lector(), "o", "outbox")
}
