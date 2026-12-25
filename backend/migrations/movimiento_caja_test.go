// 7.2 (MOVIMIENTO_CAJA, CAJA_TURNO), RF-20 (cierre del turno), RF-50 (retiro
// R), RF-69 (ingreso Alt+I con concepto), RN-22 (efectivo esperado), HU-20
// (pago a proveedor Y), RNF-12 (centavos INTEGER, tope $100.000.000), RNF-14
// (migraciones inmutables, solo hacia adelante), RNF-15 (fechas UTC con
// milisegundos) y CLAUDE.md (registros de solo agregado): migración
// 0008_movimiento_caja.sql. Plan T-PC1-18, "Datos — migración 0008" y
// "Plan de pruebas > Tanda 1". 0001–0007 intactas.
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

const sha0007 = "f36453f19c645c43ee69473ec136c6d8f5d7a7515dcd0caaed515f4e128fc9e5"

// topeCentavos es $100.000.000 (RNF-12, dinero.MaxImporteCentavos).
const topeCentavos = int64(10_000_000_000)

const insMovCaja = `INSERT INTO movimiento_caja
	(turno_id, usuario_id, tipo, proveedor_id, monto_centavos, concepto, fecha_hora, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

// nuevoProveedor inserta un proveedor activo (0002_catalogo.sql).
func nuevoProveedor(t *testing.T, b *db.Base, nombre string) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO proveedor (nombre, activo, created_at, updated_at)
		VALUES (?, 1, ?, ?)`, nombre, ahora, ahora)
}

// nuevoMovCaja inserta un movimiento válido y devuelve su id.
func nuevoMovCaja(t *testing.T, b *db.Base, turno, usuario int64, tipo string, proveedor any, monto int64, concepto any) int64 {
	t.Helper()
	return debeAndar(t, b, insMovCaja, turno, usuario, tipo, proveedor, monto, concepto, ahora, ahora)
}

