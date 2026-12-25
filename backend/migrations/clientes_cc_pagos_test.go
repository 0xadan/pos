// 7.2 (CLIENTE, MOVIMIENTO_CC, PAGO, VENTA.cliente_id), RF-21 (cuenta corriente),
// RF-71 (límite de fiado), RNF-12 (enteros STRICT, tope $100.000.000), RNF-14
// (migraciones inmutables hacia adelante, solo agregado sin recursive_triggers) y
// RNF-15 (fechas UTC con milisegundos): migración 0007_clientes_cc_pagos.sql.
// Plan T-PC1-15.
package migrations_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const sha0006 = "3cbab3f4b629b14bb52d461e99a4ed39e9dbd0a3db740f9bf374091bcb61ab6f"

func nuevoClienteSQL(t *testing.T, b *db.Base, nombre string, tel, doc *string, limite int64) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO cliente (nombre, telefono, doc_nro, limite_centavos, activo, created_at, updated_at)
		VALUES (?, ?, ?, ?, 1, ?, ?)`, nombre, tel, doc, limite, ahora, ahora)
}

func nuevoMovCC(t *testing.T, b *db.Base, clienteID int64, ventaID, turnoID *int64, usuarioID int64, tipo string, monto int64) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO movimiento_cc
		(cliente_id, venta_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?)`, clienteID, ventaID, turnoID, usuarioID, tipo, monto, ahora, ahora)
}

