// RF-65, RN-21, 7.2 (COMPRA, COMPRA_ITEM), RNF-14, RNF-15: migración
// 0011_compras.sql. Plan T-PC1-21, "Diseño" y "Pruebas" tanda A.
// Las columnas son las de 7.2 más compra.clave_solicitud (ADR 0022) y
// created_at en las dos tablas (convención de las migraciones previas).
package migrations_test

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const sha0010 = "7dc630147d8ee3ef347967b1005e81a0807aa6ec9b1512da957746f677e6b66a"

const insCompra = `INSERT INTO compra
	(proveedor_id, usuario_id, fecha, numero_comprobante, total_centavos, origen, archivo_path, clave_solicitud, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

const insCompraItem = `INSERT INTO compra_item
	(compra_id, producto_id, descripcion, cantidad_milesimas, unidades_por_pack, costo_unitario_centavos, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?)`

// RF-65: 0010 intacta, 0011 registrada y las dos tablas STRICT con sus FK e
// índice (proveedor_id, numero_comprobante).
func TestMigracion0011_Esquema(t *testing.T) {
	raw, err := os.ReadFile("0010_etiquetas_ean.sql")
	if err != nil {
		t.Fatal(err)
	}
	if h := sha256.Sum256(raw); hex.EncodeToString(h[:]) != sha0010 {
		t.Fatal("0010_etiquetas_ean.sql cambió; las migraciones aplicadas no se editan")
	}
	raw, err = os.ReadFile("0011_compras.sql")
	if err != nil {
		t.Fatalf("falta 0011_compras.sql: %v", err)
	}
	suma := sha256.Sum256(raw)
	b := abrir(t)
	if n := contar(t, b,
		"SELECT count(*) FROM schema_migraciones WHERE version = 11 AND nombre = '0011_compras.sql' AND checksum = ?",
		hex.EncodeToString(suma[:])); n != 1 {
		t.Error("falta 0011_compras.sql en schema_migraciones con su sha256")
	}
	for tabla, cols := range map[string][]string{
		"compra": {"id", "proveedor_id", "usuario_id", "fecha", "numero_comprobante", "total_centavos",
			"origen", "archivo_path", "clave_solicitud", "created_at", "pedido_id", "pago_estado",
			"iva_centavos", "percepciones_centavos", "descuento_centavos"},
		"compra_item": {"id", "compra_id", "producto_id", "descripcion", "cantidad_milesimas",
			"unidades_por_pack", "costo_unitario_centavos", "created_at", "costo_neto_unitario_centavos"},
	} {
		if n := contar(t, b, `SELECT count(*) FROM pragma_table_list
			WHERE schema = 'main' AND name = ? AND strict = 1`, tabla); n != 1 {
			t.Fatalf("falta la tabla %s STRICT", tabla)
		}
		hay := columnasDe(t, b, tabla)
		if len(hay) != len(cols) {
			t.Errorf("%s tiene %d columnas; quiero %d", tabla, len(hay), len(cols))
		}
		for _, c := range cols {
			if _, ok := hay[c]; !ok {
				t.Errorf("falta %s.%s", tabla, c)
			}
		}
	}
	for _, fk := range [][3]string{
		{"compra", "proveedor_id", "proveedor"},
		{"compra", "usuario_id", "usuario"},
		{"compra_item", "compra_id", "compra"},
		{"compra_item", "producto_id", "producto"},
	} {
		if n := contar(t, b, `SELECT count(*) FROM pragma_foreign_key_list(?)
			WHERE "from" = ? AND "table" = ?`, fk[0], fk[1], fk[2]); n != 1 {
			t.Errorf("%s.%s sin FK a %s", fk[0], fk[1], fk[2])
		}
	}
	if n := contar(t, b, `SELECT count(*) FROM pragma_index_list('compra') l
		WHERE l."unique" = 0
		AND (SELECT group_concat(name, ',') FROM pragma_index_info(l.name)) = 'proveedor_id,numero_comprobante'`); n != 1 {
		t.Error("falta el índice compra(proveedor_id, numero_comprobante), no único")
	}
}

// RF-65: CHECKs, FK y UNIQUE (clave_solicitud; compra_id + producto_id).
func TestMigracion0011_Restricciones(t *testing.T) {
	b := abrir(t)
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	usuario := nuevoUsuario(t, b)
	prod := productoDePrueba(t, b, "Galletitas de agua 300 g")
	otro := productoDePrueba(t, b, "Yerba Playadito 1 kg")

	compras := []struct {
		nombre                                                   string
		prov, usuario, fecha, numero, total, origen, path, clave any
		ok                                                       bool
	}{
		{"válida", prov, usuario, "2026-12-07", "A-0001", 996, "MANUAL", nil, "c-1", true},
		{"sin número y total 0", prov, usuario, "2026-12-07", nil, 0, "MANUAL", nil, "c-2", true},
		{"mismo número (lo avisa el servicio)", prov, usuario, "2026-12-07", "A-0001", 996, "MANUAL", nil, "c-3", true},
		{"BOLETA_IA", prov, usuario, "2026-12-07", nil, 1, "BOLETA_IA", nil, "c-4", true},
		{"clave repetida", prov, usuario, "2026-12-07", nil, 1, "MANUAL", nil, "c-1", false},
		{"clave NULL", prov, usuario, "2026-12-07", nil, 1, "MANUAL", nil, nil, false},
		{"total negativo", prov, usuario, "2026-12-07", nil, -1, "MANUAL", nil, "c-5", false},
		{"origen desconocido", prov, usuario, "2026-12-07", nil, 1, "OTRO", nil, "c-6", false},
		{"fecha con otro formato", prov, usuario, "07/12/2026", nil, 1, "MANUAL", nil, "c-7", false},
		{"fecha NULL", prov, usuario, nil, nil, 1, "MANUAL", nil, "c-8", false},
		{"proveedor inexistente", 9999, usuario, "2026-12-07", nil, 1, "MANUAL", nil, "c-9", false},
		{"sin proveedor", nil, usuario, "2026-12-07", nil, 1, "MANUAL", nil, "c-10", false},
		{"usuario inexistente", prov, 9999, "2026-12-07", nil, 1, "MANUAL", nil, "c-11", false},
	}
	for _, c := range compras {
		err := exec(t, b, insCompra, c.prov, c.usuario, c.fecha, c.numero, c.total, c.origen, c.path, c.clave, ahora)
		if (err == nil) != c.ok {
			t.Errorf("compra %q: err = %v; ok esperado %v", c.nombre, err, c.ok)
		}
	}

	var compra int64
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT id FROM compra WHERE clave_solicitud = 'c-1'").Scan(&compra); err != nil {
		t.Fatal(err)
	}
	items := []struct {
		nombre                                        string
		compra, prod, desc, cantidad, unidades, costo any
		ok                                            bool
	}{
		{"válido", compra, prod, "Galletitas", 12000, 12, 83, true},
		{"costo 0", compra, otro, "Yerba", 1000, 1, 0, true},
		{"producto repetido en la compra", compra, prod, "Galletitas", 1000, 1, 90, false},
		{"cantidad 0", compra + 1, prod, "G", 0, 1, 90, false},
		{"unidades 0", compra + 1, prod, "G", 1000, 0, 90, false},
		{"costo negativo", compra + 1, prod, "G", 1000, 1, -1, false},
		{"sin producto", compra + 1, nil, "G", 1000, 1, 90, false},
		{"producto inexistente", compra + 1, 9999, "G", 1000, 1, 90, false},
		{"compra inexistente", 9999, prod, "G", 1000, 1, 90, false},
		{"mismo producto en otra compra", compra + 1, prod, "G", 1000, 1, 90, true},
	}
	for _, c := range items {
		err := exec(t, b, insCompraItem, c.compra, c.prod, c.desc, c.cantidad, c.unidades, c.costo, ahora)
		if (err == nil) != c.ok {
			t.Errorf("ítem %q: err = %v; ok esperado %v", c.nombre, err, c.ok)
		}
	}
}

// RF-65, RN-21: compra y compra_item son de solo agregado, también contra
// REPLACE sin recursive_triggers.
func TestMigracion0011_SoloAgregado(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	usuario := nuevoUsuario(t, b)
	prod := productoDePrueba(t, b, "Galletitas de agua 300 g")
	compra := debeAndar(t, b, insCompra, prov, usuario, "2026-12-07", nil, 996, "MANUAL", nil, "c-1", ahora)
	it := debeAndar(t, b, insCompraItem, compra, prod, "Galletitas", 12000, 12, 83, ahora)

	otra, err := sql.Open("sqlite", (&url.URL{Scheme: "file", OmitHost: true, Path: ruta}).String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = otra.Close() })

	for nombre, q := range map[string]string{
		"update compra":      "UPDATE compra SET total_centavos = 1",
		"delete compra":      "DELETE FROM compra",
		"update compra_item": "UPDATE compra_item SET costo_unitario_centavos = 1",
		"delete compra_item": "DELETE FROM compra_item",
		"replace compra por id": `REPLACE INTO compra SELECT id, proveedor_id, usuario_id, fecha, numero_comprobante,
			1, origen, archivo_path, 'c-falsa', created_at FROM compra`,
		"replace compra por clave": `REPLACE INTO compra (proveedor_id, usuario_id, fecha, total_centavos, origen, clave_solicitud, created_at)
			SELECT proveedor_id, usuario_id, fecha, 1, origen, clave_solicitud, created_at FROM compra`,
		"replace item por id": `REPLACE INTO compra_item SELECT id, compra_id, producto_id, descripcion,
			1000, 1, 1, created_at FROM compra_item`,
		"replace item por compra y producto": `REPLACE INTO compra_item (compra_id, producto_id, descripcion,
			cantidad_milesimas, unidades_por_pack, costo_unitario_centavos, created_at)
			SELECT compra_id, producto_id, descripcion, 1000, 1, 1, created_at FROM compra_item`,
	} {
		if _, err := otra.ExecContext(t.Context(), q); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM compra WHERE id = ? AND total_centavos = 996", compra); n != 1 {
		t.Error("la compra cambió")
	}
	if n := contar(t, b, "SELECT count(*) FROM compra_item WHERE id = ? AND costo_unitario_centavos = 83", it); n != 1 {
		t.Error("el ítem cambió")
	}
}

// RF-65, RNF-14: 0011 se aplica sobre una base 0001-0010 con datos.
func TestMigracion0011_SobreBaseConDatos(t *testing.T) {
	previas := fstest.MapFS{}
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.Name() >= "0011" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		previas[e.Name()] = &fstest.MapFile{Data: raw}
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	prov := nuevoProveedor(t, vieja, "Distribuidora Sur")
	prod := productoDePrueba(t, vieja, "Galletitas de agua 300 g")
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("aplicar 0011 sobre base con datos: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	compra := debeAndar(t, b, insCompra, prov, nuevoUsuario(t, b), "2026-12-07", nil, 83, "MANUAL", nil, "c-1", ahora)
	debeAndar(t, b, insCompraItem, compra, prod, "Galletitas", 1000, 1, 83, ahora)
}
