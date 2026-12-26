package migrations_test

import "testing"

// RF-02, 7.2 (propuesta 0138): la seña tiene de 1 a 30 letras y solo cambia con el ticket abierto o en espera.
func TestVentaSena(t *testing.T) {
	f := nuevoFixtureCF(t)
	venta := func(estado string) int64 {
		t.Helper()
		res, err := f.b.Escritor().ExecContext(t.Context(), `INSERT INTO venta
			(numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			SELECT max(numero_ticket) + 1, turno_id, usuario_id, dispositivo_id, fecha_hora, 100, 0, 100, ?, 0, created_at FROM venta`, estado)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := res.LastInsertId()
		return id
	}
	poner := func(id int64, sena any) error {
		return exec(t, f.b, "UPDATE venta SET sena = ? WHERE id = ?", sena, id)
	}
	for _, estado := range []string{"EnCurso", "Pausada"} {
		id := venta(estado)
		for _, s := range []any{"campera roja", "ññññññññññññññññññññññññññññññ", nil} {
			if err := poner(id, s); err != nil {
				t.Errorf("%s con %v: %v", estado, s, err)
			}
		}
		for _, s := range []any{"", "ñññññññññññññññññññññññññññññññ"} {
			if poner(id, s) == nil {
				t.Errorf("%s aceptó %q", estado, s)
			}
		}
	}
	for _, estado := range []string{"EsperandoPago", "Confirmada", "DevueltaParcial", "Anulada", "Cancelada"} {
		if poner(venta(estado), "x") == nil {
			t.Errorf("%s dejó cambiar la seña", estado)
		}
	}
}
