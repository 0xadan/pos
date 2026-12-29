// RNF-01 RNF-08 (FIX-20261229-simulacion-3, M1): la búsqueda del próximo evento corre cada segundo dentro de la transacción
// de escritura. Los eventos procesados no se borran nunca: si los recorriera, frenaría las ventas cada vez más.
package outbox

import (
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/db/dbtest"
	"pos/backend/migrations"
)

func TestConsultaToma_NoRecorreLoProcesado(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	for _, orden := range []string{ordenPorID, ordenCaja} {
		consulta, args := consultaToma([]string{"a", "b"}, orden, time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC))
		espia := &dbtest.Espia{Ejecutor: b.Lector(), Consultas: []dbtest.Consulta{{SQL: consulta, Args: args}}}
		espia.ExigirSinRecorrer(t, b.Lector(), "outbox")
	}
}
