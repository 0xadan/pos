// 10.4 "Escritura atómica del archivo de PLU" (T-PC4-01, Tanda 2). Adaptador
// real del puerto servicio.DestinoPLU, siempre en t.TempDir().
//
// Contrato: package balanza; func NuevoArchivo() *Archivo;
// func (*Archivo) Escribir(ctx, ruta string, contenido []byte) (cambiado bool, err error):
// crea la carpeta (0755); si el contenido es igual no escribe; si no, escribe
// un temporal en la misma carpeta, fsync, rename y fsync de la carpeta; ante
// cualquier falla borra el temporal y deja el archivo anterior intacto.
package balanza_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/catalogo/adaptadores/balanza"
)

func nombres(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

// Falla del rename (el destino es una carpeta con contenido) y carpeta sin
// permiso: error, lo anterior intacto y ningún .tmp huérfano.
func TestExportarPLU_Atomico(t *testing.T) {
	a := balanza.NuevoArchivo()

	t.Run("rename imposible", func(t *testing.T) {
		dir := t.TempDir()
		destino := filepath.Join(dir, "plu.csv")
		if err := os.MkdirAll(filepath.Join(destino, "adentro"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := a.Escribir(t.Context(), destino, []byte("PLU;NOMBRE;PRECIO_KG;TIPO\r\n")); err == nil {
			t.Fatal("escribir sobre una carpeta debía fallar")
		}
		if st, err := os.Stat(filepath.Join(destino, "adentro")); err != nil || !st.IsDir() {
			t.Errorf("lo que había en el destino cambió: %v", err)
		}
		if got := nombres(t, dir); len(got) != 1 || got[0] != "plu.csv" {
			t.Errorf("carpeta = %v; quiero solo plu.csv (sin .tmp)", got)
		}
	})

	t.Run("carpeta sin permiso de escritura", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root ignora los permisos")
		}
		dir := t.TempDir()
		destino := filepath.Join(dir, "plu.csv")
		if err := os.WriteFile(destino, []byte("viejo"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(dir, 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
		if _, err := a.Escribir(t.Context(), destino, []byte("nuevo")); err == nil {
			t.Fatal("sin permiso de escritura debía fallar")
		}
		if b, _ := os.ReadFile(destino); string(b) != "viejo" {
			t.Errorf("plu.csv = %q; quiero «viejo» intacto", b)
		}
		if got := nombres(t, dir); len(got) != 1 {
			t.Errorf("carpeta = %v; quiero solo plu.csv", got)
		}
	})
}

// Éxito: solo queda plu.csv (carpeta nueva incluida); mismo contenido → no se
// reescribe (cambiado=false, mtime intacto).
func TestArchivo_SinTemporalesYContenidoIgual(t *testing.T) {
	a := balanza.NuevoArchivo()
	dir := filepath.Join(t.TempDir(), "balanza")
	destino := filepath.Join(dir, "plu.csv")
	contenido := []byte("PLU;NOMBRE;PRECIO_KG;TIPO\r\n101;Jamón Cocido;12000,00;PESABLE\r\n")

	cambiado, err := a.Escribir(t.Context(), destino, contenido)
	if err != nil || !cambiado {
		t.Fatalf("primera escritura = %v, %v; quiero cambiado", cambiado, err)
	}
	if got := nombres(t, dir); len(got) != 1 || got[0] != "plu.csv" {
		t.Errorf("carpeta = %v; quiero solo plu.csv", got)
	}
	viejo := mtimeViejo(t, destino)
	cambiado, err = a.Escribir(t.Context(), destino, contenido)
	if err != nil || cambiado {
		t.Fatalf("segunda escritura = %v, %v; quiero cambiado=false", cambiado, err)
	}
	if st, _ := os.Stat(destino); !st.ModTime().Equal(viejo) {
		t.Errorf("se reescribió: mtime %v", st.ModTime())
	}
	if b, _ := os.ReadFile(destino); string(b) != string(contenido) {
		t.Errorf("contenido = %q", b)
	}
	// Contenido distinto: se reescribe.
	if cambiado, err = a.Escribir(t.Context(), destino, []byte("otro")); err != nil || !cambiado {
		t.Errorf("contenido distinto = %v, %v; quiero cambiado", cambiado, err)
	}
}

// mtimeViejo fija una fecha vieja en el archivo para notar si se reescribe.
func mtimeViejo(t *testing.T, ruta string) (viejo time.Time) {
	t.Helper()
	viejo = time.Date(2001, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(ruta, viejo, viejo); err != nil {
		t.Fatal(err)
	}
	return viejo
}
