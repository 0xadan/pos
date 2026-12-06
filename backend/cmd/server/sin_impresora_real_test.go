// CLAUDE.md "Pruebas automáticas: nunca la impresora real" y RNF-05
// (T-PC1-17): ninguna prueba nombra el dispositivo real, las ayudas de
// cmd/server fijan POS_IMPRESORA=falso y también `make dev-backend` y el
// servidor de Playwright (frontend/e2e/servidor.sh).
package main

import (
	"bufio"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// raizRepo es la raíz del repositorio desde backend/cmd/server.
var raizRepo = filepath.Join("..", "..", "..")

// CLAUDE.md RNF-05
func TestSinImpresoraReal(t *testing.T) {
	t.Run("las ayudas de cmd/server usan la impresora falsa", func(t *testing.T) {
		if got := entorno(nil)("POS_IMPRESORA"); got != "falso" {
			t.Fatalf("entorno(nil)(POS_IMPRESORA) = %q; quiero falso", got)
		}
		if got := entorno(map[string]string{"POS_DIR_DATOS": t.TempDir()})("POS_IMPRESORA"); got != "falso" {
			t.Fatalf("sin POS_IMPRESORA = %q; quiero falso", got)
		}
		otra := filepath.Join(t.TempDir(), "lp")
		if got := entorno(map[string]string{"POS_IMPRESORA": otra})("POS_IMPRESORA"); got != otra {
			t.Fatalf("con POS_IMPRESORA explícita = %q; quiero %q", got, otra)
		}
	})

	t.Run("ninguna prueba nombra el dispositivo real", func(t *testing.T) {
		// Armadas por partes para que este archivo no se encuentre a sí mismo.
		prohibidas := []string{"/dev/" + "epson-pos", "/dev/" + "usb/lp"}
		esPrueba := func(nombre string) bool {
			return strings.HasSuffix(nombre, "_test.go") || strings.HasSuffix(nombre, ".test.ts") ||
				strings.HasSuffix(nombre, ".spec.ts")
		}
		revisados := 0
		for _, dir := range []string{filepath.Join(raizRepo, "backend"), filepath.Join(raizRepo, "frontend", "src"),
			filepath.Join(raizRepo, "frontend", "e2e")} {
			err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() && (d.Name() == "node_modules" || d.Name() == "interfaz") {
					return filepath.SkipDir
				}
				if d.IsDir() || !(esPrueba(d.Name()) || filepath.Ext(d.Name()) == ".sh") {
					return nil
				}
				b, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				revisados++
				for _, prohibida := range prohibidas {
					if strings.Contains(string(b), prohibida) {
						t.Errorf("%s nombra %s: las pruebas usan la impresora falsa o rutas en t.TempDir()", p, prohibida)
					}
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		if revisados < 50 {
			t.Fatalf("revisé solo %d archivos de prueba: ¿cambió la estructura del repositorio?", revisados)
		}
	})

	t.Run("make dev-backend y el servidor de Playwright fijan POS_IMPRESORA=falso", func(t *testing.T) {
		receta := recetaMake(t, filepath.Join(raizRepo, "Makefile"), "dev-backend")
		if !strings.Contains(receta, "POS_IMPRESORA=falso") {
			t.Errorf("la receta dev-backend del Makefile no fija POS_IMPRESORA=falso:\n%s", receta)
		}
		sh, err := os.ReadFile(filepath.Join(raizRepo, "frontend", "e2e", "servidor.sh"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(sh), "export POS_IMPRESORA=falso") {
			t.Error("frontend/e2e/servidor.sh no exporta POS_IMPRESORA=falso")
		}
	})
}

// recetaMake devuelve las líneas de la receta de un objetivo del Makefile.
func recetaMake(t *testing.T, ruta, objetivo string) string {
	t.Helper()
	f, err := os.Open(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var sb strings.Builder
	dentro := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		linea := sc.Text()
		switch {
		case strings.HasPrefix(linea, objetivo+":"):
			dentro = true
		case dentro && strings.HasPrefix(linea, "\t"):
			sb.WriteString(linea + "\n")
		case dentro:
			return sb.String()
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if !dentro {
		t.Fatalf("no encontré el objetivo %s en %s", objetivo, ruta)
	}
	return sb.String()
}
