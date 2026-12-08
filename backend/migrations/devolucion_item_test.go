// RF-64, RN-08, RNF-12, RNF-15: migración 0012_devolucion_items.sql (T-PC1-22,
// tanda 2). 0001–0011 intactas.
//
//	devolucion_item(id, devolucion_id → devolucion, item_venta_id → item_venta,
//	cantidad_milesimas > 0, monto_centavos (admite negativos), created_at),
//	STRICT, UNIQUE(devolucion_id, item_venta_id), solo agregado.
package migrations_test

import (
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// RF-64 RN-08
func TestMigracion0012_DevolucionItems(t *testing.T) {
	previas := fstest.MapFS{}
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if e.Name() >= "0012" {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		previas[e.Name()] = &fstest.MapFile{Data: raw}
	}

	// Base con datos anteriores a la 0012.
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	usuario := nuevoUsuario(t, vieja)
	caja := cajaPC(t, vieja)
	turno := nuevoTurno(t, vieja, usuario, caja, 2_000_000, ahora)
	venta := nuevaVenta(t, vieja, 1, turno, usuario, caja, "EnCurso")
	const insItem = `INSERT INTO item_venta (venta_id, tipo, descripcion, cantidad_milesimas, unidades_por_pack,
		precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, 'SENA', 'Pan', 1000, 1, 150000, 150000, 0, 1, 0, ?)`
	item1 := debeAndar(t, vieja, insItem, venta, ahora)
	item2 := debeAndar(t, vieja, insItem, venta, ahora)
	dev := debeAndar(t, vieja, insDevolucion, venta, "VENTA", usuario, usuario, "Previa", 0, 150_000, ahora, ahora)
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("abrir con 0012 sobre base con datos: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 12 AND nombre = '0012_devolucion_items.sql'"); n != 1 {
		t.Fatal("falta 0012_devolucion_items.sql aplicada")
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_table_list WHERE name = 'devolucion_item' AND strict = 1"); n != 1 {
		t.Fatal("falta la tabla devolucion_item STRICT")
	}
	// Las devoluciones previas no se rellenan.
	if n := contar(t, b, "SELECT count(*) FROM devolucion_item"); n != 0 {
		t.Fatalf("devolucion_item = %d filas; quiero 0", n)
	}

	const ins = `INSERT INTO devolucion_item (devolucion_id, item_venta_id, cantidad_milesimas, monto_centavos, created_at)
		VALUES (?, ?, ?, ?, ?)`
	id := debeAndar(t, b, ins, dev, item1, 1000, 150_000, ahora)
	for _, c := range []struct {
		nombre              string
		dev, item, cantidad any
		monto               any
	}{
		{"par repetido", dev, item1, 1000, 1},
		{"cantidad 0", dev, item2, 0, 1},
		{"cantidad negativa", dev, item2, -1, 1},
		{"monto decimal", dev, item2, 1000, 1.5},
		{"devolución inexistente", 9999, item2, 1000, 1},
		{"ítem inexistente", dev, 9999, 1000, 1},
	} {
		if err := exec(t, b, ins, c.dev, c.item, c.cantidad, c.monto, ahora); err == nil {
			t.Errorf("%s: se aceptó", c.nombre)
		}
	}
	debeAndar(t, b, ins, dev, item2, 1000, -500, ahora) // monto negativo admitido

	for _, q := range []string{
		"UPDATE devolucion_item SET monto_centavos = 1 WHERE id = ?",
		"DELETE FROM devolucion_item WHERE id = ?",
		`INSERT OR REPLACE INTO devolucion_item (id, devolucion_id, item_venta_id, cantidad_milesimas, monto_centavos, created_at)
			SELECT id, devolucion_id, item_venta_id, 1, 1, created_at FROM devolucion_item WHERE id = ?`,
	} {
		if err := exec(t, b, q, id); err == nil {
			t.Errorf("se permitió: %s", q)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM devolucion_item WHERE id = ? AND monto_centavos = 150000", id); n != 1 {
		t.Error("la línea original cambió")
	}
}
