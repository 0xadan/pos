// RN-24 RF-41 7.2 (tablas fuera del maestro: propuesta 0038, ADR 0057) @PC-5 T-PC5-09 dec. 16 y 18:
// migración 0044_lectura_boleta.sql, solo hacia adelante.
//
// NOTA PARA dev-backend: el runner exige numeración sin huecos y esta rama llega hasta 0039; la 0044
// está reservada (reservar.py) y estas pruebas quedan rojas hasta que 0040-0043 entren a la rama (merge).
//
// Contrato fijado (STRICT, fechas con db.Fecha):
//
//	lectura_boleta (id, boleta_token TEXT UNIQUE NOT NULL, proveedor_id → proveedor, usuario_id → usuario,
//	  dispositivo_id → dispositivo, sha256_imagen TEXT NOT NULL (64 hex), funcion TEXT NOT NULL,
//	  modelo TEXT NOT NULL, fecha_hora, created_at)
//	lectura_boleta_resultado (lectura_id PK → lectura_boleta, codigo TEXT NOT NULL, lineas INTEGER >= 0,
//	  descartadas INTEGER >= 0, created_at)
//	las dos de solo agregado (sin UPDATE, DELETE ni REPLACE);
//	CREATE UNIQUE INDEX compra_archivo_unico ON compra (archivo_path) WHERE archivo_path IS NOT NULL.
package migrations_test

import (
	"strings"
	"testing"
)

const insLectura = `INSERT INTO lectura_boleta
	(boleta_token, proveedor_id, usuario_id, dispositivo_id, sha256_imagen, funcion, modelo, fecha_hora, created_at)
	VALUES (?, ?, ?, ?, ?, 'LeerBoleta', 'gemini-3.5-flash-lite', ?, ?)`

const insResultadoLectura = `INSERT INTO lectura_boleta_resultado (lectura_id, codigo, lineas, descartadas, created_at)
	VALUES (?, ?, ?, ?, ?)`

var sha64 = strings.Repeat("ab", 32)

// dec. 18: 0044 aplicada, tablas STRICT y vacías.
func TestMigracion0044_Esquema(t *testing.T) {
	b := abrir(t)
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 44 AND nombre = '0044_lectura_boleta.sql'"); n != 1 {
		t.Fatal("falta 0044_lectura_boleta.sql en schema_migraciones")
	}
	for _, tabla := range []string{"lectura_boleta", "lectura_boleta_resultado"} {
		if n := contar(t, b, `SELECT count(*) FROM pragma_table_list WHERE schema = 'main' AND name = ? AND strict = 1`, tabla); n != 1 {
			t.Errorf("la tabla %s tiene que ser STRICT", tabla)
		}
		if n := contar(t, b, "SELECT count(*) FROM "+tabla); n != 0 {
			t.Errorf("%s nació con %d filas; quiero 0", tabla, n)
		}
	}
}

// dec. 18: token único, FK a proveedor/usuario/dispositivo, un resultado por lectura, contadores >= 0.
func TestMigracion0044_Restricciones(t *testing.T) {
	b := abrir(t)
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	l := debeAndar(t, b, insLectura, "11111111-1111-4111-8111-111111111111", prov, usuario, caja, sha64, ahora, ahora)

	if err := exec(t, b, insLectura, "11111111-1111-4111-8111-111111111111", prov, usuario, caja, sha64, ahora, ahora); err == nil {
		t.Error("aceptó el mismo boleta_token dos veces")
	}
	for nombre, args := range map[string][]any{
		"proveedor inexistente":   {"t-2", 9999, usuario, caja, sha64, ahora, ahora},
		"usuario inexistente":     {"t-3", prov, 9999, caja, sha64, ahora, ahora},
		"dispositivo inexistente": {"t-4", prov, usuario, 9999, sha64, ahora, ahora},
		"token vacío":             {"", prov, usuario, caja, sha64, ahora, ahora},
	} {
		if err := exec(t, b, insLectura, args...); err == nil {
			t.Errorf("%s: se aceptó la fila", nombre)
		}
	}

	debeAndar(t, b, insResultadoLectura, l, "ok", 12, 0, ahora)
	if err := exec(t, b, insResultadoLectura, l, "ok", 1, 0, ahora); err == nil {
		t.Error("aceptó dos resultados para la misma lectura")
	}
	if err := exec(t, b, insResultadoLectura, 9999, "ok", 1, 0, ahora); err == nil {
		t.Error("aceptó un resultado de una lectura inexistente")
	}
	l2 := debeAndar(t, b, insLectura, "t-5", prov, usuario, caja, sha64, ahora, ahora)
	for nombre, args := range map[string][]any{
		"líneas negativas":      {l2, "ok", -1, 0, ahora},
		"descartadas negativas": {l2, "ok", 0, -1, ahora},
		"código vacío":          {l2, "", 0, 0, ahora},
	} {
		if err := exec(t, b, insResultadoLectura, args...); err == nil {
			t.Errorf("%s: se aceptó la fila", nombre)
		}
	}
}

