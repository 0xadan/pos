// RF-18, CP-87 (T-NUE-136, propuesta 0129): FALTANTE_ANOTADO no se borra ni se pisa; solo se quita, una vez.
package migrations_test

import "testing"

func TestMigracionFaltanteAnotado(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	producto := int64(contar(t, b, "SELECT min(id) FROM producto"))
	const ins = "INSERT INTO faltante_anotado (producto_id, usuario_id, quitado_por, quitado_en, created_at) VALUES (?, ?, ?, ?, ?)"
	id := debeAndar(t, b, ins, producto, usuario, nil, nil, ahora)
	otro := debeAndar(t, b, ins, producto, usuario, nil, nil, luego)

	for nombre, args := range map[string][]any{
		"producto inexistente": {99999, usuario, nil, nil, ahora},
		"usuario inexistente":  {producto, 99999, nil, nil, ahora},
		"quitado sin hora":     {producto, usuario, usuario, nil, ahora},
		"quitado sin usuario":  {producto, usuario, nil, luego, ahora},
		"fecha con otra forma": {producto, usuario, nil, nil, "2026-12-01 10:00:00"},
	} {
		if exec(t, b, ins, args...) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	for nombre, q := range map[string]string{
		"borrar":           "DELETE FROM faltante_anotado WHERE id = ?",
		"pisar":            "INSERT OR REPLACE INTO faltante_anotado (id, producto_id, usuario_id, created_at) SELECT id, producto_id, usuario_id, created_at FROM faltante_anotado WHERE id = ?",
		"cambiar la fecha": "UPDATE faltante_anotado SET created_at = '2026-01-01T00:00:00.000Z' WHERE id = ?",
		"cambiar quién":    "UPDATE faltante_anotado SET usuario_id = usuario_id + 1 WHERE id = ?",
	} {
		if exec(t, b, q, id) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	const quitar = "UPDATE faltante_anotado SET quitado_por = ?, quitado_en = ? WHERE id = ?"
	debeAndar(t, b, quitar, usuario, luego, id)
	if exec(t, b, quitar, usuario, luego, id) == nil {
		t.Error("se quitó dos veces")
	}
	if exec(t, b, "UPDATE faltante_anotado SET quitado_por = NULL, quitado_en = NULL WHERE id = ?", id) == nil {
		t.Error("se deshizo la quita")
	}
	if n := contar(t, b, "SELECT count(*) FROM faltante_anotado WHERE quitado_en IS NULL AND id = ?", otro); n != 1 {
		t.Error("la otra marca cambió")
	}
}
