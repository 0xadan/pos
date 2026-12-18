// RF-13, CP-74, propuesta 0049 (T-PC6-19): la migración que rearma cola_etiqueta
// con el motivo PRODUCTO_NUEVO conserva las filas, los índices y los triggers.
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

func TestMigracionEtiquetaProductoNuevo_SobreBaseConDatos(t *testing.T) {
	entradas, err := fs.ReadDir(migrations.Archivos, ".")
	if err != nil {
		t.Fatal(err)
	}
	var nombre string
	for _, e := range entradas {
		if strings.Contains(e.Name(), "etiqueta_producto_nuevo") {
			nombre = e.Name()
		}
	}
	if nombre == "" {
		t.Fatal("falta la migración etiqueta_producto_nuevo")
	}
	previas := fstest.MapFS{}
	for _, e := range entradas {
		if e.Name() >= nombre {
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
	a := productoDePrueba(t, vieja, "Yerba")
	b2 := productoDePrueba(t, vieja, "Fideos")
	c := productoDePrueba(t, vieja, "Arroz")
	impresa := "2026-12-07T10:00:00.000Z"
	debeAndar(t, vieja, insColaEtiqueta, a, "PRECIO_MANUAL", "PENDIENTE", nil, ahora, ahora)
	debeAndar(t, vieja, insColaEtiqueta, b2, "MANUAL", "IMPRESA", impresa, ahora, ahora)
	debeAndar(t, vieja, insColaEtiqueta, c, "AUMENTO_MASIVO", "DESCARTADA", nil, ahora, ahora)
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("aplicar la migración sobre una base con etiquetas: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	// Las tres filas siguen, con los mismos ids, motivos y estados.
	if n := contar(t, b, `SELECT count(*) FROM cola_etiqueta WHERE
		(id = 1 AND producto_id = ? AND motivo = 'PRECIO_MANUAL' AND estado = 'PENDIENTE' AND impresa_en IS NULL AND origen = 'MANUAL') OR
		(id = 2 AND producto_id = ? AND motivo = 'MANUAL' AND estado = 'IMPRESA' AND impresa_en = ?) OR
		(id = 3 AND producto_id = ? AND motivo = 'AUMENTO_MASIVO' AND estado = 'DESCARTADA')`, a, b2, impresa, c); n != 3 {
		t.Fatalf("filas conservadas = %d; quiero 3", n)
	}

	// El motivo nuevo entra; uno inventado no.
	debeAndar(t, b, insColaEtiqueta, c, "PRODUCTO_NUEVO", "PENDIENTE", nil, ahora, ahora)
	if err := exec(t, b, insColaEtiqueta, b2, "INVENTADO", "PENDIENTE", nil, ahora, ahora); err == nil {
		t.Error("se aceptó un motivo inventado")
	}
	// Una sola pendiente por producto, y no se reemplaza ni se borra.
	if err := exec(t, b, insColaEtiqueta, c, "MANUAL", "PENDIENTE", nil, ahora, ahora); err == nil {
		t.Error("dos pendientes del mismo producto")
	}
	for nombre, q := range map[string]string{
		"borrar":                      "DELETE FROM cola_etiqueta",
		"reimprimir una impresa":      "UPDATE cola_etiqueta SET estado = 'PENDIENTE', impresa_en = NULL WHERE id = 2",
		"cambiar el producto":         "UPDATE cola_etiqueta SET producto_id = producto_id + 1 WHERE id = 1",
		"origen ASISTENTE sin paso":   "UPDATE cola_etiqueta SET origen = 'ASISTENTE' WHERE id = 1",
		"insertar ASISTENTE sin paso": "INSERT INTO cola_etiqueta (producto_id, motivo, estado, created_at, updated_at, origen) VALUES (" + "1, 'MANUAL', 'DESCARTADA', '" + ahora + "', '" + ahora + "', 'ASISTENTE')",
	} {
		if _, err := b.Escritor().ExecContext(t.Context(), q); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	// Los índices de la 0010 siguen.
	if n := contar(t, b, `SELECT count(*) FROM sqlite_master WHERE type = 'index' AND name IN
		('cola_etiqueta_pendiente', 'cola_etiqueta_estado')`); n != 2 {
		t.Errorf("índices de cola_etiqueta = %d; quiero 2", n)
	}
	for _, tr := range []string{"cola_etiqueta_sin_reemplazo", "cola_etiqueta_sin_delete", "cola_etiqueta_inmutable",
		"cola_etiqueta_final", "cola_etiqueta_origen_coherente", "cola_etiqueta_origen_inmutable"} {
		if n := contar(t, b, `SELECT count(*) FROM sqlite_master WHERE type = 'trigger' AND name = ? AND tbl_name = 'cola_etiqueta'`, tr); n != 1 {
			t.Errorf("falta el trigger %s", tr)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_foreign_key_check"); n != 0 {
		t.Errorf("foreign_key_check devuelve %d filas; quiero 0", n)
	}
}
