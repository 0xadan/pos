// 7.2 (VENTA, ITEM_VENTA), 7.4 (7 estados de VENTA), RF-05 (ticket en curso
// persistido en SQLite), RF-34 (unidades_por_pack), RN-17 (costo congelado),
// RN-21 y CLAUDE.md (tablas de registro de solo agregado), RNF-12 (enteros
// STRICT), RNF-14 (migraciones inmutables hacia adelante) y RNF-15 (fechas UTC
// con milisegundos): migración 0006_ventas.sql. Plan T-PC1-10.
package migrations_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const sha0005 = "4fd54e8e2b7ec369033a5d69256db504ca9993100142e1de2afa249d1177a843"

// nuevaVenta inserta una fila válida en venta.
func nuevaVenta(t *testing.T, b *db.Base, ticket, turno, usuario, dispositivo int64, estado string) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id,
		fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (?, ?, ?, ?, ?, 0, 0, 0, ?, 0, ?)`, ticket, turno, usuario, dispositivo, ahora, estado, ahora)
}

// nuevoItemVenta inserta una línea PRODUCTO válida en item_venta.
func nuevoItemVenta(t *testing.T, b *db.Base, ventaID, productoID, rubroID int64) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
		cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
		costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, ?, ?, 'PRODUCTO', 'Coca-Cola 2.25L', 4000, 1, 150000, 600000, 90000, 0, 0, ?)`,
		ventaID, productoID, rubroID, ahora)
}

