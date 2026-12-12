// RN-09, CP-08 @PC-3 (T-PC3-05, ronda 1, seguridad INFO): el arranque tiene que cablear el tope del receptor al servicio
// de pos; si faltara, el tope valdría 0 (apagado) y nunca se pediría documento.
// Corrección H3 de PC-3 (RN-09, RN-23): pos (ConTopeReceptor) y pagos (ConFacturacionCobros) reciben la regla canónica
// fiscaldominio.ExigeIdentificacion, no una copia ni nil.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// llamadasA devuelve los argumentos de cada llamada a un método con ese nombre en main.go.
func llamadasA(t *testing.T, metodo string) [][]ast.Expr {
	t.Helper()
	arch, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var args [][]ast.Expr
	ast.Inspect(arch, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			if s, ok := c.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == metodo {
				args = append(args, c.Args)
			}
		}
		return true
	})
	return args
}

func mencionaSelector(n ast.Node, nombre string) bool {
	var ok bool
	ast.Inspect(n, func(m ast.Node) bool {
		if sel, es := m.(*ast.SelectorExpr); es && sel.Sel.Name == nombre {
			ok = true
		}
		return true
	})
	return ok
}

// esReglaCanonica: el argumento es exactamente fiscaldominio.ExigeIdentificacion.
func esReglaCanonica(e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "ExigeIdentificacion" {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "fiscaldominio"
}

func TestMain_CablaTopeReceptor(t *testing.T) {
	ll := llamadasA(t, "ConTopeReceptor")
	if len(ll) != 1 || len(ll[0]) != 2 {
		t.Fatalf("ConTopeReceptor: %d llamadas; quiero 1 con 2 argumentos (tope y regla)", len(ll))
	}
	if !mencionaSelector(ll[0][0], "ArcaTopeConsumidorFinalCentavos") {
		t.Error("el tope de ConTopeReceptor no sale de features.ArcaTopeConsumidorFinalCentavos")
	}
	if !esReglaCanonica(ll[0][1]) {
		t.Error("ConTopeReceptor no recibe fiscaldominio.ExigeIdentificacion")
	}
}

func TestMain_CablaReglaFacturacionCobros(t *testing.T) {
	ll := llamadasA(t, "ConFacturacionCobros")
	if len(ll) != 1 || len(ll[0]) != 3 {
		t.Fatalf("ConFacturacionCobros: %d llamadas; quiero 1 con 3 argumentos (outbox, tope y regla)", len(ll))
	}
	if !mencionaSelector(ll[0][1], "ArcaTopeConsumidorFinalCentavos") {
		t.Error("el tope de ConFacturacionCobros no sale de features.ArcaTopeConsumidorFinalCentavos")
	}
	if !esReglaCanonica(ll[0][2]) {
		t.Error("ConFacturacionCobros no recibe fiscaldominio.ExigeIdentificacion")
	}
}
