// T-PC4-02 (RF-32, RN-21): migración 0035_operador_dispositivo.sql. Agrega
// dispositivo.operador_usuario_id (NULL = Dueño) con clave foránea a usuario.
package migrations_test

import (
	"testing"
)

// RF-32: 0035 aplicada y la columna existe, nullable, sin valor por defecto.
func TestOperadorDispositivo0035_Columna(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 35 AND nombre = '0035_operador_dispositivo.sql'"); n != 1 {
		t.Fatal("falta 0035_operador_dispositivo.sql en schema_migraciones")
	}
	var tipo string
	var notnull int
	var def *string
	err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT type, \"notnull\", dflt_value FROM pragma_table_info('dispositivo') WHERE name = 'operador_usuario_id'").Scan(&tipo, &notnull, &def)
	if err != nil {
		t.Fatalf("falta dispositivo.operador_usuario_id: %v", err)
	}
	if tipo != "INTEGER" || notnull != 0 || def != nil {
		t.Errorf("columna = %s notnull=%d default=%v; quiero INTEGER nullable sin default", tipo, notnull, def)
	}
}

// RF-32 supuesto 9: los dispositivos existentes quedan con NULL (opera el Dueño).
func TestOperadorDispositivo0035_ExistentesEnNull(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM dispositivo WHERE operador_usuario_id IS NOT NULL"); n != 0 {
		t.Errorf("%d dispositivos con operador; quiero 0", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM dispositivo"); n == 0 {
		t.Error("tendría que haber al menos la «Caja PC» sembrada")
	}
}

// RF-32: la columna tiene clave foránea a usuario(id).
func TestOperadorDispositivo0035_ClaveForanea(t *testing.T) {
	b := abrir(t)
	var tabla, hacia string
	err := b.Escritor().QueryRowContext(t.Context(),
		`SELECT "table", "to" FROM pragma_foreign_key_list('dispositivo') WHERE "from" = 'operador_usuario_id'`).Scan(&tabla, &hacia)
	if err != nil {
		t.Fatalf("sin clave foránea: %v", err)
	}
	if tabla != "usuario" || hacia != "id" {
		t.Errorf("FK hacia %s(%s); quiero usuario(id)", tabla, hacia)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE dispositivo SET operador_usuario_id = 99999"); err == nil {
		t.Error("aceptó un operador que no existe")
	}
}
