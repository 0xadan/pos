// T-DIS-06 (decisión 1), RF-21, RNF-12: GET /api/clientes/{id}/movimientos trae, en cada movimiento, el número de
// ticket de su venta (null si no viene de una venta) y el saldo después de ese movimiento (centavos int64).
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

func TestHTTP_MovimientosCliente_TicketYSaldoCorrido(t *testing.T) {
	a := nuevaAPIConFiado(t, true, true)
	a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).quiere(t, http.StatusCreated)
	r := a.post("/api/clientes", `{"nombre":"Juan Pérez","limite_centavos":5000000,"saldo_inicial_centavos":1500000}`).
		quiere(t, http.StatusCreated)
	var cli struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	if err := json.Unmarshal(r.cuerpo, &cli); err != nil {
		t.Fatal(err)
	}
	var turno, disp int64
	if err := a.base.Lector().QueryRowContext(t.Context(), `SELECT id, dispositivo_id FROM caja_turno WHERE estado = 'ABIERTO'`).
		Scan(&turno, &disp); err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) int64 {
		t.Helper()
		res, err := a.base.Escritor().ExecContext(t.Context(), q, args...)
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	venta := func(ticket, total int64, cuando time.Time) int64 {
		f := db.Fecha(cuando)
		return exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id, fecha_hora,
			total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, 'Confirmada', 0, ?)`, ticket, turno, a.dueno, disp, cli.Cliente.ID, f, total, total, f)
	}
	mov := func(ventaID any, tipo string, monto int64, cuando time.Time) {
		f := db.Fecha(cuando)
		exec(`INSERT INTO movimiento_cc (cliente_id, venta_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 0, ?, ?)`, cli.Cliente.ID, ventaID, turno, a.dueno, tipo, monto, f, f)
	}
	t1 := apertura.Add(time.Hour)
	mov(venta(81, 620_000, t1), "CARGO", 620_000, t1)
	mov(nil, "PAGO", -1_000_000, t1.Add(time.Hour))
	t3 := t1.Add(2 * time.Hour)
	mov(venta(84, 610_000, t3), "CARGO", 610_000, t3)
	mov(venta(85, 50_000, t3), "CARGO", 50_000, t3) // misma hora: desempata el id

	res := a.get(fmt.Sprintf("/api/clientes/%d/movimientos", cli.Cliente.ID)).quiere(t, http.StatusOK)
	if conDecimalesHTTP.Match(res.cuerpo) {
		t.Errorf("movimientos con decimales: %s", res.cuerpo)
	}
	var crudo struct {
		Cliente struct {
			SaldoCentavos int64 `json:"saldo_centavos"`
		} `json:"cliente"`
		Movimientos []map[string]json.RawMessage `json:"movimientos"`
	}
	if err := json.Unmarshal(res.cuerpo, &crudo); err != nil {
		t.Fatal(err)
	}
	quiero := []struct {
		tipo   string
		ticket string
		saldo  string
	}{
		{"CARGO", "85", "1780000"},
		{"CARGO", "84", "1730000"},
		{"PAGO", "null", "1120000"},
		{"CARGO", "81", "2120000"},
		{"SALDO_INICIAL", "null", "1500000"},
	}
	if len(crudo.Movimientos) != len(quiero) {
		t.Fatalf("movimientos = %s; quiero %d", res.cuerpo, len(quiero))
	}
	for i, q := range quiero {
		m := crudo.Movimientos[i]
		tk, okT := m["venta_numero_ticket"]
		sd, okS := m["saldo_despues_centavos"]
		if string(m["tipo"]) != `"`+q.tipo+`"` || !okT || string(tk) != q.ticket || !okS || string(sd) != q.saldo {
			t.Errorf("movimiento %d = tipo %s ticket %s saldo %s; quiero %s %s %s", i, m["tipo"], tk, sd, q.tipo, q.ticket, q.saldo)
		}
	}
	if crudo.Cliente.SaldoCentavos != 1_780_000 {
		t.Errorf("saldo del cliente = %d; quiero el del movimiento más nuevo (1780000)", crudo.Cliente.SaldoCentavos)
	}
}
