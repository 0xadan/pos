// RF-89 RF-53 (T-NUE-125, propuesta 0131, ADR 0128): una deuda cobrada con el Point se cuenta como tarjeta con Point, no a mano.
package servicio_test

import (
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
)

// pagoPointCC es un cobro de cuenta de otro cliente registrado por el Point.
func pagoPointCC(e *fiscaltest.Entorno, cuit string, monto int64) int64 {
	e.T.Helper()
	base := e.NuevoPagoCC(cuit, 1_000)
	f := e.Reloj.Ahora().UTC().Format(iso)
	e.SQL(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		SELECT cliente_id, turno_id, usuario_id, 'PAGO', ?, 0, ?, ? FROM movimiento_cc ORDER BY id DESC LIMIT 1`, -monto, f, f)
	e.SQL(`INSERT INTO pago (movimiento_cc_id, turno_id, cuenta_cobro_id, medio, monto_centavos, cuotas, id_externo, created_at)
		SELECT (SELECT max(id) FROM movimiento_cc), turno_id, cuenta_cobro_id, 'TARJETA', ?, 1, 'mp:PAY1', ? FROM pago WHERE id = ?`, monto, f, base)
	e.SQL(`INSERT INTO intento_cobro_cc (id, cliente_id, cuenta_cobro_id, medio, monto_centavos, clave_solicitud, idempotency_key, external_reference,
			estado, vence_en, tope_centavos, a_favor, imprimir, usuario_id, dispositivo_id, created_at)
		SELECT 1, m.cliente_id, p.cuenta_cobro_id, 'POINT', p.monto_centavos, 'k', 'k', 'cuenta-1', 'EsperandoPago', ?, 0, 0, 0, m.usuario_id,
			(SELECT min(id) FROM dispositivo), ? FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id ORDER BY p.id DESC LIMIT 1`, f, f)
	e.SQL(`UPDATE intento_cobro_cc SET estado = 'Aprobado', pago_id = (SELECT max(id) FROM pago)`)
	var id int64
	if err := e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT max(id) FROM pago`).Scan(&id); err != nil {
		e.T.Fatal(err)
	}
	return id
}

func TestConciliacion_CobroDeCuentaConPoint(t *testing.T) {
	e := nuevoEntornoConc(t)
	pagoPointCC(e.Entorno, fiscaltest.CuitA, 50_000)
	for _, m := range e.conciliar(e.Reloj.Ahora().UTC().Format("2006-01"), "").Medios {
		if quiero := map[string]int64{"TARJETA_POINT": 50_000, "QR": 1_000}[m.Medio]; int64(m.Cobrado) != quiero {
			t.Errorf("%s = %d; quiero %d", m.Medio, m.Cobrado, quiero)
		}
	}
}

func TestPendientes_CobroDeCuentaConPoint(t *testing.T) {
	c := nuevoCt(t)
	pago := pagoPointCC(c.Entorno, cuitB, 50_000)
	c.imputarCC(pago, 50_000, 1)
	c.SinPuntoVenta(cuitB)
	c.publicar(servicio.EventoCobroCCFacturacionPedida, map[string]any{"pago_id": pago})
	c.procesar()
	if evs := c.pendientes().Eventos; len(evs) != 1 || evs[0].Medio != "Tarjeta con Point" {
		t.Errorf("eventos = %+v; quiero uno de «Tarjeta con Point»", evs)
	}
}
