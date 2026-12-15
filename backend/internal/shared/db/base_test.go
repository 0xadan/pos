// 10.1 y RNF-14: SQLite en WAL con foreign_keys, synchronous FULL y
// busy_timeout; una conexión de escritura y un pool de lectura de 4; base en
// 0600 (secretos y datos de clientes). Plan T-PC1-03 (a), "Conexiones".
package db_test

import (
	"context"
	"database/sql"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
)

// pragma lee un PRAGMA como texto en la conexión dada.
func pragma(t *testing.T, c db.Ejecutor, nombre string) string {
	t.Helper()
	var v string
	if err := c.QueryRowContext(t.Context(), "PRAGMA "+nombre).Scan(&v); err != nil {
		t.Fatalf("PRAGMA %s: %v", nombre, err)
	}
	return v
}

func revisarPragmas(t *testing.T, quien string, c db.Ejecutor, quiero map[string]string) {
	t.Helper()
	claves := make([]string, 0, len(quiero))
	for k := range quiero {
		claves = append(claves, k)
	}
	slices.Sort(claves)
	for _, k := range claves {
		if got := pragma(t, c, k); got != quiero[k] {
			t.Errorf("%s: PRAGMA %s = %q; quiero %q", quien, k, got, quiero[k])
		}
	}
}

// 10.1 RNF-14: PRAGMAs del escritor (recursive_triggers: sin eso INSERT OR
// REPLACE saltea el trigger de DELETE de las tablas de solo agregado).
func TestAbrir_PragmasDelEscritor(t *testing.T) {
	b, _ := abrir(t, fsPrueba())

	c, err := b.Escritor().Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	revisarPragmas(t, "escritor", c, map[string]string{
		"journal_mode":       "wal",
		"foreign_keys":       "1",
		"synchronous":        "2", // FULL
		"busy_timeout":       "5000",
		"recursive_triggers": "1",
		"query_only":         "0",
	})
}

// 10.1 RNF-14: un solo escritor.
func TestAbrir_UnSoloEscritor(t *testing.T) {
	b, _ := abrir(t, fsPrueba())
	if got := b.Escritor().Stats().MaxOpenConnections; got != 1 {
		t.Errorf("escritor con MaxOpenConnections = %d; quiero 1", got)
	}
}

// 10.1 RNF-14: pool de lectura de 4 y PRAGMAs en cada una de las 4 conexiones.
func TestAbrir_PragmasDeLasCuatroLectoras(t *testing.T) {
	b, _ := abrir(t, fsPrueba())

	if got := b.Lector().Stats().MaxOpenConnections; got != 4 {
		t.Fatalf("lector con MaxOpenConnections = %d; quiero 4", got)
	}

	// Tomar las 4 a la vez obliga a que sean conexiones distintas.
	var conns []*sql.Conn
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()
	for range 4 {
		c, err := b.Lector().Conn(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		conns = append(conns, c)
	}
	for i, c := range conns {
		revisarPragmas(t, "lectora "+string(rune('1'+i)), c, map[string]string{
			"journal_mode": "wal",
			"foreign_keys": "1",
			"busy_timeout": "5000",
			"query_only":   "1",
		})
	}
}

// 10.1: el pool de lectura no puede escribir.
func TestAbrir_LectorNoEscribe(t *testing.T) {
	b, _ := abrir(t, fsPrueba())
	ctx := t.Context()

	sentencias := []string{
		"INSERT INTO prueba (nombre) VALUES ('desde el lector')",
		"CREATE TABLE otra (x INTEGER) STRICT",
		"DELETE FROM prueba",
	}
	for _, s := range sentencias {
		if _, err := b.Lector().ExecContext(ctx, s); err == nil {
			t.Errorf("el lector ejecutó %q sin error", s)
		}
	}
	if n := contar(t, b.Escritor(), "SELECT count(*) FROM prueba"); n != 0 {
		t.Errorf("prueba tiene %d filas; quiero 0", n)
	}
	if existeTabla(t, b.Escritor(), "otra") {
		t.Error("el lector creó la tabla otra")
	}
}

// 10.1 RNF-14: el escritor usa _txlock=immediate: la transacción toma el lock
// de escritura al empezar, no al primer INSERT.
func TestAbrir_TransaccionInmediata(t *testing.T) {
	b, ruta := abrir(t, fsPrueba())
	ctx := t.Context()

	tx, err := b.Escritor().BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	// Otra conexión, sin espera, intenta tomar el lock de escritura.
	otra, err := sql.Open("sqlite", "file:"+ruta+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatal(err)
	}
	defer otra.Close()
	c, err := otra.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if _, err := c.ExecContext(ctx, "BEGIN IMMEDIATE"); err == nil {
		_, _ = c.ExecContext(ctx, "ROLLBACK")
		t.Fatal("otra conexión tomó el lock de escritura con una transacción del escritor abierta; falta _txlock=immediate")
	}

	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatalf("con el escritor libre, BEGIN IMMEDIATE falló: %v", err)
	}
	_, _ = c.ExecContext(ctx, "ROLLBACK")
}

