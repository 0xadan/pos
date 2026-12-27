package outbox_test

import (
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/db/dbtest"
)

// RNF-01 (auditoría 2026-12-26, B-018): buscar si ya hay un evento pendiente de ese tipo no recorre todo el outbox, que
// no se borra nunca. Corre dentro de la transacción de un cambio de precio (exportación a la balanza).
func TestPublicarSiNoHayPendiente_NoRecorreElOutbox_B018(t *testing.T) {
	e := nuevoEntorno(t)
	const tipo = "PLUBalanzaExportacionPedida"
	var espia *dbtest.Espia
	var primero, segundo int64
	var nuevo1, nuevo2 bool
	err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		espia = &dbtest.Espia{Ejecutor: tx}
		var err error
		if primero, nuevo1, err = e.ob.PublicarSiNoHayPendiente(t.Context(), espia, tipo, map[string]any{}); err != nil {
			return err
		}
		segundo, nuevo2, err = e.ob.PublicarSiNoHayPendiente(t.Context(), espia, tipo, map[string]any{})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !nuevo1 || nuevo2 || primero != segundo {
		t.Fatalf("publicó %d (nuevo %v) y %d (nuevo %v); quiero el mismo evento, nuevo solo la primera vez", primero, nuevo1, segundo, nuevo2)
	}
	espia.ExigirSinRecorrer(t, e.base.Lector(), "outbox")
}
