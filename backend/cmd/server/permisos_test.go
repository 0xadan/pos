// T-PC4-02 tanda 2: todos los patrones del servidor tienen que estar
// clasificados para el Cajero (RF-26 PC-4, supuesto 2, segunda mirada 6).
// Una ruta nueva obliga a decidir en permisos.Vedadas o permisos.Permitidas.
package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"pos/backend/internal/shared/permisos"
)

var (
	reRegistro = regexp.MustCompile(`mux\.Handle(?:Func)?\(\s*("[^"]*")(?:\s*\+\s*(\w+))?`)
	reConst    = regexp.MustCompile(`(\w+)\s*=\s*"(/[^"]*)"`)
)

// patronesDelServidor recorre el código de los módulos y junta los patrones que
// registran en el mux (más GET /salud, de servidor.NuevoMux).
func patronesDelServidor(t *testing.T) []string {
	t.Helper()
	vistos := map[string]bool{}
	recorrer := func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(ruta, ".go") || strings.HasSuffix(ruta, "_test.go") {
			return err
		}
		src, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		consts := map[string]string{}
		for _, m := range reConst.FindAllStringSubmatch(string(src), -1) {
			consts[m[1]] = m[2]
		}
		for _, m := range reRegistro.FindAllStringSubmatch(string(src), -1) {
			p := strings.Trim(m[1], `"`)
			if m[2] != "" {
				v, ok := consts[m[2]]
				if !ok {
					t.Errorf("%s: no pude resolver la constante %s del patrón %q", ruta, m[2], p)
					continue
				}
				p += v
			}
			vistos[p] = true
		}
		return nil
	}
	// Los módulos y, además, las rutas propias de este paquete (recuperar una copia).
	for _, raiz := range []string{"../../internal", "."} {
		if err := filepath.WalkDir(raiz, recorrer); err != nil {
			t.Fatal(err)
		}
	}
	vistos["GET /salud"] = true
	var out []string
	for p := range vistos {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// RF-26 PC-4: ninguna ruta del servidor queda sin clasificar (no falla abierto).
func TestPermisos_TodosLosPatronesClasificados(t *testing.T) {
	patrones := patronesDelServidor(t)
	if len(patrones) < 150 {
		t.Fatalf("encontré solo %d patrones: el recorrido está roto", len(patrones))
	}
	for _, p := range patrones {
		v, perm := permisos.Vedadas[p], permisos.Permitidas[p]
		switch {
		case v && perm:
			t.Errorf("%q está en Vedadas y en Permitidas", p)
		case !v && !perm:
			t.Errorf("%q no está clasificado: agregalo a permisos.Vedadas o a permisos.Permitidas", p)
		}
	}
	// Y al revés: nada clasificado que no exista (un error de tipeo vedaría nada).
	existe := map[string]bool{}
	for _, p := range patrones {
		existe[p] = true
	}
	for _, mapa := range []map[string]bool{permisos.Vedadas, permisos.Permitidas} {
		for p := range mapa {
			if !existe[p] {
				t.Errorf("%q está clasificado pero ninguna ruta lo registra", p)
			}
		}
	}
}
