// RN-03 RN-12 7.2 7.4 (T-NUE-124, propuesta 0131, 0123): el cobro de cuenta con QR o Point.
package migrations_test

import (
	"fmt"
	"testing"
)

func TestMigracion0123_IntentoCobroCC(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 0, ahora)
	venta := nuevaVenta(t, b, 1, turno, usuario, caja, "EsperandoPago")
	cliente := nuevoClienteSQL(t, b, "Marta", nil, nil, 0)
	debeAndar(t, b, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at) VALUES ('20123456786', 'A', ?, ?)`, ahora, ahora)
	cuenta := func(n string) int64 {
		return debeAndar(t, b, `INSERT INTO cuenta_cobro (cuit, tipo, nombre, token_cifrado, mp_user_id, admite_qr, created_at, updated_at)
			VALUES ('20123456786', 'MP', ?, 'v1:x', ?, 1, ?, ?)`, n, n, ahora, ahora)
	}
	c1, c2 := cuenta("A"), cuenta("B")
	alta := func(id, cta int64, clave, ref, estado string) error {
		return exec(t, b, `INSERT INTO intento_cobro_cc (id, cliente_id, cuenta_cobro_id, medio, monto_centavos, clave_solicitud, idempotency_key,
			external_reference, estado, vence_en, tope_centavos, a_favor, imprimir, usuario_id, dispositivo_id, created_at)
			VALUES (?, ?, ?, 'QR', 1000, ?, ?, ?, ?, ?, 0, 0, 0, ?, ?, ?)`, id, cliente, cta, clave, "u-"+clave, ref, estado, luego, usuario, caja, ahora)
	}
	deVenta := func(cta int64, n int) error {
		return exec(t, b, `INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference, estado, vence_en, imprimir, created_at)
			VALUES (?, ?, 'QR', ?, 1000, ?, ?, 'Creado', ?, 0, ?)`, venta, n, cta, fmt.Sprint("v-", n), fmt.Sprint("venta-1-", n), luego, ahora)
	}
	rechaza := func(que string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("se aceptó: %s", que)
		}
	}
	anda := func(que string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", que, err)
		}
	}
	set := func(s string, id int64) error {
		return exec(t, b, "UPDATE intento_cobro_cc SET "+s+" WHERE id = ?", id)
	}

	rechaza("referencia que no es la del intento", alta(1, c1, "k1", "cuenta-9", "Creado"))
	anda("alta", alta(1, c1, "k1", "cuenta-1", "Creado"))
	rechaza("segundo abierto de la cuenta", alta(2, c1, "k2", "cuenta-2", "Creado"))
	rechaza("una venta en una cuenta con cobro de deuda", deVenta(c1, 1))
	anda("venta en otra cuenta", deVenta(c2, 1))
	rechaza("cobro de deuda en una cuenta con venta", alta(2, c2, "k2", "cuenta-2", "Creado"))

	for _, s := range []string{"monto_centavos = 2", "cliente_id = 99", "clave_solicitud = 'z'", "idempotency_key = 'z'", "tope_centavos = 5",
		"receptor_doc_nro = '1'", "usuario_id = 99", "a_favor = 1", "estado = 'Aprobado', tardio = 'PENDIENTE'", "visto_en = created_at"} {
		rechaza("cambio "+s, set(s, 1))
	}
	anda("esperando", set("mp_order_id = 'ORD1', estado = 'EsperandoPago'", 1))
	rechaza("otra orden", set("mp_order_id = 'ORD2'", 1))
	rechaza("aprobado sin pago ni tardío", set("estado = 'Aprobado'", 1))
	anda("timeout", set("estado = 'Timeout'", 1))
	rechaza("Timeout no vuelve", set("estado = 'EsperandoPago'", 1))
	anda("aprobado tardío", set("estado = 'Aprobado', tardio = 'PENDIENTE', respuesta_json = '{\"id_externo\":\"mp:7\"}'", 1))
	rechaza("anotado sin pago", set("tardio = 'ANOTADO'", 1))
	rechaza("respuesta de uno cerrado", set("respuesta_json = '{}'", 1))

	pago := func(cli, cta int64, ext string) int64 {
		m := debeAndar(t, b, `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			VALUES (?, ?, ?, 'PAGO', -1000, 0, ?, ?)`, cli, turno, usuario, ahora, ahora)
		return debeAndar(t, b, `INSERT INTO pago (movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, id_externo, created_at)
			VALUES (?, ?, ?, 'QR', 1000, ?, ?)`, m, turno, cta, ext, ahora)
	}
	otro := nuevoClienteSQL(t, b, "Otro", nil, nil, 0)
	rechaza("pago de otro cliente", set(fmt.Sprintf("tardio = 'ANOTADO', pago_id = %d", pago(otro, c1, "mp:1")), 1))
	rechaza("pago de otra cuenta", set(fmt.Sprintf("tardio = 'ANOTADO', pago_id = %d", pago(cliente, c2, "mp:2")), 1))
	bueno := pago(cliente, c1, "mp:7")
	anda("anotado", set(fmt.Sprintf("tardio = 'ANOTADO', pago_id = %d", bueno), 1))
	rechaza("ya resuelto", set("tardio = 'DEVUELTO', pago_id = NULL", 1))
	rechaza("DELETE", exec(t, b, "DELETE FROM intento_cobro_cc"))
	rechaza("OR REPLACE", exec(t, b, "INSERT OR REPLACE INTO intento_cobro_cc SELECT * FROM intento_cobro_cc WHERE id = 1"))

	anda("otro cobro tras cerrar el primero", alta(2, c1, "k2", "cuenta-2", "Creado"))
	anda("rechazado", set("estado = 'Rechazado'", 2))
	anda("visto", set("visto_en = created_at", 2))
	rechaza("visto dos veces", set("visto_en = vence_en", 2))
	anda("tercero", alta(3, c1, "k3", "cuenta-3", "EsperandoPago"))
	rechaza("un pago en dos cobros", set(fmt.Sprintf("estado = 'Aprobado', pago_id = %d", bueno), 3))

	// 0126 (RN-03, propuesta 0139): el de otro cliente vale solo al resolver el tardío, y solo si se anotó a mano.
	mov := debeAndar(t, b, `INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		VALUES (?, ?, ?, 'PAGO', -1000, 0, ?, ?)`, otro, turno, usuario, ahora, ahora)
	aMano := debeAndar(t, b, `INSERT INTO pago (movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, id_externo, aprobado_manual, created_at)
		VALUES (?, ?, ?, 'QR', 1000, 'mp:9', 1, ?)`, mov, turno, c1, ahora)
	rechaza("de otro cliente sin ser tardío", set(fmt.Sprintf("estado = 'Aprobado', pago_id = %d", aMano), 3))
	anda("tardío", set("estado = 'Aprobado', tardio = 'PENDIENTE'", 3))
	rechaza("de otro cliente y no anotado a mano", set(fmt.Sprintf("tardio = 'ANOTADO', pago_id = %d", pago(otro, c1, "mp:8")), 3))
	anda("de otro cliente, anotado a mano", set(fmt.Sprintf("tardio = 'ANOTADO', pago_id = %d", aMano), 3))
}