// 10.1 (rutas configurables): la ruta se escapa; espacios, ?, # y % no cambian
// el archivo ni se leen como parámetros del DSN.
func TestAbrir_RutaConCaracteresEspeciales(t *testing.T) {
	carpetas := []string{
		"datos con espacio ?#%",
		"a%20b",
		"x?mode=memory&cache=shared",
		"y#_pragma=query_only(1)",
	}
	for _, nombre := range carpetas {
		t.Run(nombre, func(t *testing.T) {
			base := t.TempDir()
			dir := filepath.Join(base, nombre)
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			ruta := filepath.Join(dir, "pos.db")
			b := abrirEn(t, ruta, fsPrueba())

			err := b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
				_, err := tx.ExecContext(t.Context(), "INSERT INTO prueba (nombre) VALUES ('Ana')")
				return err
			})
			if err != nil {
				t.Fatalf("escribir: %v", err)
			}
			if n := contar(t, b.Lector(), "SELECT count(*) FROM prueba"); n != 1 {
				t.Errorf("el lector ve %d filas; quiero 1 (¿lee otra base?)", n)
			}
			if _, err := os.Stat(ruta); err != nil {
				t.Errorf("no está la base en %q: %v", ruta, err)
			}
			if got := nombresEn(t, base); !slices.Equal(got, []string{nombre}) {
				t.Errorf("en %s quedó %v; quiero solo la carpeta %q", base, got, nombre)
			}
			for _, n := range nombresEn(t, dir) {
				if n != "pos.db" && n != "pos.db-wal" && n != "pos.db-shm" {
					t.Errorf("archivo inesperado en la carpeta de datos: %q", n)
				}
			}
		})
	}
}

// RNF-14 y plan "Conexiones": pos.db, -wal y -shm quedan en 0600 aunque la
// máscara del proceso sea la habitual (022).
func TestAbrir_Permisos0600(t *testing.T) {
	anterior := syscall.Umask(0o022)
	t.Cleanup(func() { syscall.Umask(anterior) })

	b, ruta := abrir(t, fsPrueba())
	err := b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(t.Context(), "INSERT INTO prueba (nombre) VALUES ('Ana')")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, r := range []string{ruta, ruta + "-wal", ruta + "-shm"} {
		info, err := os.Stat(r)
		if err != nil {
			t.Errorf("%s: %v", filepath.Base(r), err)
			continue
		}
		if p := info.Mode().Perm(); p != 0o600 {
			t.Errorf("%s con permisos %04o; quiero 0600", filepath.Base(r), p)
		}
	}

	// Reabrir una base existente en 0600 funciona.
	if err := b.Cerrar(); err != nil {
		t.Fatalf("Cerrar: %v", err)
	}
	abrirEn(t, ruta, fsPrueba())
}

