// RN-12, CP-21, RF-08 @PC-2 (T-PC2-08): "un pago externo, una venta" y "un pago por intento" se
// sostienen en la base, sin pasar por el servicio. Dos defensas por regla: el índice UNIQUE y el
// trigger de solo agregado; la prueba exige las dos (si se borra una, falla).
package sqlite_test

import (
	"errors"
	"testing"
	"time"

	"modernc.org/sqlite"

	"pos/backend/internal/shared/db"
)

func esConstraint(err error) bool {
	sq, ok := errors.AsType[*sqlite.Error](err)
	return ok && sq.Code()&0xff == 19 // SQLITE_CONSTRAINT
}

func insertarPagoQR(b *db.Base, t *testing.T, id, venta int64, intento any, idExterno string, cuenta int64) error {
	t.Helper()
	_, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO pago (id, venta_id, turno_id, intento_cobro_id, cuenta_cobro_id, medio,
		monto_centavos, estado, id_externo, created_at) VALUES (?, ?, 1, ?, ?, 'QR', 495000, 'APROBADO', ?, '2026-12-11T12:00:00.000Z')`,
		id, venta, intento, cuenta, idExterno)
	return err
}

func tieneUnico(t *testing.T, b *db.Base, tabla, indice string) bool {
	t.Helper()
	var n int
	if err := b.Lector().QueryRowContext(t.Context(),
		`SELECT count(*) FROM pragma_index_list(?) WHERE name = ? AND "unique" = 1`, tabla, indice).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n == 1
}

// RN-12, CP-21: el mismo ID externo en otra venta se rechaza; el mismo intento con dos pagos, también.
func TestPagoUnico_IndicesUNIQUE_RN12(t *testing.T) {
	b, repo := abrirBasePagos(t)
	ahora := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	cuenta, cuenta2 := sembrarCuentasMP(t, b, repo, ahora)
	sinFK(t, b)
	sembrarVentaTicket(t, b, 1, 41, ahora)
	sembrarVentaTicket(t, b, 2, 42, ahora)
	for _, i := range []struct{ id, venta, cuenta int64 }{{1, 1, cuenta}, {2, 2, cuenta2}} {
		ejecutarSQL(t, b, `INSERT INTO intento_cobro (id, venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key,
			external_reference, mp_order_id, estado, vence_en, imprimir, created_at)
			VALUES (?, ?, 1, 'QR', ?, 495000, ?, ?, ?, 'EsperandoPago', '2026-12-11T12:10:00.000Z', 1, '2026-12-11T12:00:00.000Z')`,
			i.id, i.venta, i.cuenta, "clave-"+string(rune('0'+i.id)), "venta-"+string(rune('0'+i.id))+"-1", "ORD"+string(rune('0'+i.id)))
	}

	t.Run("el índice y el trigger existen", func(t *testing.T) {
		if !tieneUnico(t, b, "pago", "pago_id_externo") || !tieneUnico(t, b, "pago", "pago_intento_cobro") {
			t.Fatal("faltan los índices UNIQUE pago_id_externo o pago_intento_cobro")
		}
		var n int
		if err := b.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM sqlite_master WHERE type = 'trigger'
			AND name IN ('pago_sin_reemplazo', 'pago_intento_de_su_venta')`).Scan(&n); err != nil || n != 2 {
			t.Fatalf("triggers de pago = %d, %v; quiero 2", n, err)
		}
	})

	if err := insertarPagoQR(b, t, 1, 1, 1, "mp:PAY1", cuenta); err != nil {
		t.Fatalf("el primer pago tiene que entrar: %v", err)
	}
	t.Run("mismo id_externo en otra venta", func(t *testing.T) {
		if err := insertarPagoQR(b, t, 2, 2, 2, "mp:PAY1", cuenta); !esConstraint(err) {
			t.Fatalf("error = %v; quiero una violación de restricción", err)
		}
	})
	t.Run("mismo intento con otro id_externo", func(t *testing.T) {
		if err := insertarPagoQR(b, t, 3, 1, 1, "mp:PAY2", cuenta); !esConstraint(err) {
			t.Fatalf("error = %v; quiero una violación de restricción", err)
		}
	})
	t.Run("sin duplicados en la base", func(t *testing.T) {
		var n int
		if err := b.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM pago").Scan(&n); err != nil || n != 1 {
			t.Fatalf("pagos = %d, %v; quiero 1", n, err)
		}
	})
}
