// RF-40 @PC-1 (T-PC1-20, decisión 9): precio sugerido = costo + margen de la
// categoría (recargo sobre el costo), hacia arriba al múltiplo.
//
//	POST /api/catalogo/precio-sugerido {costo_centavos, categoria_id}
//	  → 200 {precio_centavos, margen_pb, multiplo_centavos}
package http_test

import (
	"net/http"
	"testing"
)

// RF-40: Bebidas (30%) con múltiplo $50: $800 → $1.040 → $1.050.
func TestHTTP_PrecioSugerido(t *testing.T) {
	a, cat, _ := apiBebidas(t)
	r := a.pedir("POST", "/api/catalogo/precio-sugerido", map[string]any{"costo_centavos": 80_000, "categoria_id": cat}).
		quiere(t, http.StatusOK).objeto(t)
	if num(t, r, "precio_centavos") != 105_000 || num(t, r, "margen_pb") != 3000 || num(t, r, "multiplo_centavos") != 5000 {
		t.Errorf("precio sugerido = %v; quiero 105000, 3000 y 5000", r)
	}
	for nombre, cuerpo := range map[string]any{
		"costo 0":            map[string]any{"costo_centavos": 0, "categoria_id": cat},
		"categoría inválida": map[string]any{"costo_centavos": 80_000, "categoria_id": 99_999},
		"costo decimal":      map[string]any{"costo_centavos": 10.5, "categoria_id": cat},
	} {
		t.Run(nombre, func(t *testing.T) {
			a.pedir("POST", "/api/catalogo/precio-sugerido", cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		})
	}
}