// RNF-14 y plan "Conexiones": si pos.db existe con permisos más abiertos que
// 0600, no se abre (y no se arregla en silencio).
func TestAbrir_RechazaPermisosAbiertos(t *testing.T) {
	t.Run("0600 se acepta", func(t *testing.T) {
		ruta := filepath.Join(t.TempDir(), "pos.db")
		if err := os.WriteFile(ruta, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		abrirEn(t, ruta, fsPrueba())
	})

	for _, modo := range []os.FileMode{0o644, 0o640, 0o604, 0o660, 0o666} {
		t.Run(modo.String(), func(t *testing.T) {
			ruta := filepath.Join(t.TempDir(), "pos.db")
			if err := os.WriteFile(ruta, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(ruta, modo); err != nil {
				t.Fatal(err)
			}
			b, err := db.Abrir(t.Context(), ruta, fsPrueba())
			if err == nil {
				b.Cerrar()
				t.Fatalf("Abrir con pos.db en %04o no devolvió error", modo)
			}
			if !errors.Is(err, db.ErrPermisos) {
				t.Errorf("Abrir con pos.db en %04o: %v; quiero ErrPermisos", modo, err)
			}
			if !strings.Contains(err.Error(), ruta) {
				t.Errorf("el error %q no dice qué archivo es", err)
			}
		})
	}
}

// 10.1 (T-PC1-01: el servidor no crea carpetas): Abrir tampoco.
func TestAbrir_NoCreaCarpetas(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "no-existe")
	b, err := db.Abrir(t.Context(), filepath.Join(dir, "pos.db"), fsPrueba())
	if err == nil {
		b.Cerrar()
		t.Error("Abrir en una carpeta inexistente no devolvió error")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("Abrir creó %s (err=%v)", dir, err)
	}
}

// 10.1 (apagado ordenado): Cerrar cierra escritor y lectores y deja la base
// sin -wal pendiente (el último cierre hace el checkpoint).
func TestCerrar_CierraTodo(t *testing.T) {
	b, ruta := abrir(t, fsPrueba())
	ctx := context.WithoutCancel(t.Context())
	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO prueba (nombre) VALUES ('Ana')")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := contar(t, b.Lector(), "SELECT count(*) FROM prueba"); n != 1 {
		t.Fatalf("lector ve %d filas; quiero 1", n)
	}

	if err := b.Cerrar(); err != nil {
		t.Fatalf("Cerrar: %v", err)
	}
	if err := b.Escritor().PingContext(ctx); err == nil {
		t.Error("después de Cerrar el escritor sigue abierto")
	}
	if err := b.Lector().PingContext(ctx); err == nil {
		t.Error("después de Cerrar el lector sigue abierto")
	}
	if _, err := os.Stat(ruta + "-wal"); !os.IsNotExist(err) {
		t.Errorf("después de Cerrar quedó pos.db-wal (err=%v); quiero cierre limpio", err)
	}

	// Lo escrito sigue ahí al reabrir.
	b2 := abrirEn(t, ruta, fsPrueba())
	if n := contar(t, b2.Lector(), "SELECT count(*) FROM prueba"); n != 1 {
		t.Errorf("al reabrir hay %d filas; quiero 1", n)
	}
}

// ADR 0005 (cierre limpio), auditoría PC-4 H1: si database/sql descarta la
// conexión del escritor (una tx con el ctx cancelado), el pool queda con 0
// conexiones de escritura y solo las de lectura al llegar a Cerrar. Igual tiene
// que quedar la base sin -wal y con lo confirmado.
func TestCerrar_SinConexionDeEscrituraNoDejaWAL(t *testing.T) {
	b, ruta := abrir(t, fsPrueba())
	ctx := context.WithoutCancel(t.Context())
	b.Escritor().SetMaxIdleConns(0) // la conexión se descarta al soltarla
	err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO prueba (nombre) VALUES ('Ana')")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := b.Escritor().Stats().OpenConnections; n != 0 {
		t.Fatalf("el escritor tiene %d conexiones abiertas; quiero 0", n)
	}
	if n := contar(t, b.Lector(), "SELECT count(*) FROM prueba"); n != 1 {
		t.Fatalf("lector ve %d filas; quiero 1", n)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatalf("Cerrar: %v", err)
	}
	if _, err := os.Stat(ruta + "-wal"); !os.IsNotExist(err) {
		t.Errorf("después de Cerrar quedó pos.db-wal (err=%v); quiero cierre limpio", err)
	}
	b2 := abrirEn(t, ruta, fsPrueba())
	if n := contar(t, b2.Lector(), "SELECT count(*) FROM prueba"); n != 1 {
		t.Errorf("al reabrir hay %d filas; quiero 1", n)
	}
}

