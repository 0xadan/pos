// RNF-14 10.1 y CLAUDE.md (Convenciones): migraciones SQL numeradas, embebidas,
// aplicadas por un runner propio en orden, una sola vez, cada una en su
// transacción y solo hacia adelante; no arranca si una aplicada cambió o si la
// base es más nueva que el programa. T-PC1-03 (a).
package db_test

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
)

func archivo(sql string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(sql)} }

const crearT = "CREATE TABLE t (orden INTEGER PRIMARY KEY, n INTEGER NOT NULL) STRICT;\n"

type migracion struct {
	version  int
	nombre   string
	checksum string
	aplicada string
}

func migracionesAplicadas(t *testing.T, e db.Ejecutor) []migracion {
	t.Helper()
	filas, err := e.QueryContext(t.Context(),
		"SELECT version, nombre, checksum, aplicada_en FROM schema_migraciones ORDER BY version")
	if err != nil {
		t.Fatalf("leer schema_migraciones: %v", err)
	}
	defer filas.Close()
	var ms []migracion
	for filas.Next() {
		var m migracion
		if err := filas.Scan(&m.version, &m.nombre, &m.checksum, &m.aplicada); err != nil {
			t.Fatal(err)
		}
		ms = append(ms, m)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	return ms
}

func valoresDeT(t *testing.T, e db.Ejecutor) []int {
	t.Helper()
	filas, err := e.QueryContext(t.Context(), "SELECT n FROM t ORDER BY orden")
	if err != nil {
		t.Fatalf("leer t: %v", err)
	}
	defer filas.Close()
	var ns []int
	for filas.Next() {
		var n int
		if err := filas.Scan(&n); err != nil {
			t.Fatal(err)
		}
		ns = append(ns, n)
	}
	return ns
}

func sha(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// 10.1: en orden por número, una sola vez, y registradas con checksum sha256.
func TestMigrar_EnOrdenYUnaSolaVez(t *testing.T) {
	fsys := fstest.MapFS{
		"0003_tres.sql":  archivo("INSERT INTO t (n) VALUES (3);"),
		"0001_crear.sql": archivo(crearT + "INSERT INTO t (n) VALUES (1);"),
		"0002_dos.sql":   archivo("INSERT INTO t (n) VALUES (2);"),
	}
	b, ruta := abrir(t, fsys)

	if got := valoresDeT(t, b.Escritor()); len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Fatalf("t = %v; quiero [1 2 3] (en orden)", got)
	}

	ms := migracionesAplicadas(t, b.Escritor())
	quiero := []struct{ nombre, contenido string }{
		{"0001_crear.sql", crearT + "INSERT INTO t (n) VALUES (1);"},
		{"0002_dos.sql", "INSERT INTO t (n) VALUES (2);"},
		{"0003_tres.sql", "INSERT INTO t (n) VALUES (3);"},
	}
	if len(ms) != len(quiero) {
		t.Fatalf("schema_migraciones tiene %d filas; quiero %d", len(ms), len(quiero))
	}
	for i, q := range quiero {
		m := ms[i]
		if m.version != i+1 || m.nombre != q.nombre || m.checksum != sha(q.contenido) {
			t.Errorf("fila %d = {%d %q %s}; quiero {%d %q %s}", i, m.version, m.nombre, m.checksum, i+1, q.nombre, sha(q.contenido))
		}
		if _, err := db.LeerFecha(m.aplicada); err != nil {
			t.Errorf("aplicada_en %q no tiene el formato de fechas: %v", m.aplicada, err)
		}
	}

	// Migrar de nuevo sobre la misma base no repite nada.
	if err := db.Migrar(t.Context(), b.Escritor(), fsys); err != nil {
		t.Fatalf("segunda Migrar: %v", err)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b2 := abrirEn(t, ruta, fsys)
	if got := valoresDeT(t, b2.Escritor()); len(got) != 3 {
		t.Errorf("después de migrar y reabrir t = %v; quiero [1 2 3]", got)
	}
	if got := len(migracionesAplicadas(t, b2.Escritor())); got != 3 {
		t.Errorf("schema_migraciones tiene %d filas; quiero 3", got)
	}
}

// 10.1 (solo hacia adelante): una versión nueva del programa aplica solo las que faltan.
func TestMigrar_SoloLasPendientes(t *testing.T) {
	v1 := fstest.MapFS{"0001_crear.sql": archivo(crearT + "INSERT INTO t (n) VALUES (1);")}
	b, ruta := abrir(t, v1)
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	v2 := fstest.MapFS{
		"0001_crear.sql": v1["0001_crear.sql"],
		"0002_dos.sql":   archivo("INSERT INTO t (n) VALUES (2);"),
	}
	b2 := abrirEn(t, ruta, v2)
	if got := valoresDeT(t, b2.Escritor()); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Errorf("t = %v; quiero [1 2]", got)
	}
}

// 10.1: cada migración en su transacción; si una falla, se deshace entera,
// no se registra, y las anteriores quedan.
func TestMigrar_RollbackSiFalla(t *testing.T) {
	buena := fstest.MapFS{"0001_crear.sql": archivo(crearT + "INSERT INTO t (n) VALUES (1);")}
	b, ruta := abrir(t, buena)

	mala := fstest.MapFS{
		"0001_crear.sql": buena["0001_crear.sql"],
		"0002_falla.sql": archivo("CREATE TABLE u (x INTEGER) STRICT;\n" +
			"INSERT INTO t (n) VALUES (2);\n" +
			"INSERT INTO no_existe (x) VALUES (1);\n"),
	}
	err := db.Migrar(t.Context(), b.Escritor(), mala)
	if err == nil {
		t.Fatal("Migrar con una sentencia inválida no devolvió error")
	}
	if !strings.Contains(err.Error(), "0002_falla.sql") {
		t.Errorf("el error %q no dice qué migración falló", err)
	}

	if existeTabla(t, b.Escritor(), "u") {
		t.Error("quedó la tabla u de la migración fallida")
	}
	if got := valoresDeT(t, b.Escritor()); len(got) != 1 || got[0] != 1 {
		t.Errorf("t = %v; quiero [1]", got)
	}
	if ms := migracionesAplicadas(t, b.Escritor()); len(ms) != 1 || ms[0].version != 1 {
		t.Errorf("schema_migraciones = %+v; quiero solo la 1", ms)
	}

	// Abrir con la fallida tampoco arranca; con la buena sí.
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	if b2, err := db.Abrir(t.Context(), ruta, mala); err == nil {
		b2.Cerrar()
		t.Error("Abrir con una migración que falla no devolvió error")
	}
	abrirEn(t, ruta, buena)
}

// 10.1 y hueco 12: si cambió el contenido de una aplicada, no arranca y no
// aplica nada más.
func TestMigrar_ChecksumCambiado(t *testing.T) {
	original := fstest.MapFS{"0001_crear.sql": archivo(crearT)}
	b, ruta := abrir(t, original)
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	editadas := []struct{ nombre, contenido string }{
		{"comentario agregado", crearT + "-- un comentario\n"},
		{"un espacio", crearT + " "},
		{"otra columna", "CREATE TABLE t (orden INTEGER PRIMARY KEY, n INTEGER NOT NULL, m INTEGER) STRICT;\n"},
	}
	for _, e := range editadas {
		t.Run(e.nombre, func(t *testing.T) {
			fsys := fstest.MapFS{
				"0001_crear.sql": archivo(e.contenido),
				"0002_nueva.sql": archivo("CREATE TABLE nueva (x INTEGER) STRICT;"),
			}
			b, err := db.Abrir(t.Context(), ruta, fsys)
			if err == nil {
				b.Cerrar()
				t.Fatal("Abrir con 0001 editada no devolvió error")
			}
			if !errors.Is(err, db.ErrMigracionAlterada) {
				t.Errorf("err = %v; quiero ErrMigracionAlterada", err)
			}
			if !strings.Contains(err.Error(), "0001_crear.sql") {
				t.Errorf("el error %q no dice qué migración cambió", err)
			}
		})
	}

	// Nada se aplicó: con la original abre y no está la tabla de 0002.
	b2 := abrirEn(t, ruta, original)
	if existeTabla(t, b2.Escritor(), "nueva") {
		t.Error("se aplicó 0002 aunque 0001 estaba alterada")
	}
	if got := len(migracionesAplicadas(t, b2.Escritor())); got != 1 {
		t.Errorf("schema_migraciones tiene %d filas; quiero 1", got)
	}
}

// 10.1 y hueco 12: una base migrada por un programa más nuevo no la abre uno viejo.
func TestMigrar_BaseMasNueva(t *testing.T) {
	nueva := fstest.MapFS{
		"0001_crear.sql": archivo(crearT),
		"0002_dos.sql":   archivo("INSERT INTO t (n) VALUES (2);"),
	}
	b, ruta := abrir(t, nueva)
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	vieja := fstest.MapFS{"0001_crear.sql": nueva["0001_crear.sql"]}
	b2, err := db.Abrir(t.Context(), ruta, vieja)
	if err == nil {
		b2.Cerrar()
		t.Fatal("Abrir una base más nueva no devolvió error")
	}
	if !errors.Is(err, db.ErrBaseMasNueva) {
		t.Errorf("err = %v; quiero ErrBaseMasNueva", err)
	}
}

// CLAUDE.md (Convenciones) y skill sqlite-migraciones: NNNN_nombre.sql, 4
// dígitos, minúsculas y _, desde 0001 sin huecos ni repetidas. Se valida todo
// antes de aplicar nada.
func TestMigrar_NombresInvalidos(t *testing.T) {
	uno := archivo(crearT)
	casos := []struct {
		nombre string
		fsys   fstest.MapFS
	}{
		{"sin ceros", fstest.MapFS{"0001_crear.sql": uno, "2_dos.sql": archivo("SELECT 1;")}},
		{"cinco dígitos", fstest.MapFS{"0001_crear.sql": uno, "00002_dos.sql": archivo("SELECT 1;")}},
		{"guion", fstest.MapFS{"0001_crear.sql": uno, "0002-dos.sql": archivo("SELECT 1;")}},
		{"mayúsculas", fstest.MapFS{"0001_crear.sql": uno, "0002_Dos.sql": archivo("SELECT 1;")}},
		{"espacio", fstest.MapFS{"0001_crear.sql": uno, "0002_dos tres.sql": archivo("SELECT 1;")}},
		{"sin nombre", fstest.MapFS{"0001_crear.sql": uno, "0002_.sql": archivo("SELECT 1;")}},
		{"sin número", fstest.MapFS{"0001_crear.sql": uno, "dos.sql": archivo("SELECT 1;")}},
		{"empieza en 0000", fstest.MapFS{"0000_cero.sql": archivo("SELECT 1;"), "0001_crear.sql": uno}},
		{"no empieza en 0001", fstest.MapFS{"0002_crear.sql": uno}},
		{"hueco", fstest.MapFS{"0001_crear.sql": uno, "0003_tres.sql": archivo("SELECT 1;")}},
		{"número repetido", fstest.MapFS{"0001_crear.sql": uno, "0001_otra.sql": archivo("SELECT 1;")}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			b, _ := abrir(t, fstest.MapFS{})
			err := db.Migrar(t.Context(), b.Escritor(), c.fsys)
			if !errors.Is(err, db.ErrMigracionInvalida) {
				t.Errorf("Migrar = %v; quiero ErrMigracionInvalida", err)
			}
			if existeTabla(t, b.Escritor(), "t") {
				t.Error("se aplicó 0001 aunque el conjunto era inválido; hay que validar antes de aplicar")
			}
		})
	}
}

