// RF-57 T-PC6-22: migración 0069_diseno_publicacion.sql (diseños guardados, ADR 0089).
package migrations_test

import "testing"

func TestMigracionDisenoPublicacion(t *testing.T) {
	b := abrir(t)
	const ins = `INSERT INTO diseno_publicacion (nombre, nombre_clave, plantilla, created_at, updated_at) VALUES (?, ?, 'grilla', ?, ?)`
	id := debeAndar(t, b, ins, "Finde", "finde", ahora, ahora)
	if err := exec(t, b, ins, "FINDE", "finde", ahora, ahora); err == nil {
		t.Error("se aceptó un nombre repetido entre activos")
	}
	if err := exec(t, b, "DELETE FROM diseno_publicacion WHERE id = ?", id); err == nil {
		t.Error("se permitió borrar un diseño")
	}
	debeAndar(t, b, "UPDATE diseno_publicacion SET activo = 0 WHERE id = ?", id)
	debeAndar(t, b, ins, "Finde", "finde", ahora, ahora)
}
