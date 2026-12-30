// T-AND1-04 tanda 1: migración 0137_encargado_vista_simple.sql (maestro 7.2, RN-30, RF-99). Rehace usuario (suma el rol
// ENCARGADO y vista_simple) en una base que ya tiene filas que lo referencian, y agrega a oferta y pedido_proveedor el
// autor y la clave de solicitud.
package migrations_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const fotoUsuarios = `SELECT group_concat(concat_ws('|', id, nombre, rol, ifnull(pin_hash, '-'), intentos_fallidos,
	ifnull(bloqueado_hasta, '-'), activo, created_at, updated_at, ifnull(deleted_at, '-'), puede_descuentos,
	puede_abrir_cajon, puede_devoluciones, ifnull(ultimo_ingreso, '-')), ';' ORDER BY id) FROM usuario`

func texto1(t *testing.T, b *db.Base, q string) string {
	t.Helper()
	var s string
	if err := b.Escritor().QueryRowContext(t.Context(), q).Scan(&s); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return s
}

// baseEn0136 es una base migrada solo hasta la 0136, con filas que referencian a usuario; devuelve su ruta.
func baseEn0136(t *testing.T) (string, string) {
	t.Helper()
	previas := fstest.MapFS{}
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range nombres {
		if nombre >= "0137" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, nombre)
		if err != nil {
			t.Fatal(err)
		}
		previas[nombre] = &fstest.MapFile{Data: raw}
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	dueno := debeAndar(t, b, `INSERT INTO usuario (nombre, rol, pin_hash, intentos_fallidos, activo, created_at, updated_at, ultimo_ingreso)
		VALUES ('Dueño', 'DUENO', 'h1', 2, 1, ?, ?, ?)`, ahora, luego, luego)
	cajera := debeAndar(t, b, `INSERT INTO usuario (nombre, rol, pin_hash, bloqueado_hasta, activo, created_at, updated_at,
		puede_descuentos, puede_abrir_cajon, puede_devoluciones) VALUES ('Ana', 'CAJERO', 'h2', ?, 1, ?, ?, 1, 1, 1)`, luego, ahora, ahora)
	debeAndar(t, b, `INSERT INTO usuario (nombre, rol, activo, created_at, updated_at, deleted_at) VALUES ('Vieja', 'CAJERO', 0, ?, ?, ?)`,
		ahora, ahora, luego)
	debeAndar(t, b, `INSERT INTO dispositivo (nombre, tipo, activo, operador_usuario_id, created_at, updated_at)
		VALUES ('Celu', 'PWA', 1, ?, ?, ?)`, cajera, ahora, ahora)
	turno := nuevoTurno(t, b, cajera, cajaPC(t, b), 0, ahora)
	debeAndar(t, b, `INSERT INTO log_auditoria (usuario_id, autorizado_por, dispositivo_id, accion, entidad, detalle_json, fecha_hora, created_at)
		VALUES (?, ?, ?, 'PRUEBA', 'venta', '{}', ?, ?)`, cajera, dueno, cajaPC(t, b), ahora, ahora)
	cliente := nuevoClienteSQL(t, b, "Juan Pérez", nil, nil, 0)
	nuevoMovCC(t, b, cliente, nil, &turno, cajera, "CARGO", 100_000)
	prov := debeAndar(t, b, `INSERT INTO proveedor (nombre, activo, created_at, updated_at) VALUES ('Distribuidora Sur', 1, ?, ?)`, ahora, ahora)
	debeAndar(t, b, `INSERT INTO pedido_proveedor (proveedor_id, usuario_id, estado, created_at, updated_at) VALUES (?, ?, 'BORRADOR', ?, ?)`,
		prov, cajera, ahora, ahora)
	debeAndar(t, b, `INSERT INTO oferta (titulo, tipo, estado, precio_centavos, margen_minimo_pb, vigencia_desde, vigencia_hasta,
		created_at, updated_at) VALUES ('Vieja', 'PRECIO', 'ACTIVA', 100, 0, ?, ?, ?, ?)`, ahora, luego, ahora, ahora)
	foto := texto1(t, b, fotoUsuarios)
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	return ruta, foto
}

