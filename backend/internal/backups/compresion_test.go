package backups

import (
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/cifrado"
)

// RF-25 (auditoría 2026-12-26, B-017, decisión D13): la copia comprime con gzip.BestSpeed, que se ve en el byte XFL
// de la cabecera gzip (4). Las copias de antes (nivel por defecto) las prueba TestRestaurar_BackupAnterior.
func TestCrearConClave_CompresionRapida_B017(t *testing.T) {
	dir := t.TempDir()
	cfg := Config{DirDatos: filepath.Join(dir, "datos"), DirSecretos: filepath.Join(dir, "secretos"),
		DirBackups: filepath.Join(dir, "backups")}
	for _, d := range []string{cfg.DirDatos, cfg.DirSecretos} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	b, err := sql.Open("sqlite", filepath.Join(cfg.DirDatos, "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Exec("CREATE TABLE prueba (nombre TEXT) STRICT; INSERT INTO prueba VALUES ('rápida')"); err != nil {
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
	ruta, err := CrearConClave(t.Context(), cfg, clave, cf, 1)
	if err != nil {
		t.Fatal(err)
	}
	crudo, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	crudo = crudo[len(magic):]
	n := binary.BigEndian.Uint32(crudo[:4])
	var cab cabecera
	if err := json.Unmarshal(crudo[4:4+n], &cab); err != nil {
		t.Fatal(err)
	}
	k := cf.CopiaPlano()
	g, err := aesAEAD(k[:])
	if err != nil {
		t.Fatal(err)
	}
	plano, err := g.Open(nil, cab.NoncePayload, crudo[4+n:], []byte(aadPayload))
	if err != nil {
		t.Fatal(err)
	}
	if len(plano) < 10 || plano[8] != 4 {
		t.Errorf("XFL del gzip = %d; quiero 4 (BestSpeed)", plano[8])
	}
	destino := filepath.Join(dir, "nueva")
	if err := Restaurar(t.Context(), ruta, destino, "frase del Dueño"); err != nil {
		t.Fatal(err)
	}
	if got := nombreEn(t, destino); got != "rápida" {
		t.Errorf("base restaurada = %q", got)
	}
}
