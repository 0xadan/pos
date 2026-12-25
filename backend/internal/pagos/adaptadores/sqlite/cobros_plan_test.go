package sqlite_test

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

// consultaEspia guarda la última consulta de varias filas, para pedir su plan.
type consultaEspia struct {
	db.Ejecutor
	consulta string
	args     []any
}

func (e *consultaEspia) QueryContext(ctx context.Context, q string, args ...any) (*sql.Rows, error) {
	e.consulta, e.args = q, args
	return e.Ejecutor.QueryContext(ctx, q, args...)
}

// RF-80, RF-20, RNF-02: la lista de cobros (también la del cierre) busca la factura de cada cobro por índice; si
// recorriera todos los comprobantes, el Cierre Z se volvería lento con los meses.
func TestListarCobros_NoRecorreLosComprobantes(t *testing.T) {
	b, repo := abrirBasePagos(t)
	espia := &consultaEspia{Ejecutor: b.Lector()}
	hasta := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	if _, err := repo.ListarCobrosEntre(t.Context(), espia, hasta.AddDate(0, 0, -1), hasta, 0); err != nil {
		t.Fatal(err)
	}
	filas, err := b.Lector().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+espia.consulta, espia.args...)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var plan []string
	for filas.Next() {
		var id, padre, x int
		var detalle string
		if err := filas.Scan(&id, &padre, &x, &detalle); err != nil {
			t.Fatal(err)
		}
		plan = append(plan, detalle)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	texto := strings.Join(plan, "\n")
	if strings.Contains(texto, "SCAN fp") || !strings.Contains(texto, "comprobante_fiscal_pago_id ") {
		t.Fatalf("la factura del pago no se busca por el índice comprobante_fiscal_pago_id:\n%s", texto)
	}
}
