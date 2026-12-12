// RN-19 ADR-0045 @PC-3 (T-PC3-08): migración 0027_outbox_cierres.sql. Índice parcial
// outbox (evento, created_at) WHERE estado = 'PROCESADO' AND ultimo_error IS NOT NULL: las consultas de omitidos
// (cierre omitido_receptor) y de series trabadas lo usan sin recorrer todo el outbox. Sin columnas nuevas.
package migrations_test

import (
	"strings"
	"testing"
)

func TestMigracion0027_OutboxCierres(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 27 AND nombre = '0027_outbox_cierres.sql'"); n != 1 {
		t.Fatal("falta 0027_outbox_cierres.sql en schema_migraciones")
	}
	var sqlIdx string
	if err := b.Escritor().QueryRowContext(t.Context(), `SELECT sql FROM sqlite_master WHERE type = 'index' AND tbl_name = 'outbox'
		AND sql LIKE '%ultimo_error IS NOT NULL%'`).Scan(&sqlIdx); err != nil {
		t.Fatalf("falta el índice parcial de cierres con error: %v", err)
	}
	if !strings.Contains(sqlIdx, "evento") || !strings.Contains(sqlIdx, "created_at") || !strings.Contains(sqlIdx, "'PROCESADO'") {
		t.Errorf("índice = %s; quiero (evento, created_at) parcial sobre PROCESADO", sqlIdx)
	}
	// La consulta de omitidos lo usa (y no recorre toda la tabla).
	det := plan(t, b, `SELECT id FROM outbox WHERE estado = 'PROCESADO' AND ultimo_error IS NOT NULL
		AND evento = 'VentaFacturacionPedida' AND ultimo_error = 'omitido_receptor' AND created_at >= ?`, "2026-01-01T00:00:00.000Z")
	if !strings.Contains(det, "USING INDEX") || strings.Contains(det, "SCAN outbox") || !strings.Contains(det, "outbox_cierres") {
		t.Errorf("plan = %q; quiero SEARCH con el índice outbox_cierres", det)
	}
	// Sin columnas nuevas: las del outbox son las de 0001.
	if n := contar(t, b, "SELECT count(*) FROM pragma_table_info('outbox')"); n != 9 {
		t.Errorf("outbox tiene %d columnas; quiero 9 (la 0027 no agrega columnas)", n)
	}
}
