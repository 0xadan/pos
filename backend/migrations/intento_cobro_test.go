// RN-03, RN-12, 7.2, 7.4 @PC-2: migración 0015_intento_cobro.sql. T-PC2-03, tanda 2.
package migrations_test

import (
	"fmt"
	"testing"
)

func TestMigracion0015_IntentoCobro_RN03_RN12(t *testing.T) {
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 0, ahora)
	v1 := nuevaVenta(t, b, 1, turno, usuario, caja, "EsperandoPago")
	v2 := nuevaVenta(t, b, 2, turno, usuario, caja, "EsperandoPago")
	debeAndar(t, b, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at)
		VALUES ('20123456786', 'Almacén', ?, ?)`, ahora, ahora)
	cuenta := func(nombre string) int64 {
		return debeAndar(t, b, `INSERT INTO cuenta_cobro (cuit, tipo, nombre, token_cifrado, mp_user_id, admite_qr, created_at, updated_at)
			VALUES ('20123456786', 'MP', ?, 'v1:x', ?, 1, ?, ?)`, nombre, nombre, ahora, ahora)
	}
	c1, c2 := cuenta("A"), cuenta("B")

	n := 0
	alta := func(venta int64, numero int, cta int64, estado string) error {
		n++
		return exec(t, b, `INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos,
			idempotency_key, external_reference, estado, vence_en, imprimir, created_at)
			VALUES (?, ?, 'QR', ?, 495000, ?, ?, ?, ?, 0, ?)`,
			venta, numero, cta, fmt.Sprintf("clave-%d", n), fmt.Sprintf("ref-%d", n), estado, luego, ahora)
	}
	rechaza := func(nombre string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("se aceptó: %s", nombre)
		}
	}
	cambiar := func(set string, id int64) error {
		return exec(t, b, "UPDATE intento_cobro SET "+set+" WHERE id = ?", id)
	}

	if err := alta(v1, 1, c1, "Creado"); err != nil {
		t.Fatalf("alta válida: %v", err)
	}
	id := int64(contar(t, b, "SELECT max(id) FROM intento_cobro"))
	rechaza("segundo abierto de la venta", alta(v1, 2, c2, "Creado"))
	rechaza("segundo abierto de la cuenta", alta(v2, 1, c1, "Creado"))
	rechaza("estado desconocido", alta(v2, 1, c2, "Pendiente"))

	for _, set := range []string{"venta_id = venta_id + 1", "numero = 9", "monto_centavos = 1",
		"idempotency_key = 'otra'", "external_reference = 'otra'", "cuenta_cobro_id = cuenta_cobro_id + 1",
		"vence_en = created_at", "imprimir = 1", "estado = 'Aprobado'"} { // Creado no pasa directo a Aprobado
		rechaza("cambio "+set, cambiar(set, id))
	}
	for _, set := range []string{"mp_order_id = 'ORD1', estado = 'EsperandoPago'", "respuesta_json = '{}'"} {
		if err := cambiar(set, id); err != nil {
			t.Fatalf("%s: %v", set, err)
		}
	}
	rechaza("mp_order_id cambiado", cambiar("mp_order_id = 'ORD2'", id))
	rechaza("mp_order_id borrado", cambiar("mp_order_id = NULL", id))
	if err := cambiar("estado = 'Timeout'", id); err != nil {
		t.Fatal(err)
	}
	rechaza("Timeout sigue abierto para la cuenta", alta(v2, 1, c1, "Creado"))
	rechaza("Timeout no vuelve a EsperandoPago", cambiar("estado = 'EsperandoPago'", id))
	if err := cambiar("estado = 'Cancelado'", id); err != nil {
		t.Fatal(err)
	}
	rechaza("final no cambia", cambiar("estado = 'Aprobado'", id))
	rechaza("DELETE", exec(t, b, "DELETE FROM intento_cobro WHERE id = ?", id))
	rechaza("numero repetido en la venta", alta(v1, 1, c1, "Creado"))
	rechaza("OR REPLACE", exec(t, b, `INSERT OR REPLACE INTO intento_cobro SELECT * FROM intento_cobro WHERE id = ?`, id))
	if err := alta(v1, 2, c1, "Creado"); err != nil {
		t.Fatalf("intento 2 tras cerrar el 1: %v", err)
	}

	pago := func(venta int64) error {
		return exec(t, b, `INSERT INTO pago (venta_id, turno_id, intento_cobro_id, cuenta_cobro_id, medio, monto_centavos, created_at)
			VALUES (?, ?, ?, ?, 'QR', 495000, ?)`, venta, turno, id, c1, ahora)
	}
	rechaza("pago con intento de otra venta", pago(v2))
	if err := pago(v1); err != nil {
		t.Errorf("pago con intento de su venta: %v", err)
	}
	rechaza("dos pagos del mismo intento", pago(v1)) // M2

	// H8: los cuatro medios de 7.2.
	for n, medio := range []string{"POINT", "PAYWAY", "TRANSFERENCIA"} {
		if err := exec(t, b, `INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos,
			idempotency_key, external_reference, estado, vence_en, imprimir, created_at)
			VALUES (?, ?, ?, ?, 1, ?, ?, 'Aprobado', ?, 0, ?)`,
			v2, n+10, medio, c2, medio, "ref-"+medio, luego, ahora); err != nil {
			t.Errorf("medio %s: %v", medio, err)
		}
	}
	// H1: en un final solo se anota, una vez, que el aviso se vio.
	rechaza("visto_en en un abierto", cambiar("visto_en = created_at", int64(contar(t, b,
		"SELECT id FROM intento_cobro WHERE venta_id = ? AND numero = 2", v1))))
	if err := cambiar("visto_en = created_at", id); err != nil {
		t.Errorf("visto_en en un final: %v", err)
	}
	rechaza("visto_en dos veces", cambiar("visto_en = vence_en", id))
}
