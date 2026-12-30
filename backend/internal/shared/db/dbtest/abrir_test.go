// RNF-14: la base que reciben las pruebas es la misma que dejan las migraciones (FIX-20261230-pruebas-rapidas).
package dbtest_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/db/dbtest"
	"pos/backend/migrations"
)

func abrirEn(t *testing.T, ruta string) *db.Base {
	t.Helper()
	b, err := dbtest.Abrir(t.Context(), ruta)
	if err != nil {
		t.Fatalf("dbtest.Abrir: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

// contenido devuelve el esquema y las filas de todas las tablas, sin la hora en que se aplicó cada migración.
func contenido(t *testing.T, b *db.Base) []string {
	t.Helper()
	leer := func(q string) []string {
		filas, err := b.Lector().QueryContext(t.Context(), q)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		defer filas.Close()
		var r []string
		for filas.Next() {
			var s string
			if err := filas.Scan(&s); err != nil {
				t.Fatal(err)
			}
			r = append(r, s)
		}
		if err := filas.Err(); err != nil {
			t.Fatal(err)
		}
		return r
	}
	todo := leer("SELECT type || ' ' || name || ' ' || coalesce(sql, '') FROM sqlite_master ORDER BY type, name")
	todo = append(todo, leer("SELECT version || ' ' || nombre || ' ' || checksum FROM schema_migraciones ORDER BY version")...)
	for _, tabla := range leer("SELECT name FROM sqlite_master WHERE type = 'table' ORDER BY name") {
		todo = append(todo, tabla+": "+leer(`SELECT count(*) FROM "` + tabla + `"`)[0])
	}
	return todo
}

func TestAbrir_IgualQueMigrarDesdeCero(t *testing.T) {
	directa, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer directa.Cerrar()
	quiero := contenido(t, directa)
	if len(quiero) < 100 {
		t.Fatalf("la base migrada tiene %d renglones de contenido; la comparación no mira nada", len(quiero))
	}
	if tengo := contenido(t, abrirEn(t, filepath.Join(t.TempDir(), "pos.db"))); !slices.Equal(tengo, quiero) {
		t.Errorf("la copia no es igual a la base migrada desde cero:\n%s\n--- quiero\n%s",
			strings.Join(tengo, "\n"), strings.Join(quiero, "\n"))
	}
}

// Lo que escribe una prueba no aparece en la base de otra.
func TestAbrir_CadaBaseEsAparte(t *testing.T) {
	const cuantos = "SELECT count(*) FROM usuario"
	contar := func(b *db.Base) (n int) {
		t.Helper()
		if err := b.Escritor().QueryRowContext(t.Context(), cuantos).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	una := abrirEn(t, filepath.Join(t.TempDir(), "pos.db"))
	antes := contar(una)
	if _, err := una.Escritor().ExecContext(t.Context(), `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at)
		VALUES ('Ana', 'CAJERO', 0, 1, '2026-12-30T12:00:00.000Z', '2026-12-30T12:00:00.000Z')`); err != nil {
		t.Fatal(err)
	}
	if n := contar(una); n != antes+1 {
		t.Fatalf("la base escrita tiene %d usuarios; quiero %d", n, antes+1)
	}
	if n := contar(abrirEn(t, filepath.Join(t.TempDir(), "pos.db"))); n != antes {
		t.Errorf("la base siguiente tiene %d usuarios; quiero %d", n, antes)
	}
}

// Una base que ya existe se abre como está: reabrir es parte de lo que prueban los reinicios.
func TestAbrir_NoPisaUnaBaseExistente(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b := abrirEn(t, ruta)
	if _, err := b.Escritor().ExecContext(t.Context(), "CREATE TABLE marca (x INTEGER)"); err != nil {
		t.Fatal(err)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := abrirEn(t, ruta).Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM sqlite_master WHERE name = 'marca'").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Error("dbtest.Abrir pisó una base que ya existía")
	}
	if err := dbtest.Sembrar(t.Context(), ruta); !os.IsExist(err) {
		t.Errorf("Sembrar sobre una base existente = %v; quiero que se niegue", err)
	}
}

// RNF-14: el archivo queda en 0600, como lo crea db.Abrir.
func TestSembrar_Permisos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	if err := dbtest.Sembrar(t.Context(), ruta); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if p := info.Mode().Perm(); p != 0o600 {
		t.Errorf("la base sembrada quedó en %04o; quiero 0600", p)
	}
}
