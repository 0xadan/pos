// RF-93, 7.2 (T-DIS-23, tanda 2, ADR 0081, migración 0061_grupo_precio; el número es provisorio y por eso
// no está en los nombres): tabla grupo_precio (STRICT), columna producto.grupo_precio_id y los triggers que
// respaldan «solo NORMAL». Sin DELETE trigger: grupo_precio no es tabla de registro.
package migrations_test

import (
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

const insGrupo = `INSERT INTO grupo_precio (nombre, costo_centavos, precio_venta_centavos, costo_real, margen_pb, created_at, updated_at)
	VALUES (?, ?, ?, ?, ?, ?, ?)`

func grupoDePrueba(t *testing.T, b *db.Base, nombre string) int64 {
	t.Helper()
	return debeAndar(t, b, insGrupo, nombre, 180_000, 250_000, 1, 3889, ahora, ahora)
}

func pesableDePrueba(t *testing.T, b *db.Base) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, plu, precio_kg_centavos, precio_actualizado_en, activo, created_at, updated_at)
		SELECT 'Jamón cocido', id, 'PESABLE', 101, 1200000, ?, 1, ?, ? FROM categoria ORDER BY id LIMIT 1`, ahora, ahora, ahora)
}

func libreDePrueba(t *testing.T, b *db.Base) int64 {
	t.Helper()
	return debeAndar(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, codigo_generico, margen_estimado_pb, precio_actualizado_en, activo, created_at, updated_at)
		SELECT 'Varios', id, 'PRECIO_LIBRE', '07', 3000, ?, 1, ?, ? FROM categoria ORDER BY id LIMIT 1`, ahora, ahora, ahora)
}

// RF-93 7.2: la tabla existe, es STRICT, y la columna del producto es nullable (lo existente queda sin grupo).
func TestMigracionGrupoPrecio_TablaYColumna(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM pragma_table_list WHERE name = 'grupo_precio' AND strict = 1"); n != 1 {
		t.Fatal("grupo_precio no existe o no es STRICT")
	}
	for _, col := range []string{"id", "nombre", "costo_centavos", "precio_venta_centavos", "costo_real", "margen_pb", "created_at", "updated_at"} {
		if n := contar(t, b, "SELECT count(*) FROM pragma_table_info('grupo_precio') WHERE name = ?", col); n != 1 {
			t.Errorf("falta grupo_precio.%s", col)
		}
	}
	var tipo string
	var notnull int
	if err := b.Escritor().QueryRowContext(t.Context(),
		`SELECT type, "notnull" FROM pragma_table_info('producto') WHERE name = 'grupo_precio_id'`).Scan(&tipo, &notnull); err != nil {
		t.Fatalf("falta producto.grupo_precio_id: %v", err)
	}
	if tipo != "INTEGER" || notnull != 0 {
		t.Errorf("columna = %s notnull=%d; quiero INTEGER nullable", tipo, notnull)
	}
	id := productoDePrueba(t, b, "Coca-Cola 1,5 L")
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE id = ? AND grupo_precio_id IS NULL", id); n != 1 {
		t.Error("un producto nuevo no nació sin grupo")
	}
	if n := contar(t, b, "SELECT count(*) FROM pragma_index_list('producto') WHERE name = 'producto_grupo_precio'"); n != 1 {
		t.Error("falta el índice producto_grupo_precio")
	}
}

// RF-93 7.2: CHECKs del grupo; los nulos valen (grupo vacío) y el margen puede ser negativo hasta -10000.
func TestMigracionGrupoPrecio_Checks(t *testing.T) {
	b := abrir(t)
	debeAndar(t, b, insGrupo, "Vacío", nil, nil, 0, nil, ahora, ahora)
	debeAndar(t, b, insGrupo, "Con margen negativo", 200_000, 150_000, 1, -2500, ahora, ahora)
	debeAndar(t, b, insGrupo, "Margen mínimo", 100, 0, 1, -10_000, ahora, ahora)
	for _, c := range []struct {
		nombre string
		args   []any
	}{
		{"nombre vacío", []any{"", 1, 1, 1, 0, ahora, ahora}},
		{"nombre con espacios a los costados", []any{" Yogur ", 1, 1, 1, 0, ahora, ahora}},
		{"nombre de 61", []any{strings.Repeat("n", 61), 1, 1, 1, 0, ahora, ahora}},
		{"costo negativo", []any{"A", -1, 1, 1, 0, ahora, ahora}},
		{"precio negativo", []any{"B", 1, -1, 1, 0, ahora, ahora}},
		{"costo_real 2", []any{"C", 1, 1, 2, 0, ahora, ahora}},
		{"margen bajo -10000", []any{"D", 1, 1, 1, -10_001, ahora, ahora}},
		{"fecha mal", []any{"E", 1, 1, 1, 0, "ayer", ahora}},
		{"fecha de actualización mal", []any{"F", 1, 1, 1, 0, ahora, "hoy"}},
	} {
		if err := exec(t, b, insGrupo, c.args...); err == nil {
			t.Errorf("%s: aceptó la fila", c.nombre)
		}
	}
}

