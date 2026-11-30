// RN-21, RF-46, RNF-08, RNF-15: el solo agregado y el formato de fecha los
// garantiza el esquema, no los ajustes de la conexión (revisión de T-PC1-03).
package migrations_test

import (
	"database/sql"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// Como la consola sqlite3: sin recursive_triggers, INSERT OR REPLACE no dispara
// los triggers de DELETE.
func TestEsquema_ReemplazoBloqueadoSinRecursiveTriggers(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	usuario := nuevoUsuario(t, b)
	auditoria := nuevaAuditoria(t, b, usuario, cajaPC(t, b))
	evento := nuevoEvento(t, b)

	otra, err := sql.Open("sqlite", (&url.URL{Scheme: "file", OmitHost: true, Path: ruta}).String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = otra.Close() })

	// Si el driver cambiara el valor por defecto, esta prueba dejaría de cubrir el caso.
	var recursivos int
	if err := otra.QueryRowContext(t.Context(), "PRAGMA recursive_triggers").Scan(&recursivos); err != nil || recursivos != 0 {
		t.Fatalf("recursive_triggers = %d, %v; la conexión tiene que tenerlo apagado", recursivos, err)
	}

	casos := []struct {
		nombre, q string
		args      []any
	}{
		{"auditoría", `INSERT OR REPLACE INTO log_auditoria
			(id, usuario_id, dispositivo_id, accion, entidad, fecha_hora, created_at)
			VALUES (?, ?, 1, 'FALSA', 'venta', ?, ?)`, []any{auditoria, usuario, ahora, ahora}},
		{"outbox", `REPLACE INTO outbox (id, evento, payload_json, proximo_intento, created_at)
			VALUES (?, 'Falso', '{}', ?, ?)`, []any{evento, ahora, ahora}},
	}
	for _, c := range casos {
		_, err := otra.ExecContext(t.Context(), c.q, c.args...)
		if err == nil || !strings.Contains(err.Error(), "solo agregado") {
			t.Errorf("%s: err = %v; quiero rechazo por solo agregado", c.nombre, err)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM log_auditoria WHERE accion = 'PRUEBA'"); n != 1 {
		t.Errorf("auditoría original: %d filas", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM outbox WHERE evento = 'Prueba'"); n != 1 {
		t.Errorf("evento original: %d filas", n)
	}
}

const patronFecha = "[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]T[0-9][0-9]:[0-9][0-9]:[0-9][0-9].[0-9][0-9][0-9]Z"

// RNF-15: la base rechaza fechas fuera del formato único.
func TestEsquema_FormatoDeFecha(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)

	// Cada columna de fecha de cada tabla, con un valor mal formado.
	columnas := map[string][]string{
		"usuario":            {"bloqueado_hasta", "created_at", "updated_at", "deleted_at"},
		"dispositivo":        {"ultimo_uso", "created_at", "updated_at", "deleted_at"},
		"outbox":             {"proximo_intento", "procesado_en", "created_at"},
		"log_auditoria":      {"fecha_hora", "created_at"},
		"schema_migraciones": {"aplicada_en"},
	}
	for tabla, cols := range columnas {
		var esquema string
		if err := b.Escritor().QueryRowContext(t.Context(),
			"SELECT sql FROM sqlite_schema WHERE name = ?", tabla).Scan(&esquema); err != nil {
			t.Fatal(err)
		}
		for _, c := range cols {
			if !strings.Contains(esquema, c+" GLOB '"+patronFecha+"'") {
				t.Errorf("%s.%s sin CHECK de formato de fecha", tabla, c)
			}
		}
	}
	for _, mala := range []string{"x", "2026-11-29 12:00:00", "2026-11-29T12:00:00Z", "2026-11-29T12:00:00.000-03:00"} {
		err := exec(t, b, `INSERT INTO log_auditoria
			(usuario_id, dispositivo_id, accion, entidad, fecha_hora, created_at)
			VALUES (?, ?, 'PRUEBA', 'venta', ?, ?)`, usuario, caja, mala, ahora)
		if err == nil {
			t.Errorf("se aceptó fecha_hora %q", mala)
		}
	}
}