// 10.1 (embed de *.sql): lo que no es .sql en la raíz se ignora.
func TestMigrar_IgnoraLoQueNoEsSQL(t *testing.T) {
	fsys := fstest.MapFS{
		"0001_crear.sql":       archivo(crearT),
		"LEEME.md":             archivo("no es SQL"),
		"embed.go":             archivo("package migrations"),
		"0002_dos.sql.bak":     archivo("CREATE TABLE bak (x INTEGER);"),
		"viejas/0002_otra.sql": archivo("CREATE TABLE vieja (x INTEGER);"),
	}
	b, _ := abrir(t, fsys)
	if ms := migracionesAplicadas(t, b.Escritor()); len(ms) != 1 || ms[0].nombre != "0001_crear.sql" {
		t.Errorf("schema_migraciones = %+v; quiero solo 0001_crear.sql", ms)
	}
	for _, tabla := range []string{"bak", "vieja"} {
		if existeTabla(t, b.Escritor(), tabla) {
			t.Errorf("se aplicó un archivo que no es migración (tabla %s)", tabla)
		}
	}
}

// 10.1: sin migraciones, la base abre igual y queda la tabla de control.
func TestMigrar_SinMigraciones(t *testing.T) {
	b, _ := abrir(t, fstest.MapFS{})
	if !existeTabla(t, b.Escritor(), "schema_migraciones") {
		t.Error("falta schema_migraciones")
	}
	if got := len(migracionesAplicadas(t, b.Escritor())); got != 0 {
		t.Errorf("schema_migraciones tiene %d filas; quiero 0", got)
	}
}
