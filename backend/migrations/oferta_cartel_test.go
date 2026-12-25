// RF-16 (T-NUE-134, propuesta 0134, ADR 0119): el modelo de tira «Estante» y la tabla oferta_cartel.
package migrations_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// baseAntesDe abre una base con las migraciones anteriores a la que termina en sufijo, corre las sentencias y la vuelve a
// abrir con todas.
func baseAntesDe(t *testing.T, sufijo string, sentencias ...string) *db.Base {
	t.Helper()
	previas := fstest.MapFS{}
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	encontrada := false
	for _, nombre := range nombres {
		if encontrada = strings.HasSuffix(nombre, sufijo); encontrada {
			break
		}
		b, err := fs.ReadFile(migrations.Archivos, nombre)
		if err != nil {
			t.Fatal(err)
		}
		previas[nombre] = &fstest.MapFile{Data: b}
	}
	if !encontrada {
		t.Fatalf("falta la migración %s", sufijo)
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range sentencias {
		if _, err := vieja.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

// Se conservan los modelos eliminados y el que se usa siempre; «Estante» entra activo.
func TestMigracionModeloCartelEstante(t *testing.T) {
	b := baseAntesDe(t, "_modelo_cartel_estante.sql",
		"UPDATE modelo_cartel_fijo SET activo = 0, updated_at = '2026-12-23T00:00:00.000Z' WHERE clave = 'cinta'",
		"UPDATE modelo_cartel_predeterminado SET clave = 'verduleria', updated_at = '2026-12-23T00:00:00.000Z' WHERE id = 1")
	if n := contar(t, b, "SELECT count(*) FROM modelo_cartel_fijo"); n != 16 {
		t.Errorf("modelos = %d; quiero 16", n)
	}
	for q, quiero := range map[string]int{
		"SELECT count(*) FROM modelo_cartel_fijo WHERE activo = 0":                                                                 1,
		"SELECT count(*) FROM modelo_cartel_fijo WHERE clave = 'cinta' AND activo = 0 AND updated_at = '2026-12-23T00:00:00.000Z'": 1,
		"SELECT count(*) FROM modelo_cartel_fijo WHERE clave = 'estante' AND activo = 1":                                           1,
		"SELECT count(*) FROM modelo_cartel_predeterminado WHERE id = 1 AND clave = 'verduleria'":                                  1,
		"SELECT count(*) FROM pragma_foreign_key_check":                                                                            0,
	} {
		if n := contar(t, b, q); n != quiero {
			t.Errorf("%s = %d; quiero %d", q, n, quiero)
		}
	}
	for _, q := range []string{
		"DELETE FROM modelo_cartel_fijo WHERE clave = 'estante'",
		"UPDATE modelo_cartel_fijo SET clave = 'otro' WHERE clave = 'estante'",
		"UPDATE modelo_cartel_predeterminado SET clave = 'otro' WHERE id = 1",
		"INSERT INTO modelo_cartel_predeterminado (id, updated_at) VALUES (2, '2026-12-23T00:00:00.000Z')",
	} {
		if err := exec(t, b, q); err == nil {
			t.Errorf("aceptó %s", q)
		}
	}
	if err := exec(t, b, "UPDATE modelo_cartel_predeterminado SET clave = 'estante' WHERE id = 1"); err != nil {
		t.Errorf("usar siempre «Estante»: %v", err)
	}
}
