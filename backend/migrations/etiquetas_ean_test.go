// RF-12 (CACHE_EAN), RF-13 (COLA_ETIQUETA), 7.2, RNF-14 (migraciones
// inmutables, solo hacia adelante) y RNF-15 (fechas UTC con milisegundos):
// migración 0010_etiquetas_ean.sql. Plan T-PC1-20, "Diseño > Datos (0010)" y
// "Plan de pruebas" tanda A. 0001–0009 intactas.
package migrations_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const sha0009 = "c71a03eb1c958efbd348bd783d220f6a3c01d855b77ff513e8ec9642d0442d5e"

// maxRespuestaEAN es el tope de cache_ean.respuesta_json (16 KiB, plan).
const maxRespuestaEAN = 16 * 1024

const insCacheEAN = `INSERT INTO cache_ean (codigo, fuente, respuesta_json, consultado_en) VALUES (?, ?, ?, ?)`

const insColaEtiqueta = `INSERT INTO cola_etiqueta
	(producto_id, motivo, estado, impresa_en, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?)`

// productoDePrueba inserta un producto NORMAL activo con ese nombre.
func productoDePrueba(t *testing.T, b *db.Base, nombre string) int64 {
	t.Helper()
	var catID int64
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT id FROM categoria ORDER BY id LIMIT 1").Scan(&catID); err != nil {
		t.Fatalf("buscar categoría: %v", err)
	}
	return debeAndar(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, costo_centavos, costo_real,
		precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at)
		VALUES (?, ?, 'NORMAL', 90000, 1, 150000, ?, 1, ?, ?)`, nombre, catID, ahora, ahora, ahora)
}

// RF-12, RF-13, RNF-14, RNF-15: 0010_etiquetas_ean.sql con cache_ean y
// cola_etiqueta (STRICT), sus CHECKs, el índice único parcial de PENDIENTE y
// los triggers (sin DELETE, IMPRESA/DESCARTADA finales, impresa_en si y solo
// si IMPRESA).
func TestMigracion0010(t *testing.T) {
	t.Run("0001-0009 intactas y 0010_etiquetas_ean.sql registrada", func(t *testing.T) {
		for _, m := range []struct{ archivo, want string }{
			{"0001_inicial.sql", sha0001},
			{"0002_catalogo.sql", sha0002},
			{"0003_importador_mapeo.sql", sha0003},
			{"0004_secreto.sql", sha0004},
			{"0005_caja_turno.sql", sha0005},
			{"0006_ventas.sql", sha0006},
			{"0007_clientes_cc_pagos.sql", sha0007},
			{"0008_movimiento_caja.sql", sha0008},
			{"0009_devoluciones.sql", sha0009},
		} {
			raw, err := os.ReadFile(m.archivo)
			if err != nil {
				t.Fatalf("leer %s: %v", m.archivo, err)
			}
			h := sha256.Sum256(raw)
			if got := hex.EncodeToString(h[:]); got != m.want {
				t.Fatalf("%s cambió (sha256 %s); las migraciones aplicadas no se editan", m.archivo, got)
			}
		}
		raw, err := os.ReadFile("0010_etiquetas_ean.sql")
		if err != nil {
			t.Fatalf("falta 0010_etiquetas_ean.sql: %v", err)
		}
		suma := sha256.Sum256(raw)
		b := abrir(t)
		if n := contar(t, b,
			"SELECT count(*) FROM schema_migraciones WHERE version = 10 AND nombre = '0010_etiquetas_ean.sql' AND checksum = ?",
			hex.EncodeToString(suma[:])); n != 1 {
			t.Error("falta 0010_etiquetas_ean.sql en schema_migraciones con su sha256")
		}
	})

	t.Run("esquema STRICT, columnas, FK e índice único parcial", func(t *testing.T) {
		b := abrir(t)
		for _, tabla := range []string{"cache_ean", "cola_etiqueta"} {
			if n := contar(t, b, `SELECT count(*) FROM pragma_table_list
				WHERE schema = 'main' AND name = ? AND strict = 1`, tabla); n != 1 {
				t.Fatalf("falta la tabla %s STRICT", tabla)
			}
		}
		esperadas := map[string][]columna{
			"cache_ean": {
				{"codigo", "TEXT", 1, 1},
				{"fuente", "TEXT", 1, 0},
				{"respuesta_json", "TEXT", 1, 0},
				{"consultado_en", "TEXT", 1, 0},
			},
			"cola_etiqueta": {
				{"id", "INTEGER", -1, 1},
				{"producto_id", "INTEGER", 1, 0},
				{"motivo", "TEXT", 1, 0},
				{"estado", "TEXT", 1, 0},
				{"impresa_en", "TEXT", 0, 0},
				{"created_at", "TEXT", 1, 0},
				{"updated_at", "TEXT", 1, 0},
				{"origen", "TEXT", 1, 0},               // 0052
				{"asistente_paso_id", "INTEGER", 0, 0}, // 0052
			},
		}
		for tabla, quiero := range esperadas {
			hay := columnasDe(t, b, tabla)
			if len(hay) != len(quiero) {
				t.Errorf("%s tiene %d columnas; quiero %d", tabla, len(hay), len(quiero))
			}
			for _, q := range quiero {
				c, ok := hay[q.nombre]
				if !ok {
					t.Errorf("falta %s.%s", tabla, q.nombre)
					continue
				}
				if !strings.EqualFold(c.tipo, q.tipo) {
					t.Errorf("%s.%s es %s; quiero %s", tabla, q.nombre, c.tipo, q.tipo)
				}
				if q.notNull >= 0 && c.notNull != q.notNull {
					t.Errorf("%s.%s notnull = %d; quiero %d", tabla, q.nombre, c.notNull, q.notNull)
				}
				if c.pk != q.pk {
					t.Errorf("%s.%s pk = %d; quiero %d", tabla, q.nombre, c.pk, q.pk)
				}
			}
		}
		if n := contar(t, b, `SELECT count(*) FROM pragma_foreign_key_list('cola_etiqueta')
			WHERE "from" = 'producto_id' AND "table" = 'producto'`); n != 1 {
			t.Error("cola_etiqueta.producto_id sin FK a producto")
		}
		if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('cola_etiqueta') l
			WHERE l."unique" = 1 AND l.partial = 1
			AND (SELECT group_concat(name, ',') FROM pragma_index_info(l.name)) = 'producto_id'`); n != 1 {
			t.Error("falta el índice único parcial cola_etiqueta(producto_id) WHERE estado = 'PENDIENTE'")
		}
		for tabla, cols := range map[string][]string{
			"cache_ean":     {"consultado_en"},
			"cola_etiqueta": {"impresa_en", "created_at", "updated_at"},
		} {
			var esquema string
			if err := b.Escritor().QueryRowContext(t.Context(),
				"SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = ?", tabla).Scan(&esquema); err != nil {
				t.Fatal(err)
			}
			for _, c := range cols {
				if !strings.Contains(esquema, c+" GLOB '"+patronFecha+"'") {
					t.Errorf("%s.%s sin CHECK de formato de fecha UTC", tabla, c)
				}
			}
		}
	})

	t.Run("cache_ean: json_valid, tope de 16 KiB y upsert", func(t *testing.T) {
		b := abrir(t)
		encontrado := `{"code":"7790000000010","product_name":"Galletitas de agua","product_name_es":"Galletitas de agua","brands":"Marca Ejemplo","quantity":"300 g"}`
		// Objeto JSON de exactamente n bytes ASCII.
		jsonDe := func(n int) string {
			const pre, suf = `{"x":"`, `"}`
			return pre + strings.Repeat("a", n-len(pre)-len(suf)) + suf
		}
		casos := []struct {
			nombre    string
			codigo    any
			fuente    any
			respuesta any
			fecha     any
			ok        bool
		}{
			{"encontrado", "7790000000010", "openfoodfacts", encontrado, ahora, true},
			{"no encontrado", "7790000000997", "openfoodfacts", `{"encontrado":false}`, ahora, true},
			{"justo 16 KiB", "7791234567898", "falso", jsonDe(maxRespuestaEAN), ahora, true},
			{"16 KiB + 1 rechazado", "96385074", "falso", jsonDe(maxRespuestaEAN + 1), ahora, false},
			{"JSON inválido rechazado", "77900012", "falso", `{"code":`, ahora, false},
			{"texto suelto rechazado", "77900012", "falso", "no es json", ahora, false},
			{"respuesta NULL rechazada", "77900012", "falso", nil, ahora, false},
			{"fuente NULL rechazada", "77900012", nil, `{}`, ahora, false},
			{"consultado_en sin ms rechazado", "77900012", "falso", `{}`, "2026-12-06T12:00:00Z", false},
			{"consultado_en NULL rechazado", "77900012", "falso", `{}`, nil, false},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				err := exec(t, b, insCacheEAN, c.codigo, c.fuente, c.respuesta, c.fecha)
				if c.ok && err != nil {
					t.Errorf("se rechazó: %v", err)
				}
				if !c.ok && err == nil {
					t.Error("se aceptó")
				}
			})
		}
		if err := exec(t, b, insCacheEAN, "7790000000010", "openfoodfacts", `{}`, luego); err == nil {
			t.Error("segunda fila con el mismo codigo aceptada; codigo es PK")
		}

		// Es una caché: el upsert refresca la consulta vencida (no es registro).
		if err := exec(t, b, insCacheEAN+` ON CONFLICT(codigo) DO UPDATE SET
			fuente = excluded.fuente, respuesta_json = excluded.respuesta_json, consultado_en = excluded.consultado_en`,
			"7790000000997", "openfoodfacts", encontrado, luego); err != nil {
			t.Fatalf("upsert de cache_ean rechazado: %v", err)
		}
		if n := contar(t, b, `SELECT count(*) FROM cache_ean WHERE codigo = '7790000000997'
			AND consultado_en = ? AND json_extract(respuesta_json, '$.brands') = 'Marca Ejemplo'`, luego); n != 1 {
			t.Error("el upsert no actualizó la fila de cache_ean")
		}
	})

	t.Run("cola_etiqueta: CHECKs de motivo, estado, impresa_en y FK", func(t *testing.T) {
		b := abrir(t)
		casos := []struct {
			nombre   string
			producto func() int64
			motivo   any
			estado   any
			impresa  any
			ok       bool
		}{
			{"MANUAL pendiente", nil, "MANUAL", "PENDIENTE", nil, true},
			{"PRECIO_MANUAL pendiente", nil, "PRECIO_MANUAL", "PENDIENTE", nil, true},
			{"AUMENTO_MASIVO pendiente", nil, "AUMENTO_MASIVO", "PENDIENTE", nil, true},
			{"motivo fuera del CHECK", nil, "OTRO", "PENDIENTE", nil, false},
			{"motivo en minúscula", nil, "manual", "PENDIENTE", nil, false},
			{"motivo NULL", nil, nil, "PENDIENTE", nil, false},
			{"estado fuera del CHECK", nil, "MANUAL", "BORRADA", nil, false},
			{"estado NULL", nil, "MANUAL", nil, nil, false},
			{"PENDIENTE con impresa_en", nil, "MANUAL", "PENDIENTE", ahora, false},
			{"DESCARTADA con impresa_en", nil, "MANUAL", "DESCARTADA", ahora, false},
			{"IMPRESA sin impresa_en", nil, "MANUAL", "IMPRESA", nil, false},
			{"impresa_en sin ms", nil, "MANUAL", "IMPRESA", "2026-12-06T12:00:00Z", false},
			{"producto inexistente (FK)", func() int64 { return 9999 }, "MANUAL", "PENDIENTE", nil, false},
		}
		for i, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				// Un producto por caso: el índice único parcial no interfiere.
				var prod int64
				if c.producto != nil {
					prod = c.producto()
				} else {
					prod = productoDePrueba(t, b, "Producto "+string(rune('A'+i)))
				}
				err := exec(t, b, insColaEtiqueta, prod, c.motivo, c.estado, c.impresa, ahora, ahora)
				if c.ok && err != nil {
					t.Errorf("se rechazó: %v", err)
				}
				if !c.ok && err == nil {
					t.Error("se aceptó")
				}
			})
		}
	})

	t.Run("cola_etiqueta: una sola PENDIENTE por producto", func(t *testing.T) {
		b := abrir(t)
		prod := productoDePrueba(t, b, "Galletitas de agua 300 g")
		otro := productoDePrueba(t, b, "Yerba Playadito 1 kg")
		primera := debeAndar(t, b, insColaEtiqueta, prod, "MANUAL", "PENDIENTE", nil, ahora, ahora)
		if err := exec(t, b, insColaEtiqueta, prod, "PRECIO_MANUAL", "PENDIENTE", nil, luego, luego); err == nil {
			t.Fatal("segunda PENDIENTE del mismo producto aceptada")
		}
		debeAndar(t, b, insColaEtiqueta, otro, "MANUAL", "PENDIENTE", nil, ahora, ahora)

		// Al quedar impresa, el producto puede volver a la cola.
		debeAndar(t, b, "UPDATE cola_etiqueta SET estado = 'IMPRESA', impresa_en = ?, updated_at = ? WHERE id = ?",
			luego, luego, primera)
		segunda := debeAndar(t, b, insColaEtiqueta, prod, "AUMENTO_MASIVO", "PENDIENTE", nil, luego, luego)
		debeAndar(t, b, "UPDATE cola_etiqueta SET estado = 'DESCARTADA', updated_at = ? WHERE id = ?", luego, segunda)
		debeAndar(t, b, insColaEtiqueta, prod, "MANUAL", "PENDIENTE", nil, luego, luego)
		if n := contar(t, b, "SELECT count(*) FROM cola_etiqueta WHERE producto_id = ?", prod); n != 3 {
			t.Errorf("el producto tiene %d filas en la cola; quiero 3 (IMPRESA, DESCARTADA, PENDIENTE)", n)
		}
	})

	t.Run("cola_etiqueta: ciclo PENDIENTE → IMPRESA | DESCARTADA, finales", func(t *testing.T) {
		b := abrir(t)
		prod := productoDePrueba(t, b, "Galletitas de agua 300 g")
		otro := productoDePrueba(t, b, "Yerba Playadito 1 kg")

		pend := debeAndar(t, b, insColaEtiqueta, prod, "MANUAL", "PENDIENTE", nil, ahora, ahora)
		// Con PENDIENTE previa se actualiza el motivo (decisión 5).
		if err := exec(t, b, "UPDATE cola_etiqueta SET motivo = 'AUMENTO_MASIVO', updated_at = ? WHERE id = ?", luego, pend); err != nil {
			t.Fatalf("cambiar el motivo de una PENDIENTE: %v", err)
		}
		if err := exec(t, b, "UPDATE cola_etiqueta SET estado = 'IMPRESA', updated_at = ? WHERE id = ?", luego, pend); err == nil {
			t.Error("PENDIENTE → IMPRESA sin impresa_en aceptada")
		}
		if err := exec(t, b, "UPDATE cola_etiqueta SET impresa_en = ?, updated_at = ? WHERE id = ?", luego, luego, pend); err == nil {
			t.Error("impresa_en en una PENDIENTE aceptada")
		}
		if err := exec(t, b, "UPDATE cola_etiqueta SET estado = 'IMPRESA', impresa_en = ?, updated_at = ? WHERE id = ?", luego, luego, pend); err != nil {
			t.Fatalf("PENDIENTE → IMPRESA: %v", err)
		}
		impresa := pend

		desc := debeAndar(t, b, insColaEtiqueta, otro, "MANUAL", "PENDIENTE", nil, ahora, ahora)
		if err := exec(t, b, "UPDATE cola_etiqueta SET estado = 'DESCARTADA', impresa_en = ?, updated_at = ? WHERE id = ?", luego, luego, desc); err == nil {
			t.Error("DESCARTADA con impresa_en aceptada")
		}
		if err := exec(t, b, "UPDATE cola_etiqueta SET estado = 'DESCARTADA', updated_at = ? WHERE id = ?", luego, desc); err != nil {
			t.Fatalf("PENDIENTE → DESCARTADA: %v", err)
		}

		finales := []struct {
			nombre string
			q      string
			args   []any
		}{
			{"IMPRESA → PENDIENTE", "UPDATE cola_etiqueta SET estado = 'PENDIENTE', impresa_en = NULL WHERE id = ?", []any{impresa}},
			{"IMPRESA → DESCARTADA", "UPDATE cola_etiqueta SET estado = 'DESCARTADA', impresa_en = NULL WHERE id = ?", []any{impresa}},
			{"IMPRESA cambia impresa_en", "UPDATE cola_etiqueta SET impresa_en = ? WHERE id = ?", []any{ahora, impresa}},
			{"IMPRESA cambia motivo", "UPDATE cola_etiqueta SET motivo = 'MANUAL' WHERE id = ?", []any{impresa}},
			{"IMPRESA cambia updated_at", "UPDATE cola_etiqueta SET updated_at = ? WHERE id = ?", []any{ahora, impresa}},
			{"DESCARTADA → PENDIENTE", "UPDATE cola_etiqueta SET estado = 'PENDIENTE' WHERE id = ?", []any{desc}},
			{"DESCARTADA → IMPRESA", "UPDATE cola_etiqueta SET estado = 'IMPRESA', impresa_en = ? WHERE id = ?", []any{luego, desc}},
			{"DESCARTADA cambia motivo", "UPDATE cola_etiqueta SET motivo = 'PRECIO_MANUAL' WHERE id = ?", []any{desc}},
		}
		for _, c := range finales {
			t.Run(c.nombre, func(t *testing.T) {
				if err := exec(t, b, c.q, c.args...); err == nil {
					t.Errorf("se permitió %s: IMPRESA y DESCARTADA son finales", c.nombre)
				}
			})
		}
		if n := contar(t, b, `SELECT count(*) FROM cola_etiqueta WHERE id = ? AND estado = 'IMPRESA'
			AND impresa_en = ? AND motivo = 'AUMENTO_MASIVO'`, impresa, luego); n != 1 {
			t.Error("la IMPRESA cambió")
		}
		if n := contar(t, b, "SELECT count(*) FROM cola_etiqueta WHERE id = ? AND estado = 'DESCARTADA' AND impresa_en IS NULL", desc); n != 1 {
			t.Error("la DESCARTADA cambió")
		}
	})

	t.Run("cola_etiqueta: DELETE y REPLACE rechazados (con y sin recursive_triggers)", func(t *testing.T) {
		ruta := filepath.Join(t.TempDir(), "pos.db")
		b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = b.Cerrar() })
		prod := productoDePrueba(t, b, "Galletitas de agua 300 g")
		otro := productoDePrueba(t, b, "Yerba Playadito 1 kg")
		pend := debeAndar(t, b, insColaEtiqueta, prod, "MANUAL", "PENDIENTE", nil, ahora, ahora)
		impresa := debeAndar(t, b, insColaEtiqueta, otro, "MANUAL", "PENDIENTE", nil, ahora, ahora)
		debeAndar(t, b, "UPDATE cola_etiqueta SET estado = 'IMPRESA', impresa_en = ?, updated_at = ? WHERE id = ?", luego, luego, impresa)

		otra, err := sql.Open("sqlite", (&url.URL{Scheme: "file", OmitHost: true, Path: ruta}).String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = otra.Close() })
		var recursivos int
		if err := otra.QueryRowContext(t.Context(), "PRAGMA recursive_triggers").Scan(&recursivos); err != nil || recursivos != 0 {
			t.Fatalf("recursive_triggers = %d, %v; quiero 0", recursivos, err)
		}

		casos := []struct {
			nombre string
			q      string
			args   []any
		}{
			{"DELETE de una PENDIENTE", "DELETE FROM cola_etiqueta WHERE id = ?", []any{pend}},
			{"DELETE de una IMPRESA", "DELETE FROM cola_etiqueta WHERE id = ?", []any{impresa}},
			{"DELETE todo", "DELETE FROM cola_etiqueta", nil},
			{"INSERT OR REPLACE sobre la IMPRESA", `INSERT OR REPLACE INTO cola_etiqueta
				(id, producto_id, motivo, estado, impresa_en, created_at, updated_at)
				VALUES (?, ?, 'MANUAL', 'PENDIENTE', NULL, ?, ?)`, []any{impresa, otro, luego, luego}},
			{"REPLACE sobre la PENDIENTE", `REPLACE INTO cola_etiqueta
				(id, producto_id, motivo, estado, impresa_en, created_at, updated_at)
				VALUES (?, ?, 'MANUAL', 'PENDIENTE', NULL, ?, ?)`, []any{pend, prod, luego, luego}},
			{"INSERT OR REPLACE que choca con la PENDIENTE del producto", `INSERT OR REPLACE INTO cola_etiqueta
				(producto_id, motivo, estado, impresa_en, created_at, updated_at)
				VALUES (?, 'AUMENTO_MASIVO', 'PENDIENTE', NULL, ?, ?)`, []any{prod, luego, luego}},
		}
		for _, c := range casos {
			for nombreConn, conn := range map[string]*sql.DB{"base": b.Escritor(), "sin recursive_triggers": otra} {
				t.Run(c.nombre+" ("+nombreConn+")", func(t *testing.T) {
					if _, err := conn.ExecContext(t.Context(), c.q, c.args...); err == nil {
						t.Fatalf("se permitió %s en cola_etiqueta", c.nombre)
					}
				})
			}
		}
		if n := contar(t, b, "SELECT count(*) FROM cola_etiqueta"); n != 2 {
			t.Errorf("cola_etiqueta tiene %d filas; quiero 2", n)
		}
		if n := contar(t, b, "SELECT count(*) FROM cola_etiqueta WHERE id = ? AND estado = 'PENDIENTE' AND motivo = 'MANUAL'", pend); n != 1 {
			t.Error("la PENDIENTE cambió")
		}
	})

	t.Run("migración 0010 sobre base existente 0001-0009", func(t *testing.T) {
		previas := fstest.MapFS{}
		entradas, err := fs.ReadDir(migrations.Archivos, ".")
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entradas {
			if e.Name() >= "0010" {
				continue
			}
			raw, err := fs.ReadFile(migrations.Archivos, e.Name())
			if err != nil {
				t.Fatal(err)
			}
			previas[e.Name()] = &fstest.MapFile{Data: raw}
		}
		if len(previas) != 9 {
			t.Fatalf("migraciones previas = %d; quiero 9 (0001–0009)", len(previas))
		}

		ruta := filepath.Join(t.TempDir(), "pos.db")
		vieja, err := db.Abrir(t.Context(), ruta, previas)
		if err != nil {
			t.Fatalf("abrir con 0001–0009: %v", err)
		}
		prod := productoDePrueba(t, vieja, "Galletitas de agua 300 g")
		if err := vieja.Cerrar(); err != nil {
			t.Fatal(err)
		}

		b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
		if err != nil {
			t.Fatalf("abrir con 0010 sobre base existente: %v", err)
		}
		t.Cleanup(func() { _ = b.Cerrar() })
		if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 10"); n != 1 {
			t.Fatal("la 0010 no quedó aplicada")
		}
		debeAndar(t, b, insColaEtiqueta, prod, "MANUAL", "PENDIENTE", nil, luego, luego)
		debeAndar(t, b, insCacheEAN, "7790000000010", "openfoodfacts", `{"encontrado":false}`, luego)
	})
}
