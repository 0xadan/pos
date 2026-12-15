// RN-26, RF-22, 7.2: migración 0041_rentabilidad_comisiones.sql (T-PC5-06, tanda 1).
package migrations_test

import "testing"

type entornoComisiones struct {
	cuenta, usuario, turno, venta int64
}

func prepararComisiones(t *testing.T) (*entornoComisiones, func(q string, args ...any) error, func(q string, args ...any) int64, func(q string, args ...any) int) {
	t.Helper()
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 0, ahora)
	venta := nuevaVenta(t, b, 1, turno, usuario, caja, "Confirmada")
	debeAndar(t, b, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at) VALUES ('20123456786', 'Almacén', ?, ?)`, ahora, ahora)
	cuenta := debeAndar(t, b, `INSERT INTO cuenta_cobro (cuit, tipo, nombre, token_cifrado, mp_user_id, admite_transferencia, admite_qr, admite_tarjeta, created_at, updated_at)
		VALUES ('20123456786', 'MP', 'MP Principal', 'v1:a', '1001', 1, 1, 1, ?, ?)`, ahora, ahora)
	e := &entornoComisiones{cuenta: cuenta, usuario: usuario, turno: turno, venta: venta}
	return e,
		func(q string, args ...any) error { return exec(t, b, q, args...) },
		func(q string, args ...any) int64 { return debeAndar(t, b, q, args...) },
		func(q string, args ...any) int { return contar(t, b, q, args...) }
}

const insertarComision = `INSERT INTO comision_cobro (cuenta_cobro_id, medio, cuotas, comision_pb, vigente_desde, usuario_id, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?)`

// RN-26: comision_cobro es de solo agregado y valida medio, cuotas y puntos básicos.
func TestComisionCobro_SoloAgregado(t *testing.T) {
	e, ex, ok, cuenta := prepararComisiones(t)
	if n := cuenta("SELECT count(*) FROM schema_migraciones WHERE version = 41 AND nombre = '0041_rentabilidad_comisiones.sql'"); n != 1 {
		t.Fatal("falta 0041 en schema_migraciones")
	}
	id := ok(insertarComision, e.cuenta, "QR", nil, 99, ahora, e.usuario, ahora)
	ok(insertarComision, e.cuenta, "TARJETA", 3, 350, ahora, e.usuario, ahora)
	ok(insertarComision, e.cuenta, "TARJETA", nil, 250, ahora, e.usuario, ahora)
	ok(insertarComision, e.cuenta, "TRANSFERENCIA", nil, 0, ahora, e.usuario, ahora)
	ok(insertarComision, e.cuenta, "QR", nil, 10000, ahora, e.usuario, ahora)

	malos := []struct {
		nombre string
		args   []any
	}{
		{"medio EFECTIVO", []any{e.cuenta, "EFECTIVO", nil, 10, ahora, e.usuario, ahora}},
		{"cuotas con QR", []any{e.cuenta, "QR", 3, 10, ahora, e.usuario, ahora}},
		{"cuotas 0", []any{e.cuenta, "TARJETA", 0, 10, ahora, e.usuario, ahora}},
		{"cuotas 100", []any{e.cuenta, "TARJETA", 100, 10, ahora, e.usuario, ahora}},
		{"pb negativo", []any{e.cuenta, "QR", nil, -1, ahora, e.usuario, ahora}},
		{"pb sobre 10000", []any{e.cuenta, "QR", nil, 10001, ahora, e.usuario, ahora}},
		{"fecha mal formada", []any{e.cuenta, "QR", nil, 10, "2026-12-15", e.usuario, ahora}},
		{"cuenta inexistente", []any{9999, "QR", nil, 10, ahora, e.usuario, ahora}},
		{"usuario inexistente", []any{e.cuenta, "QR", nil, 10, ahora, 9999, ahora}},
	}
	for _, m := range malos {
		if err := ex(insertarComision, m.args...); err == nil {
			t.Errorf("%s: se aceptó", m.nombre)
		}
	}
	if err := ex(`UPDATE comision_cobro SET comision_pb = 1 WHERE id = ?`, id); err == nil {
		t.Error("se permitió UPDATE")
	}
	if err := ex(`DELETE FROM comision_cobro WHERE id = ?`, id); err == nil {
		t.Error("se permitió DELETE")
	}
	if err := ex(`INSERT OR REPLACE INTO comision_cobro (id, cuenta_cobro_id, medio, cuotas, comision_pb, vigente_desde, usuario_id, created_at)
		VALUES (?, ?, 'QR', NULL, 1, ?, ?, ?)`, id, e.cuenta, ahora, e.usuario, ahora); err == nil {
		t.Error("se permitió reemplazar una fila")
	}
}

// RN-26: la comisión real de pago y cobro_recibido es opcional, acotada e inmutable.
func TestPago_ComisionRealInmutable(t *testing.T) {
	e, ex, ok, cuenta := prepararComisiones(t)
	const insPago = `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, comision_real_centavos, created_at)
		VALUES (?, ?, ?, 'TRANSFERENCIA', 100000, ?, ?)`
	sin := ok(`INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
		VALUES (?, ?, ?, 'TRANSFERENCIA', 100000, ?)`, e.venta, e.turno, e.cuenta, ahora)
	con := ok(insPago, e.venta, e.turno, e.cuenta, 990, ahora)
	if n := cuenta("SELECT count(*) FROM pago WHERE id = ? AND comision_real_centavos IS NULL", sin); n != 1 {
		t.Error("un pago sin dato debe quedar con NULL")
	}
	for _, mal := range []int64{-1, 10000000001} {
		if err := ex(insPago, e.venta, e.turno, e.cuenta, mal, ahora); err == nil {
			t.Errorf("comision_real %d aceptada", mal)
		}
	}
	if err := ex(`UPDATE pago SET comision_real_centavos = 1 WHERE id = ?`, con); err == nil {
		t.Error("se cambió comision_real de un pago")
	}
	if err := ex(`UPDATE pago SET comision_real_centavos = 1 WHERE id = ?`, sin); err == nil {
		t.Error("se completó comision_real después del INSERT")
	}
	if err := ex(`UPDATE pago SET estado = 'ANULADO' WHERE id = ?`, con); err != nil {
		t.Errorf("el estado debe poder cambiar: %v", err)
	}

	// cobro_recibido.
	const insCR = `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, comision_real_centavos, created_at)
		VALUES (?, ?, 50000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?, ?)`
	cr := ok(insCR, e.cuenta, "mp-1", ahora, 495, ahora)
	crSin := ok(insCR, e.cuenta, "mp-2", ahora, nil, ahora)
	if err := ex(insCR, e.cuenta, "mp-3", ahora, -5, ahora); err == nil {
		t.Error("cobro_recibido aceptó comision_real negativa")
	}
	if err := ex(`UPDATE cobro_recibido SET comision_real_centavos = 1 WHERE id = ?`, cr); err == nil {
		t.Error("se cambió comision_real de un cobro recibido")
	}
	if err := ex(`UPDATE cobro_recibido SET comision_real_centavos = 1 WHERE id = ?`, crSin); err == nil {
		t.Error("se completó comision_real de un cobro recibido")
	}
	if err := ex(`UPDATE cobro_recibido SET estado = 'ARevisar' WHERE id = ?`, cr); err != nil {
		t.Errorf("el estado del cobro recibido debe poder cambiar: %v", err)
	}
	if err := ex(`UPDATE cobro_recibido SET pago_id = ? WHERE id = ?`, sin, crSin); err != nil {
		t.Errorf("vincular pago_id una vez debe andar: %v", err)
	}
}

// Reglas de registro: la excepción de id_externo de la 0007 sigue intacta.
func TestPagoInmutable_ExcepcionIDExternoIntacta(t *testing.T) {
	e, ex, ok, _ := prepararComisiones(t)
	manual := ok(`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, estado, aprobado_manual, created_at)
		VALUES (?, ?, 'TRANSFERENCIA', 30000, 'PENDIENTE', 1, ?)`, e.venta, e.turno, ahora)
	auto := ok(`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, estado, created_at)
		VALUES (?, ?, 'TRANSFERENCIA', 30000, 'PENDIENTE', ?)`, e.venta, e.turno, ahora)
	if err := ex(`UPDATE pago SET id_externo = 'mp-9' WHERE id = ?`, manual); err != nil {
		t.Errorf("vincular id_externo desde aprobado_manual debe andar: %v", err)
	}
	if err := ex(`UPDATE pago SET id_externo = 'mp-9' WHERE id = ?`, auto); err == nil {
		t.Error("id_externo duplicado/no manual aceptado")
	}
	if err := ex(`UPDATE pago SET id_externo = 'mp-10' WHERE id = ?`, auto); err == nil {
		t.Error("vincular id_externo en un pago no manual debe fallar")
	}
	if err := ex(`UPDATE pago SET id_externo = 'otro' WHERE id = ?`, manual); err == nil {
		t.Error("id_externo ya vinculado no puede cambiar")
	}
}