// RF-93 7.2: nombre único sin distinguir mayúsculas ni tildes; renombrar y borrar el vacío sí se puede.
func TestMigracionGrupoPrecio_NombreUnico(t *testing.T) {
	b := abrir(t)
	id := grupoDePrueba(t, b, "Yogur")
	for _, repetido := range []string{"Yogur", "yogur", "YOGUR", "YÓGUR", "yógur"} {
		if err := exec(t, b, insGrupo, repetido, 1, 1, 1, 0, ahora, ahora); err == nil {
			t.Errorf("aceptó el nombre repetido %q", repetido)
		}
	}
	// Mayúsculas con tilde: «Cuarto Árbol» contra «cuarto árbol».
	debeAndar(t, b, insGrupo, "Cuarto Árbol", 1, 1, 1, 0, ahora, ahora)
	for _, repetido := range []string{"cuarto árbol", "CUARTO ÁRBOL"} {
		if err := exec(t, b, insGrupo, repetido, 1, 1, 1, 0, ahora, ahora); err == nil {
			t.Errorf("aceptó el nombre repetido %q", repetido)
		}
	}
	if err := exec(t, b, "UPDATE grupo_precio SET nombre = 'Yogur Ser', updated_at = ? WHERE id = ?", luego, id); err != nil {
		t.Errorf("renombrar: %v", err)
	}
	if err := exec(t, b, insGrupo, "Yogur", 1, 1, 1, 0, ahora, ahora); err != nil {
		t.Errorf("el nombre liberado por el renombre tiene que quedar libre: %v", err)
	}
	if err := exec(t, b, "DELETE FROM grupo_precio WHERE id = ?", id); err != nil {
		t.Errorf("borrar un grupo vacío: %v (no es tabla de registro)", err)
	}
}

// RF-93 7.2: la FK impide apuntar a un grupo que no existe y borrar un grupo con productos.
func TestMigracionGrupoPrecio_ClaveForanea(t *testing.T) {
	b := abrir(t)
	p := productoDePrueba(t, b, "Coca-Cola 1,5 L")
	if err := exec(t, b, "UPDATE producto SET grupo_precio_id = 9999 WHERE id = ?", p); err == nil {
		t.Error("aceptó un grupo inexistente")
	}
	g := grupoDePrueba(t, b, "Coca-Cola 1,5 L")
	if err := exec(t, b, "UPDATE producto SET grupo_precio_id = ? WHERE id = ?", g, p); err != nil {
		t.Fatalf("sumar al grupo: %v", err)
	}
	if err := exec(t, b, "DELETE FROM grupo_precio WHERE id = ?", g); err == nil {
		t.Error("borró un grupo que tiene productos")
	}
	if err := exec(t, b, "UPDATE producto SET grupo_precio_id = NULL WHERE id = ?", p); err != nil {
		t.Errorf("sacar del grupo: %v", err)
	}
}

