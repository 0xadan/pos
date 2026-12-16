// I3 de RENDIMIENTO-PC-6 (H10 de la auditoría de PC-6, T-PC6-06): el tablero de
// auditoría (RF-46, RN-21, HU-15 @PC-6) sobre un período viejo no recorre toda
// la tabla de atrás para adelante; busca por el índice de fecha_hora. RNF-01.
package auditoria

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func planDe(t *testing.T, b *db.Base, consulta string, args ...any) string {
	t.Helper()
	filas, err := b.Lector().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+consulta, args...)
	if err != nil {
		t.Fatalf("EXPLAIN %s: %v", consulta, err)
	}
	defer func() { _ = filas.Close() }()
	var detalle []string
	for filas.Next() {
		var id, padre, nada int
		var d string
		if err := filas.Scan(&id, &padre, &nada, &d); err != nil {
			t.Fatal(err)
		}
		detalle = append(detalle, d)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	return strings.Join(detalle, " | ")
}

// RNF-01, RF-46: con cualquier combinación de filtros la consulta entra por el
// rango de fecha (SEARCH a USING INDEX log_auditoria_fecha), nunca con un SCAN
// de log_auditoria, que con años de historia cuesta lineal en las filas más
// nuevas que el período.
func TestPlan_ConsultaPorIndiceDeFecha_I3(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	desde := time.Date(2024, 3, 1, 3, 0, 0, 0, time.UTC)
	hasta := desde.AddDate(0, 0, 7)
	casos := map[string]FiltroConsulta{
		"solo período":           {Desde: desde, Hasta: hasta, Limite: 50},
		"con acción":             {Desde: desde, Hasta: hasta, Accion: "ANULAR_VENTA", Limite: 50},
		"con usuario":            {Desde: desde, Hasta: hasta, UsuarioID: 1, Limite: 50},
		"página siguiente":       {Desde: desde, Hasta: hasta, AntesDe: 1000, Limite: 50},
		"todos los filtros":      {Desde: desde, Hasta: hasta, Accion: "ANULAR_VENTA", UsuarioID: 1, AntesDe: 1000, Limite: 50},
		"período de un solo día": {Desde: desde, Hasta: desde.AddDate(0, 0, 1), Limite: 1},
	}
	for nombre, f := range casos {
		t.Run(nombre, func(t *testing.T) {
			q, args := consultaSQL(f)
			p := planDe(t, b, q, args...)
			if !strings.Contains(p, "SEARCH a USING INDEX log_auditoria_fecha (fecha_hora>? AND fecha_hora<?)") ||
				strings.Contains(p, "SCAN a") {
				t.Errorf("plan = %q; quiero SEARCH a por log_auditoria_fecha (rango de fecha), sin SCAN a", p)
			}
		})
	}
}
