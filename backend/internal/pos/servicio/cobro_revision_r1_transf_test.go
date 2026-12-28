// T-PC2-07, F4 ronda 1 de revisión: pruebas del hallazgo 4 (vínculo de transferencia manual).
// Sin red (mpOrdenes y mpPagos falsos), reloj falso y SQLite temporal.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
)

// RN-12, RN-03, RN-23, RF-80, CP-06, CP-21 @PC-2, hallazgo 4: un COBRO_RECIBIDO sin pago_id cuyo id_externo ya está
// en el PAGO de otra venta no es candidato del vínculo: la venta confirma sin error, sin vínculo.
func TestTransfManual_CobroConIdExternoYaUsado_NoEsCandidato_Hallazgo4(t *testing.T) {
	e := nuevoEntornoTransf(t)
	e.conCobrosRecibidos()
	a := e.escanear("7791111111111", 1) // venta A: $4.950
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(5001, t0.Add(10*time.Second), totalQR))
	e.irA(t0.Add(30 * time.Second))
	e.consultarCobros()
	e.quieroCobro("5001", "ARevisar", false) // frenado por el ticket abierto (ADR 0113)

	// La venta A se cobró aparte y su PAGO ya lleva ese id_externo (sin intento Aprobado que lo explique).
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)})
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO pago
		(venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, id_externo, aprobado_manual, created_at)
		SELECT venta_id, turno_id, ?, 'QR', ?, 'APROBADO', 'mp:5001', 0, created_at FROM pago WHERE venta_id = ? LIMIT 1`,
		e.cuentaT, totalQR, a.ID); err != nil {
		t.Fatal(err)
	}
	if e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:5001' AND venta_id = ?", a.ID) != 1 {
		t.Fatal("la venta A tiene que tener el PAGO mp:5001")
	}
	e.quieroCobro("5001", "ARevisar", false) // frenado por el ticket abierto (ADR 0113)

	b := e.escanear("7791111111111", 1) // venta B: $4.950 por transferencia manual
	e.reloj.Avanzar(30 * time.Second)
	res := e.cobrar(e.transfManual(totalQR))
	if res.Venta.ID != b.ID || res.Venta.Estado != dominio.VentaConfirmada {
		t.Fatalf("venta = %+v; quiero la B Confirmada", res.Venta)
	}
	if e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", b.ID) != 1 ||
		e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND id_externo IS NULL AND aprobado_manual = 1", b.ID) != 1 ||
		e.contar("SELECT count(*) FROM outbox WHERE json_extract(payload_json, '$.venta_id') = ?", b.ID) != 1 {
		t.Fatal("la venta B tiene que tener 1 PAGO manual sin id_externo y 1 outbox")
	}
	if e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:5001'") != 1 {
		t.Fatal("mp:5001 tiene que quedar en un solo PAGO (el de la venta A)")
	}
	e.quieroCobro("5001", "ARevisar", false) // frenado por el ticket abierto (ADR 0113)
}

// RN-03, RN-23, RF-80, CP-06 @PC-2, hallazgo 4: si el vínculo fallara, la confirmación de la venta no se
// revierte (efectivo cobrado = venta cerrada). El fallo se simula con un trigger de prueba sobre cobro_recibido.
func TestTransfManual_VinculoFalla_NoRevierteLaVenta_Hallazgo4(t *testing.T) {
	e := nuevoEntornoTransf(t)
	e.conCobrosRecibidos()
	v := e.escanear("7791111111111", 1)
	t0 := e.reloj.Ahora()
	e.mpp.agregar(e.pago(5002, t0.Add(10*time.Second), totalQR))
	e.irA(t0.Add(30 * time.Second))
	e.consultarCobros()
	e.quieroCobro("5002", "ARevisar", false) // frenado por el ticket abierto (ADR 0113)
	if _, err := e.base.Escritor().ExecContext(t.Context(), `CREATE TRIGGER prueba_vinculo_falla BEFORE UPDATE ON cobro_recibido WHEN NEW.pago_id IS NOT NULL
		BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`); err != nil {
		t.Fatal(err)
	}

	res := e.cobrar(e.transfManual(totalQR))
	if res.Venta.ID != v.ID || res.Venta.Estado != dominio.VentaConfirmada {
		t.Fatalf("venta = %+v; quiero Confirmada aunque el vínculo falle", res.Venta)
	}
	if e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", v.ID) != 1 ||
		e.contar("SELECT count(*) FROM outbox WHERE json_extract(payload_json, '$.venta_id') = ?", v.ID) != 1 {
		t.Fatal("tiene que quedar 1 PAGO y 1 outbox")
	}
	// Sin vínculo a medias: el PAGO no puede quedar con id_externo si el cobro no quedó apuntando a él.
	if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND id_externo IS NOT NULL", v.ID); n != 0 {
		t.Fatalf("PAGO con id_externo = %d; quiero 0 (el vínculo es todo o nada)", n)
	}
	e.quieroCobro("5002", "ARevisar", false) // frenado por el ticket abierto (ADR 0113)
}
