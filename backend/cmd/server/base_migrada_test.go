package main

import (
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/db/dbtest"
)

// envMigrada es envBase con pos.db ya creada por las mismas migraciones y sin ningún dato: el servidor arranca igual
// que la primera vez (genera la clave y crea el Dueño), pero no vuelve a aplicarlas. Las pruebas del primer arranque,
// de la PC sin datos y de las actualizaciones usan envBase, que no deja ninguna base.
func envMigrada(t *testing.T) (map[string]string, string) {
	t.Helper()
	env, dir := envBase(t)
	if err := dbtest.Sembrar(t.Context(), filepath.Join(dir, archivoBase)); err != nil {
		t.Fatal(err)
	}
	return env, dir
}
