// T-PC1-24, RNF-05: la config vigente se escribe entera o no se escribe
// (temporal en la misma carpeta, fsync, rename, 0644).
//
// Contrato: func EscribirAtomico(ruta string, datos []byte) error
package archivo_test

import (
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/archivo"
)

func soloEstos(t *testing.T, dir string, quiero int) {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != quiero {
		t.Errorf("la carpeta tiene %d archivos %v; quiero %d (sin temporales)", len(es), es, quiero)
	}
}

func TestEscribirAtomico_CreaYReemplaza(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "comercio.json")
	for _, contenido := range []string{"uno largo largo", "dos"} {
		if err := archivo.EscribirAtomico(ruta, []byte(contenido)); err != nil {
			t.Fatalf("EscribirAtomico: %v", err)
		}
		b, err := os.ReadFile(ruta)
		if err != nil || string(b) != contenido {
			t.Fatalf("contenido = %q, %v; quiero %q", b, err, contenido)
		}
		fi, err := os.Stat(ruta)
		if err != nil || fi.Mode().Perm() != 0o644 {
			t.Fatalf("permisos = %v, %v; quiero 0644", fi.Mode().Perm(), err)
		}
		soloEstos(t, dir, 1)
	}
}

func TestEscribirAtomico_FallaSinDejarRestos(t *testing.T) {
	dir := t.TempDir()
	destino := filepath.Join(dir, "ocupado")
	if err := os.MkdirAll(filepath.Join(destino, "hijo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := archivo.EscribirAtomico(destino, []byte("x")); err == nil {
		t.Fatal("escribir sobre una carpeta no vacía tiene que fallar")
	}
	soloEstos(t, dir, 1)
	if err := archivo.EscribirAtomico(filepath.Join(dir, "no-existe", "a.json"), []byte("x")); err == nil {
		t.Fatal("carpeta inexistente: quiero error")
	}
}
