package backups

import (
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

func nombreEn(t *testing.T, destino string) string {
	t.Helper()
	b, err := sql.Open("sqlite", filepath.Join(destino, "datos", "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	var n string
	if err := b.QueryRow("SELECT nombre FROM prueba").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func leerCabecera(t *testing.T, ruta string) cabecera {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	b = b[len(magic):]
	n := binary.BigEndian.Uint32(b[:4])
	var c cabecera
	if err := json.Unmarshal(b[4:4+n], &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// RNF-04 RNF-11 CP-44 (T-PC6-14): con la clave guardada (sin la frase) el paquete se restaura con la frase en
// una carpeta nueva y no con otra; cada paquete lleva nonces nuevos.
func TestCrearConClave_SeRestauraConLaFrase(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{DirDatos: filepath.Join(dir, "datos"), DirConfig: filepath.Join(dir, "config"),
		DirSecretos: filepath.Join(dir, "secretos"), DirBackups: filepath.Join(dir, "backups")}
	for _, d := range []string{cfg.DirDatos, cfg.DirConfig, cfg.DirSecretos} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	b, err := sql.Open("sqlite", filepath.Join(cfg.DirDatos, "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Exec("CREATE TABLE prueba (nombre TEXT) STRICT; INSERT INTO prueba VALUES ('con clave')"); err != nil {
		t.Fatal(err)
	}
	if err := b.Close(); err != nil {
		t.Fatal(err)
	}
	clave, err := cifrado.GenerarClave(cfg.DirSecretos)
	if err != nil {
		t.Fatal(err)
	}
	cf, err := cifrado.NuevaClaveFrase("frase del Dueño")
	if err != nil {
		t.Fatal(err)
	}
	nonces := map[string]bool{}
	for i := range 2 {
		ruta, err := CrearConClave(t.Context(), cfg, clave, cf, int64(i+1))
		if err != nil {
			t.Fatal(err)
		}
		c := leerCabecera(t, ruta)
		nonces[string(c.NoncePayload)], nonces[string(c.NonceClave)] = true, true
		if err := Restaurar(t.Context(), ruta, filepath.Join(dir, "otra"), "frase del dueño"); !errors.Is(err, ErrFrase) {
			t.Fatalf("con otra frase = %v; quiero ErrFrase", err)
		}
		destino := filepath.Join(dir, "nueva-"+string(rune('a'+i)))
		if err := Restaurar(t.Context(), ruta, destino, "frase del Dueño"); err != nil {
			t.Fatal(err)
		}
		if n := nombreEn(t, destino); n != "con clave" {
			t.Errorf("base restaurada = %q", n)
		}
	}
	if len(nonces) != 4 {
		t.Errorf("hay %d nonces distintos en 2 paquetes; quiero 4 (la clave es la misma)", len(nonces))
	}
	if _, err := CrearConClave(t.Context(), cfg, clave, nil, 1); !errors.Is(err, ErrFraseVacia) {
		t.Errorf("CrearConClave sin clave = %v; quiero ErrFraseVacia", err)
	}
}

// RNF-11 (T-PC6-14): testdata/backup-anterior.posbkp lo hizo el código de antes de esta tarea.
func TestRestaurar_BackupAnterior(t *testing.T) {
	destino := filepath.Join(t.TempDir(), "nueva")
	const ruta = "testdata/backup-anterior.posbkp"
	if err := Restaurar(t.Context(), ruta, destino, registro.Secreto("otra")); !errors.Is(err, ErrFrase) {
		t.Fatalf("con otra frase = %v; quiero ErrFrase", err)
	}
	if err := Restaurar(t.Context(), ruta, destino, registro.Secreto("frase vieja del molino")); err != nil {
		t.Fatal(err)
	}
	if n := nombreEn(t, destino); n != "hecho antes de T-PC6-14" {
		t.Errorf("base restaurada = %q", n)
	}
}