// 7.2, RNF-14: 0001–0006 intactas por sha256; 0007_clientes_cc_pagos.sql
// aplicada y registrada en schema_migraciones con version = 7 y su checksum.
func TestClientes0007_MigracionesAnterioresIntactas(t *testing.T) {
	for _, m := range []struct{ archivo, want string }{
		{"0001_inicial.sql", sha0001},
		{"0002_catalogo.sql", sha0002},
		{"0003_importador_mapeo.sql", sha0003},
		{"0004_secreto.sql", sha0004},
		{"0005_caja_turno.sql", sha0005},
		{"0006_ventas.sql", sha0006},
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
	raw, err := os.ReadFile("0007_clientes_cc_pagos.sql")
	if err != nil {
		t.Fatalf("falta 0007_clientes_cc_pagos.sql: %v", err)
	}
	suma := sha256.Sum256(raw)
	b := abrir(t)
	if n := contar(t, b,
		"SELECT count(*) FROM schema_migraciones WHERE version = 7 AND nombre = '0007_clientes_cc_pagos.sql' AND checksum = ?",
		hex.EncodeToString(suma[:])); n != 1 {
		t.Error("falta 0007_clientes_cc_pagos.sql en schema_migraciones con su sha256")
	}
}

// 7.2, RF-21, RF-71, RNF-12, RNF-14, RNF-15: STRICT, columnas exactas,
// índices únicos/parciales, CHECKs de tipos/signos/vuelto y fechas UTC.
func TestClientes0007_ColumnasIndicesYCheck(t *testing.T) {
	b := abrir(t)

	for _, tabla := range []string{"cliente", "movimiento_cc", "pago"} {
		if n := contar(t, b, `SELECT count(*) FROM pragma_table_list
			WHERE schema = 'main' AND name = ? AND strict = 1`, tabla); n != 1 {
			t.Errorf("la tabla %s tiene que ser STRICT", tabla)
		}
	}

	esperadas := map[string][]columna{
		"cliente": {
			{"id", "INTEGER", -1, 1},
			{"nombre", "TEXT", 1, 0},
			{"telefono", "TEXT", 0, 0},
			{"doc_nro", "TEXT", 0, 0},
			{"limite_centavos", "INTEGER", 1, 0},
			{"activo", "INTEGER", 1, 0},
			{"created_at", "TEXT", 1, 0},
			{"updated_at", "TEXT", 1, 0},
			{"deleted_at", "TEXT", 0, 0},
			{"plazo_dias", "INTEGER", 0, 0}, // 0036 (T-PC4-07)
		},
		"movimiento_cc": {
			{"id", "INTEGER", -1, 1},
			{"cliente_id", "INTEGER", 1, 0},
			{"venta_id", "INTEGER", 0, 0},
			{"turno_id", "INTEGER", 0, 0},
			{"usuario_id", "INTEGER", 1, 0},
			{"tipo", "TEXT", 1, 0},
			{"monto_centavos", "INTEGER", 1, 0},
			{"facturado", "INTEGER", 1, 0},
			{"nota", "TEXT", 0, 0},
			{"fecha_hora", "TEXT", 1, 0},
			{"created_at", "TEXT", 1, 0},
			{"receptor_doc_tipo", "INTEGER", 0, 0}, // 0022 (T-PC3-12)
			{"receptor_doc_nro", "TEXT", 0, 0},
			{"receptor_condicion_iva", "INTEGER", 0, 0},
		},
		"pago": {
			{"id", "INTEGER", -1, 1},
			{"venta_id", "INTEGER", 0, 0},
			{"movimiento_cc_id", "INTEGER", 0, 0},
			{"devolucion_id", "INTEGER", 0, 0},
			{"turno_id", "INTEGER", 1, 0},
			{"intento_cobro_id", "INTEGER", 0, 0},
			{"cuenta_cobro_id", "INTEGER", 0, 0},
			{"medio", "TEXT", 1, 0},
			{"monto_centavos", "INTEGER", 1, 0},
			{"vuelto_centavos", "INTEGER", 1, 0},
			{"estado", "TEXT", 1, 0},
			{"id_externo", "TEXT", 0, 0},
			{"aprobado_manual", "INTEGER", 1, 0},
			{"autorizado_por", "INTEGER", 0, 0},
			{"marca_tarjeta", "TEXT", 0, 0},
			{"ultimos4", "TEXT", 0, 0},
			{"cuotas", "INTEGER", 0, 0},
			{"lote", "TEXT", 0, 0},
			{"cupon", "TEXT", 0, 0},
			{"created_at", "TEXT", 1, 0},
			{"comision_real_centavos", "INTEGER", 0, 0}, // 0041
			{"clave_solicitud", "TEXT", 0, 0},           // 0046_pago_clave_solicitud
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

	// Índices requeridos (unicidades y parcial FIFO T-PC3-04).
	if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('cliente') WHERE "unique" = 1 AND partial = 1`); n < 1 {
		t.Error("cliente sin índice único parcial sobre doc_nro activo")
	}
	if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('movimiento_cc') WHERE partial = 1`); n < 1 {
		t.Error("movimiento_cc sin índice parcial (FIFO / venta_id / turno_id)")
	}
	if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('pago') WHERE "unique" = 1 AND partial = 1`); n < 2 {
		t.Errorf("pago tiene %d índices únicos parciales; quiero >= 2 (id_externo y cuenta/lote/cupon)", n)
	}

	// Formato de fechas UTC en todas las columnas temporales.
	colsFecha := map[string][]string{
		"cliente":       {"created_at", "updated_at", "deleted_at"},
		"movimiento_cc": {"fecha_hora", "created_at"},
		"pago":          {"created_at"},
	}
	for tabla, cols := range colsFecha {
		var esquema string
		if err := b.Escritor().QueryRowContext(t.Context(),
			"SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = ?", tabla).Scan(&esquema); err != nil {
			t.Fatalf("esquema %s: %v", tabla, err)
		}
		for _, c := range cols {
			if !strings.Contains(esquema, c+" GLOB '"+patronFecha+"'") {
				t.Errorf("%s.%s sin CHECK de formato de fecha UTC", tabla, c)
			}
		}
	}

	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)
	ventaID := nuevaVenta(t, b, 1, turno, usuario, caja, "Confirmada")
	// 0013 agrega FK pago.cuenta_cobro_id -> cuenta_cobro(id).
	debeAndar(t, b, `INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at) VALUES ('20123456786', 'Titular 0007', 1, ?, ?)`, ahora, ahora)
	debeAndar(t, b, `INSERT INTO cuenta_cobro (id, cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, activo, created_at, updated_at) VALUES (1, '20123456786', 'MANUAL', 'Cuenta 0007', 0, 0, 1, 1, ?, ?)`, ahora, ahora)

	doc1 := "30111222"
	tel1 := "11-5555-1234"
	cli1 := nuevoClienteSQL(t, b, "Juan Pérez", &tel1, &doc1, 2_000_000)
	// Dos clientes sin doc_nro (NULL) sí pueden coexistir.
	cliSinDoc1 := nuevoClienteSQL(t, b, "Sin Doc 1", nil, nil, 0)
	_ = nuevoClienteSQL(t, b, "Sin Doc 2", nil, nil, 0)
	// Cliente inactivo con doc_nro no bloquea que otro cliente activo use ese doc_nro.
	docInactivo := "20999888"
	debeAndar(t, b, `INSERT INTO cliente (nombre, doc_nro, limite_centavos, activo, created_at, updated_at, deleted_at)
		VALUES ('Viejo', ?, 0, 0, ?, ?, ?)`, docInactivo, ahora, ahora, ahora)
	_ = nuevoClienteSQL(t, b, "Nuevo con mismo doc", nil, &docInactivo, 0)

	// Movimientos válidos: SALDO_INICIAL sin turno, CARGO con turno, PAGO con turno, AJUSTE +/-.
	debeAndar(t, b, `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, NULL, ?, 'SALDO_INICIAL', 1500000, 0, ?, ?)`, cli1, usuario, ahora, ahora)
	debeAndar(t, b, `INSERT INTO movimiento_cc (cliente_id, venta_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, ?, 'CARGO', 300000, 0, ?, ?)`, cli1, ventaID, turno, usuario, ahora, ahora)
	movPago := nuevoMovCC(t, b, cli1, nil, &turno, usuario, "PAGO", -1_000_000)
	debeAndar(t, b, `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, nota, fecha_hora, created_at)
		VALUES (?, NULL, ?, 'AJUSTE', -50000, 0, 'Ajuste a favor', ?, ?)`, cliSinDoc1, usuario, ahora, ahora)

	// Pagos válidos: venta, movimiento_cc (con vuelto en efectivo), devolucion (negativo), NULLs en únicos.
	debeAndar(t, b, `INSERT INTO pago (movimiento_cc_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
		VALUES (?, ?, 'EFECTIVO', 1000000, 1000000, 'APROBADO', ?)`, movPago, turno, ahora)
	debeAndar(t, b, `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, id_externo, aprobado_manual, marca_tarjeta, ultimos4, cuotas, lote, cupon, created_at)
		VALUES (?, ?, 1, 'TARJETA', 500000, 0, 'APROBADO', 'ext-1', 1, 'VISA', '4321', 3, 'L1', 'C1', ?)`, ventaID, turno, ahora)
	debeAndar(t, b, `INSERT INTO pago (devolucion_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
		VALUES (1, ?, 'EFECTIVO', -50000, 0, 'APROBADO', ?)`, turno, ahora)
	// Múltiples pagos sin id_externo ni lote/cupón permitidos.
	debeAndar(t, b, `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
		VALUES (?, ?, 'EFECTIVO', 100000, 0, 'APROBADO', ?)`, ventaID, turno, ahora)

	malas := []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"cliente nombre vacío", `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('', 0, 1, ?, ?)`, []any{ahora, ahora}},
		{"cliente nombre > 100", `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES (?, 0, 1, ?, ?)`, []any{strings.Repeat("a", 101), ahora, ahora}},
		{"cliente telefono > 40", `INSERT INTO cliente (nombre, telefono, limite_centavos, activo, created_at, updated_at) VALUES ('X', ?, 0, 1, ?, ?)`, []any{strings.Repeat("1", 41), ahora, ahora}},
		{"cliente doc_nro 6 dígitos", `INSERT INTO cliente (nombre, doc_nro, limite_centavos, activo, created_at, updated_at) VALUES ('X', '123456', 0, 1, ?, ?)`, []any{ahora, ahora}},
		{"cliente doc_nro 9 dígitos", `INSERT INTO cliente (nombre, doc_nro, limite_centavos, activo, created_at, updated_at) VALUES ('X', '123456789', 0, 1, ?, ?)`, []any{ahora, ahora}},
		{"cliente doc_nro con guión", `INSERT INTO cliente (nombre, doc_nro, limite_centavos, activo, created_at, updated_at) VALUES ('X', '30-111222', 0, 1, ?, ?)`, []any{ahora, ahora}},
		{"cliente doc_nro repetido en activo", `INSERT INTO cliente (nombre, doc_nro, limite_centavos, activo, created_at, updated_at) VALUES ('Otro', ?, 0, 1, ?, ?)`, []any{doc1, ahora, ahora}},
		{"cliente limite negativo", `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('X', -1, 1, ?, ?)`, []any{ahora, ahora}},
		{"cliente limite > tope", `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('X', 10000000001, 1, ?, ?)`, []any{ahora, ahora}},
		{"cliente limite decimal (STRICT)", `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('X', 100.5, 1, ?, ?)`, []any{ahora, ahora}},
		{"cliente activo 1 con deleted_at", `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at, deleted_at) VALUES ('X', 0, 1, ?, ?, ?)`, []any{ahora, ahora, ahora}},
		{"cliente activo 0 sin deleted_at", `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('X', 0, 0, ?, ?)`, []any{ahora, ahora}},
		{"cliente created_at formato malo", `INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('X', 0, 1, '2026-12-01', ?)`, []any{ahora}},

		{"movimiento_cc tipo desconocido", `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, ?, ?, 'OTRO', 100, 0, ?, ?)`, []any{cli1, turno, usuario, ahora, ahora}},
		{"movimiento_cc monto 0", `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, ?, ?, 'SALDO_INICIAL', 0, 0, ?, ?)`, []any{cli1, turno, usuario, ahora, ahora}},
		{"movimiento_cc CARGO negativo", `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, ?, ?, 'CARGO', -100, 0, ?, ?)`, []any{cli1, turno, usuario, ahora, ahora}},
		{"movimiento_cc PAGO positivo", `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, ?, ?, 'PAGO', 100, 0, ?, ?)`, []any{cli1, turno, usuario, ahora, ahora}},
		{"movimiento_cc CARGO sin turno", `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, NULL, ?, 'CARGO', 100, 0, ?, ?)`, []any{cli1, usuario, ahora, ahora}},
		{"movimiento_cc PAGO sin turno", `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, NULL, ?, 'PAGO', -100, 0, ?, ?)`, []any{cli1, usuario, ahora, ahora}},
		{"movimiento_cc PAGO facturado = 1", `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, ?, ?, 'PAGO', -100, 1, ?, ?)`, []any{cli1, turno, usuario, ahora, ahora}},
		{"movimiento_cc nota > 500", `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, nota, fecha_hora, created_at) VALUES (?, ?, ?, 'SALDO_INICIAL', 100, 0, ?, ?, ?)`, []any{cli1, turno, usuario, strings.Repeat("n", 501), ahora, ahora}},
		{"movimiento_cc fecha mala", `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, ?, ?, 'SALDO_INICIAL', 100, 0, '2026-12-01T12:00:00Z', ?)`, []any{cli1, turno, usuario, ahora}},

		{"pago sin destino (0 de 3)", `INSERT INTO pago (turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, 'EFECTIVO', 100, 0, 'APROBADO', ?)`, []any{turno, ahora}},
		{"pago con 2 destinos", `INSERT INTO pago (venta_id, movimiento_cc_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, ?, 'EFECTIVO', 100, 0, 'APROBADO', ?)`, []any{ventaID, movPago, turno, ahora}},
		{"pago venta monto <= 0", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'EFECTIVO', -100, 0, 'APROBADO', ?)`, []any{ventaID, turno, ahora}},
		{"pago devolucion monto > 0", `INSERT INTO pago (devolucion_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (2, ?, 'EFECTIVO', 100, 0, 'APROBADO', ?)`, []any{turno, ahora}},
		{"pago vuelto fuera de EFECTIVO", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'TRANSFERENCIA', 100, 50, 'APROBADO', ?)`, []any{ventaID, turno, ahora}},
		{"pago medio inválido", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'CHEQUE', 100, 0, 'APROBADO', ?)`, []any{ventaID, turno, ahora}},
		{"pago estado inválido", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'EFECTIVO', 100, 0, 'BORRADOR', ?)`, []any{ventaID, turno, ahora}},
		{"pago id_externo duplicado", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, id_externo, created_at) VALUES (?, ?, 'QR', 100, 0, 'APROBADO', 'ext-1', ?)`, []any{ventaID, turno, ahora}},
		{"pago (cuenta, lote, cupon) duplicado", `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, lote, cupon, created_at) VALUES (?, ?, 1, 'TARJETA', 100, 0, 'APROBADO', 'L1', 'C1', ?)`, []any{ventaID, turno, ahora}},
		{"pago ultimos4 no 4 dígitos", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, ultimos4, created_at) VALUES (?, ?, 'TARJETA', 100, 0, 'APROBADO', '12a4', ?)`, []any{ventaID, turno, ahora}},
		{"pago cuotas 0", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, cuotas, created_at) VALUES (?, ?, 'TARJETA', 100, 0, 'APROBADO', 0, ?)`, []any{ventaID, turno, ahora}},
		{"pago monto texto (STRICT)", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'EFECTIVO', 'mil', 0, 'APROBADO', ?)`, []any{ventaID, turno, ahora}},
		{"pago created_at malo", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'EFECTIVO', 100, 0, 'APROBADO', '2026-12-01T12:00:00')`, []any{ventaID, turno}},
	}
	for _, m := range malas {
		t.Run(m.nombre, func(t *testing.T) {
			if err := exec(t, b, m.sql, m.args...); err == nil {
				t.Errorf("se aceptó: %s", m.nombre)
			}
		})
	}
}