// RF-74, CP-33, RNF-04: AbrirExistenteSinMigrar abre una base existente
// verificando dueño, permisos 0600 y PRAGMAs sin correr Migrar: tolera bases
// con migraciones más nuevas (ErrBaseMasNueva), rechaza permisos abiertos y
// falla si el archivo no existe (sin crearlo).
func TestAbrirExistenteSinMigrar(t *testing.T) {
	t.Run("falla si falta archivo sin crearlo", func(t *testing.T) {
		ruta := filepath.Join(t.TempDir(), "pos.db")
		b, err := db.AbrirExistenteSinMigrar(t.Context(), ruta)
		if err == nil {
			b.Cerrar()
			t.Fatal("AbrirExistenteSinMigrar sobre archivo inexistente no devolvió error")
		}
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("error = %v; quiero fs.ErrNotExist", err)
		}
		if _, statErr := os.Stat(ruta); !os.IsNotExist(statErr) {
			t.Errorf("AbrirExistenteSinMigrar creó %s (err=%v)", ruta, statErr)
		}
	})

	t.Run("rechaza permisos más abiertos que 0600", func(t *testing.T) {
		b, ruta := abrir(t, fsPrueba())
		if err := b.Cerrar(); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(ruta, 0o644); err != nil {
			t.Fatal(err)
		}
		b2, err := db.AbrirExistenteSinMigrar(t.Context(), ruta)
		if err == nil {
			b2.Cerrar()
			t.Fatal("AbrirExistenteSinMigrar con pos.db en 0644 no devolvió error")
		}
		if !errors.Is(err, db.ErrPermisos) {
			t.Errorf("error = %v; quiero ErrPermisos", err)
		}

		if err := os.Chmod(ruta, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta+"-wal", []byte("basura"), 0o644); err != nil {
			t.Fatal(err)
		}
		b3, err := db.AbrirExistenteSinMigrar(t.Context(), ruta)
		if err == nil {
			b3.Cerrar()
			t.Fatal("AbrirExistenteSinMigrar con -wal en 0644 no devolvió error")
		}
		if !errors.Is(err, db.ErrPermisos) {
			t.Errorf("error con -wal 0644 = %v; quiero ErrPermisos", err)
		}
	})

	t.Run("abre DB con versión superior sin correr Migrar", func(t *testing.T) {
		fsN1 := fstest.MapFS{
			"0001_prueba.sql": {Data: []byte(
				"CREATE TABLE prueba (id INTEGER PRIMARY KEY, nombre TEXT NOT NULL) STRICT;\n")},
			"0002_futura.sql": {Data: []byte(
				"CREATE TABLE futura (id INTEGER PRIMARY KEY, nota TEXT NOT NULL) STRICT;\n")},
		}
		b, ruta := abrir(t, fsN1)
		if err := b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			if _, err := tx.ExecContext(t.Context(), "INSERT INTO prueba (nombre) VALUES ('N')"); err != nil {
				return err
			}
			_, err := tx.ExecContext(t.Context(), "INSERT INTO futura (nota) VALUES ('N+1')")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if err := b.Cerrar(); err != nil {
			t.Fatal(err)
		}

		// Con Abrir normal de N (solo 0001), falla con ErrBaseMasNueva.
		if bAbrir, err := db.Abrir(t.Context(), ruta, fsPrueba()); !errors.Is(err, db.ErrBaseMasNueva) {
			if bAbrir != nil {
				bAbrir.Cerrar()
			}
			t.Fatalf("Abrir = %v; quiero ErrBaseMasNueva", err)
		}

		// AbrirExistenteSinMigrar la abre igual sin correr Migrar y verifica PRAGMAs.
		bSin, err := db.AbrirExistenteSinMigrar(t.Context(), ruta)
		if err != nil {
			t.Fatalf("AbrirExistenteSinMigrar: %v", err)
		}
		defer bSin.Cerrar()

		if n := contar(t, bSin.Lector(), "SELECT count(*) FROM prueba"); n != 1 {
			t.Errorf("filas en prueba = %d; quiero 1", n)
		}
		if n := contar(t, bSin.Lector(), "SELECT count(*) FROM schema_migraciones"); n != 2 {
			t.Errorf("migraciones aplicadas = %d; quiero 2", n)
		}
		revisarPragmas(t, "lector", bSin.Lector(), map[string]string{
			"journal_mode": "wal",
			"foreign_keys": "1",
			"query_only":   "1",
		})
		revisarPragmas(t, "escritor", bSin.Escritor(), map[string]string{
			"journal_mode":       "wal",
			"foreign_keys":       "1",
			"synchronous":        "2",
			"recursive_triggers": "1",
			"query_only":         "0",
		})
	})
}
