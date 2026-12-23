// RN-03, RN-23 (auditoría 2026-12-22): el vínculo solo lee los cobros que por fecha pueden ser de los pagos, bordes incluidos.
package sqlite

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
)

func TestCobrosSinVinculo_SoloLaVentana(t *testing.T) {
	b, repo, cuenta := sembrarMedicion(t, 1)
	pago := dominio.PagoTransferenciaManual{Monto: 1000, InicioCobro: time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC), CreadoEn: time.Date(2027, 1, 5, 12, 10, 0, 0, time.UTC)}
	v := dominio.VentanaVinculo{Antes: 3 * time.Minute, Despues: 5 * time.Minute}
	desde, hasta := pago.InicioCobro.Add(-v.Antes), pago.CreadoEn.Add(v.Despues)
	for i, f := range []time.Time{desde.Add(-time.Millisecond), desde, hasta, hasta.Add(time.Millisecond)} {
		if _, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO cobro_recibido (id, cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, ?, ?, 1000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, 200+i, cuenta, "v"+string(rune('0'+i)), db.Fecha(f), db.Fecha(f)); err != nil {
			t.Fatal(err)
		}
	}
	cobros, err := repo.cobrosSinVinculo(t.Context(), b.Lector(), cuenta, []dominio.PagoTransferenciaManual{pago}, v)
	if err != nil {
		t.Fatal(err)
	}
	if len(cobros) != 2 || cobros[0].ID != 201 || cobros[1].ID != 202 {
		t.Errorf("cobros = %+v; quiero solo los de los bordes (201 y 202)", cobros)
	}
}
