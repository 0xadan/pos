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

// Ronda 1 F4 (datos): el listado de «Facturación pendiente» y las consultas reales de outbox no recorren las tablas enteras.
func TestMigracion0027_PlanesDeLaContingencia(t *testing.T) {
	b := abrir(t)
	usa := func(nombre, det, indice string) {
		t.Helper()
		if !strings.Contains(det, "USING INDEX "+indice) && !strings.Contains(det, "USING COVERING INDEX "+indice) || strings.Contains(det, "SCAN outbox") ||
			strings.Contains(det, "SCAN comprobante_fiscal") || strings.Contains(det, "SCAN c") {
			t.Errorf("%s: plan = %q; quiero SEARCH con el índice %s y sin recorrer la tabla", nombre, det, indice)
		}
	}
	// ListarPendientes (mismo SQL que el repositorio, con el asociado de la NC).
	det := plan(t, b, `SELECT c.id FROM comprobante_fiscal c LEFT JOIN comprobante_fiscal a ON a.id = c.cbte_asociado_id
		WHERE c.estado IN ('PendienteCAE', 'RechazadaARCA') ORDER BY c.id`)
	usa("ListarPendientes", det, "comprobante_fiscal_abiertos")
	// EmisionesAbiertas: eventos abiertos (índice outbox_abiertos) y cierres acotados por la fecha del pendiente más antiguo.
	usa("EmisionesAbiertas/abiertas", plan(t, b, `SELECT json_extract(payload_json, '$.comprobante_id'), estado FROM outbox
		WHERE evento = ? AND estado <> 'PROCESADO'`, "ComprobanteEmisionPedida"), "outbox_abiertos")
	det = plan(t, b, `SELECT json_extract(payload_json, '$.comprobante_id'), ultimo_error FROM outbox
		WHERE evento = ? AND estado = 'PROCESADO' AND ultimo_error IS NOT NULL
		AND created_at >= (SELECT min(created_at) FROM comprobante_fiscal WHERE estado IN ('PendienteCAE', 'RechazadaARCA'))
		ORDER BY created_at, id`, "ComprobanteEmisionPedida")
	usa("EmisionesAbiertas/cierres", det, "outbox_cierres")
	if !strings.Contains(det, "created_at>?") {
		t.Errorf("cierres: plan = %q; quiero la búsqueda acotada por created_at", det)
	}
	// Evento de emisión abierto de un comprobante (Destrabar).
	usa("EmisionAbierta", plan(t, b, `SELECT count(*) FROM outbox WHERE evento = ? AND estado <> 'PROCESADO' AND estado <> 'ERROR'
		AND json_extract(payload_json, '$.comprobante_id') = ?`, "ComprobanteEmisionPedida", 1), "outbox_abiertos")
	// EventosFacturacion.
	usa("EventosFacturacion", plan(t, b, `SELECT id FROM outbox WHERE evento IN (?, ?) AND estado <> 'PROCESADO'
		AND (intentos > 0 OR estado = 'ERROR') ORDER BY id`, "VentaFacturacionPedida", "CobroCCFacturacionPedida"), "outbox_abiertos")
}
