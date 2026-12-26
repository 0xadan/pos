// RN-22, 7.2 (T-NUE-133, propuesta 0132): las tablas control_lote y control_lote_cierre.
package migrations_test

import "testing"

func TestControlLote_SoloAgregado(t *testing.T) {
	e, ex, ok, cuenta := prepararComisiones(t)
	otra := ok(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_tarjeta, created_at, updated_at) VALUES ('20123456786', 'MANUAL', 'Otra', 1, ?, ?)`, ahora, ahora)
	conciliar := func(cuenta int64, lote string) int64 {
		t.Helper()
		return ok(`INSERT INTO conciliacion_lote (turno_id, cuenta_cobro_id, lote, esperado_centavos, conciliado, usuario_id, created_at)
			VALUES (?, ?, ?, 5000, 0, ?, ?)`, e.turno, cuenta, lote, e.usuario, ahora)
	}
	del12, del13, ajeno := conciliar(e.cuenta, "12"), conciliar(e.cuenta, "13"), conciliar(otra, "12")

	const ins = `INSERT INTO control_lote (cuenta_cobro_id, lote, esperado_centavos, declarado_centavos, diferencia_centavos, cerrado, nota, usuario_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	id := ok(ins, e.cuenta, "12", 5000, 5000, 0, 1, nil, e.usuario, ahora)
	ok(ins, e.cuenta, "12", 5000, 4000, -1000, 0, nil, e.usuario, ahora)
	ok(ins, e.cuenta, "12", 5000, 4000, -1000, 1, "Devolución", e.usuario, ahora)
	for _, m := range []struct {
		nombre string
		args   []any
	}{
		{"diferencia mal calculada", []any{e.cuenta, "12", 5000, 4000, 1000, 0, nil, e.usuario, ahora}},
		{"coincide y sin cerrar", []any{e.cuenta, "12", 5000, 5000, 0, 0, nil, e.usuario, ahora}},
		{"cerrado con diferencia y sin nota", []any{e.cuenta, "12", 5000, 4000, -1000, 1, nil, e.usuario, ahora}},
		{"nota vacía", []any{e.cuenta, "12", 5000, 4000, -1000, 1, " ", e.usuario, ahora}},
		{"declarado negativo", []any{e.cuenta, "12", 5000, -1, -5001, 0, nil, e.usuario, ahora}},
		{"lote vacío", []any{e.cuenta, " ", 5000, 5000, 0, 1, nil, e.usuario, ahora}},
		{"cuenta inexistente", []any{9999, "12", 5000, 5000, 0, 1, nil, e.usuario, ahora}},
		{"fecha mal formada", []any{e.cuenta, "12", 5000, 5000, 0, 1, nil, e.usuario, "2026-12-15"}},
	} {
		if ex(ins, m.args...) == nil {
			t.Errorf("%s: se aceptó", m.nombre)
		}
	}

	const insCierre = `INSERT INTO control_lote_cierre (control_lote_id, conciliacion_lote_id, created_at) VALUES (?, ?, ?)`
	ok(insCierre, id, del12, ahora)
	for nombre, conciliacion := range map[string]int64{"repetido": del12, "de otro lote": del13, "de otra cuenta": ajeno, "inexistente": 9999} {
		if ex(insCierre, id, conciliacion, ahora) == nil {
			t.Errorf("cierre %s: se aceptó", nombre)
		}
	}
	for _, q := range []string{
		`UPDATE control_lote SET nota = 'x'`, `DELETE FROM control_lote`,
		`UPDATE control_lote_cierre SET created_at = created_at`, `DELETE FROM control_lote_cierre`,
		`INSERT OR REPLACE INTO control_lote SELECT * FROM control_lote WHERE id = 1`,
		`INSERT OR REPLACE INTO control_lote_cierre SELECT * FROM control_lote_cierre`,
	} {
		if ex(q) == nil {
			t.Errorf("se permitió %s", q)
		}
	}
	if n := cuenta(`SELECT (SELECT count(*) FROM control_lote) * 10 + (SELECT count(*) FROM control_lote_cierre)`); n != 31 {
		t.Errorf("filas = %d; quiero 3 controles y 1 cierre", n)
	}
}
