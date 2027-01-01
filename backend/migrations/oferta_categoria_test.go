// T-NUE-159 (tanda 2a), migración 0149: categoria_id y salidas_vistas_id en «oferta», oferta_participante (solo
// agregado) y su vista. RF-14, RN-31, documento maestro 7.2.
package migrations_test

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// migracionesAntesDe deja las migraciones anteriores a «tope» (el prefijo de número).
func migracionesAntesDe(t *testing.T, tope string) fstest.MapFS {
	t.Helper()
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	previas := fstest.MapFS{}
	for _, nombre := range nombres {
		if nombre >= tope {
			continue
		}
		raw, err := fs.ReadFile(migrations.Archivos, nombre)
		if err != nil {
			t.Fatal(err)
		}
		previas[nombre] = &fstest.MapFile{Data: raw}
	}
	return previas
}

func TestMigracion0149_OfertaCategoria(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migracionesAntesDe(t, "0149"))
	if err != nil {
		t.Fatal(err)
	}
	usuario := nuevoUsuario(t, b)
	prod, _ := productoNormalDePrueba(t, b)
	categoria := int64(contar(t, b, "SELECT categoria_id FROM producto WHERE id = ?", prod))

	const alta = `INSERT INTO oferta (titulo, tipo, estado, origen, precio_centavos, cantidad_minima, descuento_centavos,
		descuento_pb, margen_minimo_pb, vigencia_desde, vigencia_hasta, created_at, updated_at)
		VALUES (?, ?, ?, 'MANUAL', ?, ?, ?, ?, 1500, ?, ?, ?, ?)`
	oferta := func(titulo, tipo, estado string, precio, cantidad, descuento, pb any) int64 {
		return debeAndar(t, b, alta, titulo, tipo, estado, precio, cantidad, descuento, pb, ahora, luego, ahora, ahora)
	}
	precio := oferta("Precio", "PRECIO", "ACTIVA", 165000, nil, nil, nil)
	cantidad := oferta("Cantidad", "CANTIDAD", "ACTIVA", 350000, 2, nil, nil)
	oferta("Combo", "COMBO", "BORRADOR", 300000, nil, nil, nil)
	oferta("Cruzada", "CRUZADA", "FINALIZADA", nil, nil, 40000, nil)
	escalera := oferta("Escalera", "ESCALERA", "ACTIVA", nil, nil, nil, nil)
	monto := oferta("Por monto", "MONTO", "BORRADOR", nil, nil, nil, 500)
	debeAndar(t, b, "INSERT INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol) VALUES (?, ?, 1000, 'ITEM')", precio, prod)
	debeAndar(t, b, "INSERT INTO oferta_escalon (oferta_id, cantidad_desde, precio_centavos) VALUES (?, 2, 175000)", escalera)
	debeAndar(t, b, "INSERT INTO oferta_cartel (oferta_id, impreso_en, sacado_en, sacado_por) VALUES (?, ?, NULL, NULL)", precio, ahora)

	var columnas []string
	rows, err := b.Escritor().QueryContext(t.Context(), "SELECT name FROM pragma_table_info('oferta')")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatal(err)
		}
		columnas = append(columnas, c)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	consultas := []string{
		"SELECT " + strings.Join(columnas, ", ") + " FROM oferta ORDER BY id",
		"SELECT * FROM oferta_item ORDER BY oferta_id, producto_id", "SELECT * FROM oferta_escalon ORDER BY oferta_id",
		"SELECT * FROM oferta_cartel ORDER BY oferta_id",
	}
	antes := map[string][]string{}
	for _, q := range consultas {
		antes[q] = filasDe(t, b, q)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	// Hasta antes de la 0150: desde ahí un MONTO sin monto_minimo_centavos no entra.
	b, err = db.Abrir(t.Context(), ruta, migracionesAntesDe(t, "0150"))
	if err != nil {
		t.Fatalf("migrar: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	for _, q := range consultas {
		if despues := filasDe(t, b, q); !slices.Equal(antes[q], despues) {
			t.Errorf("%s cambió:\nantes   %v\ndespués %v", q, antes[q], despues)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM oferta WHERE categoria_id IS NULL AND salidas_vistas_id = 0"); n != 6 {
		t.Errorf("ofertas con las columnas nuevas vacías = %d; quiero 6", n)
	}
	if rotas := filasDe(t, b, "PRAGMA foreign_key_check"); len(rotas) != 0 {
		t.Errorf("claves foráneas rotas: %v", rotas)
	}

	// categoria_id: siempre en CATEGORIA y solo ahí.
	const conCat = `INSERT INTO oferta (titulo, tipo, estado, origen, precio_centavos, descuento_pb, margen_minimo_pb,
		vigencia_desde, vigencia_hasta, created_at, updated_at, categoria_id)
		VALUES ('x', ?, 'ACTIVA', 'MANUAL', ?, ?, 1500, ?, ?, ?, ?, ?)`
	for nombre, v := range map[string][]any{
		"categoría sin categoría":     {"CATEGORIA", nil, 1000, nil},
		"categoría inexistente":       {"CATEGORIA", nil, 1000, 99999},
		"de precio con categoría":     {"PRECIO", 100, nil, categoria},
		"por monto con categoría":     {"MONTO", nil, 1000, categoria},
		"categoría sin el porcentaje": {"CATEGORIA", nil, nil, categoria},
	} {
		if exec(t, b, conCat, v[0], v[1], v[2], ahora, luego, ahora, ahora, v[3]) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	porCategoria := debeAndar(t, b, conCat, "CATEGORIA", nil, 1000, ahora, luego, ahora, ahora, categoria)

	// oferta_participante: STRICT, de solo agregado, solo para CATEGORIA o MONTO.
	if n := contar(t, b, "SELECT strict FROM pragma_table_list WHERE name = 'oferta_participante'"); n != 1 {
		t.Errorf("oferta_participante no es STRICT")
	}
	const fila = `INSERT INTO oferta_participante (oferta_id, producto_id, participa, motivo, subio_costo,
		precio_centavos, costo_centavos, comision_pb, usuario_id, creado_en) VALUES (?, ?, ?, ?, ?, 100000, ?, 0, ?, ?)`
	agregar := func(oferta int64, participa int, motivo any, subio int, costo int64, quien any) int64 {
		t.Helper()
		return debeAndar(t, b, fila, oferta, prod, participa, motivo, subio, costo, quien, ahora)
	}
	primera := agregar(porCategoria, 1, nil, 0, 70000, nil)
	agregar(monto, 1, nil, 0, 70000, nil)
	for nombre, v := range map[string][]any{
		"en una de precio":     {precio, prod, 1, nil, 0, 1, nil},
		"en una por cantidad":  {cantidad, prod, 1, nil, 0, 1, nil},
		"en una escalera":      {escalera, prod, 1, nil, 0, 1, nil},
		"oferta inexistente":   {9999, prod, 1, nil, 0, 1, nil},
		"producto inexistente": {porCategoria, 9999, 1, nil, 0, 1, nil},
		"participa 2":          {porCategoria, prod, 2, nil, 0, 1, nil},
		"participa con motivo": {porCategoria, prod, 1, "SIN_COSTO", 0, 1, nil},
		"subió el costo 2":     {porCategoria, prod, 0, "SIN_COSTO", 2, 1, nil},
		"usuario inexistente":  {porCategoria, prod, 1, nil, 0, 1, 9999},
	} {
		if exec(t, b, fila, append(v, ahora)...) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}
	for nombre, q := range map[string]string{
		"cambiar una fila":    fmt.Sprintf("UPDATE oferta_participante SET participa = 0 WHERE id = %d", primera),
		"borrar una fila":     fmt.Sprintf("DELETE FROM oferta_participante WHERE id = %d", primera),
		"reemplazar una fila": fmt.Sprintf("INSERT OR REPLACE INTO oferta_participante SELECT * FROM oferta_participante WHERE id = %d", primera),
	} {
		if exec(t, b, q) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}

	// La vista da la última fila de cada producto, y «participo» si alguna vez entró.
	const vigente = `SELECT count(*) FROM oferta_participante_vigente WHERE oferta_id = ? AND producto_id = ?
		AND participa = ? AND participo = ? AND costo_centavos = ?`
	exigir := func(donde string, oferta int64, participa, participo int, costo int64) {
		t.Helper()
		if total := contar(t, b, "SELECT count(*) FROM oferta_participante_vigente WHERE oferta_id = ?", oferta); total != 1 {
			t.Errorf("%s: la vista tiene %d filas; quiero 1", donde, total)
		}
		if contar(t, b, vigente, oferta, prod, participa, participo, costo) != 1 {
			t.Errorf("%s: quiero participa %d, participo %d, costo %d", donde, participa, participo, costo)
		}
	}
	exigir("entró", porCategoria, 1, 1, 70000)
	agregar(porCategoria, 0, "NO_LLEGA_AL_MARGEN", 1, 85000, nil)
	exigir("salió", porCategoria, 0, 1, 85000)
	agregar(porCategoria, 1, nil, 0, 70001, usuario)
	exigir("volvió", porCategoria, 1, 1, 70001)
	otra := debeAndar(t, b, conCat, "CATEGORIA", nil, 2000, ahora, luego, ahora, ahora, categoria)
	agregar(otra, 0, "SIN_COSTO", 0, 1, nil)
	exigir("nunca entró", otra, 0, 0, 1)
	exigir("la otra oferta no cambia", porCategoria, 1, 1, 70001)
}
