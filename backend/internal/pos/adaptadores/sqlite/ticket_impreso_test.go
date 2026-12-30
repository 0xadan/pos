package sqlite

import (
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// El outbox nunca se borra: buscar si ya se pidió el ticket corre dentro de una escritura y no puede recorrerlo entero
// (T-AND1-02, D1).
func TestPedidosDeImpresion_UsaElIndice(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	filas, err := b.Lector().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+consultaPedidosDeImpresion, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var plan []string
	for filas.Next() {
		var id, padre, x int
		var detalle string
		if err := filas.Scan(&id, &padre, &x, &detalle); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detalle)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	if p := strings.Join(plan, "; "); !strings.Contains(p, "USING INDEX idx_outbox_impresion_venta (<expr>=?)") {
		t.Errorf("plan = %q", p)
	}
}
