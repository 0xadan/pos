// 7.2 (modelo de datos), RN-21 y RF-46 (LOG_AUDITORIA de solo agregado),
// RNF-08 (OUTBOX), RNF-14: esquema de 0001_inicial.sql aplicado con db.Abrir.
// Plan T-PC1-03 (a), "0001_inicial.sql (tablas STRICT)".
package migrations_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/db/dbtest"
	"pos/backend/migrations"
)

var (
	ahora = db.Fecha(time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC))
	luego = db.Fecha(time.Date(2026, 11, 29, 12, 0, 2, 0, time.UTC))
)

// abrir da una base con todas las migraciones, aplicadas una sola vez por corrida del paquete. Lo que prueba el paso de
// una base vieja a la nueva usa db.Abrir directo.
func abrir(t *testing.T) *db.Base {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := dbtest.Abrir(t.Context(), ruta)
	if err != nil {
		t.Fatalf("Abrir con las migraciones embebidas: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	return b
}

func exec(t *testing.T, b *db.Base, q string, args ...any) error {
	t.Helper()
	_, err := b.Escritor().ExecContext(t.Context(), q, args...)
	return err
}

func debeAndar(t *testing.T, b *db.Base, q string, args ...any) int64 {
	t.Helper()
	r, err := b.Escritor().ExecContext(t.Context(), q, args...)
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

func contar(t *testing.T, b *db.Base, q string, args ...any) int {
	t.Helper()
	var n int
	if err := b.Escritor().QueryRowContext(t.Context(), q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}

// Inserciones válidas de referencia.
func nuevoUsuario(t *testing.T, b *db.Base) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at)
		VALUES ('Ana', 'CAJERO', 0, 1, ?, ?)`, ahora, ahora)
}

func cajaPC(t *testing.T, b *db.Base) int64 {
	t.Helper()
	var id int64
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT id FROM dispositivo WHERE tipo = 'CAJA' AND nombre = 'Caja PC'").Scan(&id); err != nil {
		t.Fatalf("buscar Caja PC: %v", err)
	}
	return id
}

func nuevoEvento(t *testing.T, b *db.Base) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES ('Prueba', '{"venta_id":1}', 'PENDIENTE', 0, ?, ?)`, ahora, ahora)
}

func nuevaAuditoria(t *testing.T, b *db.Base, usuario, dispositivo int64) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO log_auditoria
		(usuario_id, autorizado_por, dispositivo_id, accion, entidad, entidad_id, detalle_json, fecha_hora, created_at)
		VALUES (?, ?, ?, 'PRUEBA', 'venta', 7, '{"motivo":"prueba"}', ?, ?)`, usuario, usuario, dispositivo, ahora, ahora)
}

// RNF-14 10.1: las embebidas son exactamente los .sql de la carpeta, con
// nombres válidos, desde 0001_inicial.sql y sin huecos.
func TestEmbebidas_Integridad(t *testing.T) {
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	formato := regexp.MustCompile(`^(\d{4})_[a-z0-9_]*[a-z0-9]\.sql$`)
	var embebidas []string
	for i, e := range entradas {
		embebidas = append(embebidas, e.Name())
		m := formato.FindStringSubmatch(e.Name())
		if m == nil {
			t.Errorf("nombre inválido: %q", e.Name())
			continue
		}
		if quiero := fmt.Sprintf("%04d", i+1); m[1] != quiero {
			t.Errorf("migración %d es %q; quiero número %s (sin huecos)", i, e.Name(), quiero)
		}
	}
	if len(embebidas) == 0 || embebidas[0] != "0001_inicial.sql" {
		t.Fatalf("embebidas = %v; la primera tiene que ser 0001_inicial.sql", embebidas)
	}

	var enDisco []string
	for _, n := range listar(t, ".") {
		if strings.HasSuffix(n, ".sql") {
			enDisco = append(enDisco, n)
		}
	}
	if !slices.Equal(embebidas, enDisco) {
		t.Errorf("embebidas %v ≠ en disco %v", embebidas, enDisco)
	}
	for _, n := range enDisco {
		a, _ := fs.ReadFile(migrations.Archivos, n)
		d, _ := os.ReadFile(n)
		if !bytes.Equal(a, d) {
			t.Errorf("%s embebida distinta de la del disco", n)
		}
	}
}

func listar(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var n []string
	for _, e := range es {
		if !e.IsDir() {
			n = append(n, e.Name())
		}
	}
	slices.Sort(n)
	return n
}

// RNF-14: aplicar las embebidas dos veces no repite nada; queda el checksum sha256.
func TestEsquema_SeAplicaUnaVez(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	for range 2 {
		b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
		if err != nil {
			t.Fatalf("Abrir: %v", err)
		}
		if err := b.Cerrar(); err != nil {
			t.Fatal(err)
		}
	}
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()

	entradas, _ := fs.ReadDir(migrations.Archivos, ".")
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones"); n != len(entradas) {
		t.Errorf("schema_migraciones tiene %d filas; quiero %d", n, len(entradas))
	}
	contenido, _ := fs.ReadFile(migrations.Archivos, "0001_inicial.sql")
	h := sha256.Sum256(contenido)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 1 AND nombre = '0001_inicial.sql' AND checksum = ?",
		hex.EncodeToString(h[:])); n != 1 {
		t.Error("falta la fila de 0001_inicial.sql con su checksum sha256")
	}
	if n := contar(t, b, "SELECT count(*) FROM dispositivo WHERE nombre = 'Caja PC'"); n != 1 {
		t.Errorf("hay %d dispositivos Caja PC después de abrir 3 veces; quiero 1", n)
	}
}

// 7.2 y plan: 0001 crea exactamente usuario, dispositivo, outbox y log_auditoria;
// 0002 (T-PC1-05) suma las seis del catálogo; 0003 (T-PC1-06) suma
// importacion_mapeo; 0004 (T-PC1-07) suma secreto; 0005 (T-PC1-09, RF-20,
// RF-63, ADR 0011) suma caja_turno y caja_turno_mas_usado; 0006 (T-PC1-10,
// RF-05) suma venta e item_venta; 0007 (T-PC1-15, RF-21, RF-71) suma cliente,
// movimiento_cc y pago. Todas STRICT.
func TestEsquema_TablasStrict(t *testing.T) {
	b := abrir(t)
	filas, err := b.Escritor().QueryContext(t.Context(),
		"SELECT name, strict FROM pragma_table_list WHERE schema = 'main' AND type = 'table' AND name NOT LIKE 'sqlite_%' ORDER BY name")
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var tablas []string
	for filas.Next() {
		var nombre string
		var strict int
		if err := filas.Scan(&nombre, &strict); err != nil {
			t.Fatal(err)
		}
		tablas = append(tablas, nombre)
		if nombre != "schema_migraciones" && strict != 1 {
			t.Errorf("la tabla %s no es STRICT", nombre)
		}
	}
	quiero := []string{
		"ajuste_cc_facturado", "ajuste_sistema", "anotacion_celular", "anulacion_cobro_cc", "arca_condicion_iva", "arqueo_detalle", "asistente_adjunto", "asistente_conversacion", "asistente_mensaje", "asistente_paso", "asistente_texto_pedido", "backup", "backup_subida", "cache_ean", "caja_turno", "caja_turno_mas_usado",
		"categoria", "cliente", "cobro_cc_excedente", "cobro_cc_factura", "cobro_recibido", "cobro_recibido_consulta", "cobro_retencion", "cobro_ticket_espera", "codigo_barra", "cola_cartel", "cola_etiqueta", "comision_cobro", "comision_informada", "compra", "compra_anulacion", "compra_item", "compra_pedido_cambio", "comprobante_fiscal", "conciliacion_lote", "conteo_stock", "conteo_stock_renglon", "control_gondola", "control_lote", "control_lote_cierre", "correccion_deuda_inicial", "cuenta_cobro", "cuit_monotributo", "cuit_rubro", "devolucion", "devolucion_item", "devolucion_nc", "devolucion_tramo", "diseno_publicacion", "dispositivo", "drive_conexion", "entorno_arca", "espera_transferencia_cc", "facturado_externo", "faltante_anotado", "foto_quitar_fondo_uso", "grupo_precio", "historial_precio", "importacion_mapeo", "impuesto_compra",
		"imputacion_cc", "imputacion_cc_anulada", "imputacion_cc_refacturada", "intento_cobro", "intento_cobro_cc",
		"item_venta", "item_venta_monto", "lectura_boleta", "lectura_boleta_resultado", "lectura_boleta_revision", "lectura_lista", "lectura_lista_resultado", "lista_proveedor_carga", "lista_proveedor_item", "llm_clave_rechazo", "log_auditoria", "merma_consumo", "modelo_cartel", "modelo_cartel_fijo", "modelo_cartel_predeterminado", "modelo_etiqueta", "movimiento_caja", "movimiento_cc", "movimiento_stock", "nota_credito_cc", "nota_credito_venta", "nota_turno", "oferta", "oferta_apagada", "oferta_aviso", "oferta_cartel", "oferta_costo_autorizado", "oferta_escalon", "oferta_item", "oferta_participante", "outbox", "pago", "pago_celular", "pago_pendiente_proveedor", "pago_sin_union", "pedido_encargo", "pedido_encargo_cierre", "pedido_encargo_foto", "pedido_encargo_respuesta", "pedido_proveedor", "pedido_proveedor_item", "pedido_recepcion", "pedido_recepcion_foto", "pedido_recepcion_item", "primer_uso_dato", "producto", "proveedor", "rubro", "schema_migraciones", "secreto", "sinonimo", "solicitud_celular", "sorteo", "sorteo_anulacion", "sorteo_cupon", "sorteo_impresion", "sorteo_numero", "sorteo_premio", "sorteo_resultado", "sorteo_retiro", "tope_monotributo", "transferencia_a_elegir", "usuario", "venta", "venta_contingencia", "venta_contingencia_anulada", "ventas_en_celular",
	}
	if !slices.Equal(tablas, quiero) {
		t.Errorf("tablas = %v; quiero %v", tablas, quiero)
	}
}

type columna struct {
	nombre  string
	tipo    string
	notNull int // 1 NOT NULL, 0 admite NULL, -1 no se exige
	pk      int
}

// 7.2: columnas de USUARIO (solo esquema), DISPOSITIVO, OUTBOX y LOG_AUDITORIA,
// con created_at en todas. Fechas TEXT, ids y contadores INTEGER.
// T-PC1-09 (RF-20, RF-63, ADR 0011): CAJA_TURNO de 7.2 más created_at, con
// las columnas de cierre nulas (decisión 9), y CAJA_TURNO_MAS_USADO con PK
// (turno_id, posicion).
func TestEsquema_Columnas(t *testing.T) {
	b := abrir(t)
	tablas := map[string][]columna{
		"usuario": {
			{"id", "INTEGER", -1, 1},
			{"nombre", "TEXT", 1, 0},
			{"rol", "TEXT", 1, 0},
			{"pin_hash", "TEXT", 0, 0},
			{"intentos_fallidos", "INTEGER", 1, 0},
			{"bloqueado_hasta", "TEXT", 0, 0},
			{"activo", "INTEGER", 1, 0},
			{"created_at", "TEXT", 1, 0},
			{"updated_at", "TEXT", 1, 0},
			{"deleted_at", "TEXT", 0, 0},
			{"puede_descuentos", "INTEGER", 1, 0}, // 0073
			{"puede_abrir_cajon", "INTEGER", 1, 0},
			{"puede_devoluciones", "INTEGER", 1, 0},
			{"puede_comprar", "INTEGER", 1, 0},
			{"ultimo_ingreso", "TEXT", 0, 0},  // 0099
			{"vista_simple", "INTEGER", 1, 0}, // 0137
		},
		"dispositivo": {
			{"id", "INTEGER", -1, 1},
			{"nombre", "TEXT", 1, 0},
			{"tipo", "TEXT", 1, 0},
			{"token_hash", "TEXT", 0, 0},
			{"ultimo_uso", "TEXT", 0, 0},
			{"activo", "INTEGER", 1, 0},
			{"created_at", "TEXT", 1, 0},
			{"updated_at", "TEXT", 1, 0},
			{"deleted_at", "TEXT", 0, 0},
			{"operador_usuario_id", "INTEGER", 0, 0}, // 0035
		},
		"outbox": {
			{"id", "INTEGER", -1, 1},
			{"evento", "TEXT", 1, 0},
			{"payload_json", "TEXT", 1, 0},
			{"estado", "TEXT", 1, 0},
			{"intentos", "INTEGER", 1, 0},
			{"proximo_intento", "TEXT", 1, 0},
			{"ultimo_error", "TEXT", 0, 0},
			{"procesado_en", "TEXT", 0, 0},
			{"created_at", "TEXT", 1, 0},
		},
		"log_auditoria": {
			{"id", "INTEGER", -1, 1},
			{"usuario_id", "INTEGER", 1, 0},
			{"autorizado_por", "INTEGER", 0, 0},
			{"dispositivo_id", "INTEGER", 1, 0},
			{"accion", "TEXT", 1, 0},
			{"entidad", "TEXT", -1, 0},
			{"entidad_id", "INTEGER", 0, 0},
			{"detalle_json", "TEXT", -1, 0},
			{"fecha_hora", "TEXT", 1, 0},
			{"created_at", "TEXT", 1, 0},
		},
		"caja_turno": {
			{"id", "INTEGER", -1, 1},
			{"usuario_id", "INTEGER", 1, 0},
			{"dispositivo_id", "INTEGER", 1, 0},
			{"estado", "TEXT", 1, 0},
			{"fondo_fijo_centavos", "INTEGER", 1, 0},
			{"esperado_efectivo_centavos", "INTEGER", 0, 0},
			{"contado_efectivo_centavos", "INTEGER", 0, 0},
			{"diferencia_centavos", "INTEGER", 0, 0},
			{"apertura", "TEXT", 1, 0},
			{"cierre", "TEXT", 0, 0},
			{"created_at", "TEXT", 1, 0},
			{"nota_cierre", "TEXT", 0, 0},
		},
		"caja_turno_mas_usado": {
			{"turno_id", "INTEGER", -1, 1},
			{"posicion", "INTEGER", -1, 2},
			{"producto_id", "INTEGER", 1, 0},
			{"created_at", "TEXT", 1, 0},
		},
	}
	for tabla, quiero := range tablas {
		t.Run(tabla, func(t *testing.T) {
			filas, err := b.Escritor().QueryContext(t.Context(),
				`SELECT name, type, "notnull", pk FROM pragma_table_info(?)`, tabla)
			if err != nil {
				t.Fatal(err)
			}
			defer filas.Close()
			hay := map[string]columna{}
			for filas.Next() {
				var c columna
				if err := filas.Scan(&c.nombre, &c.tipo, &c.notNull, &c.pk); err != nil {
					t.Fatal(err)
				}
				hay[c.nombre] = c
			}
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
}

// 7.2 y hueco 11: la migración deja el dispositivo CAJA "Caja PC", activo y sin token.
func TestEsquema_CajaPC(t *testing.T) {
	b := abrir(t)
	var (
		n                  int
		activo             int
		token, borrado     *string
		creado, modificado string
	)
	err := b.Escritor().QueryRowContext(t.Context(), `SELECT count(*) OVER (), activo, token_hash, deleted_at, created_at, updated_at
		FROM dispositivo WHERE tipo = 'CAJA'`).Scan(&n, &activo, &token, &borrado, &creado, &modificado)
	if err != nil {
		t.Fatalf("buscar el dispositivo CAJA: %v", err)
	}
	if n != 1 {
		t.Errorf("hay %d dispositivos CAJA; quiero 1", n)
	}
	if contar(t, b, "SELECT count(*) FROM dispositivo WHERE tipo = 'CAJA' AND nombre = 'Caja PC'") != 1 {
		t.Error("el dispositivo CAJA no se llama \"Caja PC\"")
	}
	if activo != 1 || token != nil || borrado != nil {
		t.Errorf("Caja PC: activo=%d token_hash=%v deleted_at=%v; quiero activo, sin token y sin borrar", activo, token, borrado)
	}
	for _, f := range []string{creado, modificado} {
		if _, err := db.LeerFecha(f); err != nil {
			t.Errorf("fecha %q de Caja PC fuera de formato: %v", f, err)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM usuario"); n != 0 {
		t.Errorf("hay %d usuarios; el Dueño se crea en T-PC1-04", n)
	}
}

// 7.2 RNF-14: CHECKs, STRICT, FKs y únicos rechazan datos inválidos.
func TestEsquema_Restricciones(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)

	// Control: las válidas entran.
	nuevoEvento(t, b)
	nuevaAuditoria(t, b, usuario, caja)
	debeAndar(t, b, `INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at)
		VALUES (?, ?, 'PRUEBA', 'venta', '{}', ?, ?)`, usuario, caja, ahora, ahora) // autorizado_por y entidad_id nulos
	debeAndar(t, b, `INSERT INTO dispositivo (nombre, tipo, token_hash, activo, created_at, updated_at) VALUES ('Visor', 'VISOR', 'h1', 1, ?, ?)`, ahora, ahora)
	debeAndar(t, b, `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at) VALUES ('Celu', 'PWA', 1, ?, ?)`, ahora, ahora) // segundo token NULL
	debeAndar(t, b, `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at) VALUES ('Dueño', 'DUENO', 0, 1, ?, ?)`, ahora, ahora)

	malas := []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"usuario rol desconocido", `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at) VALUES ('X', 'ADMIN', 0, 1, ?, ?)`, []any{ahora, ahora}},
		{"usuario rol en minúsculas", `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at) VALUES ('X', 'cajero', 0, 1, ?, ?)`, []any{ahora, ahora}},
		{"usuario activo 2", `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at) VALUES ('X', 'CAJERO', 0, 2, ?, ?)`, []any{ahora, ahora}},
		{"usuario intentos texto (STRICT)", `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at) VALUES ('X', 'CAJERO', 'tres', 1, ?, ?)`, []any{ahora, ahora}},
		{"dispositivo tipo desconocido", `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at) VALUES ('X', 'TABLET', 1, ?, ?)`, []any{ahora, ahora}},
		{"dispositivo activo 2", `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at) VALUES ('X', 'PWA', 2, ?, ?)`, []any{ahora, ahora}},
		{"dispositivo token repetido", `INSERT INTO dispositivo (nombre, tipo, token_hash, activo, created_at, updated_at) VALUES ('X', 'PWA', 'h1', 1, ?, ?)`, []any{ahora, ahora}},
		{"outbox estado desconocido", `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES ('E', '{}', 'RARO', 0, ?, ?)`, []any{ahora, ahora}},
		{"outbox payload no JSON", `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES ('E', '{no es json', 'PENDIENTE', 0, ?, ?)`, []any{ahora, ahora}},
		{"outbox PROCESADO sin procesado_en", `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES ('E', '{}', 'PROCESADO', 1, ?, ?)`, []any{ahora, ahora}},
		{"outbox PENDIENTE con procesado_en", `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, procesado_en, created_at) VALUES ('E', '{}', 'PENDIENTE', 0, ?, ?, ?)`, []any{ahora, ahora, ahora}},
		{"outbox intentos texto (STRICT)", `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES ('E', '{}', 'PENDIENTE', 'x', ?, ?)`, []any{ahora, ahora}},
		{"auditoría usuario inexistente", `INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at) VALUES (999, ?, 'A', 'e', '{}', ?, ?)`, []any{caja, ahora, ahora}},
		{"auditoría dispositivo inexistente", `INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at) VALUES (?, 999, 'A', 'e', '{}', ?, ?)`, []any{usuario, ahora, ahora}},
		{"auditoría autorizante inexistente", `INSERT INTO log_auditoria (usuario_id, autorizado_por, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at) VALUES (?, 999, ?, 'A', 'e', '{}', ?, ?)`, []any{usuario, caja, ahora, ahora}},
		{"auditoría sin usuario", `INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at) VALUES (NULL, ?, 'A', 'e', '{}', ?, ?)`, []any{caja, ahora, ahora}},
		{"auditoría sin dispositivo", `INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at) VALUES (?, NULL, 'A', 'e', '{}', ?, ?)`, []any{usuario, ahora, ahora}},
		{"auditoría detalle no JSON", `INSERT INTO log_auditoria (usuario_id, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at) VALUES (?, ?, 'A', 'e', '{roto', ?, ?)`, []any{usuario, caja, ahora, ahora}},
	}
	for _, m := range malas {
		t.Run(m.nombre, func(t *testing.T) {
			if err := exec(t, b, m.sql, m.args...); err == nil {
				t.Errorf("se aceptó: %s", m.sql)
			}
		})
	}
}

// 7.2: hay un índice parcial para buscar pendientes sin recorrer los procesados.
func TestEsquema_IndiceParcialDePendientes(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM pragma_index_list('outbox') WHERE partial = 1"); n < 1 {
		t.Error("outbox no tiene un índice parcial de pendientes")
	}
}

// RN-21 RF-46 7.2: LOG_AUDITORIA es de solo agregado también en SQL: ni
// UPDATE, ni DELETE, ni INSERT OR REPLACE / REPLACE / UPSERT sobre una fila.
func TestEsquema_AuditoriaSoloAgregado(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	id := nuevaAuditoria(t, b, usuario, caja)

	bloqueadas := []struct {
		nombre string
		sql    string
	}{
		{"UPDATE de accion", "UPDATE log_auditoria SET accion = 'OTRA' WHERE id = ?"},
		{"UPDATE de fecha", "UPDATE log_auditoria SET fecha_hora = '2020-01-01T00:00:00.000Z' WHERE id = ?"},
		{"DELETE de una fila", "DELETE FROM log_auditoria WHERE id = ?"},
		{"DELETE de todo", "DELETE FROM log_auditoria WHERE id = ? OR 1"},
		{"INSERT OR REPLACE", `INSERT OR REPLACE INTO log_auditoria
			(id, usuario_id, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at)
			VALUES (?, ?, ?, 'OTRA', 'venta', '{}', '2020-01-01T00:00:00.000Z', '2020-01-01T00:00:00.000Z')`},
		{"REPLACE", `REPLACE INTO log_auditoria
			(id, usuario_id, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at)
			VALUES (?, ?, ?, 'OTRA', 'venta', '{}', '2020-01-01T00:00:00.000Z', '2020-01-01T00:00:00.000Z')`},
		{"UPSERT", `INSERT INTO log_auditoria
			(id, usuario_id, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at)
			VALUES (?, ?, ?, 'OTRA', 'venta', '{}', '2020-01-01T00:00:00.000Z', '2020-01-01T00:00:00.000Z')
			ON CONFLICT(id) DO UPDATE SET accion = excluded.accion`},
	}
	for _, c := range bloqueadas {
		t.Run(c.nombre, func(t *testing.T) {
			args := []any{id}
			if strings.Count(c.sql, "?") == 3 {
				args = append(args, usuario, caja)
			}
			err := exec(t, b, c.sql, args...)
			if err == nil {
				t.Fatalf("se permitió %s en log_auditoria", c.nombre)
			}
			if !strings.Contains(err.Error(), "solo agregado") {
				t.Errorf("error %q; quiero que diga \"solo agregado\"", err)
			}
		})
	}

	if n := contar(t, b, "SELECT count(*) FROM log_auditoria"); n != 1 {
		t.Errorf("log_auditoria tiene %d filas; quiero 1", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM log_auditoria WHERE id = ? AND accion = 'PRUEBA' AND fecha_hora = ?", id, ahora); n != 1 {
		t.Error("la fila de auditoría cambió")
	}
}

// RNF-08 7.2: OUTBOX cambia de estado pero no se borra; id, evento, payload y
// created_at no cambian; PROCESADO es final.
func TestEsquema_OutboxRegistro(t *testing.T) {
	b := abrir(t)
	id := nuevoEvento(t, b)

	inmutables := []struct {
		nombre string
		sql    string
	}{
		{"DELETE", "DELETE FROM outbox WHERE id = ?"},
		{"INSERT OR REPLACE", `INSERT OR REPLACE INTO outbox (id, evento, payload_json, estado, intentos, proximo_intento, created_at)
			VALUES (?, 'Otro', '{}', 'PENDIENTE', 0, '2020-01-01T00:00:00.000Z', '2020-01-01T00:00:00.000Z')`},
		{"cambiar id", "UPDATE outbox SET id = id + 100 WHERE id = ?"},
		{"cambiar evento", "UPDATE outbox SET evento = 'Otro' WHERE id = ?"},
		{"cambiar payload", `UPDATE outbox SET payload_json = '{"venta_id":2}' WHERE id = ?`},
		{"cambiar created_at", "UPDATE outbox SET created_at = '2020-01-01T00:00:00.000Z' WHERE id = ?"},
	}
	for _, c := range inmutables {
		t.Run(c.nombre, func(t *testing.T) {
			if err := exec(t, b, c.sql, id); err == nil {
				t.Errorf("se permitió %s en outbox", c.nombre)
			}
		})
	}
	if n := contar(t, b, `SELECT count(*) FROM outbox WHERE id = ? AND evento = 'Prueba' AND payload_json = '{"venta_id":1}' AND created_at = ?`, id, ahora); n != 1 {
		t.Fatal("el evento cambió o desapareció")
	}

	// Ciclo de vida permitido (plan "Outbox"): tomar, reprogramar, ERROR, Reintentar, procesar.
	permitidas := []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"tomar", "UPDATE outbox SET estado = 'EN_PROCESO', intentos = intentos + 1 WHERE id = ? AND estado = 'PENDIENTE'", []any{id}},
		{"reprogramar", "UPDATE outbox SET estado = 'PENDIENTE', proximo_intento = ?, ultimo_error = 'falló' WHERE id = ? AND estado = 'EN_PROCESO'", []any{luego, id}},
		{"tomar otra vez", "UPDATE outbox SET estado = 'EN_PROCESO', intentos = intentos + 1 WHERE id = ? AND estado = 'PENDIENTE'", []any{id}},
		{"ERROR al tope", "UPDATE outbox SET estado = 'ERROR', ultimo_error = 'tope' WHERE id = ? AND estado = 'EN_PROCESO'", []any{id}},
		{"Reintentar", "UPDATE outbox SET estado = 'PENDIENTE', intentos = 0, proximo_intento = ? WHERE id = ? AND estado = 'ERROR'", []any{luego, id}},
		{"tomar tras reintentar", "UPDATE outbox SET estado = 'EN_PROCESO', intentos = intentos + 1 WHERE id = ? AND estado = 'PENDIENTE'", []any{id}},
		{"PROCESADO", "UPDATE outbox SET estado = 'PROCESADO', procesado_en = ? WHERE id = ? AND estado = 'EN_PROCESO'", []any{luego, id}},
	}
	for _, p := range permitidas {
		r, err := b.Escritor().ExecContext(t.Context(), p.sql, p.args...)
		if err != nil {
			t.Fatalf("%s: %v", p.nombre, err)
		}
		if n, _ := r.RowsAffected(); n != 1 {
			t.Fatalf("%s afectó %d filas; quiero 1", p.nombre, n)
		}
	}

	finales := []struct {
		nombre string
		sql    string
	}{
		{"volver a PENDIENTE", "UPDATE outbox SET estado = 'PENDIENTE', procesado_en = NULL WHERE id = ?"},
		{"pasar a ERROR", "UPDATE outbox SET estado = 'ERROR', procesado_en = NULL WHERE id = ?"},
		{"cambiar ultimo_error", "UPDATE outbox SET ultimo_error = 'otro' WHERE id = ?"},
		{"cambiar intentos", "UPDATE outbox SET intentos = 5 WHERE id = ?"},
		{"cambiar procesado_en", "UPDATE outbox SET procesado_en = '2030-01-01T00:00:00.000Z' WHERE id = ?"},
		{"DELETE de procesado", "DELETE FROM outbox WHERE id = ?"},
	}
	for _, c := range finales {
		t.Run("PROCESADO es final: "+c.nombre, func(t *testing.T) {
			if err := exec(t, b, c.sql, id); err == nil {
				t.Errorf("se permitió %s sobre un evento PROCESADO", c.nombre)
			}
		})
	}
	if n := contar(t, b, "SELECT count(*) FROM outbox WHERE id = ? AND estado = 'PROCESADO' AND procesado_en = ? AND intentos = 1", id, luego); n != 1 {
		t.Error("el evento PROCESADO cambió")
	}
}
