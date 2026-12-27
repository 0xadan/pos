package fiscal

import (
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/db/dbtest"
	"pos/backend/migrations"
)

// RNF-01 RF-55 (auditoría 2026-12-26, B-018): al imprimir, saber si la emisión de una factura ya falló no recorre todo
// el outbox, que no se borra nunca: usa el índice de los eventos sin procesar.
func TestEmisionConFalla_NoRecorreElOutbox_B018(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	const ahora = "2026-12-02T00:30:00.000Z"
	for _, fila := range []struct {
		estado, procesado string
		intentos          int
		falla             any
	}{
		{"PROCESADO", ahora, 1, nil},    // ya emitida: no es una falla
		{"PENDIENTE", "", 2, "sin red"}, // falló y espera el reintento
		{"PENDIENTE", "", 0, nil},       // de otro comprobante
	} {
		var procesado any
		if fila.procesado != "" {
			procesado = fila.procesado
		}
		comprobante := 7
		if fila.intentos == 0 {
			comprobante = 8
		}
		if _, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, ultimo_error, procesado_en, created_at)
			VALUES ('ComprobanteEmisionPedida', json_object('comprobante_id', ?), ?, ?, ?, ?, ?, ?)`,
			comprobante, fila.estado, fila.intentos, ahora, fila.falla, procesado, ahora); err != nil {
			t.Fatal(err)
		}
	}
	espia := &dbtest.Espia{Ejecutor: b.Lector()}
	for id, quiero := range map[int64]bool{7: true, 8: false, 9: false} {
		falla, err := emisionConFalla(t.Context(), espia, id)
		if err != nil || falla != quiero {
			t.Errorf("emisionConFalla(%d) = %v, %v; quiero %v", id, falla, err, quiero)
		}
	}
	espia.ExigirSinRecorrer(t, b.Lector(), "outbox")
}
