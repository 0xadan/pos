package db_test

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/db"
)

// B-054: las violaciones de la base se reconocen por el código de SQLite; el texto solo distingue cuál índice o RAISE.
func TestErroresDeLaBase(t *testing.T) {
	b, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "e.db")+"?_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Close() })
	for _, s := range []string{
		`CREATE TABLE p (id INTEGER PRIMARY KEY)`,
		`CREATE TABLE t (id INTEGER PRIMARY KEY, a TEXT UNIQUE, b INTEGER NOT NULL DEFAULT 0 CHECK (b >= 0), p INTEGER REFERENCES p(id))`,
		`CREATE TRIGGER t_regla BEFORE INSERT ON t WHEN NEW.b = 99 BEGIN SELECT RAISE(ABORT, 't: no se puede 99'); END`,
		`INSERT INTO t (id, a) VALUES (1, 'x')`,
	} {
		if _, err := b.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	falla := func(s string) error {
		_, err := b.Exec(s)
		if err == nil {
			t.Fatalf("%s: no falló", s)
		}
		return fmt.Errorf("envuelto: %w", err)
	}
	casos := []struct {
		nombre        string
		err           error
		unico, regla  bool
		detalleUnico  string
		detalleDeRAIS string
	}{
		{nombre: "único", err: falla(`INSERT INTO t (a) VALUES ('x')`), unico: true, detalleUnico: "t.a"},
		{nombre: "clave primaria", err: falla(`INSERT INTO t (id, a) VALUES (1, 'z')`), unico: true, detalleUnico: "t.id"},
		{nombre: "RAISE", err: falla(`INSERT INTO t (a, b) VALUES ('r', 99)`), regla: true, detalleDeRAIS: "no se puede 99"},
		{nombre: "CHECK", err: falla(`INSERT INTO t (a, b) VALUES ('c', -1)`)},
		{nombre: "clave foránea", err: falla(`INSERT INTO t (a, p) VALUES ('f', 7)`)},
		{nombre: "NOT NULL", err: falla(`INSERT INTO t (a, b) VALUES ('n', NULL)`)},
		{nombre: "mismo texto sin código", err: errors.New("UNIQUE constraint failed: t.a; t: no se puede 99")},
		{nombre: "nil"},
	}
	for _, c := range casos {
		if got := db.EsUnico(c.err); got != c.unico {
			t.Errorf("%s: EsUnico = %v; quiero %v (%v)", c.nombre, got, c.unico, c.err)
		}
		if got := db.EsRegla(c.err, ""); got != c.regla {
			t.Errorf("%s: EsRegla = %v; quiero %v (%v)", c.nombre, got, c.regla, c.err)
		}
		if c.unico && (!db.EsUnico(c.err, c.detalleUnico) || db.EsUnico(c.err, "otra.columna")) {
			t.Errorf("%s: EsUnico no distingue la columna %q: %v", c.nombre, c.detalleUnico, c.err)
		}
		if c.regla && (!db.EsRegla(c.err, c.detalleDeRAIS) || db.EsRegla(c.err, "otra cosa")) {
			t.Errorf("%s: EsRegla no distingue el mensaje %q: %v", c.nombre, c.detalleDeRAIS, c.err)
		}
	}
}
