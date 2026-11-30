// RNF-14: ayudas comunes de las pruebas de db (10.1). T-PC1-03 (a).
package db_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
)

// fsPrueba tiene una sola migración con una tabla de prueba.
func fsPrueba() fstest.MapFS {
	return fstest.MapFS{
		"0001_prueba.sql": {Data: []byte(
			"CREATE TABLE prueba (id INTEGER PRIMARY KEY, nombre TEXT NOT NULL) STRICT;\n")},
	}
}

// abrir abre una base nueva en una carpeta temporal y la cierra al terminar.
func abrir(t *testing.T, migraciones fs.FS) (*db.Base, string) {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "pos.db")
	return abrirEn(t, ruta, migraciones), ruta
}

// abrirEn abre la base en ruta y la cierra al terminar (ignora el error del
// segundo cierre si la prueba ya la cerró).
func abrirEn(t *testing.T, ruta string, migraciones fs.FS) *db.Base {
	t.Helper()
	b, err := db.Abrir(t.Context(), ruta, migraciones)
	if err != nil {
		t.Fatalf("Abrir(%q): %v", ruta, err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

// contar devuelve SELECT count(*) de la consulta dada.
func contar(t *testing.T, e db.Ejecutor, consulta string, args ...any) int {
	t.Helper()
	var n int
	if err := e.QueryRowContext(t.Context(), consulta, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", consulta, err)
	}
	return n
}

// existeTabla dice si hay una tabla con ese nombre.
func existeTabla(t *testing.T, e db.Ejecutor, nombre string) bool {
	t.Helper()
	return contar(t, e, "SELECT count(*) FROM sqlite_schema WHERE type = 'table' AND name = ?", nombre) == 1
}

// nombresEn lista los nombres de archivo de una carpeta, ordenados.
func nombresEn(t *testing.T, dir string) []string {
	t.Helper()
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var n []string
	for _, e := range entradas {
		n = append(n, e.Name())
	}
	sort.Strings(n)
	return n
}
