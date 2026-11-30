// RNF-12: el paquete de dinero no usa punto flotante (CLAUDE.md, "Reglas que no se rompen").
package dinero_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// RNF-12
func TestSinFloat_RNF12(t *testing.T) {
	entradas, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	revisados := 0
	prohibidos := map[string]bool{"float32": true, "float64": true, "complex64": true, "complex128": true}
	for _, e := range entradas {
		nombre := e.Name()
		if e.IsDir() || !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		archivo, err := parser.ParseFile(fset, nombre, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parsear %s: %v", nombre, err)
		}
		revisados++
		ast.Inspect(archivo, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				if prohibidos[x.Name] {
					t.Errorf("%s: usa %s", fset.Position(x.Pos()), x.Name)
				}
			case *ast.BasicLit:
				if x.Kind == token.FLOAT || x.Kind == token.IMAG {
					t.Errorf("%s: literal flotante %s", fset.Position(x.Pos()), x.Value)
				}
			case *ast.SelectorExpr: // strconv.ParseFloat, big.Float, math.Float64bits…
				if strings.Contains(x.Sel.Name, "Float") {
					t.Errorf("%s: usa %s", fset.Position(x.Pos()), x.Sel.Name)
				}
			}
			return true
		})
	}
	if revisados == 0 {
		t.Fatal("no hay archivos de producción en el paquete dinero")
	}
}
