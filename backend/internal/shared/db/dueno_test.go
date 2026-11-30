// RNF-04 y RNF-14, pendiente del ADR 0005 (hueco 10 de T-PC1-04): además de
// los permisos, Abrir verifica que pos.db, -wal y -shm sean del uid del
// proceso. Prueba a29 del plan (parte a), con la costura uidDe (problema P1):
// sin root no se puede crear un archivo de otro dueño.
//
// Prueba interna (package db) para reemplazar la costura. No corre en paralelo.
package db

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

// fijarDuenoAjeno hace que uidDe informe otro uid solo para el archivo nombre.
func fijarDuenoAjeno(t *testing.T, nombre string) {
	t.Helper()
	anterior := uidDe
	uidDe = func(info fs.FileInfo) int {
		if info.Name() == nombre {
			return os.Geteuid() + 1
		}
		return anterior(info)
	}
	t.Cleanup(func() { uidDe = anterior })
}

// ADR 0005 (a29): pos.db, -wal o -shm de otro dueño → ErrPermisos, sin abrir.
func TestBase_DuenoAjeno(t *testing.T) {
	migraciones := fstest.MapFS{"0001_prueba.sql": {Data: []byte(
		"CREATE TABLE prueba (id INTEGER PRIMARY KEY) STRICT;\n")}}

	// preparar deja pos.db creada y cerrada limpia y, si hace falta, -wal y -shm
	// vacíos en 0600 (como tras un corte con la base sin checkpoint).
	preparar := func(t *testing.T, conWALySHM bool) string {
		t.Helper()
		ruta := filepath.Join(t.TempDir(), "pos.db")
		b, err := Abrir(t.Context(), ruta, migraciones)
		if err != nil {
			t.Fatalf("Abrir inicial: %v", err)
		}
		if err := b.Cerrar(); err != nil {
			t.Fatal(err)
		}
		if conWALySHM {
			for _, s := range []string{"-wal", "-shm"} {
				if err := os.WriteFile(ruta+s, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		return ruta
	}

	t.Run("control: todo del proceso abre bien", func(t *testing.T) {
		ruta := preparar(t, true)
		b, err := Abrir(t.Context(), ruta, migraciones)
		if err != nil {
			t.Fatalf("Abrir = %v; quiero nil", err)
		}
		_ = b.Cerrar()
	})

	for _, c := range []struct {
		nombre     string
		archivo    string
		conWALySHM bool
	}{
		{"pos.db ajeno", "pos.db", false},
		{"pos.db ajeno con -wal y -shm", "pos.db", true},
		{"-wal ajeno", "pos.db-wal", true},
		{"-shm ajeno", "pos.db-shm", true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			ruta := preparar(t, c.conWALySHM)
			fijarDuenoAjeno(t, c.archivo)
			b, err := Abrir(t.Context(), ruta, migraciones)
			if b != nil {
				_ = b.Cerrar()
			}
			if !errors.Is(err, ErrPermisos) {
				t.Errorf("Abrir con %s de otro dueño = %v; quiero ErrPermisos", c.archivo, err)
			}
		})
	}
}

// Revisión (a), hallazgo 2: si pos.db no existe pero quedó un -wal o un -shm,
// también se verifican (dueño y permisos) y no se crea pos.db.
func TestBase_WALySHMSinBase(t *testing.T) {
	migraciones := fstest.MapFS{"0001_prueba.sql": {Data: []byte(
		"CREATE TABLE prueba (id INTEGER PRIMARY KEY) STRICT;\n")}}
	for _, c := range []struct {
		nombre string
		sufijo string
		perm   os.FileMode
		ajeno  bool
	}{
		{"-wal 0644", "-wal", 0o644, false},
		{"-shm 0640", "-shm", 0o640, false},
		{"-wal ajeno", "-wal", 0o600, true},
		{"-shm ajeno", "-shm", 0o600, true},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			ruta := filepath.Join(t.TempDir(), "pos.db")
			if err := os.WriteFile(ruta+c.sufijo, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(ruta+c.sufijo, c.perm); err != nil {
				t.Fatal(err)
			}
			if c.ajeno {
				fijarDuenoAjeno(t, "pos.db"+c.sufijo)
			}
			b, err := Abrir(t.Context(), ruta, migraciones)
			if b != nil {
				_ = b.Cerrar()
			}
			if !errors.Is(err, ErrPermisos) {
				t.Errorf("Abrir sin pos.db y con %s = %v; quiero ErrPermisos", c.nombre, err)
			}
			if _, err := os.Lstat(ruta); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("Abrir creó pos.db con un %s inseguro (err=%v)", c.sufijo, err)
			}
		})
	}
}
