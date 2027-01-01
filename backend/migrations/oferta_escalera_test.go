// T-NUE-158 (tanda 2), migración 0148: «oferta» se rehace por el CHECK de tipo sin perder filas, referencias, triggers
// ni índices, y nace oferta_escalon. RF-14, documento maestro 7.2.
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

// filasDe devuelve cada fila como «columna=valor», ordenadas por columna, para comparar antes y después.
func filasDe(t *testing.T, b *db.Base, consulta string) []string {
	t.Helper()
	rows, err := b.Escritor().QueryContext(t.Context(), consulta)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var filas []string
	for rows.Next() {
		valores := make([]any, len(cols))
		punteros := make([]any, len(cols))
		for i := range valores {
			punteros[i] = &valores[i]
		}
		if err := rows.Scan(punteros...); err != nil {
			t.Fatal(err)
		}
		campos := make([]string, len(cols))
		for i, c := range cols {
			campos[i] = fmt.Sprintf("%s=%#v", c, valores[i])
		}
		slices.Sort(campos)
		filas = append(filas, strings.Join(campos, " "))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return filas
}

// RF-14, 7.2: desde la 0147 con una oferta de cada tipo y todo lo que las referencia.
func TestMigracion0148_OfertaEscalera(t *testing.T) {
	previas := fstest.MapFS{}
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range nombres {
		if nombre >= "0148" {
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

	usuario, disp := nuevoUsuario(t, b), cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, disp, 0, ahora)
	prod, rubro := productoNormalDePrueba(t, b)
	venta := nuevaVenta(t, b, 1, turno, usuario, disp, "EnCurso")
	grupo := debeAndar(t, b, `INSERT INTO grupo_precio (nombre, created_at, updated_at) VALUES ('Gaseosas', ?, ?)`, ahora, ahora)

	const alta = `INSERT INTO oferta (titulo, tipo, estado, origen, precio_centavos, cantidad_minima, descuento_centavos,
		descuento_pb, margen_minimo_pb, vigencia_desde, vigencia_hasta, publicada_en, imagen_path, created_at, updated_at,
		deleted_at, dias_semana, grupo_precio_id, armada_por_usuario_id, clave_solicitud, huella_solicitud, bajo_piso_autorizada)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	oferta := func(titulo, tipo, estado string, precio, cantidad, descuento, pb, grupoID any) int64 {
		return debeAndar(t, b, alta, titulo, tipo, estado, "MANUAL", precio, cantidad, descuento, pb, 1500, ahora, luego,
			nil, nil, ahora, ahora, nil, 0, grupoID, nil, nil, nil, 0)
	}
	// La primera lleva todas las columnas opcionales cargadas.
	precio := debeAndar(t, b, alta, "Yerba a $1.650", "PRECIO", "ACTIVA", "SUGERIDA", 165000, nil, nil, nil, 1200, ahora, luego,
		luego, "ofertas/yerba.png", ahora, luego, nil, 62, grupo, usuario, "clave-0148", huella('a'), 1)
	cantidad := oferta("2 x $3.500", "CANTIDAD", "ACTIVA", 350000, 2, nil, nil, nil)
	combo := oferta("Combo", "COMBO", "BORRADOR", 300000, nil, nil, nil, nil)
	cruzadaPesos := oferta("Cruzada en pesos", "CRUZADA", "ACTIVA", nil, nil, 40000, nil, nil)
	oferta("Cruzada en porciento", "CRUZADA", "FINALIZADA", nil, nil, nil, 1000, nil)
	debeAndar(t, b, "UPDATE oferta SET deleted_at = ? WHERE id = ?", luego, combo)

	debeAndar(t, b, "INSERT INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol) VALUES (?, ?, 1000, 'ITEM')", cantidad, prod)
	debeAndar(t, b, `INSERT INTO oferta_aviso (oferta_id, venta_id, mostrado_en, aceptado, usuario_id, created_at)
		VALUES (?, ?, ?, 1, ?, ?)`, cruzadaPesos, venta, ahora, usuario, ahora)
	debeAndar(t, b, "INSERT INTO oferta_cartel (oferta_id, impreso_en, sacado_en, sacado_por) VALUES (?, ?, NULL, NULL)", precio, ahora)
	debeAndar(t, b, insCartel, cantidad, "0123456789abcdef", "Cartel", 1, 100, huella('b'), []byte{1}, "PENDIENTE", nil, nil, ahora, ahora)
	debeAndar(t, b, `INSERT INTO oferta_apagada (oferta_id, motivo, costo_centavos, precio_centavos, apagada_en)
		VALUES (?, 'SUBIO_COSTO', 170000, 165000, ?)`, precio, ahora)
	const linea = `INSERT INTO item_venta (venta_id, producto_id, rubro_id, oferta_id, tipo, descripcion,
		cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos,
		costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, ?, ?, ?, 'PRODUCTO', 'Yogur', 2000, 1, 200000, 400000, 100000, 0, 0, ?)`
	debeAndar(t, b, linea, venta, prod, rubro, cantidad, ahora)

	consultas := []string{
		"SELECT * FROM oferta ORDER BY id", "SELECT * FROM oferta_item ORDER BY oferta_id, producto_id",
		"SELECT * FROM oferta_aviso ORDER BY id", "SELECT * FROM oferta_cartel ORDER BY oferta_id",
		"SELECT * FROM cola_cartel ORDER BY id", "SELECT * FROM oferta_apagada ORDER BY id",
		"SELECT * FROM item_venta ORDER BY id",
	}
	antes := map[string][]string{}
	for _, q := range consultas {
		antes[q] = filasDe(t, b, q)
		if len(antes[q]) == 0 {
			t.Fatalf("sin filas para comparar: %s", q)
		}
	}
	// Triggers e índices: los de «oferta» y los de las tablas que la referencian.
	const objetos = `SELECT type, name, tbl_name FROM sqlite_master WHERE type IN ('trigger', 'index')
		AND tbl_name IN ('oferta', 'oferta_item', 'oferta_aviso', 'oferta_cartel', 'oferta_apagada', 'cola_cartel', 'item_venta')
		ORDER BY name`
	objetosAntes := filasDe(t, b, objetos)
	const deOferta = "SELECT count(*) FROM sqlite_master WHERE tbl_name = 'oferta' AND type = ? AND sql IS NOT NULL"
	if tr, ix := contar(t, b, deOferta, "trigger"), contar(t, b, deOferta, "index"); tr != 5 || ix != 3 {
		t.Fatalf("en la 0147 «oferta» tiene %d triggers y %d índices; la prueba espera 5 y 3", tr, ix)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err = db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatalf("migrar: %v", err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	for _, q := range consultas {
		if despues := filasDe(t, b, q); !slices.Equal(antes[q], despues) {
			t.Errorf("%s cambió:\nantes   %v\ndespués %v", q, antes[q], despues)
		}
	}
	if despues := filasDe(t, b, objetos); !slices.Equal(objetosAntes, despues) {
		t.Errorf("triggers e índices:\nantes   %v\ndespués %v", objetosAntes, despues)
	}
	if rotas := filasDe(t, b, "PRAGMA foreign_key_check"); len(rotas) != 0 {
		t.Errorf("claves foráneas rotas: %v", rotas)
	}
	if n := contar(t, b, "SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name LIKE 'oferta%0148%'"); n != 0 {
		t.Errorf("quedó la copia auxiliar")
	}
	// Los triggers siguen andando y las referencias siguen exigiéndose.
	for nombre, q := range map[string]string{
		"borrar una oferta":        fmt.Sprintf("DELETE FROM oferta WHERE id = %d", precio),
		"volver de activa":         fmt.Sprintf("UPDATE oferta SET estado = 'BORRADOR' WHERE id = %d", precio),
		"cambiar el origen":        fmt.Sprintf("UPDATE oferta SET origen = 'MANUAL' WHERE id = %d", precio),
		"ítem de oferta que no es": fmt.Sprintf("INSERT INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol) VALUES (9999, %d, 1000, 'ITEM')", prod),
	} {
		if exec(t, b, q) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}

	// El CHECK de tipo acepta los siete de 7.2.
	escalera := oferta("Escalera", "ESCALERA", "ACTIVA", nil, nil, nil, nil, nil)
	oferta("Escalera de grupo", "ESCALERA", "ACTIVA", nil, nil, nil, nil, grupo)
	oferta("Por categoría", "CATEGORIA", "BORRADOR", nil, nil, nil, 1000, nil)
	oferta("Por monto", "MONTO", "BORRADOR", nil, nil, nil, 9999, nil)
	for nombre, v := range map[string]struct {
		tipo                                string
		precio, cantidad, desc, pb, grupoID any
	}{
		"tipo desconocido":           {tipo: "SORTEO"},
		"escalera con precio":        {tipo: "ESCALERA", precio: 100},
		"escalera con cantidad":      {tipo: "ESCALERA", cantidad: 2},
		"escalera con descuento":     {tipo: "ESCALERA", desc: 100},
		"escalera con porcentaje":    {tipo: "ESCALERA", pb: 100},
		"categoría sin porcentaje":   {tipo: "CATEGORIA"},
		"categoría al 100 %":         {tipo: "CATEGORIA", pb: 10000},
		"categoría con precio":       {tipo: "CATEGORIA", precio: 100, pb: 100},
		"categoría con pesos":        {tipo: "CATEGORIA", desc: 100},
		"monto con 0 %":              {tipo: "MONTO", pb: 0},
		"monto con precio":           {tipo: "MONTO", precio: 100, pb: 100},
		"categoría con grupo":        {tipo: "CATEGORIA", pb: 100, grupoID: grupo},
		"combo con grupo":            {tipo: "COMBO", precio: 100, grupoID: grupo},
		"precio sin precio (sigue)":  {tipo: "PRECIO"},
		"cruzada sin nada (sigue)":   {tipo: "CRUZADA"},
		"cantidad de uno (sigue)":    {tipo: "CANTIDAD", precio: 100, cantidad: 1},
		"precio con cantidad, sigue": {tipo: "PRECIO", precio: 100, cantidad: 2},
	} {
		if exec(t, b, alta, nombre, v.tipo, "BORRADOR", "MANUAL", v.precio, v.cantidad, v.desc, v.pb, 1500, ahora, luego,
			nil, nil, ahora, ahora, nil, 0, v.grupoID, nil, nil, nil, 0) == nil {
			t.Errorf("%s: la base lo aceptó", nombre)
		}
	}

	// oferta_escalon: STRICT, CHECK, clave por cantidad, máximo 3 y solo en una ESCALERA. Se borran al editar.
	if n := contar(t, b, "SELECT strict FROM pragma_table_list WHERE name = 'oferta_escalon'"); n != 1 {
		t.Errorf("oferta_escalon no es STRICT")
	}
	const esc = "INSERT INTO oferta_escalon (oferta_id, cantidad_desde, precio_centavos) VALUES (?, ?, ?)"
	for nombre, v := range map[string][]any{
		"desde 1": {escalera, 1, 100}, "desde 100.001": {escalera, 100001, 100}, "precio $0": {escalera, 2, 0},
		"sin precio": {escalera, 2, nil}, "oferta inexistente": {9999, 2, 100}, "en una de precio": {precio, 2, 100},
		"en una por cantidad": {cantidad, 2, 100},
	} {
		if exec(t, b, esc, v...) == nil {
			t.Errorf("escalón %s: la base lo aceptó", nombre)
		}
	}
	debeAndar(t, b, esc, escalera, 2, 175000)
	if exec(t, b, esc, escalera, 2, 170000) == nil {
		t.Error("dos escalones desde la misma cantidad")
	}
	debeAndar(t, b, esc, escalera, 3, 165000)
	debeAndar(t, b, esc, escalera, 100000, 149000)
	if exec(t, b, esc, escalera, 10, 150000) == nil {
		t.Error("la base aceptó un cuarto escalón")
	}
	debeAndar(t, b, "DELETE FROM oferta_escalon WHERE oferta_id = ?", escalera)
	debeAndar(t, b, esc, escalera, 6, 149000)
}