// RNF-14: 0001–0007 intactas por sha256; 0008_movimiento_caja.sql aplicada y
// registrada con version = 8 y su checksum.
func TestMovimientoCaja0008_MigracionesAnterioresIntactas(t *testing.T) {
	for _, m := range []struct{ archivo, want string }{
		{"0001_inicial.sql", sha0001},
		{"0002_catalogo.sql", sha0002},
		{"0003_importador_mapeo.sql", sha0003},
		{"0004_secreto.sql", sha0004},
		{"0005_caja_turno.sql", sha0005},
		{"0006_ventas.sql", sha0006},
		{"0007_clientes_cc_pagos.sql", sha0007},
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
	raw, err := os.ReadFile("0008_movimiento_caja.sql")
	if err != nil {
		t.Fatalf("falta 0008_movimiento_caja.sql: %v", err)
	}
	suma := sha256.Sum256(raw)
	b := abrir(t)
	if n := contar(t, b,
		"SELECT count(*) FROM schema_migraciones WHERE version = 8 AND nombre = '0008_movimiento_caja.sql' AND checksum = ?",
		hex.EncodeToString(suma[:])); n != 1 {
		t.Error("falta 0008_movimiento_caja.sql en schema_migraciones con su sha256")
	}
}

// 7.2 RN-22 RNF-12 RNF-15: movimiento_caja STRICT con las columnas de 7.2 más
// created_at; FKs a caja_turno, usuario y proveedor; índice (turno_id, tipo);
// fechas UTC con milisegundos.
func TestMovimientoCaja_Esquema_ColumnasYChecks(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, `SELECT count(*) FROM pragma_table_list
		WHERE schema = 'main' AND name = 'movimiento_caja' AND strict = 1`); n != 1 {
		t.Fatal("falta la tabla movimiento_caja STRICT")
	}

	quiero := []columna{
		{"id", "INTEGER", -1, 1},
		{"turno_id", "INTEGER", 1, 0},
		{"usuario_id", "INTEGER", 1, 0},
		{"tipo", "TEXT", 1, 0},
		{"proveedor_id", "INTEGER", 0, 0},
		{"monto_centavos", "INTEGER", 1, 0},
		{"concepto", "TEXT", 0, 0},
		{"fecha_hora", "TEXT", 1, 0},
		{"created_at", "TEXT", 1, 0},
		{"clave_solicitud", "TEXT", 0, 0}, // 0111
	}
	hay := columnasDe(t, b, "movimiento_caja")
	if len(hay) != len(quiero) {
		t.Errorf("movimiento_caja tiene %d columnas; quiero %d (7.2 + created_at + clave_solicitud)", len(hay), len(quiero))
	}
	for _, q := range quiero {
		c, ok := hay[q.nombre]
		if !ok {
			t.Errorf("falta movimiento_caja.%s", q.nombre)
			continue
		}
		if !strings.EqualFold(c.tipo, q.tipo) {
			t.Errorf("movimiento_caja.%s es %s; quiero %s", q.nombre, c.tipo, q.tipo)
		}
		if q.notNull >= 0 && c.notNull != q.notNull {
			t.Errorf("movimiento_caja.%s notnull = %d; quiero %d", q.nombre, c.notNull, q.notNull)
		}
		if c.pk != q.pk {
			t.Errorf("movimiento_caja.%s pk = %d; quiero %d", q.nombre, c.pk, q.pk)
		}
	}

	for col, tabla := range map[string]string{"turno_id": "caja_turno", "usuario_id": "usuario", "proveedor_id": "proveedor"} {
		if n := contar(t, b, `SELECT count(*) FROM pragma_foreign_key_list('movimiento_caja')
			WHERE "from" = ? AND "table" = ?`, col, tabla); n != 1 {
			t.Errorf("movimiento_caja.%s sin FK a %s", col, tabla)
		}
	}

	// Índice (turno_id, tipo): las sumas del esperado y del cierre son por turno y tipo.
	if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('movimiento_caja') l
		WHERE (SELECT group_concat(name, ',') FROM (SELECT name FROM pragma_index_info(l.name) ORDER BY seqno)) = 'turno_id,tipo'`); n < 1 {
		t.Error("falta el índice de movimiento_caja sobre (turno_id, tipo)")
	}

	var esquema string
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = 'movimiento_caja'").Scan(&esquema); err != nil {
		t.Fatal(err)
	}
	for _, c := range []string{"fecha_hora", "created_at"} {
		if !strings.Contains(esquema, c+" GLOB '"+patronFecha+"'") {
			t.Errorf("movimiento_caja.%s sin CHECK de formato de fecha UTC", c)
		}
	}

	// Un movimiento de cada tipo válido entra (HU-18, HU-20, HU-06, RN-22 gasto).
	usuario := nuevoUsuario(t, b)
	turno := nuevoTurno(t, b, usuario, cajaPC(t, b), 2_000_000, ahora)
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	nuevoMovCaja(t, b, turno, usuario, "INGRESO", nil, 1_000_000, "Cambio del banco")
	nuevoMovCaja(t, b, turno, usuario, "RETIRO", nil, 5_000_000, nil)
	nuevoMovCaja(t, b, turno, usuario, "PAGO_PROVEEDOR", prov, 4_000_000, nil)
	nuevoMovCaja(t, b, turno, usuario, "GASTO", nil, 150_000, "Artículos de limpieza")
	if n := contar(t, b, "SELECT count(*) FROM movimiento_caja WHERE turno_id = ?", turno); n != 4 {
		t.Errorf("movimiento_caja tiene %d filas; quiero 4", n)
	}

	for _, m := range []string{"2026-12-02T00:30:00Z", "2026-12-01T21:30:00.000-03:00", "2026-12-02 00:30:00.000Z"} {
		if err := exec(t, b, insMovCaja, turno, usuario, "RETIRO", nil, 100, nil, m, ahora); err == nil {
			t.Errorf("se aceptó fecha_hora %q", m)
		}
		if err := exec(t, b, insMovCaja, turno, usuario, "RETIRO", nil, 100, nil, ahora, m); err == nil {
			t.Errorf("se aceptó created_at %q", m)
		}
	}
}

// RF-50 RF-69 HU-20 RNF-12: monto de 1 centavo a $100.000.000; tipo en los
// cuatro de 7.2; proveedor si y solo si PAGO_PROVEEDOR; concepto obligatorio
// en INGRESO; concepto de hasta 80 caracteres (contados como caracteres, no
// bytes).
func TestMovimientoCaja_Checks_MontoTipoProveedorConcepto(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	turno := nuevoTurno(t, b, usuario, cajaPC(t, b), 2_000_000, ahora)
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	c80 := strings.Repeat("ñ", 80)
	c81 := strings.Repeat("ñ", 81)

	casos := []struct {
		nombre    string
		tipo      any
		proveedor any
		monto     any
		concepto  any
		ok        bool
	}{
		{"monto 1 centavo", "RETIRO", nil, int64(1), nil, true},
		{"monto tope $100.000.000", "RETIRO", nil, topeCentavos, nil, true},
		{"monto 0", "RETIRO", nil, int64(0), nil, false},
		{"monto negativo", "RETIRO", nil, int64(-100), nil, false},
		{"monto tope + 1", "RETIRO", nil, topeCentavos + 1, nil, false},
		{"monto NULL", "RETIRO", nil, nil, nil, false},
		{"monto decimal (STRICT)", "RETIRO", nil, 100.5, nil, false},
		{"monto texto (STRICT)", "RETIRO", nil, "mil", nil, false},
		{"tipo fuera de los 4", "PRESTAMO", nil, int64(100), nil, false},
		{"tipo en minúsculas", "retiro", nil, int64(100), nil, false},
		{"tipo NULL", nil, nil, int64(100), nil, false},
		{"HU-20 PAGO_PROVEEDOR con proveedor", "PAGO_PROVEEDOR", prov, int64(4_000_000), nil, true},
		{"PAGO_PROVEEDOR sin proveedor", "PAGO_PROVEEDOR", nil, int64(4_000_000), nil, false},
		{"RETIRO con proveedor", "RETIRO", prov, int64(100), nil, false},
		{"INGRESO con proveedor", "INGRESO", prov, int64(100), "Cambio del banco", false},
		{"GASTO con proveedor", "GASTO", prov, int64(100), nil, false},
		{"proveedor inexistente (FK)", "PAGO_PROVEEDOR", int64(9999), int64(100), nil, false},
		{"RF-69 INGRESO con concepto", "INGRESO", nil, int64(1_000_000), "Cambio del banco", true},
		{"RF-69 INGRESO sin concepto", "INGRESO", nil, int64(1_000_000), nil, false},
		{"RETIRO sin concepto", "RETIRO", nil, int64(100), nil, true},
		{"concepto de 80 caracteres con ñ", "RETIRO", nil, int64(100), c80, true},
		{"concepto de 81 caracteres", "RETIRO", nil, int64(100), c81, false},
		{"INGRESO con concepto de 81", "INGRESO", nil, int64(100), c81, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := exec(t, b, insMovCaja, turno, usuario, c.tipo, c.proveedor, c.monto, c.concepto, ahora, ahora)
			if c.ok && err != nil {
				t.Errorf("se rechazó: %v", err)
			}
			if !c.ok && err == nil {
				t.Error("se aceptó")
			}
		})
	}
}

// CLAUDE.md (registros de solo agregado), 7.2: movimiento_caja no se
// modifica, no se borra ni se reemplaza, tampoco desde una conexión sin
// recursive_triggers.
func TestMovimientoCaja_SoloAgregado(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	usuario := nuevoUsuario(t, b)
	turno := nuevoTurno(t, b, usuario, cajaPC(t, b), 2_000_000, ahora)
	id := nuevoMovCaja(t, b, turno, usuario, "RETIRO", nil, 5_000_000, "Depósito en el banco")

	otra, err := sql.Open("sqlite", (&url.URL{Scheme: "file", OmitHost: true, Path: ruta}).String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = otra.Close() })
	var recursivos int
	if err := otra.QueryRowContext(t.Context(), "PRAGMA recursive_triggers").Scan(&recursivos); err != nil || recursivos != 0 {
		t.Fatalf("recursive_triggers = %d, %v; la conexión tiene que tenerlo apagado", recursivos, err)
	}

	casos := []struct {
		nombre string
		q      string
		args   []any
	}{
		{"UPDATE de monto", "UPDATE movimiento_caja SET monto_centavos = 1 WHERE id = ?", []any{id}},
		{"UPDATE de concepto", "UPDATE movimiento_caja SET concepto = 'Corrección' WHERE id = ?", []any{id}},
		{"UPDATE de tipo", "UPDATE movimiento_caja SET tipo = 'INGRESO' WHERE id = ?", []any{id}},
		{"DELETE", "DELETE FROM movimiento_caja WHERE id = ?", []any{id}},
		{"DELETE de todo", "DELETE FROM movimiento_caja", nil},
		{"INSERT OR REPLACE", `INSERT OR REPLACE INTO movimiento_caja
			(id, turno_id, usuario_id, tipo, proveedor_id, monto_centavos, concepto, fecha_hora, created_at)
			VALUES (?, ?, ?, 'RETIRO', NULL, 1, NULL, ?, ?)`, []any{id, turno, usuario, luego, luego}},
		{"REPLACE", `REPLACE INTO movimiento_caja
			(id, turno_id, usuario_id, tipo, proveedor_id, monto_centavos, concepto, fecha_hora, created_at)
			VALUES (?, ?, ?, 'RETIRO', NULL, 1, NULL, ?, ?)`, []any{id, turno, usuario, luego, luego}},
		{"UPSERT", `INSERT INTO movimiento_caja
			(id, turno_id, usuario_id, tipo, proveedor_id, monto_centavos, concepto, fecha_hora, created_at)
			VALUES (?, ?, ?, 'RETIRO', NULL, 1, NULL, ?, ?)
			ON CONFLICT(id) DO UPDATE SET monto_centavos = excluded.monto_centavos`, []any{id, turno, usuario, luego, luego}},
	}
	for _, c := range casos {
		for nombreConn, conn := range map[string]*sql.DB{"base": b.Escritor(), "sin recursive_triggers": otra} {
			t.Run(c.nombre+" ("+nombreConn+")", func(t *testing.T) {
				_, err := conn.ExecContext(t.Context(), c.q, c.args...)
				if err == nil {
					t.Fatalf("se permitió %s en movimiento_caja", c.nombre)
				}
				if c.nombre != "UPSERT" && !strings.Contains(err.Error(), "solo agregado") {
					t.Errorf("error %q; quiero que diga \"solo agregado\"", err)
				}
			})
		}
	}
	if n := contar(t, b, `SELECT count(*) FROM movimiento_caja WHERE id = ? AND tipo = 'RETIRO'
		AND monto_centavos = 5000000 AND concepto = 'Depósito en el banco' AND fecha_hora = ?`, id, ahora); n != 1 {
		t.Error("el movimiento cambió o desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM movimiento_caja"); n != 1 {
		t.Errorf("movimiento_caja tiene %d filas; quiero 1", n)
	}
}

// RF-20 RF-50: solo se registra un movimiento en un turno ABIERTO; con el
// turno CERRADO o inexistente se rechaza.
func TestMovimientoCaja_TurnoCerrado_RechazaInsert(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	turno := nuevoTurno(t, b, usuario, cajaPC(t, b), 2_000_000, ahora)
	nuevoMovCaja(t, b, turno, usuario, "RETIRO", nil, 100, nil)
	cerrarTurno(t, b, turno)

	if err := exec(t, b, insMovCaja, turno, usuario, "RETIRO", nil, 100, nil, luego, luego); err == nil {
		t.Error("se aceptó un movimiento en un turno CERRADO")
	}
	if err := exec(t, b, insMovCaja, int64(9999), usuario, "RETIRO", nil, 100, nil, luego, luego); err == nil {
		t.Error("se aceptó un movimiento en un turno inexistente")
	}
	if err := exec(t, b, insMovCaja, nil, usuario, "RETIRO", nil, 100, nil, luego, luego); err == nil {
		t.Error("se aceptó un movimiento sin turno")
	}
	if err := exec(t, b, insMovCaja, turno, int64(9999), "RETIRO", nil, 100, nil, luego, luego); err == nil {
		t.Error("se aceptó un movimiento de un usuario inexistente")
	}
	if n := contar(t, b, "SELECT count(*) FROM movimiento_caja"); n != 1 {
		t.Errorf("movimiento_caja tiene %d filas; quiero 1", n)
	}

	// El turno siguiente (ABIERTO) sí recibe movimientos.
	siguiente := nuevoTurno(t, b, usuario, cajaPC(t, b), 0, luego)
	nuevoMovCaja(t, b, siguiente, usuario, "INGRESO", nil, 1_000_000, "Cambio del banco")
}

// RF-20 RN-22: pasar a CERRADO exige esperado, contado y diferencia no nulos,
// contado entre $0 y $100.000.000 y diferencia = contado − esperado (el
// esperado puede ser negativo: retiros por encima del esperado, supuesto 4).
// CERRADO sigue siendo final (trigger de la 0005).
func TestCajaTurno_CierreValido(t *testing.T) {
	const upd = `UPDATE caja_turno SET estado = 'CERRADO', cierre = ?,
		esperado_efectivo_centavos = ?, contado_efectivo_centavos = ?, diferencia_centavos = ?
		WHERE id = ? AND estado = 'ABIERTO'`
	// Turno "completo" del plan: esperado $19.700.
	const esperado = int64(1_970_000)
	casos := []struct {
		nombre                        string
		esperado, contado, diferencia any
		ok                            bool
	}{
		{"faltante: contado $19.500, diferencia −$200", esperado, int64(1_950_000), int64(-20_000), true},
		{"sobrante: contado $19.800, diferencia +$100", esperado, int64(1_980_000), int64(10_000), true},
		{"sin diferencia: contado $19.700", esperado, esperado, int64(0), true},
		{"contado $0", esperado, int64(0), -esperado, true},
		{"contado tope", int64(0), topeCentavos, topeCentavos, true},
		{"esperado negativo con diferencia correcta", int64(-500_000), int64(0), int64(500_000), true},
		{"sin los tres importes", nil, nil, nil, false},
		{"sin esperado", nil, int64(1_950_000), int64(-20_000), false},
		{"sin contado ni diferencia", esperado, nil, nil, false},
		{"diferencia ≠ contado − esperado", esperado, int64(1_950_000), int64(0), false},
		{"diferencia con el signo al revés", esperado, int64(1_950_000), int64(20_000), false},
		{"contado negativo", esperado, int64(-1), -1 - esperado, false},
		{"contado tope + 1", int64(0), topeCentavos + 1, topeCentavos + 1, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			b := abrir(t)
			turno := nuevoTurno(t, b, nuevoUsuario(t, b), cajaPC(t, b), 5_000_000, ahora)
			err := exec(t, b, upd, luego, c.esperado, c.contado, c.diferencia, turno)
			if c.ok && err != nil {
				t.Fatalf("se rechazó: %v", err)
			}
			if !c.ok {
				if err == nil {
					t.Fatal("se aceptó")
				}
				if n := contar(t, b, "SELECT count(*) FROM caja_turno WHERE id = ? AND estado = 'ABIERTO'", turno); n != 1 {
					t.Error("el turno dejó de estar ABIERTO tras un cierre rechazado")
				}
				return
			}
			// CERRADO es final: ni corregir el contado ni reabrir.
			if err := exec(t, b, `UPDATE caja_turno SET contado_efectivo_centavos = contado_efectivo_centavos + 1,
				diferencia_centavos = diferencia_centavos + 1 WHERE id = ?`, turno); err == nil {
				t.Error("se cambió el contado de un turno CERRADO")
			}
			if err := exec(t, b, `UPDATE caja_turno SET estado = 'ABIERTO', cierre = NULL, esperado_efectivo_centavos = NULL,
				contado_efectivo_centavos = NULL, diferencia_centavos = NULL WHERE id = ?`, turno); err == nil {
				t.Error("se reabrió un turno CERRADO")
			}
		})
	}
}

// RNF-14 (solo hacia adelante): una base con 0001–0007, un turno ABIERTO con
// una venta y su pago en efectivo, recibe la 0008 al abrir sin perder ni
// cambiar datos; el turno abierto puede recibir movimientos después.
func TestMigraciones_0008_SobreBaseExistente(t *testing.T) {
	previas := fstest.MapFS{}
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.Name() >= "0008" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		previas[e.Name()] = &fstest.MapFile{Data: raw}
	}
	if len(previas) != 7 {
		t.Fatalf("migraciones previas = %d; quiero 7 (0001–0007)", len(previas))
	}

	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatalf("abrir con 0001–0007: %v", err)
	}
	usuario := nuevoUsuario(t, vieja)
	caja := cajaPC(t, vieja)
	turno := nuevoTurno(t, vieja, usuario, caja, 5_000_000, ahora)
	venta := nuevaVenta(t, vieja, 1, turno, usuario, caja, "Confirmada")
	debeAndar(t, vieja, `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
		VALUES (?, ?, 'EFECTIVO', 170000, 30000, 'APROBADO', ?)`, venta, turno, ahora)
	if n := contar(t, vieja, "SELECT count(*) FROM sqlite_schema WHERE name = 'movimiento_caja'"); n != 0 {
		t.Fatal("la base vieja ya tiene movimiento_caja")
	}
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("abrir con la 0008 sobre la base existente: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 8"); n != 1 {
		t.Fatal("la 0008 no quedó aplicada sobre la base existente")
	}
	if n := contar(t, b, `SELECT count(*) FROM caja_turno WHERE id = ? AND estado = 'ABIERTO'
		AND fondo_fijo_centavos = 5000000 AND apertura = ? AND esperado_efectivo_centavos IS NULL`, turno, ahora); n != 1 {
		t.Error("el turno abierto cambió al migrar")
	}
	if n := contar(t, b, `SELECT count(*) FROM pago WHERE venta_id = ? AND turno_id = ? AND medio = 'EFECTIVO'
		AND monto_centavos = 170000 AND vuelto_centavos = 30000`, venta, turno); n != 1 {
		t.Error("el pago cambió al migrar")
	}
	if n := contar(t, b, "SELECT count(*) FROM venta WHERE id = ? AND turno_id = ?", venta, turno); n != 1 {
		t.Error("la venta cambió al migrar")
	}
	if n := contar(t, b, "SELECT count(*) FROM movimiento_caja"); n != 0 {
		t.Errorf("movimiento_caja nació con %d filas; quiero 0", n)
	}
	nuevoMovCaja(t, b, turno, usuario, "INGRESO", nil, 1_000_000, "Cambio del banco")
}