// RF-93 7.2: respaldo en la base de «solo NORMAL» en el alta y en la modificación.
func TestMigracionGrupoPrecio_TriggersSoloNormal(t *testing.T) {
	b := abrir(t)
	g := grupoDePrueba(t, b, "Coca-Cola 1,5 L")
	normal := productoDePrueba(t, b, "Coca-Cola 1,5 L")
	pesable := pesableDePrueba(t, b)
	libre := libreDePrueba(t, b)

	if err := exec(t, b, "UPDATE producto SET grupo_precio_id = ? WHERE id = ?", g, normal); err != nil {
		t.Fatalf("un NORMAL entra al grupo: %v", err)
	}
	for nombre, id := range map[string]int64{"PESABLE": pesable, "PRECIO_LIBRE": libre} {
		if err := exec(t, b, "UPDATE producto SET grupo_precio_id = ? WHERE id = ?", g, id); err == nil {
			t.Errorf("UPDATE: un %s entró al grupo", nombre)
		}
	}
	// Alta directa con grupo.
	if err := exec(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, plu, precio_kg_centavos, grupo_precio_id, precio_actualizado_en, activo, created_at, updated_at)
		SELECT 'Queso', id, 'PESABLE', 102, 100, ?, ?, 1, ?, ? FROM categoria ORDER BY id LIMIT 1`, g, ahora, ahora, ahora); err == nil {
		t.Error("INSERT: un PESABLE nació con grupo")
	}
	if err := exec(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, codigo_generico, margen_estimado_pb, grupo_precio_id, precio_actualizado_en, activo, created_at, updated_at)
		SELECT 'Varios 2', id, 'PRECIO_LIBRE', '08', 3000, ?, ?, 1, ?, ? FROM categoria ORDER BY id LIMIT 1`, g, ahora, ahora, ahora); err == nil {
		t.Error("INSERT: un PRECIO_LIBRE nació con grupo")
	}
	if err := exec(t, b, `INSERT INTO producto (nombre, categoria_id, tipo, precio_venta_centavos, grupo_precio_id, precio_actualizado_en, activo, created_at, updated_at)
		SELECT 'Coca Zero 1,5 L', id, 'NORMAL', 250000, ?, ?, 1, ?, ? FROM categoria ORDER BY id LIMIT 1`, g, ahora, ahora, ahora); err != nil {
		t.Errorf("INSERT: un NORMAL con grupo: %v", err)
	}
	// Un agrupado no cambia de tipo (el CHECK de 0002 ya exige plu y precio/kg; el trigger lo respalda).
	if err := exec(t, b, "UPDATE producto SET tipo = 'PESABLE', plu = 150, precio_kg_centavos = 100, precio_venta_centavos = NULL WHERE id = ?", normal); err == nil {
		t.Error("UPDATE: un agrupado pasó a PESABLE")
	}
	if n := contar(t, b, "SELECT count(*) FROM producto WHERE grupo_precio_id = ?", g); n != 2 {
		t.Errorf("productos en el grupo = %d; quiero 2", n)
	}
}

// RF-93 7.2 P7: el nombre único trata É, Í, Ü y Ñ como el índice de modelo_cartel_nombre_activo: lower() de SQLite
// es solo ASCII, así que las mayúsculas con tilde se bajan a mano. Á É Í Ó Ú se igualan a su minúscula Y a la
// letra sin tilde (como «YÓGUR» = «yogur»); Ñ y Ü se igualan solo a su minúscula (no a «n» ni «u»).
func TestMigracionGrupoPrecio_NombreUnico_Tildes_P7(t *testing.T) {
	b := abrir(t)
	debeAndar(t, b, insGrupo, "Éclair", 1, 1, 1, 0, ahora, ahora)
	debeAndar(t, b, insGrupo, "Íntimo", 1, 1, 1, 0, ahora, ahora)
	debeAndar(t, b, insGrupo, "Pingüino", 1, 1, 1, 0, ahora, ahora)
	debeAndar(t, b, insGrupo, "Año", 1, 1, 1, 0, ahora, ahora)
	for _, repetido := range []string{"éclair", "ÉCLAIR", "eclair", "Eclair", "íntimo", "ÍNTIMO", "intimo", "Intimo",
		"pingüino", "PINGÜINO", "año", "AÑO"} {
		if err := exec(t, b, insGrupo, repetido, 1, 1, 1, 0, ahora, ahora); err == nil {
			t.Errorf("aceptó el nombre repetido %q", repetido)
		}
	}
	// Ñ y Ü no se igualan a n ni u: son letras distintas («año» no es «ano»).
	for _, distinto := range []string{"Ano", "Pinguino"} {
		if err := exec(t, b, insGrupo, distinto, 1, 1, 1, 0, ahora, ahora); err != nil {
			t.Errorf("rechazó %q, que es otro nombre: %v", distinto, err)
		}
	}
}

// RF-93 7.2 B4: el id de grupo no se reutiliza tras borrar (la auditoría apuntaría al grupo nuevo).
func TestMigracionGrupoPrecio_IdNoSeReutiliza_B4(t *testing.T) {
	b := abrir(t)
	primero := grupoDePrueba(t, b, "Yogur")
	segundo := grupoDePrueba(t, b, "Leche")
	if err := exec(t, b, "DELETE FROM grupo_precio WHERE id = ?", segundo); err != nil {
		t.Fatal(err)
	}
	tercero := grupoDePrueba(t, b, "Queso")
	if tercero <= segundo || tercero == primero {
		t.Errorf("id nuevo = %d tras borrar el %d; quiero uno mayor (AUTOINCREMENT)", tercero, segundo)
	}
}