// dec. 18, RN-24: las dos tablas son de solo agregado (UPDATE, DELETE y REPLACE se rechazan).
func TestMigracion0044_SoloAgregado(t *testing.T) {
	b := abrir(t)
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	l := debeAndar(t, b, insLectura, "t-1", prov, usuario, caja, sha64, ahora, ahora)
	debeAndar(t, b, insResultadoLectura, l, "ok", 3, 1, ahora)

	for nombre, q := range map[string]string{
		"update lectura":   "UPDATE lectura_boleta SET modelo = 'otro'",
		"delete lectura":   "DELETE FROM lectura_boleta",
		"update resultado": "UPDATE lectura_boleta_resultado SET lineas = 99",
		"delete resultado": "DELETE FROM lectura_boleta_resultado",
		"replace lectura": `REPLACE INTO lectura_boleta (id, boleta_token, proveedor_id, usuario_id, dispositivo_id,
			sha256_imagen, funcion, modelo, fecha_hora, created_at)
			SELECT id, boleta_token, proveedor_id, usuario_id, dispositivo_id, sha256_imagen, funcion, 'otro', fecha_hora, created_at
			FROM lectura_boleta`,
		"replace lectura por token": `REPLACE INTO lectura_boleta (boleta_token, proveedor_id, usuario_id, dispositivo_id,
			sha256_imagen, funcion, modelo, fecha_hora, created_at)
			SELECT boleta_token, proveedor_id, usuario_id, dispositivo_id, sha256_imagen, funcion, 'otro', fecha_hora, created_at
			FROM lectura_boleta`,
		"replace resultado": `REPLACE INTO lectura_boleta_resultado (lectura_id, codigo, lineas, descartadas, created_at)
			SELECT lectura_id, codigo, 99, descartadas, created_at FROM lectura_boleta_resultado`,
	} {
		if err := exec(t, b, q); err == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	if n := contar(t, b, "SELECT count(*) FROM lectura_boleta WHERE modelo = 'gemini-3.5-flash-lite'"); n != 1 {
		t.Error("la lectura cambió")
	}
	if n := contar(t, b, "SELECT count(*) FROM lectura_boleta_resultado WHERE lineas = 3 AND descartadas = 1"); n != 1 {
		t.Error("el resultado cambió")
	}
}

// dec. 16: índice único parcial sobre compra.archivo_path: los NULL se repiten, un archivo no.
func TestMigracion0044_IndiceArchivoUnico(t *testing.T) {
	b := abrir(t)
	prov := nuevoProveedor(t, b, "Distribuidora Sur")
	usuario := nuevoUsuario(t, b)

	if n := contar(t, b, `SELECT count(*) FROM sqlite_master WHERE type = 'index' AND name = 'compra_archivo_unico'
		AND tbl_name = 'compra' AND sql LIKE '%UNIQUE%' AND sql LIKE '%WHERE%'`); n != 1 {
		t.Fatalf("índice único parcial compra_archivo_unico = %d; quiero 1", n)
	}
	debeAndar(t, b, insCompra, prov, usuario, "2026-12-07", nil, 100, "MANUAL", nil, "m-1", ahora)
	debeAndar(t, b, insCompra, prov, usuario, "2026-12-07", nil, 100, "MANUAL", nil, "m-2", ahora)
	debeAndar(t, b, insCompra, prov, usuario, "2026-12-07", nil, 100, "BOLETA_IA", "boletas/aaa.jpg", "b-1", ahora)
	if err := exec(t, b, insCompra, prov, usuario, "2026-12-07", nil, 100, "BOLETA_IA", "boletas/aaa.jpg", "b-2", ahora); err == nil {
		t.Error("aceptó dos compras con el mismo archivo_path")
	}
	debeAndar(t, b, insCompra, prov, usuario, "2026-12-07", nil, 100, "BOLETA_IA", "boletas/bbb.jpg", "b-3", ahora)
}