// Maestro 7.2: la rehechura conserva datos, ids y claves foráneas, y deja las reglas nuevas.
func TestMigracion0137_Encargado(t *testing.T) {
	ruta, antes := baseEn0136(t)
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("aplicar 0137 con filas hijas: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 137 AND nombre = '0137_encargado_vista_simple.sql'"); n != 1 {
		t.Fatal("falta 0137_encargado_vista_simple.sql en schema_migraciones")
	}
	if despues := texto1(t, b, fotoUsuarios); despues != antes {
		t.Errorf("cambiaron los usuarios:\n%s\n%s", antes, despues)
	}
	if n := contar(t, b, "SELECT count(*) FROM usuario WHERE vista_simple <> 0"); n != 0 {
		t.Errorf("%d usuarios viejos quedaron con vista simple", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_foreign_key_check"); n != 0 {
		t.Errorf("claves foráneas rotas: %d", n)
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_table_list WHERE schema = 'main' AND name = 'usuario' AND strict = 1"); n != 1 {
		t.Error("usuario dejó de ser STRICT")
	}
	if n := contar(t, b, "SELECT count(*) FROM sqlite_schema WHERE type = 'table' AND name LIKE 'usuario%'"); n != 1 {
		t.Errorf("tablas usuario* = %d; quiero solo usuario (sin auxiliar)", n)
	}
	// Las hijas siguen apuntando a usuario.
	if err := exec(t, b, "UPDATE dispositivo SET operador_usuario_id = 999 WHERE nombre = 'Celu'"); err == nil {
		t.Error("se guardó un operador inexistente: se perdió la clave foránea")
	}
	if err := exec(t, b, "DELETE FROM usuario WHERE nombre = 'Ana'"); err == nil {
		t.Error("se borró un usuario referenciado")
	}

	const alta = `INSERT INTO usuario (nombre, rol, activo, created_at, updated_at, puede_descuentos, puede_abrir_cajon,
		puede_devoluciones, vista_simple) VALUES ('x', ?, 1, ?, ?, ?, ?, ?, ?)`
	for _, c := range []struct {
		que               string
		rol               string
		desc, cajon, devo int
		simple            int
		anda              bool
	}{
		{"encargado sin permisos", "ENCARGADO", 0, 0, 0, 1, true},
		{"cajero con permisos", "CAJERO", 1, 1, 1, 1, true},
		{"encargado con descuentos", "ENCARGADO", 1, 0, 0, 1, false},
		{"encargado que abre el cajón", "ENCARGADO", 0, 1, 0, 1, false},
		{"encargado con devoluciones", "ENCARGADO", 0, 0, 1, 1, false},
		{"rol desconocido", "ADMIN", 0, 0, 0, 0, false},
		{"vista simple 2", "CAJERO", 0, 0, 0, 2, false},
	} {
		err := exec(t, b, alta, c.rol, ahora, ahora, c.desc, c.cajon, c.devo, c.simple)
		if (err == nil) != c.anda {
			t.Errorf("%s: err = %v", c.que, err)
		}
	}
	if err := exec(t, b, "UPDATE usuario SET rol = 'ENCARGADO' WHERE nombre = 'Ana'"); err == nil {
		t.Error("una cajera con permisos pasó a Encargado sin perderlos")
	}

	dueno := int64(contar(t, b, "SELECT id FROM usuario WHERE rol = 'DUENO'"))
	huella := strings.Repeat("a", 64)
	// oferta: autor, clave y huella; los tres nulos en las viejas.
	if n := contar(t, b, "SELECT count(*) FROM oferta WHERE armada_por_usuario_id IS NULL AND clave_solicitud IS NULL AND huella_solicitud IS NULL"); n != 1 {
		t.Errorf("oferta vieja: %d; quiero autor, clave y huella en NULL", n)
	}
	const altaO = `INSERT INTO oferta (titulo, tipo, estado, precio_centavos, margen_minimo_pb, vigencia_desde, vigencia_hasta,
		created_at, updated_at, armada_por_usuario_id, clave_solicitud, huella_solicitud)
		VALUES ('n', 'PRECIO', 'BORRADOR', 100, 0, ?, ?, ?, ?, ?, ?, ?)`
	debeAndar(t, b, altaO, ahora, luego, ahora, ahora, dueno, "k1", huella)
	debeAndar(t, b, altaO, ahora, luego, ahora, ahora, nil, nil, nil)
	debeAndar(t, b, altaO, ahora, luego, ahora, ahora, nil, nil, nil) // dos sin clave
	for que, v := range map[string][3]any{
		"clave repetida":    {dueno, "k1", huella},
		"clave vacía":       {dueno, "", huella},
		"clave de 101":      {dueno, strings.Repeat("k", 101), huella},
		"huella corta":      {dueno, "k2", "abc"},
		"autor inexistente": {999, "k3", huella},
	} {
		if err := exec(t, b, altaO, ahora, luego, ahora, ahora, v[0], v[1], v[2]); err == nil {
			t.Errorf("oferta con %s: se guardó", que)
		}
	}
	// pedido_proveedor: clave y huella.
	const altaP = `INSERT INTO pedido_proveedor (proveedor_id, usuario_id, estado, created_at, updated_at, clave_solicitud, huella_solicitud)
		VALUES ((SELECT min(id) FROM proveedor), ?, 'BORRADOR', ?, ?, ?, ?)`
	debeAndar(t, b, altaP, dueno, ahora, ahora, "k1", huella) // la misma clave que en oferta: son índices distintos
	debeAndar(t, b, altaP, dueno, ahora, ahora, nil, nil)
	for que, v := range map[string][2]any{
		"clave repetida": {"k1", huella},
		"clave vacía":    {"", huella},
		"clave de 101":   {strings.Repeat("k", 101), huella},
		"huella corta":   {"k2", "abc"},
	} {
		if err := exec(t, b, altaP, dueno, ahora, ahora, v[0], v[1]); err == nil {
			t.Errorf("pedido con %s: se guardó", que)
		}
	}
}
