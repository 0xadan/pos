// RF-56 RN-24 RN-11 PC-5 H6: migración 0050_pendientes_menores.sql (uso de quitar fondo de solo
// agregado, trigger de receptor en INSERT de venta, índices de cuit_rubro y dispositivo).
package migrations_test

import "testing"

func TestMigracion0050_PendientesMenores(t *testing.T) {
	f := nuevoFixtureReceptor(t)
	b := f.b
	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 50 AND nombre = '0050_pendientes_menores.sql'"); n != 1 {
		t.Fatal("falta 0050_pendientes_menores.sql en schema_migraciones")
	}

	// (b) receptor al insertar la venta: sin receptor pasa, válido pasa, incompleto aborta.
	nuevaVenta(t, b, 1, f.turno, f.usuario, f.caja, "EnCurso")
	conReceptor := func(n int64, tipo, nro, cond any) error {
		return exec(t, b, `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id,
			fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at,
			receptor_doc_tipo, receptor_doc_nro, receptor_condicion_iva) VALUES (?, ?, ?, ?, ?, 0, 0, 0, 'Cancelada', 0, ?, ?, ?, ?)`,
			n, f.turno, f.usuario, f.caja, ahora, ahora, tipo, nro, cond)
	}
	if err := conReceptor(2, 96, "12345678", 5); err != nil {
		t.Errorf("receptor válido rechazado: %v", err)
	}
	if err := conReceptor(3, 96, nil, 5); err == nil {
		t.Error("aceptó un receptor incompleto")
	}
	if err := conReceptor(4, 96, "123", 5); err == nil {
		t.Error("aceptó un DNI de forma inválida")
	}

	// (a) uso de quitar fondo: solo agregado.
	prod := productoDePrueba(t, b, "Yerba")
	const insUso = `INSERT INTO foto_quitar_fondo_uso (producto_id, usuario_id, dispositivo_id, created_at) VALUES (?, ?, ?, ?)`
	id := debeAndar(t, b, insUso, prod, f.usuario, f.caja, ahora)
	if err := exec(t, b, insUso, prod, f.usuario, nil, ahora); err != nil {
		t.Errorf("dispositivo NULL rechazado: %v", err)
	}
	if err := exec(t, b, "UPDATE foto_quitar_fondo_uso SET usuario_id = usuario_id WHERE id = ?", id); err == nil {
		t.Error("aceptó un UPDATE")
	}
	if err := exec(t, b, "DELETE FROM foto_quitar_fondo_uso WHERE id = ?", id); err == nil {
		t.Error("aceptó un DELETE")
	}
	if err := exec(t, b, "INSERT OR REPLACE INTO foto_quitar_fondo_uso (id, producto_id, usuario_id, dispositivo_id, created_at) VALUES (?, ?, ?, ?, ?)",
		id, prod, f.usuario, f.caja, ahora); err == nil {
		t.Error("aceptó un REPLACE")
	}

	// (c) y (d) índices.
	for _, ix := range []string{"foto_quitar_fondo_uso_fecha", "cuit_rubro_rubro", "dispositivo_operador"} {
		if n := contar(t, b, "SELECT count(*) FROM sqlite_master WHERE type = 'index' AND name = ?", ix); n != 1 {
			t.Errorf("falta el índice %s", ix)
		}
	}
}
