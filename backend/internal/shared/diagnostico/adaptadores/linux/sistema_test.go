// T-PC6-12 (RNF-04, RNF-05, RNF-15): el Sistema real sobre una raíz temporal.
package linux

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/diagnostico"
)

func nuevoTmp(t *testing.T) (*Sistema, string) {
	t.Helper()
	raiz := t.TempDir()
	return &Sistema{Raiz: raiz}, raiz
}

func escribir(t *testing.T, ruta, txt string, modo os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(txt), modo); err != nil {
		t.Fatal(err)
	}
}

func TestSistemaLinux(t *testing.T) {
	t.Run("Stat", func(t *testing.T) {
		s, raiz := nuevoTmp(t)
		escribir(t, filepath.Join(raiz, "a/b.txt"), "x", 0o640)
		if i, err := s.Stat("/a/b.txt"); err != nil || i.EsDir || i.Modo != 0o640 || i.EsDispositivo {
			t.Errorf("archivo: %+v %v", i, err)
		}
		if i, err := s.Stat("/a"); err != nil || !i.EsDir {
			t.Errorf("dir: %+v %v", i, err)
		}
		if _, err := s.Stat("/nada"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("no existe: %v", err)
		}
	})
	t.Run("PuedeLeer y PuedeEscribir", func(t *testing.T) {
		s, raiz := nuevoTmp(t)
		escribir(t, filepath.Join(raiz, "f"), "x", 0o600)
		if err := s.PuedeLeer("/f"); err != nil {
			t.Error(err)
		}
		if err := s.PuedeEscribir("/f"); err != nil {
			t.Error(err)
		}
		if err := s.PuedeLeer("/nada"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("leer inexistente: %v", err)
		}
		if os.Getuid() != 0 {
			if err := os.Chmod(filepath.Join(raiz, "f"), 0o400); err != nil {
				t.Fatal(err)
			}
			if err := s.PuedeEscribir("/f"); !errors.Is(err, fs.ErrPermission) {
				t.Errorf("escribir sólo lectura: %v", err)
			}
		}
	})
	t.Run("Leer acota a 64 KiB", func(t *testing.T) {
		s, raiz := nuevoTmp(t)
		escribir(t, filepath.Join(raiz, "g"), strings.Repeat("z", 200<<10), 0o600)
		b, err := s.Leer("/g")
		if err != nil || len(b) != 64<<10 {
			t.Errorf("len = %d, err = %v", len(b), err)
		}
		if _, err := s.Leer("/nada"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("inexistente: %v", err)
		}
	})
	t.Run("Listar", func(t *testing.T) {
		s, raiz := nuevoTmp(t)
		escribir(t, filepath.Join(raiz, "d/uno"), "abc", 0o600)
		if err := os.Mkdir(filepath.Join(raiz, "d/sub"), 0o755); err != nil {
			t.Fatal(err)
		}
		es, err := s.Listar("/d")
		if err != nil || len(es) != 2 {
			t.Fatalf("%v %v", es, err)
		}
		m := map[string]diagnostico.Entrada{}
		for _, e := range es {
			m[e.Nombre] = e
		}
		if m["uno"].Tamano != 3 || m["uno"].EsDir || !m["sub"].EsDir || m["uno"].ModTime.IsZero() {
			t.Errorf("entradas: %+v", m)
		}
		if _, err := s.Listar("/nada"); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("inexistente: %v", err)
		}
	})
	t.Run("Espacio", func(t *testing.T) {
		s, _ := nuevoTmp(t)
		libre, total, err := s.Espacio("/")
		if err != nil || total == 0 || libre > total {
			t.Errorf("libre=%d total=%d err=%v", libre, total, err)
		}
	})
	t.Run("EscribirPrueba no deja archivos", func(t *testing.T) {
		s, raiz := nuevoTmp(t)
		dur, err := s.EscribirPrueba("/", 4096)
		if err != nil || dur <= 0 {
			t.Errorf("dur=%v err=%v", dur, err)
		}
		if es, _ := os.ReadDir(raiz); len(es) != 0 {
			t.Errorf("quedaron %d archivos", len(es))
		}
		if _, err := s.EscribirPrueba("/nada", 10); err == nil {
			t.Error("tendría que fallar en una carpeta inexistente")
		}
	})
	t.Run("RSS", func(t *testing.T) {
		s, _ := nuevoTmp(t)
		if v, err := s.RSS(0); err != nil || v == 0 {
			t.Errorf("rss=%d err=%v", v, err)
		}
		if v, err := s.RSS(os.Getpid()); err != nil || v == 0 {
			t.Errorf("rss pid=%d err=%v", v, err)
		}
	})
	t.Run("Ejecutar rechaza comandos fuera de la lista", func(t *testing.T) {
		s, _ := nuevoTmp(t)
		if _, err := s.Ejecutar(context.Background(), "sh", "-c", "echo hola"); err == nil || errors.Is(err, diagnostico.ErrSinComando) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("Ejecutar sin comando", func(t *testing.T) {
		s, _ := nuevoTmp(t)
		s.DirsBin = []string{t.TempDir()}
		if _, err := s.Ejecutar(context.Background(), "lpstat", "-v"); !errors.Is(err, diagnostico.ErrSinComando) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("Ejecutar busca solo en las carpetas permitidas y no hereda el entorno", func(t *testing.T) {
		s, _ := nuevoTmp(t)
		bin := t.TempDir()
		escribir(t, filepath.Join(bin, "lpstat"), "#!/bin/sh\necho \"PATH=$PATH LC=$LC_ALL MP=$POS_MP_TOKEN\"\n", 0o755)
		s.DirsBin = []string{bin}
		t.Setenv("POS_MP_TOKEN", "MARCA-SECRETA")
		// Un lpstat en el PATH del proceso, fuera de las carpetas permitidas, no se usa.
		ajeno := t.TempDir()
		escribir(t, filepath.Join(ajeno, "timedatectl"), "#!/bin/sh\necho ajeno\n", 0o755)
		t.Setenv("PATH", ajeno+":/usr/bin:/bin")
		if _, err := s.Ejecutar(context.Background(), "timedatectl"); !errors.Is(err, diagnostico.ErrSinComando) {
			t.Errorf("usó el PATH del proceso: %v", err)
		}
		out, err := s.Ejecutar(context.Background(), "lpstat")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out, "MARCA-SECRETA") || !strings.Contains(out, "PATH="+pathSeguro) || !strings.Contains(out, "LC=C") {
			t.Errorf("entorno heredado: %q", out)
		}
	})
}
