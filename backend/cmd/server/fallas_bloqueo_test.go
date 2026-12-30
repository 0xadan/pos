// T-PC6-11 (pruebas de fallas, RNF-14, RN-12, CP-30): base bloqueada por otra conexión mientras la caja cobra.
// Corre run en el mismo proceso (arrancar). WAL deja leer, pero no escribir: el cobro falla después de que vence
// busy_timeout, con un error sin jerga, y al soltar el bloqueo el mismo envío confirma una sola venta.
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// RNF-14 RN-12 CP-30 @PC-1.
func TestFallas_BaseBloqueada(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	rutaDB := filepath.Join(dir, "pos.db")
	e := arrancar(t, env)
	defer apagar(t, e)
	l := nuevoLlamador(e.addr, sembrarSesion(t, dir))
	l.debe(t, http.StatusCreated, "POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo))
	sembrarNormalPorAPI(t, l.cliente(t), "Yerba Bloqueo", 495_000, codigoProducto(900), 1, nil)
	l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/escanear", map[string]any{"codigo": codigoProducto(900), "origen": "lector", "multiplicador": 1})
	cobro := map[string]any{"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 495_000, "efectivo_recibido_centavos": 495_000}}}

	// Otra conexión toma el candado de escritura.
	otra, err := sql.Open("sqlite", "file:"+rutaDB+"?_pragma=busy_timeout(10000)")
	if err != nil {
		t.Fatal(err)
	}
	defer otra.Close()
	conn, err := otra.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(t.Context(), "BEGIN EXCLUSIVE"); err != nil {
		t.Fatalf("BEGIN EXCLUSIVE: %v", err)
	}
	soltar := func() {
		_, _ = conn.ExecContext(context.WithoutCancel(t.Context()), "ROLLBACK")
		_ = conn.Close()
	}
	defer soltar()

	// El cobro falla después de busy_timeout (≥ 4,5 s, tope 15 s) con 5xx y sin jerga.
	t0 := time.Now()
	s, b, err := l.hacer("POST", "/api/caja/ticket/cobrar", cobro)
	if err != nil {
		t.Fatal(err)
	}
	if dur := time.Since(t0); dur < 4500*time.Millisecond || dur > 15*time.Second {
		t.Errorf("el cobro bloqueado tardó %v; quiero entre 4,5 s y 15 s", dur)
	}
	if s < 500 || s > 599 {
		t.Fatalf("cobrar con la base bloqueada = %d %s; quiero 5xx", s, b)
	}
	for _, jerga := range []string{"SQLITE", "sqlite", "database", "locked", "busy"} {
		if strings.Contains(string(b), jerga) {
			t.Errorf("el mensaje al usuario trae jerga %q: %s", jerga, b)
		}
	}

	// WAL deja leer: el ticket sigue respondiendo y no cambió nada.
	if tk := verTicket(t, l); tk.Venta == nil || tk.Venta.Estado != "EnCurso" || len(tk.Venta.Items) != 1 {
		t.Errorf("ticket con la base bloqueada = %+v; quiero la venta EnCurso con su ítem", tk.Venta)
	}
	d := abrirPlano(t, rutaDB)
	if n := contarSQL(t, d, `SELECT count(*) FROM pago`) + contarSQL(t, d, `SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'`); n != 0 {
		t.Errorf("el cobro fallido dejó %d filas (pago + VentaConfirmada); quiero 0", n)
	}

	// Se suelta el bloqueo: reintentar el mismo envío confirma una venta.
	soltar()
	l.debe(t, http.StatusOK, "POST", "/api/caja/ticket/cobrar", cobro)
	// Reenviar otra vez el mismo cuerpo después del éxito: el ticket ya no está abierto, no se crea nada.
	s, b, err = l.hacer("POST", "/api/caja/ticket/cobrar", cobro)
	if err != nil {
		t.Fatal(err)
	}
	if s != http.StatusConflict && s != http.StatusBadRequest {
		t.Errorf("reenvío después del éxito = %d %s; quiero rechazo 4xx (ticket vacío)", s, b)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM venta WHERE estado = 'Confirmada'`); n != 1 {
		t.Errorf("ventas confirmadas = %d; quiero 1", n)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM pago`); n != 1 {
		t.Errorf("PAGO = %d; quiero 1", n)
	}
	if n := contarSQL(t, d, `SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'`); n != 1 {
		t.Errorf("VentaConfirmada = %d; quiero 1", n)
	}
	esperarOutboxDrenado(t, dir)
	verificarInvariantes(t, rutaDB, invDrenado)
}
