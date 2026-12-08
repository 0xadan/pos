package backups

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"

	_ "modernc.org/sqlite"
)

// RF-25 RN-07 RNF-11 CP-44: crear y restaurar conserva la base sin frase fuera del paquete.
func TestCrearYRestaurarBackup(t *testing.T) {
	dir := t.TempDir()
	datos := filepath.Join(dir, "datos")
	secretos := filepath.Join(dir, "secretos")
	configuracion := filepath.Join(dir, "config")
	backups := filepath.Join(dir, "backups")
	for _, ruta := range []string{datos, secretos, configuracion, backups} {
		if err := os.Mkdir(ruta, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	base := filepath.Join(datos, "pos.db")
	db, err := sql.Open("sqlite", base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE prueba (id INTEGER PRIMARY KEY, nombre TEXT NOT NULL) STRICT"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO prueba(nombre) VALUES ('base-de-prueba')"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configuracion, "comercio.json"), []byte(`{"nombre":"Prueba"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	clave, err := cifrado.GenerarClave(secretos)
	if err != nil {
		t.Fatal(err)
	}

	ruta, err := Crear(context.Background(), Config{
		DirDatos: datos, DirConfig: configuracion, DirSecretos: secretos, DirBackups: backups,
	}, clave, registro.Secreto("frase-de-prueba"), 42)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("backup tiene permisos %04o", info.Mode().Perm())
	}
	if err := Restaurar(context.Background(), ruta, filepath.Join(dir, "nueva"), registro.Secreto("frase-incorrecta")); err == nil {
		t.Fatal("restauración aceptó una frase incorrecta")
	}
	destino := filepath.Join(dir, "nueva")
	if err := Restaurar(context.Background(), ruta, destino, registro.Secreto("frase-de-prueba")); err != nil {
		t.Fatal(err)
	}
	copia, err := os.ReadFile(filepath.Join(destino, "datos", "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	if len(copia) == 0 {
		t.Fatal("base restaurada vacía")
	}
}

// RF-25: el aviso mensual no bloquea caja y usa una fecha persistida.
func TestAvisoRestauracionPrueba(t *testing.T) {
	dir := t.TempDir()
	ahora := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	debe, err := AvisoRestauracionPrueba(dir, ahora)
	if err != nil {
		t.Fatal(err)
	}
	if !debe {
		t.Fatal("sin restauración previa, debe avisar")
	}
	if err := RegistrarRestauracionPrueba(dir, ahora); err != nil {
		t.Fatal(err)
	}
	debe, err = AvisoRestauracionPrueba(dir, ahora.Add(29*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if debe {
		t.Fatal("antes de 30 días no debe avisar")
	}
	debe, err = AvisoRestauracionPrueba(dir, ahora.Add(31*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !debe {
		t.Fatal("a los 31 días debe avisar")
	}
}
