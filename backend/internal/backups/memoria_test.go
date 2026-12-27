// RF-25 RNF-02 (auditoría 2026-12-26, B-017): la copia del Cierre Z no arma el paquete varias veces en memoria.
package backups

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
)

// Con una base de 8 MB que no se comprime, crear la copia pide menos de dos veces y media el tamaño del paquete (los
// bloques donde se junta y el paquete entero, que se cifra en el mismo lugar). Antes pedía más de tres veces: el
// búfer que crecía duplicándose y otra copia entera para el cifrado. El paquete es el mismo y se restaura igual.
func TestCrearConClave_MemoriaAcotada_B017(t *testing.T) {
	cfg, clave := localDePrueba(t)
	db, err := sql.Open("sqlite", filepath.Join(cfg.DirDatos, "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO t VALUES (randomblob(8000000))`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(filepath.Join(cfg.DirDatos, "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	cf, err := cifrado.NuevaClaveFrase(registro.Secreto("frase de prueba")) // fuera de la medición: Argon2 pide lo suyo
	if err != nil {
		t.Fatal(err)
	}

	var antes, despues runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&antes)
	ruta, err := CrearConClave(t.Context(), cfg, clave, cf, 7)
	runtime.ReadMemStats(&despues)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	pedido, paquete := despues.TotalAlloc-antes.TotalAlloc, uint64(info.Size())
	if paquete < 8_000_000 {
		t.Fatalf("paquete de %d bytes; la prueba necesita uno de 8 MB o más", paquete)
	}
	if tope := paquete * 5 / 2; pedido > tope {
		t.Errorf("crear la copia pidió %d bytes de memoria para un paquete de %d; quiero hasta %d (2,5 veces)", pedido, paquete, tope)
	}

	destino := filepath.Join(t.TempDir(), "nueva")
	if err := Restaurar(t.Context(), ruta, destino, registro.Secreto("frase de prueba")); err != nil {
		t.Fatalf("Restaurar = %v", err)
	}
	copia, err := os.ReadFile(filepath.Join(destino, "datos", "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	// VACUUM INTO reescribe el archivo: se compara el contenido, no los bytes.
	if len(copia) < 8_000_000 || len(original) < 8_000_000 {
		t.Fatalf("base restaurada de %d bytes (original %d)", len(copia), len(original))
	}
	r, err := sql.Open("sqlite", filepath.Join(destino, "datos", "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	o, err := sql.Open("sqlite", filepath.Join(cfg.DirDatos, "pos.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()
	var a, b []byte
	if err := o.QueryRow(`SELECT b FROM t ORDER BY length(b) DESC LIMIT 1`).Scan(&a); err != nil {
		t.Fatal(err)
	}
	if err := r.QueryRow(`SELECT b FROM t ORDER BY length(b) DESC LIMIT 1`).Scan(&b); err != nil {
		t.Fatal(err)
	}
	if len(a) != 8_000_000 || !bytes.Equal(a, b) {
		t.Errorf("el contenido restaurado no es el original (%d y %d bytes)", len(a), len(b))
	}
}
