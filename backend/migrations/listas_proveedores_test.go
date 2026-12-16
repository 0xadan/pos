// RF-17, RN-24, CU-03 (T-PC6-01, migración 0048): lectura_lista, lectura_lista_resultado,
// lista_proveedor_carga y lista_proveedor_item (tablas fuera de 7.2: ADR de la tarea). STRICT y de solo agregado.
package migrations_test

import (
	"strings"
	"testing"
)

const insLectLista = `INSERT INTO lectura_lista
	(lista_token, proveedor_id, usuario_id, dispositivo_id, sha256_archivo, mime_type, modelo, fecha_hora, created_at)
	VALUES (?, ?, ?, ?, ?, ?, 'gemini-3.5-flash-lite', ?, ?)`

const insResLista = `INSERT INTO lectura_lista_resultado (lectura_id, codigo, lineas, descartadas, created_at)
	VALUES (?, ?, ?, ?, ?)`

const insCargaLista = `INSERT INTO lista_proveedor_carga
	(lista_token, clave_solicitud, hash_solicitud, proveedor_id, usuario_id, dispositivo_id, vigencia_desde, items_guardados, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

const insItemLista = `INSERT INTO lista_proveedor_item
	(carga_id, proveedor_id, producto_id, codigo_proveedor, descripcion, unidades_por_pack, precio_costo_centavos,
	 vigencia_desde, confianza_pb, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

func TestMigracion_ListasProveedores_StrictYSoloAgregado(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 48 AND nombre = '0048_listas_proveedores.sql'"); n != 1 {
		t.Fatal("falta 0048_listas_proveedores.sql")
	}
	tablas := []string{"lectura_lista", "lectura_lista_resultado", "lista_proveedor_carga", "lista_proveedor_item"}
	for _, tabla := range tablas {
		if n := contar(t, b, `SELECT count(*) FROM pragma_table_list WHERE schema = 'main' AND name = ? AND strict = 1`, tabla); n != 1 {
			t.Errorf("la tabla %s tiene que ser STRICT", tabla)
		}
	}
	if n := contar(t, b, `SELECT count(*) FROM pragma_table_info('lista_proveedor_carga') WHERE name = 'archivo_path'`); n != 0 {
		t.Error("lista_proveedor_carga no lleva archivo_path")
	}

	prov := nuevoProveedor(t, b, "Corredor Norte")
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	prod, err := insertarProducto(t, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	prod2, err := insertarProducto(t, b, map[string]any{"nombre": "Azúcar 1 kg"})
	if err != nil {
		t.Fatal(err)
	}
	hash := strings.Repeat("cd", 32)

	// lectura_lista
	l := debeAndar(t, b, insLectLista, "tok-1", prov, usuario, caja, sha64, "application/pdf", ahora, ahora)
	for nombre, args := range map[string][]any{
		"token repetido":  {"tok-1", prov, usuario, caja, sha64, "image/png", ahora, ahora},
		"token vacío":     {"", prov, usuario, caja, sha64, "image/png", ahora, ahora},
		"mime inventado":  {"tok-2", prov, usuario, caja, sha64, "text/html", ahora, ahora},
		"sha corto":       {"tok-3", prov, usuario, caja, "abc", "image/png", ahora, ahora},
		"proveedor falta": {"tok-4", 9999, usuario, caja, sha64, "image/png", ahora, ahora},
		"fecha mala":      {"tok-5", prov, usuario, caja, sha64, "image/png", "2026-11-29", ahora},
	} {
		if err := exec(t, b, insLectLista, args...); err == nil {
			t.Errorf("lectura_lista, %s: se aceptó", nombre)
		}
	}
	debeAndar(t, b, insResLista, l, "ok", 12, 0, ahora)
	for nombre, args := range map[string][]any{
		"dos resultados":   {l, "ok", 1, 0, ahora},
		"líneas negativas": {l + 1, "ok", -1, 0, ahora},
	} {
		if err := exec(t, b, insResLista, args...); err == nil {
			t.Errorf("lectura_lista_resultado, %s: se aceptó", nombre)
		}
	}

	// lista_proveedor_carga
	c := debeAndar(t, b, insCargaLista, "tok-1", "clave-1", hash, prov, usuario, caja, "2026-11-29", 1, ahora)
	for nombre, args := range map[string][]any{
		"token repetido":        {"tok-1", "clave-2", hash, prov, usuario, caja, "2026-11-29", 1, ahora},
		"clave repetida":        {"tok-2", "clave-1", hash, prov, usuario, caja, "2026-11-29", 1, ahora},
		"clave vacía":           {"tok-2", "", hash, prov, usuario, caja, "2026-11-29", 1, ahora},
		"hash corto":            {"tok-2", "clave-2", "abc", prov, usuario, caja, "2026-11-29", 1, ahora},
		"vigencia con hora":     {"tok-2", "clave-2", hash, prov, usuario, caja, ahora, 1, ahora},
		"sin ítems":             {"tok-2", "clave-2", hash, prov, usuario, caja, "2026-11-29", 0, ahora},
		"proveedor inexistente": {"tok-2", "clave-2", hash, 9999, usuario, caja, "2026-11-29", 1, ahora},
	} {
		if err := exec(t, b, insCargaLista, args...); err == nil {
			t.Errorf("lista_proveedor_carga, %s: se aceptó", nombre)
		}
	}

	// lista_proveedor_item
	i := debeAndar(t, b, insItemLista, c, prov, prod, "A-1", "Yerba x12", 12, 3_840_000, "2026-11-29", 9500, ahora)
	for nombre, args := range map[string][]any{
		"producto repetido en la carga": {c, prov, prod, "A-1", "Yerba", 12, 100, "2026-11-29", 9500, ahora},
		"pack cero":                     {c, prov, prod2, "", "Yerba", 0, 100, "2026-11-29", 9500, ahora},
		"pack enorme":                   {c, prov, prod2, "", "Yerba", 10000, 100, "2026-11-29", 9500, ahora},
		"costo cero":                    {c, prov, prod2, "", "Yerba", 1, 0, "2026-11-29", 9500, ahora},
		"descripción vacía":             {c, prov, prod2, "", "", 1, 100, "2026-11-29", 9500, ahora},
		"confianza > 10000":             {c, prov, prod2, "", "Yerba", 1, 100, "2026-11-29", 10001, ahora},
		"carga inexistente":             {9999, prov, prod2, "", "Yerba", 1, 100, "2026-11-29", 9500, ahora},
		"producto inexistente":          {c, prov, 9999, "", "Yerba", 1, 100, "2026-11-29", 9500, ahora},
		"código largo":                  {c, prov, prod2, strings.Repeat("a", 65), "Yerba", 1, 100, "2026-11-29", 9500, ahora},
	} {
		if err := exec(t, b, insItemLista, args...); err == nil {
			t.Errorf("lista_proveedor_item, %s: se aceptó", nombre)
		}
	}
	if n := contar(t, b, `SELECT count(*) FROM sqlite_master WHERE type = 'index' AND tbl_name = 'lista_proveedor_item'
		AND sql LIKE '%producto_id, proveedor_id, vigencia_desde DESC, id DESC%'`); n != 1 {
		t.Errorf("índice de última cotización = %d; quiero 1", n)
	}

	// Solo agregado: sin UPDATE, DELETE ni REPLACE.
	for nombre, q := range map[string]string{
		"update lectura":            "UPDATE lectura_lista SET modelo = 'otro'",
		"delete lectura":            "DELETE FROM lectura_lista",
		"update resultado":          "UPDATE lectura_lista_resultado SET lineas = 99",
		"delete resultado":          "DELETE FROM lectura_lista_resultado",
		"update carga":              "UPDATE lista_proveedor_carga SET items_guardados = 5",
		"delete carga":              "DELETE FROM lista_proveedor_carga",
		"update ítem":               "UPDATE lista_proveedor_item SET precio_costo_centavos = 1",
		"delete ítem":               "DELETE FROM lista_proveedor_item",
		"replace lectura":           `REPLACE INTO lectura_lista (id, lista_token, proveedor_id, usuario_id, dispositivo_id, sha256_archivo, mime_type, modelo, fecha_hora, created_at) SELECT id, lista_token, proveedor_id, usuario_id, dispositivo_id, sha256_archivo, mime_type, 'x', fecha_hora, created_at FROM lectura_lista`,
		"replace carga por clave":   `REPLACE INTO lista_proveedor_carga (lista_token, clave_solicitud, hash_solicitud, proveedor_id, usuario_id, dispositivo_id, vigencia_desde, items_guardados, created_at) SELECT 'otro', clave_solicitud, hash_solicitud, proveedor_id, usuario_id, dispositivo_id, vigencia_desde, items_guardados, created_at FROM lista_proveedor_carga`,
		"replace ítem por producto": `REPLACE INTO lista_proveedor_item (carga_id, proveedor_id, producto_id, descripcion, precio_costo_centavos, vigencia_desde, confianza_pb, created_at) SELECT carga_id, proveedor_id, producto_id, descripcion, 1, vigencia_desde, confianza_pb, created_at FROM lista_proveedor_item`,
	} {
		if err := exec(t, b, q); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM lista_proveedor_item WHERE id = ? AND precio_costo_centavos = 3840000", i); n != 1 {
		t.Error("el ítem cambió")
	}
	if n := contar(t, b, "SELECT count(*) FROM lista_proveedor_carga WHERE lista_token = 'tok-1' AND items_guardados = 1"); n != 1 {
		t.Error("la carga cambió")
	}
}
