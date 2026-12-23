// RF-33, RF-35, RN-21, RN-22, HU-17, RNF-12, RNF-14, RNF-15, ADR 0020:
// migración 0009_devoluciones.sql. Plan T-PC1-19 ("Tanda 2"). 0001–0008 intactas.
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

const sha0008 = "54575863313ae793e9e53203efd0c825872a7bce55b5c0daf11ae8aa83925cff"

const insDevolucion = `INSERT INTO devolucion
	(venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

// RF-33, RF-35, RNF-12, RNF-14, RNF-15, ADR 0020: verifica 0001–0008 intactas,
// migración 0009_devoluciones.sql aplicada, tabla devolucion STRICT, CHECKs de
// tipo/venta_id/total/monto/motivo, índices, triggers de solo agregado y
// migración sobre base existente 0001–0008.
func TestMigracion0009_Devoluciones(t *testing.T) {
	t.Run("0001-0008 intactas y 0009_devoluciones.sql registrada", func(t *testing.T) {
		for _, m := range []struct{ archivo, want string }{
			{"0001_inicial.sql", sha0001},
			{"0002_catalogo.sql", sha0002},
			{"0003_importador_mapeo.sql", sha0003},
			{"0004_secreto.sql", sha0004},
			{"0005_caja_turno.sql", sha0005},
			{"0006_ventas.sql", sha0006},
			{"0007_clientes_cc_pagos.sql", sha0007},
			{"0008_movimiento_caja.sql", sha0008},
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
		raw, err := os.ReadFile("0009_devoluciones.sql")
		if err != nil {
			t.Fatalf("falta 0009_devoluciones.sql: %v", err)
		}
		suma := sha256.Sum256(raw)
		b := abrir(t)
		if n := contar(t, b,
			"SELECT count(*) FROM schema_migraciones WHERE version = 9 AND nombre = '0009_devoluciones.sql' AND checksum = ?",
			hex.EncodeToString(suma[:])); n != 1 {
			t.Error("falta 0009_devoluciones.sql en schema_migraciones con su sha256")
		}
	})

	t.Run("esquema STRICT, columnas, FKs e índices", func(t *testing.T) {
		b := abrir(t)
		if n := contar(t, b, `SELECT count(*) FROM pragma_table_list
			WHERE schema = 'main' AND name = 'devolucion' AND strict = 1`); n != 1 {
			t.Fatal("falta la tabla devolucion STRICT")
		}

		quiero := []columna{
			{"id", "INTEGER", -1, 1},
			{"venta_id", "INTEGER", 0, 0},
			{"tipo", "TEXT", 1, 0},
			{"usuario_id", "INTEGER", 1, 0},
			{"autorizado_por", "INTEGER", 0, 0},
			{"motivo", "TEXT", 1, 0},
			{"total", "INTEGER", 1, 0},
			{"monto_centavos", "INTEGER", 1, 0},
			{"fecha_hora", "TEXT", 1, 0},
			{"created_at", "TEXT", 1, 0},
			{"clave_solicitud", "TEXT", 0, 0}, // migración 0067 (ADR 0084)
		}
		hay := columnasDe(t, b, "devolucion")
		if len(hay) != len(quiero) {
			t.Errorf("devolucion tiene %d columnas; quiero %d", len(hay), len(quiero))
		}
		for _, q := range quiero {
			c, ok := hay[q.nombre]
			if !ok {
				t.Errorf("falta devolucion.%s", q.nombre)
				continue
			}
			if !strings.EqualFold(c.tipo, q.tipo) {
				t.Errorf("devolucion.%s es %s; quiero %s", q.nombre, c.tipo, q.tipo)
			}
			if q.notNull >= 0 && c.notNull != q.notNull {
				t.Errorf("devolucion.%s notnull = %d; quiero %d", q.nombre, c.notNull, q.notNull)
			}
			if c.pk != q.pk {
				t.Errorf("devolucion.%s pk = %d; quiero %d", q.nombre, c.pk, q.pk)
			}
		}

		for col, tabla := range map[string]string{
			"venta_id":       "venta",
			"usuario_id":     "usuario",
			"autorizado_por": "usuario",
		} {
			if n := contar(t, b, `SELECT count(*) FROM pragma_foreign_key_list('devolucion')
				WHERE "from" = ? AND "table" = ?`, col, tabla); n != 1 {
				t.Errorf("devolucion.%s sin FK a %s", col, tabla)
			}
		}

		if n := contar(t, b, `SELECT count(*) FROM sqlite_schema
			WHERE type = 'index' AND tbl_name = 'devolucion' AND name = 'devolucion_venta'
			AND sql LIKE '%WHERE venta_id IS NOT NULL%'`); n != 1 {
			t.Error("falta índice parcial devolucion_venta(venta_id) WHERE venta_id IS NOT NULL")
		}
		if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('devolucion') l
			WHERE l.name = 'devolucion_fecha'
			AND (SELECT group_concat(name, ',') FROM (SELECT name FROM pragma_index_info(l.name) ORDER BY seqno)) = 'fecha_hora,id'`); n != 1 {
			t.Error("falta índice devolucion_fecha(fecha_hora, id)")
		}

		var esquema string
		if err := b.Escritor().QueryRowContext(t.Context(),
			"SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = 'devolucion'").Scan(&esquema); err != nil {
			t.Fatal(err)
		}
		for _, c := range []string{"fecha_hora", "created_at"} {
			if !strings.Contains(esquema, c+" GLOB '"+patronFecha+"'") {
				t.Errorf("devolucion.%s sin CHECK de formato de fecha UTC", c)
			}
		}
	})

	t.Run("CHECKs de tipo, venta_id, total, monto_centavos y motivo", func(t *testing.T) {
		b := abrir(t)
		usuario := nuevoUsuario(t, b)
		caja := cajaPC(t, b)
		turno := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)
		ventaID := nuevaVenta(t, b, 1, turno, usuario, caja, "Confirmada")
		m500 := strings.Repeat("ñ", 500)
		m501 := strings.Repeat("ñ", 501)

		casos := []struct {
			nombre  string
			ventaID any
			tipo    any
			autPor  any
			motivo  any
			total   any
			monto   any
			fecha   string
			creado  string
			ok      bool
		}{
			{"VENTA parcial válida", ventaID, "VENTA", usuario, "Producto vencido", int64(0), int64(300_000), ahora, ahora, true},
			{"VENTA total válida en tope", ventaID, "VENTA", usuario, m500, int64(1), topeCentavos, ahora, ahora, true},
			{"VENTA sin autorizado_por también entra en SQL", ventaID, "VENTA", nil, "Error", int64(1), int64(1), ahora, ahora, true},
			{"SENA sin venta_id y total=1", nil, "SENA", usuario, "Devolución de seña", int64(1), int64(200_000), ahora, ahora, true},
			{"ENVASE sin venta_id y total=1", nil, "ENVASE", usuario, "Retorno de envase", int64(1), int64(50_000), ahora, ahora, true},
			{"VENTA con venta_id NULL rechazada", nil, "VENTA", usuario, "Motivo", int64(1), int64(100), ahora, ahora, false},
			{"SENA con venta_id NOT NULL rechazada", ventaID, "SENA", usuario, "Motivo", int64(1), int64(100), ahora, ahora, false},
			{"ENVASE con venta_id NOT NULL rechazada", ventaID, "ENVASE", usuario, "Motivo", int64(1), int64(100), ahora, ahora, false},
			{"SENA con total=0 rechazada", nil, "SENA", usuario, "Motivo", int64(0), int64(100), ahora, ahora, false},
			{"ENVASE con total=0 rechazada", nil, "ENVASE", usuario, "Motivo", int64(0), int64(100), ahora, ahora, false},
			{"tipo inválido", nil, "OTRO", usuario, "Motivo", int64(1), int64(100), ahora, ahora, false},
			{"tipo minúscula", nil, "sena", usuario, "Motivo", int64(1), int64(100), ahora, ahora, false},
			{"tipo NULL", nil, nil, usuario, "Motivo", int64(1), int64(100), ahora, ahora, false},
			{"monto 0 rechazado", ventaID, "VENTA", usuario, "Motivo", int64(0), int64(0), ahora, ahora, false},
			{"monto negativo rechazado", ventaID, "VENTA", usuario, "Motivo", int64(0), int64(-100), ahora, ahora, false},
			{"monto tope+1 rechazado", ventaID, "VENTA", usuario, "Motivo", int64(0), topeCentavos + 1, ahora, ahora, false},
			{"monto decimal STRICT rechazado", ventaID, "VENTA", usuario, "Motivo", int64(0), 100.5, ahora, ahora, false},
			{"monto texto STRICT rechazado", ventaID, "VENTA", usuario, "Motivo", int64(0), "mil", ahora, ahora, false},
			{"motivo vacío rechazado", ventaID, "VENTA", usuario, "", int64(0), int64(100), ahora, ahora, false},
			{"motivo > 500 chars rechazado", ventaID, "VENTA", usuario, m501, int64(0), int64(100), ahora, ahora, false},
			{"motivo NULL rechazado", ventaID, "VENTA", usuario, nil, int64(0), int64(100), ahora, ahora, false},
			{"total=2 rechazado", ventaID, "VENTA", usuario, "Motivo", int64(2), int64(100), ahora, ahora, false},
			{"fecha_hora sin ms rechazada", ventaID, "VENTA", usuario, "Motivo", int64(0), int64(100), "2026-12-02T00:30:00Z", ahora, false},
			{"created_at sin Z rechazada", ventaID, "VENTA", usuario, "Motivo", int64(0), int64(100), ahora, "2026-12-02T00:30:00.000", false},
			{"venta_id inexistente FK rechazada", int64(9999), "VENTA", usuario, "Motivo", int64(0), int64(100), ahora, ahora, false},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				err := exec(t, b, insDevolucion, c.ventaID, c.tipo, usuario, c.autPor, c.motivo, c.total, c.monto, c.fecha, c.creado)
				if c.ok && err != nil {
					t.Errorf("se rechazó: %v", err)
				}
				if !c.ok && err == nil {
					t.Error("se aceptó")
				}
			})
		}
	})

	t.Run("triggers de solo agregado (con y sin recursive_triggers)", func(t *testing.T) {
		ruta := filepath.Join(t.TempDir(), "pos.db")
		b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = b.Cerrar() })

		usuario := nuevoUsuario(t, b)
		caja := cajaPC(t, b)
		turno := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)
		ventaID := nuevaVenta(t, b, 1, turno, usuario, caja, "Confirmada")
		devID := debeAndar(t, b, insDevolucion, ventaID, "VENTA", usuario, usuario, "Producto vencido", 0, 300_000, ahora, ahora)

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
			{"UPDATE monto", "UPDATE devolucion SET monto_centavos = 1 WHERE id = ?", []any{devID}},
			{"UPDATE motivo", "UPDATE devolucion SET motivo = 'Otro' WHERE id = ?", []any{devID}},
			{"UPDATE tipo", "UPDATE devolucion SET tipo = 'SENA', venta_id = NULL, total = 1 WHERE id = ?", []any{devID}},
			{"DELETE por id", "DELETE FROM devolucion WHERE id = ?", []any{devID}},
			{"DELETE todo", "DELETE FROM devolucion", nil},
			{"INSERT OR REPLACE", `INSERT OR REPLACE INTO devolucion
				(id, venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
				VALUES (?, ?, 'VENTA', ?, ?, 'Otro', 0, 100, ?, ?)`, []any{devID, ventaID, usuario, usuario, luego, luego}},
			{"REPLACE", `REPLACE INTO devolucion
				(id, venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
				VALUES (?, ?, 'VENTA', ?, ?, 'Otro', 0, 100, ?, ?)`, []any{devID, ventaID, usuario, usuario, luego, luego}},
			{"UPSERT", `INSERT INTO devolucion
				(id, venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
				VALUES (?, ?, 'VENTA', ?, ?, 'Otro', 0, 100, ?, ?)
				ON CONFLICT(id) DO UPDATE SET monto_centavos = excluded.monto_centavos`, []any{devID, ventaID, usuario, usuario, luego, luego}},
		}
		for _, c := range casos {
			for nombreConn, conn := range map[string]*sql.DB{"base": b.Escritor(), "sin recursive_triggers": otra} {
				t.Run(c.nombre+" ("+nombreConn+")", func(t *testing.T) {
					_, err := conn.ExecContext(t.Context(), c.q, c.args...)
					if err == nil {
						t.Fatalf("se permitió %s en devolucion", c.nombre)
					}
					if c.nombre != "UPSERT" && !strings.Contains(err.Error(), "solo agregado") {
						t.Errorf("error %q; quiero que diga \"solo agregado\"", err)
					}
				})
			}
		}
		if n := contar(t, b, "SELECT count(*) FROM devolucion"); n != 1 {
			t.Errorf("devolucion tiene %d filas; quiero 1", n)
		}
	})

	t.Run("migración 0009 sobre base existente 0001-0008", func(t *testing.T) {
		previas := fstest.MapFS{}
		entradas, err := fs.ReadDir(migrations.Archivos, ".")
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entradas {
			if e.Name() >= "0009" {
				continue
			}
			raw, err := fs.ReadFile(migrations.Archivos, e.Name())
			if err != nil {
				t.Fatal(err)
			}
			previas[e.Name()] = &fstest.MapFile{Data: raw}
		}
		if len(previas) != 8 {
			t.Fatalf("migraciones previas = %d; quiero 8 (0001–0008)", len(previas))
		}

		ruta := filepath.Join(t.TempDir(), "pos.db")
		vieja, err := db.Abrir(t.Context(), ruta, previas)
		if err != nil {
			t.Fatalf("abrir con 0001–0008: %v", err)
		}
		usuario := nuevoUsuario(t, vieja)
		caja := cajaPC(t, vieja)
		turno := nuevoTurno(t, vieja, usuario, caja, 5_000_000, ahora)
		ventaID := nuevaVenta(t, vieja, 1, turno, usuario, caja, "Confirmada")
		if err := vieja.Cerrar(); err != nil {
			t.Fatal(err)
		}

		b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
		if err != nil {
			t.Fatalf("abrir con 0009 sobre base existente: %v", err)
		}
		t.Cleanup(func() { _ = b.Cerrar() })

		if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 9"); n != 1 {
			t.Fatal("la 0009 no quedó aplicada")
		}
		devID := debeAndar(t, b, insDevolucion, ventaID, "VENTA", usuario, usuario, "Devolución post migración", 0, 100_000, luego, luego)
		debeAndar(t, b, `INSERT INTO pago (devolucion_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, autorizado_por, created_at)
			VALUES (?, ?, 'EFECTIVO', -100000, 0, 'APROBADO', ?, ?)`, devID, turno, usuario, luego)
	})
}
