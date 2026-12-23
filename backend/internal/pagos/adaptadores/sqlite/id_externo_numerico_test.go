// RN-12, RF-80, ADR 0036 @PC-2 (T-PC2-08): el CAST a TEXT hace que un id_externo guardado como
// número JSON en respuesta_json se compare igual que el texto de pago/cobro_recibido.
package sqlite

import (
	"testing"

	"pos/backend/internal/pagos/dominio"
)

func TestIDExternoNumericoEnRespuestaJSON_RN12(t *testing.T) {
	b, repo, cuenta := sembrarMedicion(t, 1)
	ctx := t.Context()
	const f = "2026-12-11T12:00:00.000Z"
	if _, err := b.Escritor().ExecContext(ctx, `INSERT INTO intento_cobro (id, venta_id, numero, medio, cuenta_cobro_id, monto_centavos,
			idempotency_key, external_reference, mp_order_id, estado, respuesta_json, vence_en, imprimir, created_at)
		VALUES (100, 100, 1, 'QR', ?, 1000, 'k100', 'venta-100-1', 'ORD100', 'Aprobado', '{"id_externo":777}', ?, 1, ?)`, cuenta, f, f); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(ctx, `INSERT INTO cobro_recibido (id, cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (100, ?, '777', 1000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, cuenta, f, f); err != nil {
		t.Fatal(err)
	}
	usado, err := repo.PagoExternoUsado(ctx, b.Lector(), "777")
	if err != nil || !usado {
		t.Errorf("PagoExternoUsado(777) = %v, %v; quiero true (id numérico en el JSON)", usado, err)
	}
	cobros, err := repo.cobrosSinVinculo(ctx, b.Lector(), cuenta, siempre, dominio.VentanaVinculo{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cobros {
		if c.ID == 100 {
			t.Errorf("el cobro 777 ya es de un intento Aprobado y no tiene que figurar sin vínculo")
		}
	}
	if len(cobros) != 1 {
		t.Errorf("cobros sin vínculo = %d; quiero 1 (el que no es de ningún intento)", len(cobros))
	}
}
