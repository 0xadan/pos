// ADR 0036 @PC-2: migración 0017_indices_intento_cobro.sql (T-PC2-08).
package migrations_test

import (
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

// plan devuelve el detalle de todas las filas de EXPLAIN QUERY PLAN.
func plan(t *testing.T, b *db.Base, q string, args ...any) string {
	t.Helper()
	filas, err := b.Escritor().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+q, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var out []string
	for filas.Next() {
		var det string
		if err := filas.Scan(new(int), new(int), new(int), &det); err != nil {
			t.Fatal(err)
		}
		out = append(out, det)
	}
	return strings.Join(out, " | ")
}

// RF-80, RN-12: el índice existe y las consultas por ID externo del intento lo usan.
func TestMigracion0017_IndicesIntentoCobro(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 17 AND nombre = '0017_indices_intento_cobro.sql'"); n != 1 {
		t.Fatal("falta 0017_indices_intento_cobro.sql en schema_migraciones")
	}
	if n := contar(t, b, "SELECT count(*) FROM sqlite_master WHERE type = 'index' AND name = 'intento_cobro_id_externo'"); n != 1 {
		t.Error("falta el índice intento_cobro_id_externo")
	}
	// PagoExternoUsado (intentos.go).
	det := plan(t, b, `SELECT 1 FROM intento_cobro
		WHERE estado = 'Aprobado' AND CAST(json_extract(respuesta_json, '$.id_externo') AS TEXT) = ?`, "x")
	if !strings.HasPrefix(det, "SEARCH intento_cobro USING INDEX intento_cobro_id_externo") {
		t.Errorf("plan = %q; quiero que use intento_cobro_id_externo", det)
	}
	// cobrosSinVinculo (cobros_recibidos.go): la subconsulta correlacionada también tiene que usarlo.
	det = plan(t, b, `SELECT cr.id FROM cobro_recibido cr
		WHERE cr.cuenta_cobro_id = ? AND cr.pago_id IS NULL
		AND NOT EXISTS (SELECT 1 FROM intento_cobro i WHERE i.estado = 'Aprobado'
			AND CAST(json_extract(i.respuesta_json, '$.id_externo') AS TEXT) = cr.id_externo)`, 1)
	if !strings.Contains(det, "USING INDEX intento_cobro_id_externo") {
		t.Errorf("plan de cobrosSinVinculo = %q; quiero que use intento_cobro_id_externo", det)
	}
	// Primer intento de la venta: alcanza el UNIQUE (venta_id, numero) de 0015.
	det = plan(t, b, "SELECT MIN(created_at) FROM intento_cobro WHERE venta_id = ?", 1)
	if !strings.Contains(det, "SEARCH intento_cobro USING") || strings.Contains(det, "SCAN") {
		t.Errorf("plan del primer intento = %q; quiero SEARCH por venta_id", det)
	}
}
