package migrations_test

import "testing"

// RF-26 RN-21 (0070): los permisos nacen apagados y solo valen 0 o 1.
func TestMigracion0070_PermisosCajero(t *testing.T) {
	b := abrir(t)
	if _, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO usuario (nombre, rol, activo, created_at, updated_at)
		VALUES ('Ana', 'CAJERO', 1, '2026-12-23T00:00:00.000Z', '2026-12-23T00:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	var d, c, v int
	if err := b.Lector().QueryRowContext(t.Context(),
		"SELECT puede_descuentos, puede_abrir_cajon, puede_devoluciones FROM usuario WHERE nombre = 'Ana'").Scan(&d, &c, &v); err != nil {
		t.Fatal(err)
	}
	if d+c+v != 0 {
		t.Errorf("permisos iniciales = %d %d %d; quiero todos apagados", d, c, v)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET puede_descuentos = 2"); err == nil {
		t.Error("aceptó un permiso = 2")
	}
}
