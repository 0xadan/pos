// RF-25, RF-74, RNF-04, RNF-11 (auditoría 2026-12-22, A2 y M11): sin lugar en el disco, restaurar avisa y un backup que falla no deja
// la base sin cifrar.
package backups

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

// /dev/full acepta abrir y responde «no queda espacio» al escribir, como un disco lleno.
func TestCopiarArbol_DiscoLlenoEsError(t *testing.T) {
	origen, destino := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(origen, "pos.db"), []byte("datos"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/dev/full", filepath.Join(destino, "pos.db")); err != nil {
		t.Fatal(err)
	}
	if err := copiarArbol(origen, destino); !errors.Is(err, syscall.ENOSPC) {
		t.Fatalf("copiarArbol = %v; quiero ENOSPC", err)
	}
}

func TestCrear_FalloNoDejaLaBaseSinCifrar(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{DirDatos: filepath.Join(dir, "datos"), DirBackups: filepath.Join(dir, "backups"), DirSecretos: filepath.Join(dir, "secretos")}
	for _, d := range []string{cfg.DirDatos, cfg.DirBackups, cfg.DirSecretos} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	ruta := filepath.Join(cfg.DirDatos, "pos.db")
	db, err := sql.Open("sqlite", ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE t (id INTEGER PRIMARY KEY, b BLOB);
		WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 200) INSERT INTO t SELECT i, randomblob(3000) FROM n`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	// La mitad de la base rota: VACUUM INTO empieza a copiar y falla.
	f, err := os.OpenFile(ruta, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	basura := make([]byte, 200_000)
	for i := range basura {
		basura[i] = 0xFF
	}
	if _, err := f.WriteAt(basura, 300_000); err != nil {
		t.Fatal(err)
	}
	f.Close()
	clave, err := cifrado.GenerarClave(cfg.DirSecretos)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Crear(t.Context(), cfg, clave, registro.Secreto("frase"), 1); err == nil {
		t.Fatal("el backup de una base rota no falló")
	}
	if e, _ := os.ReadDir(cfg.DirBackups); len(e) != 0 {
		t.Errorf("quedó %v en la carpeta de backups", e)
	}
}

func TestLimpiarTemporales(t *testing.T) {
	datos, backups := t.TempDir(), t.TempDir()
	ahora := time.Now()
	viejo, nuevo := ahora.Add(-2*time.Hour), ahora.Add(-time.Minute)
	crear := func(ruta string, carpeta bool, cuando time.Time) {
		t.Helper()
		if carpeta {
			if err := os.MkdirAll(filepath.Join(ruta, "secretos"), 0o700); err != nil {
				t.Fatal(err)
			}
		} else if err := os.WriteFile(ruta, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(ruta, cuando, cuando); err != nil {
			t.Fatal(err)
		}
	}
	crear(filepath.Join(backups, ".backup-1.tmp.snapshot"), false, viejo)
	crear(filepath.Join(datos, ".restauracion-1"), true, viejo)
	crear(filepath.Join(datos, ".instalacion-1"), true, viejo)
	quedan := []string{filepath.Join(backups, ".backup-2.tmp.snapshot"), filepath.Join(datos, ".restauracion-2"),
		filepath.Join(datos, "pos.db"), filepath.Join(datos, "fotos"), filepath.Join(backups, "pos-backup-1.posbkp")}
	crear(quedan[0], false, nuevo) // uno en curso
	crear(quedan[1], true, nuevo)
	crear(quedan[2], false, viejo)
	crear(quedan[3], true, viejo)
	crear(quedan[4], false, viejo)
	if n, err := LimpiarTemporales(datos, backups, ahora); err != nil || n != 3 {
		t.Fatalf("LimpiarTemporales = %d, %v; quiero 3", n, err)
	}
	for _, r := range quedan {
		if _, err := os.Stat(r); err != nil {
			t.Errorf("borró %s", r)
		}
	}
}
