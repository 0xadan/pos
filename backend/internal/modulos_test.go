// RNF-07 (monolito modular): exactamente los 10 módulos del documento maestro,
// cada uno con doc.go del mismo paquete y sin lógica. T-PC1-01.
package internal_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

var modulosRNF07 = []string{
	"backups", "catalogo", "compras_ia", "contabilidad", "fiscal",
	"hardware", "ofertas", "pagos", "pos", "shared",
}

func TestModulosRNF07(t *testing.T) {
	entradas, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entradas {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	sort.Strings(dirs)

	quiero := map[string]bool{}
	for _, m := range modulosRNF07 {
		quiero[m] = true
	}
	hay := map[string]bool{}
	for _, d := range dirs {
		hay[d] = true
		if !quiero[d] {
			t.Errorf("internal/%s no es un módulo de RNF-07", d)
		}
	}

	for _, m := range modulosRNF07 {
		t.Run(m, func(t *testing.T) {
			if !hay[m] {
				t.Fatalf("falta internal/%s", m)
			}
			ruta := filepath.Join(m, "doc.go")
			f, err := parser.ParseFile(token.NewFileSet(), ruta, nil, parser.ParseComments)
			if err != nil {
				t.Fatalf("doc.go de %s: %v", m, err)
			}
			if f.Name.Name != m {
				t.Errorf("%s declara package %s; quiero %s", ruta, f.Name.Name, m)
			}
			if f.Doc == nil {
				t.Errorf("%s sin comentario de paquete", ruta)
			}
			if len(f.Decls) != 0 || len(f.Imports) != 0 {
				t.Errorf("%s tiene declaraciones o imports; doc.go va sin lógica", ruta)
			}
		})
	}
}