func productoNormalDePrueba(t *testing.T, b *db.Base) (productoID, rubroID int64) {
	t.Helper()
	var catID int64
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT c.id, c.rubro_id FROM categoria c ORDER BY c.id LIMIT 1").Scan(&catID, &rubroID); err != nil {
		t.Fatalf("buscar categoría: %v", err)
	}
	productoID = debeAndar(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, costo_centavos, costo_real,
		precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at)
		VALUES ('Coca-Cola 2.25L', ?, 'NORMAL', 90000, 1, 150000, ?, 1, ?, ?)`, catID, ahora, ahora, ahora)
	return productoID, rubroID
}

// RNF-14, CLAUDE.md: 0001–0005 intactas por sha256; 0006_ventas.sql aplicada y
// registrada en schema_migraciones con su checksum.
func TestVentas0006_MigracionesAnterioresIntactas(t *testing.T) {
	for _, m := range []struct{ archivo, want string }{
		{"0001_inicial.sql", sha0001},
		{"0002_catalogo.sql", sha0002},
		{"0003_importador_mapeo.sql", sha0003},
		{"0004_secreto.sql", sha0004},
		{"0005_caja_turno.sql", sha0005},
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
	raw, err := os.ReadFile("0006_ventas.sql")
	if err != nil {
		t.Fatalf("falta 0006_ventas.sql: %v", err)
	}
	suma := sha256.Sum256(raw)
	b := abrir(t)
	if n := contar(t, b,
		"SELECT count(*) FROM schema_migraciones WHERE version = 6 AND nombre = '0006_ventas.sql' AND checksum = ?",
		hex.EncodeToString(suma[:])); n != 1 {
		t.Error("falta 0006_ventas.sql en schema_migraciones con su sha256")
	}
}

// 7.2, 7.4, RF-34, RN-17, RNF-12, RNF-14: columnas STRICT de venta e item_venta
// (con unidades_por_pack y motivo_cancelacion, sin FKs a cliente/oferta),
// 7 estados de 7.4, CHECKs de totales, tipos y booleanos/enteros.
func TestVentas0006_ColumnasYCheck(t *testing.T) {
	b := abrir(t)

	for _, tabla := range []string{"venta", "item_venta"} {
		if n := contar(t, b, `SELECT count(*) FROM pragma_table_list
			WHERE schema = 'main' AND name = ? AND strict = 1`, tabla); n != 1 {
			t.Errorf("la tabla %s tiene que ser STRICT", tabla)
		}
	}

	esperadas := map[string][]columna{
		"venta": {
			{"id", "INTEGER", -1, 1},
			{"numero_ticket", "INTEGER", 1, 0},
			{"turno_id", "INTEGER", 1, 0},
			{"usuario_id", "INTEGER", 1, 0},
			{"dispositivo_id", "INTEGER", 1, 0},
			{"cliente_id", "INTEGER", 0, 0},
			{"fecha_hora", "TEXT", 1, 0},
			{"total_bruto_centavos", "INTEGER", 1, 0},
			{"ajustes_centavos", "INTEGER", 1, 0},
			{"total_final_centavos", "INTEGER", 1, 0},
			{"estado", "TEXT", 1, 0},
			{"facturar_manual", "INTEGER", 1, 0},
			{"receptor_doc_tipo", "INTEGER", 0, 0},
			{"receptor_doc_nro", "TEXT", 0, 0},
			{"receptor_condicion_iva", "INTEGER", 0, 0},
			{"receptor_tope_centavos", "INTEGER", 0, 0},
			{"motivo_cancelacion", "TEXT", 0, 0},
			{"created_at", "TEXT", 1, 0},
			{"nota", "TEXT", 0, 0},   // 0075 (T-NUE-02)
			{"sena", "TEXT", 0, 0},   // T-NUE-128
			{"origen", "TEXT", 1, 0}, // 0138 (T-AND2-04)
			{"clave_contingencia", "TEXT", 0, 0},
		},
		"item_venta": {
			{"id", "INTEGER", -1, 1},
			{"venta_id", "INTEGER", 1, 0},
			{"producto_id", "INTEGER", 0, 0},
			{"rubro_id", "INTEGER", 0, 0},
			{"oferta_id", "INTEGER", 0, 0},
			{"item_ajustado_id", "INTEGER", 0, 0},
			{"tipo", "TEXT", 1, 0},
			{"descripcion", "TEXT", 1, 0},
			{"cantidad_milesimas", "INTEGER", 1, 0},
			{"unidades_por_pack", "INTEGER", 1, 0},
			{"precio_unitario_centavos", "INTEGER", 1, 0},
			{"importe_centavos", "INTEGER", 1, 0},
			{"costo_unitario_centavos", "INTEGER", 1, 0},
			{"costo_estimado", "INTEGER", 1, 0},
			{"devuelto_milesimas", "INTEGER", 1, 0},
			{"created_at", "TEXT", 1, 0},
			{"por_importe", "INTEGER", 1, 0},           // 0120 (T-NUE-135)
			{"monto_minimo_centavos", "INTEGER", 0, 0}, // 0150 (T-NUE-160)
			{"monto_descuento_pb", "INTEGER", 0, 0},
			{"en_pausa", "INTEGER", 1, 0},
		},
	}
	for tabla, quiero := range esperadas {
		t.Run("columnas "+tabla, func(t *testing.T) {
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
		})
	}

	// Sin FKs a cliente ni a oferta todavía (llegan en T-PC1-15 y PC-5).
	for _, c := range []struct{ tabla, prohibida string }{
		{"venta", "cliente"},
		{"item_venta", "oferta"},
	} {
		if n := contar(t, b, fmt.Sprintf("SELECT count(*) FROM pragma_foreign_key_list('%s') WHERE \"table\" = ?", c.tabla), c.prohibida); n != 0 {
			t.Errorf("%s no debe tener FK a %s todavía", c.tabla, c.prohibida)
		}
	}

	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)
	prodID, rubroID := productoNormalDePrueba(t, b)

	// Los 7 estados de 7.4 entran.
	estados74 := []string{"EnCurso", "Pausada", "Cancelada", "EsperandoPago", "Confirmada", "DevueltaParcial", "Anulada"}
	for i, est := range estados74 {
		nuevaVenta(t, b, int64(i+1), turno, usuario, caja, est)
	}

	// Todos los tipos válidos de item_venta (7.2) entran.
	ventaID := nuevaVenta(t, b, 100, turno, usuario, caja, "Confirmada")
	debeAndar(t, b, `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
		cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
		costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at) VALUES
		(?, ?, ?, 'PRODUCTO', 'Pack x6', 1000, 6, 500000, 500000, 300000, 0, 0, ?),
		(?, ?, ?, 'GENERICO', 'Pan', 1000, 1, 150000, 150000, 0, 1, 0, ?),
		(?, ?, ?, 'PESABLE', 'Jamón', 250, 1, 1200000, 300000, 800000, 0, 0, ?),
		(?, NULL, NULL, 'AJUSTE', 'Descuento', 1000, 1, -50000, -50000, 0, 0, 0, ?),
		(?, NULL, NULL, 'SENA', 'Seña', 1000, 1, 100000, 100000, 0, 0, 0, ?),
		(?, NULL, NULL, 'ENVASE', 'Envase', 1000, 1, 50000, 50000, 0, 0, 0, ?)`,
		ventaID, prodID, rubroID, ahora,
		ventaID, prodID, rubroID, ahora,
		ventaID, prodID, rubroID, ahora,
		ventaID, ahora,
		ventaID, ahora,
		ventaID, ahora)

	malas := []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"estado desconocido", `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (200, ?, ?, ?, ?, 0, 0, 0, 'Abierta', 0, ?)`, []any{turno, usuario, caja, ahora, ahora}},
		{"estado en minúsculas", `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (201, ?, ?, ?, ?, 0, 0, 0, 'confirmada', 0, ?)`, []any{turno, usuario, caja, ahora, ahora}},
		{"total_final distinto de bruto + ajustes", `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (202, ?, ?, ?, ?, 150000, -10000, 150000, 'Confirmada', 0, ?)`, []any{turno, usuario, caja, ahora, ahora}},
		{"facturar_manual 2", `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (203, ?, ?, ?, ?, 0, 0, 0, 'Confirmada', 2, ?)`, []any{turno, usuario, caja, ahora, ahora}},
		{"numero_ticket duplicado", `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (100, ?, ?, ?, ?, 0, 0, 0, 'Confirmada', 0, ?)`, []any{turno, usuario, caja, ahora, ahora}},
		{"venta total_bruto texto (STRICT)", `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (204, ?, ?, ?, ?, 'mil', 0, 'mil', 'Confirmada', 0, ?)`, []any{turno, usuario, caja, ahora, ahora}},
		{"venta total_bruto decimal (STRICT)", `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (205, ?, ?, ?, ?, 150.5, 0, 150.5, 'Confirmada', 0, ?)`, []any{turno, usuario, caja, ahora, ahora}},
		{"item tipo desconocido", `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
			cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'DESCUENTO', 'x', 1000, 1, 100, 100, 0, 0, 0, ?)`, []any{ventaID, prodID, rubroID, ahora}},
		{"item tipo en minúsculas", `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
			cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'producto', 'x', 1000, 1, 100, 100, 0, 0, 0, ?)`, []any{ventaID, prodID, rubroID, ahora}},
		{"unidades_por_pack 0", `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
			cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'PRODUCTO', 'x', 1000, 0, 100, 100, 0, 0, 0, ?)`, []any{ventaID, prodID, rubroID, ahora}},
		{"cantidad_milesimas negativa", `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
			cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'PRODUCTO', 'x', -1, 1, 100, 100, 0, 0, 0, ?)`, []any{ventaID, prodID, rubroID, ahora}},
		{"devuelto_milesimas negativa", `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
			cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'PRODUCTO', 'x', 1000, 1, 100, 100, 0, 0, -1, ?)`, []any{ventaID, prodID, rubroID, ahora}},
		{"costo_estimado 2", `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
			cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'PRODUCTO', 'x', 1000, 1, 100, 100, 0, 2, 0, ?)`, []any{ventaID, prodID, rubroID, ahora}},
		{"item cantidad decimal (STRICT)", `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
			cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'PRODUCTO', 'x', 1.5, 1, 100, 100, 0, 0, 0, ?)`, []any{ventaID, prodID, rubroID, ahora}},
		{"item precio texto (STRICT)", `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
			cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, 'PRODUCTO', 'x', 1000, 1, 'cien', 100, 0, 0, 0, ?)`, []any{ventaID, prodID, rubroID, ahora}},
	}
	for _, c := range malas {
		t.Run(c.nombre, func(t *testing.T) {
			if err := exec(t, b, c.sql, c.args...); err == nil {
				t.Errorf("se aceptó %s", c.nombre)
			}
		})
	}
}

// RNF-15: venta.fecha_hora, venta.created_at e item_venta.created_at solo
// aceptan 2006-01-02T15:04:05.000Z.
func TestVentas0006_FormatoDeFecha(t *testing.T) {
	b := abrir(t)
	columnas := map[string][]string{
		"venta":      {"fecha_hora", "created_at"},
		"item_venta": {"created_at"},
	}
	for tabla, cols := range columnas {
		var esquema string
		if err := b.Escritor().QueryRowContext(t.Context(),
			"SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = ?", tabla).Scan(&esquema); err != nil {
			t.Fatalf("la tabla %s no existe: %v", tabla, err)
		}
		for _, c := range cols {
			if !strings.Contains(esquema, c+" GLOB '"+patronFecha+"'") {
				t.Errorf("%s.%s sin CHECK de formato de fecha", tabla, c)
			}
		}
	}

	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)
	prodID, rubroID := productoNormalDePrueba(t, b)
	ventaBuena := nuevaVenta(t, b, 1, turno, usuario, caja, "Confirmada")

	malas := []string{
		"2026-12-02T00:30:00.000+00:00",
		"2026-12-02T00:30:00Z",
		"2026-12-01T21:30:00.000",
		"2026-12-01T21:30:00.000-03:00",
		"2026-12-02 00:30:00.000Z",
	}
	for i, m := range malas {
		t.Run("venta.fecha_hora "+m, func(t *testing.T) {
			if err := exec(t, b, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id,
				fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
				VALUES (?, ?, ?, ?, ?, 0, 0, 0, 'Confirmada', 0, ?)`, i+10, turno, usuario, caja, m, ahora); err == nil {
				t.Errorf("se aceptó venta.fecha_hora %q", m)
			}
		})
		t.Run("venta.created_at "+m, func(t *testing.T) {
			if err := exec(t, b, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id,
				fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
				VALUES (?, ?, ?, ?, ?, 0, 0, 0, 'Confirmada', 0, ?)`, i+20, turno, usuario, caja, ahora, m); err == nil {
				t.Errorf("se aceptó venta.created_at %q", m)
			}
		})
		t.Run("item_venta.created_at "+m, func(t *testing.T) {
			if err := exec(t, b, `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
				cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
				costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
				VALUES (?, ?, ?, 'PRODUCTO', 'X', 1000, 1, 100, 100, 0, 0, 0, ?)`, ventaBuena, prodID, rubroID, m); err == nil {
				t.Errorf("se aceptó item_venta.created_at %q", m)
			}
		})
	}
}

// RF-05, 7.2, 7.4: índice único parcial venta_en_curso_dispositivo rechaza una
// segunda venta EnCurso en el mismo dispositivo, pero permite otro dispositivo
// y múltiples Pausada/Confirmada/Cancelada en el mismo.
func TestVentas0006_SoloUnEnCursoPorDispositivo(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('venta')
		WHERE name = 'venta_en_curso_dispositivo' AND "unique" = 1 AND partial = 1`); n != 1 {
		t.Error("falta el índice único parcial venta_en_curso_dispositivo")
	}

	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	otraCaja := debeAndar(t, b, `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at)
		VALUES ('PWA 1', 'PWA', 1, ?, ?)`, ahora, ahora)
	turno := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)

	nuevaVenta(t, b, 1, turno, usuario, caja, "EnCurso")
	if err := exec(t, b, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id,
		fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (2, ?, ?, ?, ?, 0, 0, 0, 'EnCurso', 0, ?)`, turno, usuario, caja, ahora, ahora); err == nil {
		t.Fatal("se aceptó una segunda venta EnCurso en el mismo dispositivo")
	}

	// Otro dispositivo puede tener su propia venta EnCurso; el primero puede
	// tener múltiples Pausada, Confirmada y Cancelada.
	nuevaVenta(t, b, 3, turno, usuario, otraCaja, "EnCurso")
	nuevaVenta(t, b, 4, turno, usuario, caja, "Pausada")
	nuevaVenta(t, b, 5, turno, usuario, caja, "Pausada")
	nuevaVenta(t, b, 6, turno, usuario, caja, "Confirmada")
	nuevaVenta(t, b, 7, turno, usuario, caja, "Cancelada")
}

// 7.2, 7.4, RN-21, CLAUDE.md: venta e item_venta son de solo agregado (sin
// DELETE/REPLACE/UPSERT); identidad de venta inmutable; estados finales no
// retroceden ni cambian totales; item_venta solo cambia en EnCurso.
func TestVentas0006_SoloAgregadoEInmutabilidad(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	otroUsuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	otraCaja := debeAndar(t, b, `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at)
		VALUES ('PWA', 'PWA', 1, ?, ?)`, ahora, ahora)
	turno1 := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)
	cerrarTurno(t, b, turno1)
	turno2 := nuevoTurno(t, b, usuario, caja, 2_000_000, luego)
	prodID, rubroID := productoNormalDePrueba(t, b)

	vCurso := nuevaVenta(t, b, 1, turno2, usuario, caja, "EnCurso")
	itemCurso := nuevoItemVenta(t, b, vCurso, prodID, rubroID)
	itemCurso2 := nuevoItemVenta(t, b, vCurso, prodID, rubroID)

	// Supr sobre EnCurso está permitido (decremento y puesta en 0).
	debeAndar(t, b, "UPDATE item_venta SET cantidad_milesimas = 3000, importe_centavos = 450000 WHERE id = ?", itemCurso)
	debeAndar(t, b, "UPDATE item_venta SET cantidad_milesimas = 0, importe_centavos = 0 WHERE id = ?", itemCurso)

	// Ventas en otros estados para verificar inmutabilidad y reglas de devuelto_milesimas.
	vConf := nuevaVenta(t, b, 2, turno2, usuario, caja, "Confirmada")
	itemConf := nuevoItemVenta(t, b, vConf, prodID, rubroID)
	vCanc := nuevaVenta(t, b, 3, turno2, usuario, caja, "Cancelada")
	itemCanc := nuevoItemVenta(t, b, vCanc, prodID, rubroID)
	vAnul := nuevaVenta(t, b, 4, turno2, usuario, caja, "Anulada")
	itemAnul := nuevoItemVenta(t, b, vAnul, prodID, rubroID)
	vPaus := nuevaVenta(t, b, 5, turno2, usuario, caja, "Pausada")
	itemPaus := nuevoItemVenta(t, b, vPaus, prodID, rubroID)
	vEspera := nuevaVenta(t, b, 6, turno2, usuario, caja, "EsperandoPago")
	itemEspera := nuevoItemVenta(t, b, vEspera, prodID, rubroID)
	vDev := nuevaVenta(t, b, 7, turno2, usuario, caja, "DevueltaParcial")
	itemDev := nuevoItemVenta(t, b, vDev, prodID, rubroID)

	soloAgregado := []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"DELETE venta", "DELETE FROM venta WHERE id = ?", []any{vCurso}},
		{"INSERT OR REPLACE venta", `INSERT OR REPLACE INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id,
			fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, 99, ?, ?, ?, ?, 0, 0, 0, 'Confirmada', 0, ?)`, []any{vConf, turno2, usuario, caja, luego, luego}},
		{"REPLACE venta", `REPLACE INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id,
			fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, 99, ?, ?, ?, ?, 0, 0, 0, 'Confirmada', 0, ?)`, []any{vConf, turno2, usuario, caja, luego, luego}},
		{"UPSERT venta", `INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id,
			fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, 99, ?, ?, ?, ?, 0, 0, 0, 'Confirmada', 0, ?)
			ON CONFLICT(id) DO UPDATE SET estado = excluded.estado`, []any{vConf, turno2, usuario, caja, luego, luego}},
		{"DELETE item_venta", "DELETE FROM item_venta WHERE id = ?", []any{itemCurso}},
		{"INSERT OR REPLACE item_venta", `INSERT OR REPLACE INTO item_venta (id, venta_id, producto_id, rubro_id, tipo,
			descripcion, cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, ?, 'PRODUCTO', 'X', 1000, 1, 100, 100, 0, 0, 0, ?)`, []any{itemCurso, vCurso, prodID, rubroID, luego}},
		{"REPLACE item_venta", `REPLACE INTO item_venta (id, venta_id, producto_id, rubro_id, tipo,
			descripcion, cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, ?, 'PRODUCTO', 'X', 1000, 1, 100, 100, 0, 0, 0, ?)`, []any{itemCurso, vCurso, prodID, rubroID, luego}},
		{"UPSERT item_venta", `INSERT INTO item_venta (id, venta_id, producto_id, rubro_id, tipo,
			descripcion, cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, ?, 'PRODUCTO', 'X', 1000, 1, 100, 100, 0, 0, 0, ?)
			ON CONFLICT(id) DO UPDATE SET cantidad_milesimas = excluded.cantidad_milesimas`, []any{itemCurso, vCurso, prodID, rubroID, luego}},
	}
	for _, c := range soloAgregado {
		t.Run(c.nombre, func(t *testing.T) {
			err := exec(t, b, c.sql, c.args...)
			if err == nil {
				t.Fatalf("se permitió %s", c.nombre)
			}
			if !strings.Contains(err.Error(), "solo agregado") {
				t.Errorf("error %q; quiero que diga \"solo agregado\"", err)
			}
		})
	}

	inmutables := []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"venta cambiar id", "UPDATE venta SET id = id + 100 WHERE id = ?", []any{vCurso}},
		{"venta cambiar numero_ticket", "UPDATE venta SET numero_ticket = 999 WHERE id = ?", []any{vCurso}},
		{"venta cambiar turno_id", "UPDATE venta SET turno_id = ? WHERE id = ?", []any{turno1, vCurso}},
		{"venta cambiar usuario_id", "UPDATE venta SET usuario_id = ? WHERE id = ?", []any{otroUsuario, vCurso}},
		{"venta cambiar dispositivo_id", "UPDATE venta SET dispositivo_id = ? WHERE id = ?", []any{otraCaja, vCurso}},
		{"venta cambiar created_at", "UPDATE venta SET created_at = ? WHERE id = ?", []any{luego, vCurso}},
		{"Confirmada vuelve a EnCurso", "UPDATE venta SET estado = 'EnCurso' WHERE id = ?", []any{vConf}},
		{"Confirmada cambia totales", "UPDATE venta SET total_bruto_centavos = 1, total_final_centavos = 1 WHERE id = ?", []any{vConf}},
		{"Confirmada cambia fecha_hora", "UPDATE venta SET fecha_hora = ? WHERE id = ?", []any{luego, vConf}},
		{"Confirmada cambia cliente_id", "UPDATE venta SET cliente_id = 1 WHERE id = ?", []any{vConf}},
		{"Confirmada cambia facturar_manual", "UPDATE venta SET facturar_manual = 1 WHERE id = ?", []any{vConf}},
		{"Confirmada cambia motivo_cancelacion", "UPDATE venta SET motivo_cancelacion = 'error' WHERE id = ?", []any{vConf}},
		{"DevueltaParcial vuelve a Confirmada", "UPDATE venta SET estado = 'Confirmada' WHERE id = ?", []any{vDev}},
		{"DevueltaParcial cambia totales", "UPDATE venta SET total_bruto_centavos = 1, total_final_centavos = 1 WHERE id = ?", []any{vDev}},
		{"DevueltaParcial cambia fecha_hora", "UPDATE venta SET fecha_hora = ? WHERE id = ?", []any{luego, vDev}},
		{"DevueltaParcial cambia cliente_id", "UPDATE venta SET cliente_id = 1 WHERE id = ?", []any{vDev}},
		{"DevueltaParcial cambia facturar_manual", "UPDATE venta SET facturar_manual = 1 WHERE id = ?", []any{vDev}},
		{"DevueltaParcial cambia motivo_cancelacion", "UPDATE venta SET motivo_cancelacion = 'error' WHERE id = ?", []any{vDev}},
		{"Cancelada vuelve a EnCurso", "UPDATE venta SET estado = 'EnCurso' WHERE id = ?", []any{vCanc}},
		{"Anulada vuelve a Confirmada", "UPDATE venta SET estado = 'Confirmada' WHERE id = ?", []any{vAnul}},
		{"item_venta cambiar cantidad en Confirmada", "UPDATE item_venta SET cantidad_milesimas = 0, importe_centavos = 0 WHERE id = ?", []any{itemConf}},
		{"item_venta cambiar descripcion en EnCurso", "UPDATE item_venta SET descripcion = 'Otra' WHERE id = ?", []any{itemCurso2}},
		{"item_venta cambiar oferta_id en EnCurso", "UPDATE item_venta SET oferta_id = 9 WHERE id = ?", []any{itemCurso2}},
		{"item_venta cambiar item_ajustado_id en EnCurso", "UPDATE item_venta SET item_ajustado_id = ? WHERE id = ?", []any{itemCurso, itemCurso2}},
		{"item_venta cambiar descripcion en Confirmada", "UPDATE item_venta SET descripcion = 'Otra' WHERE id = ?", []any{itemConf}},
		{"item_venta cambiar oferta_id en Confirmada", "UPDATE item_venta SET oferta_id = 9 WHERE id = ?", []any{itemConf}},
		{"item_venta cambiar item_ajustado_id en Confirmada", "UPDATE item_venta SET item_ajustado_id = ? WHERE id = ?", []any{itemCurso, itemConf}},
		{"item_venta cambiar devuelto_milesimas en EnCurso", "UPDATE item_venta SET devuelto_milesimas = 1000 WHERE id = ?", []any{itemCurso2}},
		{"item_venta cambiar devuelto_milesimas en Pausada", "UPDATE item_venta SET devuelto_milesimas = 1000 WHERE id = ?", []any{itemPaus}},
		{"item_venta cambiar devuelto_milesimas en EsperandoPago", "UPDATE item_venta SET devuelto_milesimas = 1000 WHERE id = ?", []any{itemEspera}},
		{"item_venta cambiar devuelto_milesimas en Cancelada", "UPDATE item_venta SET devuelto_milesimas = 1000 WHERE id = ?", []any{itemCanc}},
		{"item_venta cambiar devuelto_milesimas en Anulada", "UPDATE item_venta SET devuelto_milesimas = 1000 WHERE id = ?", []any{itemAnul}},
	}
	for _, c := range inmutables {
		t.Run(c.nombre, func(t *testing.T) {
			if err := exec(t, b, c.sql, c.args...); err == nil {
				t.Errorf("se permitió %s", c.nombre)
			}
		})
	}

	// devuelto_milesimas solo puede incrementarse en Confirmada / DevueltaParcial.
	debeAndar(t, b, "UPDATE item_venta SET devuelto_milesimas = 1000 WHERE id = ?", itemConf)
	if err := exec(t, b, "UPDATE item_venta SET devuelto_milesimas = 500 WHERE id = ?", itemConf); err == nil {
		t.Error("se permitió decrementar devuelto_milesimas en Confirmada")
	}

	debeAndar(t, b, "UPDATE venta SET estado = 'DevueltaParcial' WHERE id = ?", vConf)
	debeAndar(t, b, "UPDATE item_venta SET devuelto_milesimas = 2000 WHERE id = ?", itemConf)
	if err := exec(t, b, "UPDATE item_venta SET devuelto_milesimas = 1000 WHERE id = ?", itemConf); err == nil {
		t.Error("se permitió decrementar devuelto_milesimas en DevueltaParcial")
	}

	debeAndar(t, b, "UPDATE item_venta SET devuelto_milesimas = 1500 WHERE id = ?", itemDev)
	if err := exec(t, b, "UPDATE item_venta SET devuelto_milesimas = 1000 WHERE id = ?", itemDev); err == nil {
		t.Error("se permitió decrementar devuelto_milesimas en vDev")
	}

	// Al pasar a Anulada tampoco se puede seguir cambiando devuelto_milesimas.
	debeAndar(t, b, "UPDATE venta SET estado = 'Anulada' WHERE id = ?", vConf)
	if err := exec(t, b, "UPDATE item_venta SET devuelto_milesimas = 3000 WHERE id = ?", itemConf); err == nil {
		t.Error("se permitió cambiar devuelto_milesimas en venta Anulada")
	}
}

// 7.2, RNF-14, CLAUDE.md: sin recursive_triggers = 0, INSERT OR REPLACE /
// REPLACE / UPDATE OR REPLACE sobre venta (inclusive nuevo id EnCurso en el
// mismo dispositivo) e item_venta quedan bloqueados sin borrar filas existentes.
func TestVentas0006_ReemplazoBloqueadoSinRecursiveTriggers(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)
	prodID, rubroID := productoNormalDePrueba(t, b)
	vCurso := nuevaVenta(t, b, 1, turno, usuario, caja, "EnCurso")
	itemCurso := nuevoItemVenta(t, b, vCurso, prodID, rubroID)
	vConf := nuevaVenta(t, b, 2, turno, usuario, caja, "Confirmada")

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
		nombre, q string
		args      []any
	}{
		{"venta existente INSERT OR REPLACE", `INSERT OR REPLACE INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id,
			fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, 1, ?, ?, ?, ?, 0, 0, 0, 'Confirmada', 0, ?)`, []any{vConf, turno, usuario, caja, luego, luego}},
		{"venta EnCurso id nuevo en mismo dispositivo", `INSERT OR REPLACE INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id,
			fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, 99, ?, ?, ?, ?, 0, 0, 0, 'EnCurso', 0, ?)`, []any{vConf + 100, turno, usuario, caja, luego, luego}},
		{"venta EnCurso sin id en mismo dispositivo", `REPLACE INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id,
			fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (100, ?, ?, ?, ?, 0, 0, 0, 'EnCurso', 0, ?)`, []any{turno, usuario, caja, luego, luego}},
		{"venta UPDATE OR REPLACE Confirmada a EnCurso", `UPDATE OR REPLACE venta SET estado = 'EnCurso' WHERE id = ?`, []any{vConf}},
		{"item_venta INSERT OR REPLACE", `INSERT OR REPLACE INTO item_venta (id, venta_id, producto_id, rubro_id, tipo,
			descripcion, cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
			costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
			VALUES (?, ?, ?, ?, 'PRODUCTO', 'Otra', 1000, 1, 100, 100, 0, 0, 0, ?)`, []any{itemCurso, vCurso, prodID, rubroID, luego}},
	}
	for _, c := range casos {
		if _, err := otra.ExecContext(t.Context(), c.q, c.args...); err == nil {
			t.Errorf("%s: se permitió sin error", c.nombre)
		}
	}

	if n := contar(t, b, "SELECT count(*) FROM venta"); n != 2 {
		t.Errorf("venta tiene %d filas; quiero 2", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM venta WHERE id = ? AND estado = 'EnCurso'", vCurso); n != 1 {
		t.Error("la venta EnCurso original cambió o desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM item_venta WHERE id = ? AND descripcion = 'Coca-Cola 2.25L'", itemCurso); n != 1 {
		t.Error("el item_venta original cambió o desapareció")
	}
}
