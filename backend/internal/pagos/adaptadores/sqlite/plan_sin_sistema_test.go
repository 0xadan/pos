// RN-23.7 (T-AND2-04): la consulta que corre por cada cobro del Cierre Z parte de las ventas sin sistema, no de todos los pagos.
package sqlite

import (
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestVentaSinSistemaPara_NoRecorreLosPagos(t *testing.T) {
	b, err := db.Abrir(t.Context(), t.TempDir()+"/pos.db", migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	filas, err := b.Lector().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+consultaVentaSinSistemaPara, 1, 1, "a", "b", "a", "b")
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var plan []string
	for filas.Next() {
		var (
			id, padre, x int
			paso         string
		)
		if err := filas.Scan(&id, &padre, &x, &paso); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, paso)
	}
	texto := strings.Join(plan, "\n")
	if !strings.Contains(texto, "INDEX venta_sin_sistema (fecha_hora>? AND fecha_hora<?)") || !strings.Contains(texto, "SEARCH p USING INDEX pago_venta") {
		t.Errorf("plan:\n%s", texto)
	}
	for _, paso := range plan {
		if strings.HasPrefix(paso, "SCAN p") || strings.HasPrefix(paso, "SCAN v") || strings.HasPrefix(paso, "SCAN t") {
			t.Errorf("recorre una tabla entera: %s", paso)
		}
	}
}
