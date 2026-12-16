// RF-09 RF-10 RF-11 (T-PC6-16, tanda 2): run() compara POS_ARCA con el entorno guardado en la base.
// Los casos que no arrancan cortan antes de la red; nunca se arranca con produccion/homologacion un caso que arrancaría.
package main

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

var fechaEntorno = db.Fecha(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))

// baseSembrada crea la base con un arranque en falso, guarda el entorno y siembra con sembrar(ejecutar).
func baseSembrada(t *testing.T, guardado string, sembrar func(ejecutar func(q string, args ...any))) (map[string]string, string) {
	t.Helper()
	env, dir := envBase(t)
	env["POS_ARCA"] = "falso"
	apagar(t, arrancar(t, env))
	b, err := db.Abrir(t.Context(), filepath.Join(dir, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := b.Cerrar(); err != nil {
			t.Fatal(err)
		}
	}()
	conn, err := b.Escritor().Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ej := func(q string, args ...any) {
		t.Helper()
		if _, err := conn.ExecContext(t.Context(), q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	ej(`PRAGMA foreign_keys = OFF`)
	ej(`INSERT OR REPLACE INTO entorno_arca (id, entorno, actualizado_en) VALUES (1, ?, ?)`, guardado, fechaEntorno)
	sembrar(ej)
	return env, dir
}

func eventoPendiente(nombre, payload string) func(func(string, ...any)) {
	return func(ej func(string, ...any)) {
		ej(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES (?, ?, 'PENDIENTE', 0, ?, ?)`,
			nombre, payload, fechaEntorno, fechaEntorno)
	}
}

func comprobanteSembrado(ej func(string, ...any)) {
	ej(`INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (999, '20123456786', 2, 11, 99, '0', 5, 100000, 'PendienteCAE', 0, ?, ?)`,
		fechaEntorno, fechaEntorno)
}

// noArranca corre run con el entorno dado y verifica el mensaje y que el evento siga intacto.
func noArranca(t *testing.T, env map[string]string, dir, evento string) string {
	t.Helper()
	salida := esperarError(t, env)
	if !strings.Contains(salida, "no arranca") {
		t.Errorf("stderr sin \"no arranca\":\n%s", salida)
	}
	if evento != "" {
		b, err := db.Abrir(context.Background(), filepath.Join(dir, "pos.db"), migrations.Archivos)
		if err != nil {
			t.Fatal(err)
		}
		defer b.Cerrar()
		var n int
		if err := b.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM outbox WHERE evento = ? AND estado = 'PENDIENTE' AND intentos = 0`, evento).Scan(&n); err != nil || n != 1 {
			t.Errorf("evento %s PENDIENTE con intentos=0: n=%d err=%v", evento, n, err)
		}
	}
	return salida
}

func TestEntornoARCA_A1_ComprobanteHomologacionConProduccion(t *testing.T) {
	env, dir := baseSembrada(t, "homologacion", comprobanteSembrado)
	env["POS_ARCA"] = "produccion"
	salida := noArranca(t, env, dir, "")
	if !strings.Contains(salida, "produccion-arca.md") {
		t.Errorf("stderr sin la referencia al runbook:\n%s", salida)
	}
}

func TestEntornoARCA_A3_VentaFacturacionPedidaPendiente(t *testing.T) {
	env, dir := baseSembrada(t, "homologacion", eventoPendiente("VentaFacturacionPedida", `{"venta_id":999}`))
	env["POS_ARCA"] = "produccion"
	salida := noArranca(t, env, dir, "VentaFacturacionPedida")
	if !strings.Contains(salida, "produccion-arca.md") {
		t.Errorf("stderr sin la referencia al runbook:\n%s", salida)
	}
}

func TestEntornoARCA_A3b_VentaConfirmadaConPolitica(t *testing.T) {
	env, dir := baseSembrada(t, "homologacion", eventoPendiente("VentaConfirmada", `{"venta_id":999,"politica":"AUTOMATICA"}`))
	env["POS_ARCA"] = "produccion"
	salida := noArranca(t, env, dir, "VentaConfirmada")
	if !strings.Contains(salida, "produccion-arca.md") {
		t.Errorf("stderr sin la referencia al runbook:\n%s", salida)
	}
}

func TestEntornoARCA_A4_ProduccionGuardadoConOtroModo(t *testing.T) {
	for _, modo := range []string{"homologacion", "falso"} {
		t.Run(modo, func(t *testing.T) {
			env, dir := baseSembrada(t, "produccion", eventoPendiente("VentaFacturacionPedida", `{"venta_id":999}`))
			env["POS_ARCA"] = modo
			noArranca(t, env, dir, "VentaFacturacionPedida")
		})
	}
}

func TestEntornoARCA_A2_BaseNuevaConFalsoQuedaFalso(t *testing.T) {
	env, dir := envBase(t)
	env["POS_ARCA"] = "falso"
	apagar(t, arrancar(t, env))
	b, err := db.Abrir(t.Context(), filepath.Join(dir, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	var modo string
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT entorno FROM entorno_arca WHERE id = 1`).Scan(&modo); err != nil || modo != "falso" {
		t.Errorf("entorno_arca = %q (err %v); quiero falso", modo, err)
	}
}

// RF-09 RF-10 RF-11 (T-PC6-16, F4 ronda 1, hallazgo bloqueante de revisor-pruebas): run() verifica el entorno de
// ARCA una sola vez, despues de inicializar y antes de outbox, worker, puertos de ARCA y servidor; y corta si falla.
func TestArranque_OrdenVerificacionEntornoARCA(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	var run *ast.FuncDecl
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == "run" && fd.Recv == nil {
			run = fd
		}
	}
	if run == nil {
		t.Fatal("no encontre run() en main.go")
	}
	pos := map[string][]token.Pos{}
	var verif *ast.IfStmt
	ast.Inspect(run.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			nombre := ""
			switch fn := x.Fun.(type) {
			case *ast.Ident:
				nombre = fn.Name
			case *ast.SelectorExpr:
				nombre = fn.Sel.Name
				if id, ok := fn.X.(*ast.Ident); ok {
					pos[id.Name+"."+fn.Sel.Name] = append(pos[id.Name+"."+fn.Sel.Name], x.Pos())
				}
			}
			pos[nombre] = append(pos[nombre], x.Pos())
		case *ast.IfStmt:
			if as, ok := x.Init.(*ast.AssignStmt); ok && len(as.Rhs) == 1 {
				if c, ok := as.Rhs[0].(*ast.CallExpr); ok {
					if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "verificarEntornoARCA" {
						verif = x
					}
				}
			}
		}
		return true
	})
	if len(pos["verificarEntornoARCA"]) != 1 || verif == nil {
		t.Fatalf("verificarEntornoARCA se llama %d veces en run (como init de un if); quiero 1", len(pos["verificarEntornoARCA"]))
	}
	v := pos["verificarEntornoARCA"][0]
	if ini := pos["inicializar"]; len(ini) != 1 || ini[0] >= v {
		t.Errorf("verificarEntornoARCA tiene que ir despues de inicializar")
	}
	despues := []string{"outbox.Nuevo", "Correr", "RecuperarHuerfanos", "puertosARCA", "wsaaDe", "wsfeDe",
		"fiscalservicio.NuevoProveedorTA", "Listen", "net.Listen", "Serve"}
	for _, nombre := range despues {
		for _, p := range pos[nombre] {
			if p < v {
				t.Errorf("%s (linea %d) corre antes de verificarEntornoARCA (linea %d)", nombre,
					fset.Position(p).Line, fset.Position(v).Line)
			}
		}
	}
	if len(pos["outbox.Nuevo"]) == 0 || len(pos["Correr"]) == 0 {
		t.Errorf("no encontre outbox.Nuevo o Correr en run: la prueba perdio su referencia")
	}
	corta := false
	for _, st := range verif.Body.List {
		if _, ok := st.(*ast.ReturnStmt); ok {
			corta = true
		}
	}
	if !corta {
		t.Errorf("el if de verificarEntornoARCA tiene que cortar con return")
	}
}
