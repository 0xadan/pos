package sqlite

import (
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// RF-64 RNF-01: la marca de ítem ajustado usa índice; no recorre item_venta
// por cada ítem del informe.
func TestInforme_ConsultaDeItemsSinScanDeAjustes(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	filas, err := b.Lector().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+consultaItemsInforme,
		"2026-12-01T00:00:00.000Z", "2026-12-02T00:00:00.000Z")
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var plan []string
	for filas.Next() {
		var id, padre, sinUso int
		var detalle string
		if err := filas.Scan(&id, &padre, &sinUso, &detalle); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detalle)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	texto := strings.Join(plan, "\n")
	if strings.Contains(texto, "SCAN aj") || !strings.Contains(texto, "item_venta_ajustado") {
		t.Fatalf("plan:\n%s", texto)
	}
}
