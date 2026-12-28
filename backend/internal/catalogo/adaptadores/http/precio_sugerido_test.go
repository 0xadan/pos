// RF-40 @PC-1 (T-PC1-20, decisión 9): precio sugerido = costo + margen de la
// categoría (recargo sobre el costo), al múltiplo más cercano.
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

// RF-40 (T-DIS-13): margen_pb opcional, en puntos básicos; si viene gana
// sobre el de la categoría y no hace falta categoría. Fuera de 0..100.000 o
// no entero = 400 datos_invalidos.
func TestHTTP_PrecioSugerido_MargenPropio(t *testing.T) {
	a, cat, _ := apiBebidas(t)
	casos := []struct {
		nombre         string
		cuerpo         map[string]any
		precio, margen int64
	}{
		// $800 + 40,10 % = $1.120,80 → al más cercano, $1.100.
		{"gana sobre la categoría", map[string]any{"costo_centavos": 80_000, "categoria_id": cat, "margen_pb": 4010}, 110_000, 4010},
		{"sin categoría", map[string]any{"costo_centavos": 80_000, "margen_pb": 5000}, 120_000, 5000},
		{"margen 0", map[string]any{"costo_centavos": 80_000, "categoria_id": 0, "margen_pb": 0}, 80_000, 0},
		{"null = el de la categoría", map[string]any{"costo_centavos": 80_000, "categoria_id": cat, "margen_pb": nil}, 105_000, 3000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			r := a.pedir("POST", "/api/catalogo/precio-sugerido", c.cuerpo).quiere(t, http.StatusOK).objeto(t)
			if num(t, r, "precio_centavos") != c.precio || num(t, r, "margen_pb") != c.margen || num(t, r, "multiplo_centavos") != 5000 {
				t.Errorf("precio sugerido = %v; quiero %d, %d y 5000", r, c.precio, c.margen)
			}
		})
	}
	for nombre, cuerpo := range map[string]any{
		"margen negativo":            map[string]any{"costo_centavos": 80_000, "categoria_id": cat, "margen_pb": -1},
		"margen arriba del tope":     map[string]any{"costo_centavos": 80_000, "categoria_id": cat, "margen_pb": 100_001},
		"margen decimal":             map[string]any{"costo_centavos": 80_000, "categoria_id": cat, "margen_pb": 30.5},
		"margen texto":               map[string]any{"costo_centavos": 80_000, "categoria_id": cat, "margen_pb": "30"},
		"sin categoría y sin margen": map[string]any{"costo_centavos": 80_000},
	} {
		t.Run(nombre, func(t *testing.T) {
			a.pedir("POST", "/api/catalogo/precio-sugerido", cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		})
	}
}
