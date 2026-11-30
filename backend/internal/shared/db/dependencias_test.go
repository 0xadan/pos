// RNF-14 y CLAUDE.md (Stack, versiones fijas): modernc.org/sqlite v1.63.0 con
// modernc.org/libc v1.80.1 exacta (si no coinciden, el driver puede romperse) y
// lint compilando sin CGO. Plan T-PC1-03, "control de dependencias".
package db_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// requeridas lee las líneas "módulo versión" de los require de go.mod.
func requeridas(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	versiones := map[string]string{}
	enBloque := false
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		switch {
		case l == "require (":
			enBloque = true
			continue
		case enBloque && l == ")":
			enBloque = false
			continue
		case strings.HasPrefix(l, "require "):
			l = strings.TrimPrefix(l, "require ")
		case !enBloque:
			continue
		}
		if campos := strings.Fields(l); len(campos) >= 2 {
			versiones[campos[0]] = campos[1]
		}
	}
	return versiones
}

func TestDependencias_SQLiteYLibcFijas(t *testing.T) {
	v := requeridas(t)
	quiero := map[string]string{
		"modernc.org/sqlite": "v1.63.0",
		"modernc.org/libc":   "v1.80.1",
	}
	for mod, ver := range quiero {
		if v[mod] != ver {
			t.Errorf("go.mod: %s = %q; quiero %s (aprobada por el Dueño)", mod, v[mod], ver)
		}
	}
}

// CLAUDE.md (Stack: modernc sin CGO): make lint compila con CGO_ENABLED=0.
func TestDependencias_LintSinCGO(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	var receta []string
	dentro := false
	for _, l := range strings.Split(string(b), "\n") {
		switch {
		case strings.HasPrefix(l, "lint:"):
			dentro = true
		case dentro && strings.HasPrefix(l, "\t"):
			receta = append(receta, l)
		case dentro:
			dentro = false
		}
	}
	if len(receta) == 0 {
		t.Fatal("no encontré el objetivo lint en el Makefile")
	}
	unida := strings.Join(strings.Fields(strings.ReplaceAll(strings.Join(receta, " "), "\\", " ")), " ")
	if strings.Contains(unida, "CGO_ENABLED=0 go build") {
		return
	}
	t.Errorf("make lint no compila con CGO_ENABLED=0 go build; receta:\n%s", strings.Join(receta, "\n"))
}
