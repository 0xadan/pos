// RN-23.3, RN-04 @PC-3 (auditoría 2026-12-22, C1): el arranque conecta el vínculo de Alt+W con los cobros recibidos. Si
// faltara, una transferencia de cuenta corriente volvería a salir con dos Facturas C sin que falle nada más.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestCmdServer_CableaVinculoCobroCC(t *testing.T) {
	arch, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	conectado := 0
	ast.Inspect(arch, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if s, ok := c.Fun.(*ast.SelectorExpr); !ok || s.Sel.Name != "ConVinculoCobros" || len(c.Args) != 1 {
			return true
		}
		ast.Inspect(c.Args[0], func(m ast.Node) bool {
			if s, ok := m.(*ast.SelectorExpr); ok && s.Sel.Name == "VincularTransferenciaManual" {
				conectado++
			}
			return true
		})
		return true
	})
	if conectado != 1 {
		t.Fatalf("ConVinculoCobros con VincularTransferenciaManual: %d en main.go; quiero 1", conectado)
	}
}
