// RNF-08, RN-19, ADR 0039 (punto 2) y 0083 (auditoría 2026-12-22, A4): un pos-server que no puede arrancar no llega a tocar el
// trabajo de otro: toma el puerto antes de abrir la base y los workers arrancan recién con todo armado.
package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"net"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestRun_PuertoOcupadoNoTocaElOutbox(t *testing.T) {
	env, dir := envBase(t)
	apagar(t, arrancar(t, env))
	b, err := db.Abrir(t.Context(), filepath.Join(dir, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	f := db.Fecha(time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC))
	r, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES ('PruebaEnCurso', '{}', 'EN_PROCESO', 1, ?, ?)`, f, f) // lo está haciendo la otra instancia
	if err != nil {
		t.Fatal(err)
	}
	id, _ := r.LastInsertId()

	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	env["POS_DIRECCION"] = ln.Addr().String()
	esperarError(t, env)

	var estado string
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT estado FROM outbox WHERE id = ?`, id).Scan(&estado); err != nil {
		t.Fatal(err)
	}
	if estado != "EN_PROCESO" {
		t.Errorf("el segundo servidor dejó el evento %s; quiero EN_PROCESO (es de la otra instancia)", estado)
	}
}

// Lo que puede fallar al arrancar va antes que los workers; si no, una versión que no levanta puede pedir un CAE.
func TestRun_OrdenDelArranque(t *testing.T) {
	arch, err := parser.ParseFile(token.NewFileSet(), "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	pos := map[string]token.Pos{}
	ast.Inspect(arch, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "run" {
			return true
		}
		ast.Inspect(fn, func(m ast.Node) bool {
			if c, ok := m.(*ast.CallExpr); ok {
				nombre := ""
				switch f := c.Fun.(type) {
				case *ast.Ident:
					nombre = f.Name
				case *ast.SelectorExpr:
					nombre = f.Sel.Name
				}
				if _, ya := pos[nombre]; !ya {
					pos[nombre] = c.Pos()
				}
			}
			return true
		})
		return false
	})
	orden := []string{"Escuchar", "inicializar", "armarConfiguracion", "armarAsistente", "RecuperarHuerfanos", "Correr", "seguirCobrosQR", "Serve"}
	for i, n := range orden {
		if pos[n] == token.NoPos {
			t.Fatalf("run no llama a %s", n)
		}
		if i > 0 && pos[n] < pos[orden[i-1]] {
			t.Errorf("%s va antes que %s", n, orden[i-1])
		}
	}
}
