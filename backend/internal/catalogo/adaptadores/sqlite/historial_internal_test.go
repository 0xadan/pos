package sqlite

import (
	"strings"
	"testing"
)

// RNF-01, U-014: la lista de Productos pide el origen del precio en cada página. El historial es de solo agregado y
// crece siempre: se entra por producto con historial_precio_producto, sin recorrerlo ni ordenarlo aparte.
func TestPlanOrigenesDePrecio_UsaElIndice(t *testing.T) {
	b := abrirInterno(t)
	q, args := consultaOrigenesDePrecio([]int64{1, 2, 3})
	plan := planDe(t, b, q, args...)
	if !strings.Contains(plan, "SEARCH h USING INDEX historial_precio_producto (producto_id=?)") {
		t.Errorf("no entra por historial_precio_producto: %s", plan)
	}
	if strings.Contains(plan, "SCAN") || strings.Contains(plan, "TEMP B-TREE") {
		t.Errorf("recorre u ordena de más: %s", plan)
	}
}
