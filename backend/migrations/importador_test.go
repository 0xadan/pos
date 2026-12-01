// RNF-14, RNF-15, RF-49: migración 0003_importador_mapeo.sql (ADR 0008).
// Verifica inmutabilidad de 0001 y 0002, esquema STRICT de importacion_mapeo,
// PK compuesta (origen, clave_origen), FK a producto(id), fecha UTC, índice
// importacion_mapeo_producto y UPSERT idempotente. T-PC1-06.
package migrations_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

const sha0002 = "2cfca4a85bc8800afdb273aa5df3b46559869feb9a173a15e4ba3c2e731afcf0"

// RNF-14, RNF-15, RF-49
func TestMigracion0003_ImportacionMapeo(t *testing.T) {
	// 0001 y 0002 intactas: nunca se edita una migración ya aplicada.
	for _, m := range []struct {
		archivo, want string
	}{
		{"0001_inicial.sql", sha0001},
		{"0002_catalogo.sql", sha0002},
	} {
		raw, err := os.ReadFile(m.archivo)
		if err != nil {
			t.Fatalf("leer %s: %v", m.archivo, err)
		}
		h := sha256.Sum256(raw)
		if got := hex.EncodeToString(h[:]); got != m.want {
			t.Fatalf("%s cambió (sha256 %s, want %s); las migraciones aplicadas no se editan", m.archivo, got, m.want)
		}
	}

	raw0003, err := os.ReadFile("0003_importador_mapeo.sql")
	if err != nil {
		t.Fatalf("falta 0003_importador_mapeo.sql: %v", err)
	}
	sum0003 := sha256.Sum256(raw0003)

	b := abrir(t)
	if n := contar(t, b,
		"SELECT count(*) FROM schema_migraciones WHERE version = 3 AND nombre = '0003_importador_mapeo.sql' AND checksum = ?",
		hex.EncodeToString(sum0003[:])); n != 1 {
		t.Errorf("falta registro de 0003_importador_mapeo.sql en schema_migraciones con su sha256")
	}

	var strict int
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT strict FROM pragma_table_list WHERE schema = 'main' AND name = 'importacion_mapeo'").Scan(&strict); err != nil {
		t.Fatalf("importacion_mapeo no existe: %v", err)
	}
	if strict != 1 {
		t.Errorf("importacion_mapeo strict = %d; quiero 1", strict)
	}

	hay := columnasDe(t, b, "importacion_mapeo")
	esperadas := []columna{
		{"origen", "TEXT", 1, 1},
		{"clave_origen", "TEXT", 1, 2},
		{"producto_id", "INTEGER", 1, 0},
		{"created_at", "TEXT", 1, 0},
	}
	if len(hay) != len(esperadas) {
		t.Errorf("importacion_mapeo tiene %d columnas; quiero %d", len(hay), len(esperadas))
	}
	for _, q := range esperadas {
		c, ok := hay[q.nombre]
		if !ok {
			t.Errorf("falta importacion_mapeo.%s", q.nombre)
			continue
		}
		if !strings.EqualFold(c.tipo, q.tipo) || c.notNull != q.notNull || c.pk != q.pk {
			t.Errorf("columna %s = %+v; quiero %+v", q.nombre, c, q)
		}
	}

	var esquema string
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = 'importacion_mapeo'").Scan(&esquema); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(esquema, "created_at GLOB '"+patronFecha+"'") {
		t.Errorf("importacion_mapeo.created_at sin CHECK de formato de fecha UTC")
	}

	// Índice importacion_mapeo_producto (producto_id).
	var idxCol string
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT name FROM pragma_index_info('importacion_mapeo_producto')").Scan(&idxCol); err != nil || idxCol != "producto_id" {
		t.Errorf("índice importacion_mapeo_producto: col=%q err=%v; quiero producto_id", idxCol, err)
	}

	prod1, err := insertarProducto(t, b, map[string]any{"referencia": "4000"})
	if err != nil {
		t.Fatal(err)
	}
	prod2, err := insertarProducto(t, b, map[string]any{"referencia": "4001", "nombre": "Segundo producto"})
	if err != nil {
		t.Fatal(err)
	}

	// Rechazos de STRICT, NOT NULL, FK y fecha UTC.
	ins := `INSERT INTO importacion_mapeo (origen, clave_origen, producto_id, created_at) VALUES (?, ?, ?, ?)`
	rechazos := []struct {
		nombre string
		args   []any
	}{
		{"producto_id texto (STRICT)", []any{"STARPOS", "105", "no-es-int", ahora}},
		{"producto_id inexistente (FK)", []any{"STARPOS", "105", 99999, ahora}},
		{"created_at sin milisegundos", []any{"STARPOS", "105", prod1, "2026-11-29T12:00:00Z"}},
		{"created_at texto inválido", []any{"STARPOS", "105", prod1, "ayer"}},
		{"origen NULL", []any{nil, "105", prod1, ahora}},
		{"clave_origen NULL", []any{"STARPOS", nil, prod1, ahora}},
		{"origen vacío", []any{"", "105", prod1, ahora}},
		{"clave_origen vacío", []any{"STARPOS", "", prod1, ahora}},
		{"producto_id NULL", []any{"STARPOS", "105", nil, ahora}},
		{"created_at NULL", []any{"STARPOS", "105", prod1, nil}},
	}
	for _, r := range rechazos {
		t.Run("rechaza "+r.nombre, func(t *testing.T) {
			if err := exec(t, b, ins, r.args...); err == nil {
				t.Errorf("se aceptó %s", r.nombre)
			}
		})
	}

	// UPSERT idempotente sobre (origen, clave_origen).
	upsert := `INSERT INTO importacion_mapeo (origen, clave_origen, producto_id, created_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(origen, clave_origen) DO UPDATE SET
			producto_id = excluded.producto_id,
			created_at  = excluded.created_at`
	debeAndar(t, b, upsert, "STARPOS", "105", prod1, ahora)
	debeAndar(t, b, upsert, "STARPOS", "105", prod2, luego)
	// Otra clave con distinto origen o distinta clave coexiste.
	debeAndar(t, b, upsert, "STARPOS", "351", prod1, ahora)

	if n := contar(t, b, "SELECT count(*) FROM importacion_mapeo WHERE origen = 'STARPOS' AND clave_origen = '105'"); n != 1 {
		t.Errorf("filas para ('STARPOS','105') = %d; quiero 1", n)
	}
	var gotProd int64
	var gotFecha string
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT producto_id, created_at FROM importacion_mapeo WHERE origen = 'STARPOS' AND clave_origen = '105'").
		Scan(&gotProd, &gotFecha); err != nil {
		t.Fatal(err)
	}
	if gotProd != prod2 || gotFecha != luego {
		t.Errorf("después de UPSERT = (%d, %q); quiero (%d, %q)", gotProd, gotFecha, prod2, luego)
	}
}
