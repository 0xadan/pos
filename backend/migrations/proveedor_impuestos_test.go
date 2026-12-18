// RF-92 CP-75, 7.2 (T-PC6-20, tanda 2; migración provisoria
// 0058_proveedor_impuestos.sql, el número puede cambiar por eso no está en los
// nombres): PROVEEDOR.costo_sin_impuestos, iva_pb y otros_impuestos_pb.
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

// migracionesSin copia las migraciones embebidas menos las que terminan en sufijo y las
// posteriores a ella (si no, quedaría un hueco en la numeración).
func migracionesSin(t *testing.T, sufijo string) fs.FS {
	t.Helper()
	m := fstest.MapFS{}
	ents, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	quitadas, corte := 0, ""
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), sufijo) {
			corte = e.Name()
		}
	}
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), sufijo) {
			quitadas++
			continue
		}
		if corte != "" && e.Name() > corte {
			continue
		}
		b, err := fs.ReadFile(migrations.Archivos, e.Name())
		if err != nil {
			t.Fatal(err)
		}
		m[e.Name()] = &fstest.MapFile{Data: b}
	}
	if quitadas != 1 {
		t.Fatalf("migraciones que terminan en %q = %d; quiero 1", sufijo, quitadas)
	}
	return m
}

// RF-92 7.2: un proveedor cargado antes de la migración queda (0, 2100, 0) =
// «Ya es el precio final»; los CHECK rechazan lo inválido.
func TestMigracionProveedorImpuestos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	antes, err := db.Abrir(t.Context(), ruta, migracionesSin(t, "_proveedor_impuestos.sql"))
	if err != nil {
		t.Fatal(err)
	}
	previo := nuevoProveedor(t, antes, "Distribuidora Sur")
	if err := antes.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("aplicar la migración sobre una base con proveedores: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	for _, c := range []struct {
		col, tipo, defecto string
	}{
		{"costo_sin_impuestos", "INTEGER", "0"},
		{"iva_pb", "INTEGER", "2100"},
		{"otros_impuestos_pb", "INTEGER", "0"},
	} {
		if n := contar(t, b, `SELECT count(*) FROM pragma_table_info('proveedor') WHERE name = ? AND type = ? AND "notnull" = 1 AND dflt_value = ?`,
			c.col, c.tipo, c.defecto); n != 1 {
			t.Errorf("proveedor.%s: quiero %s NOT NULL DEFAULT %s", c.col, c.tipo, c.defecto)
		}
	}
	if n := contar(t, b, `SELECT count(*) FROM proveedor WHERE id = ? AND costo_sin_impuestos = 0 AND iva_pb = 2100 AND otros_impuestos_pb = 0`, previo); n != 1 {
		t.Error("el proveedor previo no quedó en (0, 2100, 0)")
	}

	actualizar := `UPDATE proveedor SET costo_sin_impuestos = ?, iva_pb = ?, otros_impuestos_pb = ? WHERE id = ?`
	for _, v := range [][3]int{{1, 1050, 300}, {0, 0, 10000}, {1, 2100, 0}} {
		if err := exec(t, b, actualizar, v[0], v[1], v[2], previo); err != nil {
			t.Errorf("%v rechazada: %v", v, err)
		}
	}
	malos := map[string][3]int{
		"IVA 2700":              {0, 2700, 0},
		"otros 10001":           {0, 2100, 10001},
		"otros negativos":       {0, 2100, -1},
		"costo_sin_impuestos 2": {2, 2100, 0},
	}
	for nombre, v := range malos {
		if err := exec(t, b, actualizar, v[0], v[1], v[2], previo); err == nil {
			t.Errorf("%s: el CHECK no lo rechazó", nombre)
		}
	}
	if err := exec(t, b, actualizar, 1, 1050, 300, previo); err != nil {
		t.Fatal(err)
	}
}
