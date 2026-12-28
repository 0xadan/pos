// RN-26, 7.2 (T-NUE-132, propuesta 0132): la tabla comision_informada.
package migrations_test

import "testing"

func TestComisionInformada_SoloAgregado(t *testing.T) {
	e, ex, ok, cuenta := prepararComisiones(t)
	const ins = `INSERT INTO comision_informada (cuenta_cobro_id, id_externo, medio, cuotas, monto_centavos, comision_centavos, fecha_pago, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	id := ok(ins, e.cuenta, "mp:1", "QR", nil, 100_000, 800, ahora, ahora)
	ok(ins, e.cuenta, "mp:2", "TARJETA", 3, 100_000, 9_000, ahora, ahora)
	ok(ins, e.cuenta, "mp:3", "TARJETA", nil, 100_000, 100_000, ahora, ahora)
	ok(ins, e.cuenta, "mp:4", "TRANSFERENCIA", nil, 100_000, 0, ahora, ahora)
	for _, m := range []struct {
		nombre string
		args   []any
	}{
		{"id repetido", []any{e.cuenta, "mp:1", "QR", nil, 100_000, 800, ahora, ahora}},
		{"id vacío", []any{e.cuenta, "", "QR", nil, 100_000, 800, ahora, ahora}},
		{"medio EFECTIVO", []any{e.cuenta, "mp:9", "EFECTIVO", nil, 100_000, 800, ahora, ahora}},
		{"cuotas con QR", []any{e.cuenta, "mp:9", "QR", 3, 100_000, 800, ahora, ahora}},
		{"cuotas 0", []any{e.cuenta, "mp:9", "TARJETA", 0, 100_000, 800, ahora, ahora}},
		{"monto 0", []any{e.cuenta, "mp:9", "QR", nil, 0, 0, ahora, ahora}},
		{"comisión negativa", []any{e.cuenta, "mp:9", "QR", nil, 100_000, -1, ahora, ahora}},
		{"comisión mayor al monto", []any{e.cuenta, "mp:9", "QR", nil, 100_000, 100_001, ahora, ahora}},
		{"fecha mal formada", []any{e.cuenta, "mp:9", "QR", nil, 100_000, 800, "2026-12-15", ahora}},
		{"cuenta inexistente", []any{9999, "mp:9", "QR", nil, 100_000, 800, ahora, ahora}},
	} {
		if err := ex(ins, m.args...); err == nil {
			t.Errorf("%s: se aceptó", m.nombre)
		}
	}
	if ex(`UPDATE comision_informada SET comision_centavos = 1 WHERE id = ?`, id) == nil {
		t.Error("se permitió UPDATE")
	}
	if ex(`DELETE FROM comision_informada WHERE id = ?`, id) == nil {
		t.Error("se permitió DELETE")
	}
	if ex(`INSERT OR REPLACE INTO comision_informada (id, cuenta_cobro_id, id_externo, medio, monto_centavos, comision_centavos, fecha_pago, created_at)
		VALUES (?, ?, 'mp:8', 'QR', 100000, 1, ?, ?)`, id, e.cuenta, ahora, ahora) == nil {
		t.Error("se permitió reemplazar una fila")
	}
	if n := cuenta(`SELECT count(*) FROM comision_informada`); n != 4 {
		t.Errorf("filas = %d; quiero 4", n)
	}
}
