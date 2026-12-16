// RF-09 RF-10 RF-11 (T-PC6-16, tanda 2): migración 0046_entorno_arca.sql.
// Tabla entorno_arca de una sola fila (id = 1): entorno homologacion|produccion|falso y actualizado_en UTC; nace vacía.
package migrations_test

import "testing"

const altaEntorno = `INSERT INTO entorno_arca (id, entorno, actualizado_en) VALUES (?, ?, ?)`

func TestMigracion0046_AplicadaYVacia(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 46 AND nombre = '0046_entorno_arca.sql'"); n != 1 {
		t.Fatal("falta 0046_entorno_arca.sql en schema_migraciones")
	}
	if n := contar(t, b, "SELECT count(*) FROM entorno_arca"); n != 0 {
		t.Errorf("la tabla nació con %d filas; quiero 0", n)
	}
}

func TestMigracion0046_Checks(t *testing.T) {
	b := abrir(t)
	casos := []struct {
		nombre string
		id     int
		modo   string
		fecha  string
	}{
		{"id 2", 2, "homologacion", ahora},
		{"entorno otro", 1, "otro", ahora},
		{"entorno vacío", 1, "", ahora},
		{"fecha mal formada", 1, "homologacion", "ayer"},
		{"fecha sin milisegundos", 1, "homologacion", "2026-11-29T12:00:00Z"},
	}
	for _, c := range casos {
		if err := exec(t, b, altaEntorno, c.id, c.modo, c.fecha); err == nil {
			t.Errorf("%s: aceptó la fila", c.nombre)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM entorno_arca"); n != 0 {
		t.Fatalf("filas = %d; quiero 0 (ninguna era válida)", n)
	}
	for _, m := range []string{"homologacion", "produccion", "falso"} {
		debeAndar(t, b, `INSERT OR REPLACE INTO entorno_arca (id, entorno, actualizado_en) VALUES (1, ?, ?)`, m, ahora)
	}
	if n := contar(t, b, "SELECT count(*) FROM entorno_arca"); n != 1 {
		t.Errorf("filas = %d; quiero 1 (una sola fila)", n)
	}
}
