// RF-25, RN-07, RNF-11 (auditoría 2026-12-25, I47): lo que se puede copiar se puede restaurar, y lo que no, avisa al copiar.
package backups

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

// bajarTope cambia un tope solo durante la prueba.
func bajarTope(t *testing.T, tope *int64, valor int64) {
	t.Helper()
	antes := *tope
	*tope = valor
	t.Cleanup(func() { *tope = antes })
}

// localDePrueba arma una base de unos 80 KiB que casi no se comprime, con su clave.
func localDePrueba(t *testing.T) (Config, *cifrado.ClaveDatos) {
	t.Helper()
	dir := t.TempDir()
	cfg := Config{DirDatos: filepath.Join(dir, "datos"), DirConfig: filepath.Join(dir, "config"),
		DirSecretos: filepath.Join(dir, "secretos"), DirBackups: filepath.Join(dir, "backups")}
	for _, d := range []string{cfg.DirDatos, cfg.DirConfig, cfg.DirSecretos, cfg.DirBackups} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	db, err := sql.Open("sqlite", filepath.Join(cfg.DirDatos, "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE t (b BLOB); INSERT INTO t VALUES (randomblob(80000))`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	clave, err := cifrado.GenerarClave(cfg.DirSecretos)
	if err != nil {
		t.Fatal(err)
	}
	return cfg, clave
}

func TestBaseMasGrandeQueElTopeDeLosDemasArchivosSeRestaura(t *testing.T) {
	bajarTope(t, &topeArchivo, 10_000)
	cfg, clave := localDePrueba(t)
	ruta, err := Crear(t.Context(), cfg, clave, registro.Secreto("frase"), 1)
	if err != nil {
		t.Fatal(err)
	}
	destino := filepath.Join(t.TempDir(), "nueva")
	if err := Restaurar(t.Context(), ruta, destino, registro.Secreto("frase")); err != nil {
		t.Fatalf("Restaurar = %v; la copia se creó sin error", err)
	}
	if _, err := os.Stat(filepath.Join(destino, "datos", "pos.db")); err != nil {
		t.Fatal(err)
	}
}

func TestCrearFallaSiRestaurarNoLoAceptaria(t *testing.T) {
	for nombre, c := range map[string]struct {
		tope  *int64
		valor int64
	}{
		"base":            {&topeBase, 50_000},
		"config":          {&topeArchivo, 10_000},
		"paquete cifrado": {&topePayload, 50_000},
	} {
		t.Run(nombre, func(t *testing.T) {
			cfg, clave := localDePrueba(t)
			if err := os.WriteFile(filepath.Join(cfg.DirConfig, "comercio.json"), make([]byte, 20_000), 0o600); err != nil {
				t.Fatal(err)
			}
			bajarTope(t, c.tope, c.valor)
			if _, err := Crear(t.Context(), cfg, clave, registro.Secreto("frase"), 1); !errors.Is(err, ErrDemasiadoGrande) {
				t.Errorf("Crear = %v; quiero ErrDemasiadoGrande", err)
			}
			if e, _ := os.ReadDir(cfg.DirBackups); len(e) != 0 {
				t.Errorf("quedó %v en la carpeta de backups", e)
			}
		})
	}
}
