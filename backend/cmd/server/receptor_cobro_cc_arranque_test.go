// RN-09, CP-08 @PC-3 (T-PC3-12): el arranque cablea las tres dependencias del receptor del cobro de cuenta (Alt+W). Si faltaran,
// el cobro digital falla (ConReceptorCC nil) o, peor, el tope valdría 0 y nunca se pediría documento.
//
// Contrato: main.go llama una vez a svcContabilidad.ConReceptorCC(tope, exige, validar) con
//   - tope que lee features.ArcaTopeConsumidorFinalCentavos,
//   - exige = fiscaldominio.ExigeIdentificacion,
//   - validar = una función no nil (usa fiscaldominio.ValidarReceptor y la caché arca_condicion_iva con la q de la tx).
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestCmdServer_CableaReceptorCobroCC(t *testing.T) {
	arch, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var llamadas int
	var conTope, conExige, validarNoNil bool
	menciona := func(n ast.Node, nombre string) bool {
		var ok bool
		ast.Inspect(n, func(m ast.Node) bool {
			if sel, es := m.(*ast.SelectorExpr); es && sel.Sel.Name == nombre {
				ok = true
			}
			return true
		})
		return ok
	}
	ast.Inspect(arch, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		s, ok := c.Fun.(*ast.SelectorExpr)
		if !ok || s.Sel.Name != "ConReceptorCC" {
			return true
		}
		llamadas++
		if len(c.Args) != 3 {
			return true
		}
		conTope = menciona(c.Args[0], "ArcaTopeConsumidorFinalCentavos")
		conExige = menciona(c.Args[1], "ExigeIdentificacion")
		if id, nil_ := c.Args[2].(*ast.Ident); !(nil_ && id.Name == "nil") {
			validarNoNil = true
		}
		return true
	})
	if llamadas != 1 {
		t.Fatalf("ConReceptorCC: %d llamadas en main.go; quiero 1", llamadas)
	}
	if !conTope {
		t.Error("el tope de ConReceptorCC no sale de features.ArcaTopeConsumidorFinalCentavos")
	}
	if !conExige {
		t.Error("ConReceptorCC no recibe fiscaldominio.ExigeIdentificacion")
	}
	if !validarNoNil {
		t.Error("ConReceptorCC no recibe un validador no nil")
	}
}
