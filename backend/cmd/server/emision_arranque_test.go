// RN-10, CP-24, RF-10 @PC-3 (T-PC3-03, tanda T4): cableado de la emisión en cmd/server.
//
// Contrato fijado: run arma el Emisor (ClienteWSFE sobre wsfeDe(modoARCA), el TA ya existente) y registra el manejador
// de ComprobanteEmisionPedida en el outbox ANTES de RecuperarHuerfanos. Con POS_ARCA=falso y sin comprobantes ni CUIT
// con punto de venta, el arranque no se rompe. El WSFE real se arma una sola vez (un único cliente HTTP, T-PC3-02):
// wsfeDe se llama una vez en el código de producción de cmd/server. NO se conecta VentaConfirmada (T-PC3-04).
package main

import (
	"encoding/json"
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

// Plan 8a: arranque con POS_ARCA=falso, sin comprobantes ni CUIT con punto de venta.
// Un evento pendiente de emisión tiene manejador (si no, RecuperarHuerfanos avisa "sin manejador").
func TestArranque_POSARCAFalsoSinComprobantes(t *testing.T) {
	env, dir := envBase(t)
	env["POS_ARCA"] = "falso"
	apagar(t, arrancar(t, env)) // crea y migra la base

	b, err := db.Abrir(t.Context(), filepath.Join(dir, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	ahora := db.Fecha(time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC))
	if _, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO outbox
		(evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES ('ComprobanteEmisionPedida', '{"comprobante_id":9999}', 'PENDIENTE', 0, ?, ?)`, ahora, ahora); err != nil {
		t.Fatal(err)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}

	e := arrancar(t, env) // no se rompe; listo llega después de RecuperarHuerfanos
	apagar(t, e)

	for _, l := range strings.Split(strings.TrimSpace(e.stderr.String()), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) == nil && strings.Contains(l, "ComprobanteEmisionPedida") &&
			(m["level"] == "WARN" || m["level"] == "ERROR") {
			t.Errorf("el evento ComprobanteEmisionPedida no tiene manejador registrado: %s", l)
		}
	}
}

// T-PC3-02 (deuda): el WSFE real reusa un único cliente HTTP, o sea que main lo arma una sola vez.
// Se cuentan las llamadas a wsfeDe en el AST del código de producción (no depende del formato ni de los comentarios).
func TestArranque_WSFEUnicoCliente(t *testing.T) {
	fset := token.NewFileSet()
	archivos, err := filepath.Glob("*.go")
	if err != nil || len(archivos) == 0 {
		t.Fatalf("no encontré las fuentes de cmd/server: %v", err)
	}
	llamadas := 0
	for _, a := range archivos {
		if strings.HasSuffix(a, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, a, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if id, ok := c.Fun.(*ast.Ident); ok && id.Name == "wsfeDe" {
					llamadas++
				}
			}
			return true
		})
	}
	if llamadas != 1 {
		t.Errorf("wsfeDe se llama %d veces en cmd/server; quiero 1 (un único cliente WSFE)", llamadas)
	}
}
