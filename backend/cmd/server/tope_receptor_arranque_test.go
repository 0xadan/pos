// RN-09, CP-08 @PC-3 (T-PC3-05, ronda 1, seguridad INFO): el arranque tiene que cablear el tope del receptor al servicio
// de pos; si faltara, el tope valdría 0 (apagado) y nunca se pediría documento.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestMain_CablaTopeReceptor(t *testing.T) {
	arch, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var llamadas, conTope int
	ast.Inspect(arch, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "ConTopeReceptor" {
			llamadas++
			if len(c.Args) == 1 {
				ast.Inspect(c.Args[0], func(m ast.Node) bool {
					if sel, ok := m.(*ast.SelectorExpr); ok && sel.Sel.Name == "ArcaTopeConsumidorFinalCentavos" {
						conTope++
					}
					return true
				})
			}
		}
		return true
	})
	if llamadas != 1 || conTope != 1 {
		t.Fatalf("ConTopeReceptor: %d llamadas, %d leyendo ArcaTopeConsumidorFinalCentavos; quiero 1 y 1", llamadas, conTope)
	}
}