// 7.2, RNF-14, RF-21: solo agregado en cliente/movimiento_cc/pago, bloqueo de
// REPLACE/UPSERT sin recursive_triggers, baja lógica impedida si saldo ≠ 0 e
// inmutabilidad de registros (salvo facturado 0→1 en CARGO y vínculo id_externo
// en pago manual).
func TestClientes0007_SoloAgregadoReemplazoYBajaConSaldo(t *testing.T) {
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
	// 0013 agrega FK pago.cuenta_cobro_id -> cuenta_cobro(id).
	debeAndar(t, b, `INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at) VALUES ('20123456786', 'Titular 0007', 1, ?, ?)`, ahora, ahora)
	debeAndar(t, b, `INSERT INTO cuenta_cobro (id, cuit, tipo, nombre, admite_transferencia, admite_qr, admite_tarjeta, activo, created_at, updated_at) VALUES (1, '20123456786', 'MANUAL', 'Cuenta 0007', 0, 0, 1, 1, ?, ?)`, ahora, ahora)

	doc1 := "30111222"
	doc2 := "30999888"
	cli := nuevoClienteSQL(t, b, "Juan Pérez", nil, &doc1, 2_000_000)
	cliOtro := nuevoClienteSQL(t, b, "María Gómez", nil, &doc2, 1_000_000)
	cliBaja := debeAndar(t, b, `INSERT INTO cliente (nombre, doc_nro, limite_centavos, activo, created_at, updated_at, deleted_at)
		VALUES ('Dado de baja', ?, 0, 0, ?, ?, ?)`, doc1, ahora, ahora, ahora)
	movCargo := debeAndar(t, b, `INSERT INTO movimiento_cc
		(cliente_id, venta_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, ?, 'CARGO', 1500000, 0, ?, ?)`, cli, ventaID, turno, usuario, ahora, ahora)
	movPago := nuevoMovCC(t, b, cli, nil, &turno, usuario, "PAGO", -500_000)
	pagoAuto := debeAndar(t, b, `INSERT INTO pago (movimiento_cc_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, aprobado_manual, created_at)
		VALUES (?, ?, 'EFECTIVO', 500000, 0, 'APROBADO', 0, ?)`, movPago, turno, ahora)
	pagoManual := debeAndar(t, b, `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, aprobado_manual, created_at)
		VALUES (?, ?, 'TRANSFERENCIA', 300000, 0, 'PENDIENTE', 1, ?)`, ventaID, turno, ahora)
	pagoExt := debeAndar(t, b, `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, id_externo, lote, cupon, created_at)
		VALUES (?, ?, 1, 'TARJETA', 200000, 0, 'APROBADO', 'ext-existente', 'L1', 'C1', ?)`, ventaID, turno, ahora)

	// Baja lógica con saldo ≠ 0 (15.000 - 5.000 = 10.000) debe fallar en SQL.
	if err := exec(t, b, `UPDATE cliente SET activo = 0, deleted_at = ?, updated_at = ? WHERE id = ?`, luego, luego, cli); err == nil {
		t.Fatal("se permitió dar de baja un cliente con saldo != 0")
	}

	// Conexión sin recursive_triggers para verificar reemplazos, IGNOREs, UPSERTs y DELETE.
	otra, err := sql.Open("sqlite", (&url.URL{Scheme: "file", OmitHost: true, Path: ruta}).String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = otra.Close() })
	var recursivos int
	if err := otra.QueryRowContext(t.Context(), "PRAGMA recursive_triggers").Scan(&recursivos); err != nil || recursivos != 0 {
		t.Fatalf("recursive_triggers = %d, %v; quiero 0", recursivos, err)
	}

	bloqueadas := []struct {
		nombre string
		sql    string
		args   []any
		quiero string
	}{
		{"DELETE cliente", "DELETE FROM cliente WHERE id = ?", []any{cli}, "solo agregado"},
		{"INSERT OR REPLACE cliente", `INSERT OR REPLACE INTO cliente (id, nombre, doc_nro, limite_centavos, activo, created_at, updated_at)
			VALUES (?, 'Otro', '30111222', 0, 1, ?, ?)`, []any{cli, luego, luego}, "solo agregado"},
		{"REPLACE cliente por doc_nro", `REPLACE INTO cliente (nombre, doc_nro, limite_centavos, activo, created_at, updated_at)
			VALUES ('Otro', '30111222', 0, 1, ?, ?)`, []any{luego, luego}, "cliente: doc_nro repetido"},
		{"UPDATE OR REPLACE cliente doc_nro repetido", `UPDATE OR REPLACE cliente SET doc_nro = ?, updated_at = ? WHERE id = ?`,
			[]any{doc1, luego, cliOtro}, "cliente: doc_nro repetido"},
		{"UPDATE OR REPLACE cliente reactivar doc_nro repetido", `UPDATE OR REPLACE cliente SET activo = 1, deleted_at = NULL, updated_at = ? WHERE id = ?`,
			[]any{luego, cliBaja}, "cliente: doc_nro repetido"},
		{"INSERT OR IGNORE cliente por id", `INSERT OR IGNORE INTO cliente (id, nombre, doc_nro, limite_centavos, activo, created_at, updated_at)
			VALUES (?, 'Ignorado', NULL, 0, 1, ?, ?)`, []any{cli, luego, luego}, "solo agregado"},
		{"INSERT OR IGNORE cliente por doc_nro", `INSERT OR IGNORE INTO cliente (nombre, doc_nro, limite_centavos, activo, created_at, updated_at)
			VALUES ('Ignorado', ?, 0, 1, ?, ?)`, []any{doc1, luego, luego}, "cliente: doc_nro repetido"},
		{"UPSERT cliente por id", `INSERT INTO cliente (id, nombre, doc_nro, limite_centavos, activo, created_at, updated_at)
			VALUES (?, 'Upsert', NULL, 0, 1, ?, ?) ON CONFLICT(id) DO UPDATE SET nombre = excluded.nombre`,
			[]any{cli, luego, luego}, "solo agregado"},
		{"UPSERT cliente por doc_nro", `INSERT INTO cliente (nombre, doc_nro, limite_centavos, activo, created_at, updated_at)
			VALUES ('Upsert', ?, 0, 1, ?, ?) ON CONFLICT(doc_nro) WHERE doc_nro IS NOT NULL AND activo = 1 DO UPDATE SET nombre = excluded.nombre`,
			[]any{doc1, luego, luego}, "cliente: doc_nro repetido"},

		{"DELETE movimiento_cc", "DELETE FROM movimiento_cc WHERE id = ?", []any{movCargo}, "solo agregado"},
		{"INSERT OR REPLACE movimiento_cc", `INSERT OR REPLACE INTO movimiento_cc (id, cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			VALUES (?, ?, ?, ?, 'CARGO', 1, 0, ?, ?)`, []any{movCargo, cli, turno, usuario, luego, luego}, "solo agregado"},
		{"INSERT OR IGNORE movimiento_cc", `INSERT OR IGNORE INTO movimiento_cc (id, cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			VALUES (?, ?, ?, ?, 'CARGO', 1, 0, ?, ?)`, []any{movCargo, cli, turno, usuario, luego, luego}, "solo agregado"},
		{"UPSERT movimiento_cc", `INSERT INTO movimiento_cc (id, cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			VALUES (?, ?, ?, ?, 'CARGO', 1, 0, ?, ?) ON CONFLICT(id) DO UPDATE SET monto_centavos = excluded.monto_centavos`,
			[]any{movCargo, cli, turno, usuario, luego, luego}, "solo agregado"},
		{"UPDATE movimiento_cc monto", "UPDATE movimiento_cc SET monto_centavos = 1 WHERE id = ?", []any{movCargo}, "solo agregado"},
		{"UPDATE movimiento_cc facturado en PAGO", "UPDATE movimiento_cc SET facturado = 1 WHERE id = ?", []any{movPago}, "solo agregado"},

		{"DELETE pago", "DELETE FROM pago WHERE id = ?", []any{pagoAuto}, "solo agregado"},
		{"INSERT OR REPLACE pago", `INSERT OR REPLACE INTO pago (id, movimiento_cc_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
			VALUES (?, ?, ?, 'EFECTIVO', 1, 0, 'APROBADO', ?)`, []any{pagoAuto, movPago, turno, luego}, "solo agregado"},
		{"REPLACE pago sin id por id_externo", `REPLACE INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, id_externo, created_at)
			VALUES (?, ?, 'QR', 1, 0, 'APROBADO', 'ext-existente', ?)`, []any{ventaID, turno, luego}, "solo agregado"},
		{"REPLACE pago sin id por cuenta/lote/cupon", `REPLACE INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, lote, cupon, created_at)
			VALUES (?, ?, 1, 'TARJETA', 1, 0, 'APROBADO', 'L1', 'C1', ?)`, []any{ventaID, turno, luego}, "solo agregado"},
		{"INSERT OR IGNORE pago por id", `INSERT OR IGNORE INTO pago (id, movimiento_cc_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
			VALUES (?, ?, ?, 'EFECTIVO', 1, 0, 'APROBADO', ?)`, []any{pagoAuto, movPago, turno, luego}, "solo agregado"},
		{"INSERT OR IGNORE pago por id_externo", `INSERT OR IGNORE INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, id_externo, created_at)
			VALUES (?, ?, 'QR', 1, 0, 'APROBADO', 'ext-existente', ?)`, []any{ventaID, turno, luego}, "solo agregado"},
		{"INSERT OR IGNORE pago por cuenta/lote/cupon", `INSERT OR IGNORE INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, lote, cupon, created_at)
			VALUES (?, ?, 1, 'TARJETA', 1, 0, 'APROBADO', 'L1', 'C1', ?)`, []any{ventaID, turno, luego}, "solo agregado"},
		{"UPSERT pago por id", `INSERT INTO pago (id, movimiento_cc_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
			VALUES (?, ?, ?, 'EFECTIVO', 1, 0, 'APROBADO', ?) ON CONFLICT(id) DO UPDATE SET monto_centavos = excluded.monto_centavos`,
			[]any{pagoAuto, movPago, turno, luego}, "solo agregado"},
		{"UPSERT pago por id_externo", `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, id_externo, created_at)
			VALUES (?, ?, 'QR', 1, 0, 'APROBADO', 'ext-existente', ?) ON CONFLICT(id_externo) WHERE id_externo IS NOT NULL DO UPDATE SET monto_centavos = excluded.monto_centavos`,
			[]any{ventaID, turno, luego}, "solo agregado"},
		{"UPSERT pago por cuenta/lote/cupon", `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, vuelto_centavos, estado, lote, cupon, created_at)
			VALUES (?, ?, 1, 'TARJETA', 1, 0, 'APROBADO', 'L1', 'C1', ?) ON CONFLICT(cuenta_cobro_id, lote, cupon) WHERE lote IS NOT NULL AND cupon IS NOT NULL DO UPDATE SET monto_centavos = excluded.monto_centavos`,
			[]any{ventaID, turno, luego}, "ON CONFLICT clause does not match"}, // sin índice único desde 0116: el alta la frena el trigger
		{"UPDATE OR REPLACE pago id_externo colisionando", `UPDATE OR REPLACE pago SET estado = 'APROBADO', id_externo = 'ext-existente' WHERE id = ?`,
			[]any{pagoManual}, "pago:"},
		{"UPDATE pago monto", "UPDATE pago SET monto_centavos = 1 WHERE id = ?", []any{pagoAuto}, "pago:"},
		{"UPDATE pago medio", "UPDATE pago SET medio = 'QR' WHERE id = ?", []any{pagoAuto}, "pago:"},
		{"UPDATE pago id_externo en no manual", "UPDATE pago SET id_externo = 'mp-1' WHERE id = ?", []any{pagoAuto}, "pago:"},
	}
	for _, c := range bloqueadas {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := otra.ExecContext(t.Context(), c.sql, c.args...)
			if err == nil || !strings.Contains(err.Error(), c.quiero) {
				t.Errorf("se permitió o dio error distinto en %s: err = %v; quiero %q", c.nombre, err, c.quiero)
			}
		})
	}

	// Verificar que ninguna fila original fue borrada ni alterada tras las operaciones bloqueadas.
	if n := contar(t, b, "SELECT count(*) FROM cliente"); n != 3 {
		t.Errorf("cliente tiene %d filas; quiero 3", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM cliente WHERE id = ? AND nombre = 'Juan Pérez' AND doc_nro = ? AND activo = 1", cli, doc1); n != 1 {
		t.Error("el cliente activo original cambió o desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM cliente WHERE id = ? AND nombre = 'María Gómez' AND doc_nro = ? AND activo = 1", cliOtro, doc2); n != 1 {
		t.Error("el segundo cliente activo cambió o desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM cliente WHERE id = ? AND nombre = 'Dado de baja' AND doc_nro = ? AND activo = 0 AND deleted_at = ?", cliBaja, doc1, ahora); n != 1 {
		t.Error("el cliente dado de baja cambió o desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM movimiento_cc"); n != 2 {
		t.Errorf("movimiento_cc tiene %d filas; quiero 2", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM movimiento_cc WHERE id = ? AND monto_centavos = 1500000 AND facturado = 0", movCargo); n != 1 {
		t.Error("movCargo original cambió o desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM movimiento_cc WHERE id = ? AND monto_centavos = -500000 AND facturado = 0", movPago); n != 1 {
		t.Error("movPago original cambió o desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM pago"); n != 3 {
		t.Errorf("pago tiene %d filas; quiero 3", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM pago WHERE id = ? AND medio = 'EFECTIVO' AND monto_centavos = 500000 AND id_externo IS NULL", pagoAuto); n != 1 {
		t.Error("pagoAuto original cambió o desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM pago WHERE id = ? AND estado = 'PENDIENTE' AND id_externo IS NULL AND aprobado_manual = 1", pagoManual); n != 1 {
		t.Error("pagoManual original cambió o desapareció")
	}
	if n := contar(t, b, "SELECT count(*) FROM pago WHERE id = ? AND monto_centavos = 200000 AND id_externo = 'ext-existente' AND lote = 'L1' AND cupon = 'C1'", pagoExt); n != 1 {
		t.Error("pagoExt original cambió o desapareció")
	}

	// Mutaciones permitidas:
	// 1) CARGO.facturado 0 -> 1 (y luego 1 -> 0 queda bloqueado).
	debeAndar(t, b, "UPDATE movimiento_cc SET facturado = 1 WHERE id = ?", movCargo)
	if err := exec(t, b, "UPDATE movimiento_cc SET facturado = 0 WHERE id = ?", movCargo); err == nil {
		t.Error("se permitió revertir movimiento_cc.facturado de 1 a 0")
	}
	// 2) pago.estado y vínculo posterior de id_externo en pago manual.
	debeAndar(t, b, "UPDATE pago SET estado = 'APROBADO', id_externo = 'mp-real-99' WHERE id = ?", pagoManual)
	if err := exec(t, b, "UPDATE pago SET id_externo = 'mp-otro' WHERE id = ?", pagoManual); err == nil {
		t.Error("se permitió sobreescribir id_externo ya vinculado")
	}

	// Saldar la deuda completa permite la baja lógica.
	nuevoMovCC(t, b, cli, nil, &turno, usuario, "PAGO", -1_000_000)
	debeAndar(t, b, "UPDATE cliente SET activo = 0, deleted_at = ?, updated_at = ? WHERE id = ?", luego, luego, cli)
}

// 7.2, RNF-14: triggers referenciales de venta.cliente_id validan existencia en
// cliente sin alterar pragma_foreign_key_list('venta') ni romper venta_estado_final.
func TestClientes0007_IntegridadVentaClienteID(t *testing.T) {
	b := abrir(t)

	// No se agregó FK en ALTER TABLE; la lista de FKs a cliente sigue vacía.
	if n := contar(t, b, `SELECT count(*) FROM pragma_foreign_key_list('venta') WHERE "table" = 'cliente'`); n != 0 {
		t.Errorf("venta no debe alterar pragma_foreign_key_list; hay %d FKs a cliente", n)
	}
	if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('venta') WHERE name = 'venta_cliente' AND partial = 1`); n != 1 {
		t.Errorf("falta índice parcial venta_cliente sobre venta(cliente_id); count=%d", n)
	}

	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 2_000_000, ahora)
	cli := nuevoClienteSQL(t, b, "Juan Pérez", nil, nil, 2_000_000)

	// INSERT con cliente_id NULL y con cliente_id válido funcionan.
	vSinCli := nuevaVenta(t, b, 1, turno, usuario, caja, "EnCurso")
	vConCli := debeAndar(t, b, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id,
		fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (2, ?, ?, ?, ?, ?, 0, 0, 0, 'Confirmada', 0, ?)`, turno, usuario, caja, cli, ahora, ahora)

	// UPDATE EnCurso a cliente existente y luego NULL funciona.
	debeAndar(t, b, "UPDATE venta SET cliente_id = ? WHERE id = ?", cli, vSinCli)
	debeAndar(t, b, "UPDATE venta SET cliente_id = NULL WHERE id = ?", vSinCli)

	// INSERT y UPDATE con cliente_id inexistente fallan.
	if err := exec(t, b, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id,
		fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (3, ?, ?, ?, 999999, ?, 0, 0, 0, 'Confirmada', 0, ?)`, turno, usuario, caja, ahora, ahora); err == nil {
		t.Error("se permitió INSERT en venta con cliente_id inexistente")
	}
	if err := exec(t, b, "UPDATE venta SET cliente_id = 999999 WHERE id = ?", vSinCli); err == nil {
		t.Error("se permitió UPDATE en venta con cliente_id inexistente")
	}
	// venta_estado_final sigue impidiendo cambiar cliente_id en Confirmada.
	if err := exec(t, b, "UPDATE venta SET cliente_id = NULL WHERE id = ?", vConCli); err == nil {
		t.Error("se permitió modificar cliente_id en venta Confirmada")
	}
}
