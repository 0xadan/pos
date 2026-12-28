// Package dbtest tiene ayudas para las pruebas que miran cómo se consulta la base (RNF-01): guardar las consultas de
// una función y pedirle a SQLite el plan de cada una.
package dbtest

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

// Consulta es una lectura que pasó por el Espia.
type Consulta struct {
	SQL  string
	Args []any
}

// Espia delega en el ejecutor y guarda las lecturas que pasan por él.
type Espia struct {
	db.Ejecutor
	Consultas []Consulta
}

func (e *Espia) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	e.Consultas = append(e.Consultas, Consulta{q, args})
	return e.Ejecutor.QueryContext(ctx, q, args...)
}

func (e *Espia) QueryRowContext(ctx context.Context, q string, args ...any) *sql.Row {
	e.Consultas = append(e.Consultas, Consulta{q, args})
	return e.Ejecutor.QueryRowContext(ctx, q, args...)
}

// Plan devuelve el plan de SQLite de la consulta, un paso por renglón.
func Plan(t testing.TB, q db.Ejecutor, c Consulta) string {
	t.Helper()
	filas, err := q.QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+c.SQL, c.Args...)
	if err != nil {
		t.Fatalf("plan de la consulta: %v\n%s", err, c.SQL)
	}
	defer filas.Close()
	var pasos []string
	for filas.Next() {
		var id, padre, x int
		var detalle string
		if err := filas.Scan(&id, &padre, &x, &detalle); err != nil {
			t.Fatal(err)
		}
		pasos = append(pasos, detalle)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	return strings.Join(pasos, "\n")
}

// ExigirSinRecorrer falla si alguna de las consultas guardadas recorre entera una de esas tablas, nombradas como
// aparecen en la consulta (el alias, si tiene). Tiene que haber pasado al menos una consulta.
func (e *Espia) ExigirSinRecorrer(t testing.TB, q db.Ejecutor, tablas ...string) {
	t.Helper()
	if len(e.Consultas) == 0 {
		t.Fatal("no pasó ninguna consulta por el espía")
	}
	for _, c := range e.Consultas {
		plan := Plan(t, q, c)
		for paso := range strings.SplitSeq(plan, "\n") {
			for _, tabla := range tablas {
				if paso == "SCAN "+tabla {
					t.Errorf("la consulta recorre toda la tabla %s:\n%s\nplan:\n%s", tabla, c.SQL, plan)
				}
			}
		}
	}
}
