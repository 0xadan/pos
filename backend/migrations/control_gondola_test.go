// RF-96 (T-AND3-04): CONTROL_GONDOLA es de solo agregado.
package migrations_test

import "testing"

const insControl = `INTO control_gondola (id, producto_id, coincide, precio_centavos, usuario_id, controlado_en, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?)`

func TestControlGondola_SoloAgregado(t *testing.T) {
	b := abrir(t)
	u := debeAndar(t, b, "INSERT INTO usuario (nombre, rol, activo, created_at, updated_at) VALUES ('Ana', 'CAJERO', 1, ?, ?)", ahora, ahora)
	p, _ := productoNormalDePrueba(t, b)
	debeAndar(t, b, "INSERT "+insControl, 1, p, 0, 485000, u, ahora, ahora)
	// El mismo producto se controla muchas veces.
	debeAndar(t, b, "INSERT "+insControl, 2, p, 1, 485000, u, ahora, ahora)
	for nombre, args := range map[string][]any{
		"fila pisada":        {1, p, 1, 485000, u, ahora, ahora},
		"producto ajeno":     {3, 999, 1, 485000, u, ahora, ahora},
		"usuario ajeno":      {3, p, 1, 485000, 999, ahora, ahora},
		"coincide raro":      {3, p, 2, 485000, u, ahora, ahora},
		"sin precio":         {3, p, 1, 0, u, ahora, ahora},
		"fecha mal hecha":    {3, p, 1, 485000, u, "2026-12-30", ahora},
		"creado mal escrito": {3, p, 1, 485000, u, ahora, "ayer"},
	} {
		for _, como := range []string{"INSERT ", "INSERT OR REPLACE "} {
			if err := exec(t, b, como+insControl, args...); err == nil {
				t.Errorf("%s con %s: se aceptó", nombre, como)
			}
		}
	}
	for _, q := range []string{"UPDATE control_gondola SET coincide = 1", "DELETE FROM control_gondola"} {
		if err := exec(t, b, q); err == nil {
			t.Errorf("se aceptó %s", q)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM control_gondola WHERE id = 1 AND coincide = 0"); n != 1 {
		t.Errorf("filas = %d", n)
	}
}
