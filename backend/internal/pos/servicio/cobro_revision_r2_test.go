// T-PC2-07, F4 ronda 2 de revisión: pruebas que distinguen las guardas de código de la red de
// seguridad del índice único pago_id_externo (migración 0007). Sin red, reloj falso y SQLite temporal.
package servicio_test

import (
	"context"
	"testing"

	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// qrCuentaVinculos cuenta las llamadas a VincularPagoManual del puerto real.
type qrCuentaVinculos struct {
	servicio.PagosQR
	vinculos int
}

func (q *qrCuentaVinculos) VincularPagoManual(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, medio string, monto dinero.Centavos, idExterno string) (bool, error) {
	q.vinculos++
	return q.PagosQR.VincularPagoManual(ctx, tx, ventaID, cuentaID, medio, monto, idExterno)
}

// CU-01 Alt. D, RN-12, CP-22 @PC-2, ronda 2 (mutación l): si el processed (D6) trae un pago ya usado en
// otra venta, el cierre ni siquiera intenta vincular: la guarda PagoExternoUsado corta antes del
// UPDATE, no el índice único con rollback del savepoint.
func TestPasadoManual_D6PagoYaUsado_NoIntentaVincular_Ronda2(t *testing.T) {
	e := nuevoEntornoQR(t)
	a := e.escanear("7791111111111", 1)
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)})
	b, _ := e.vender()
	e.aManualQR()
	e.vuelveMP("processed")
	e.seguir() // D6: la venta B sigue abierta con el pago PAY1 sin cobrar
	e.quieroEstados(b.ID, "EnCurso/Timeout")
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO pago
		(venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, id_externo, aprobado_manual, created_at)
		SELECT venta_id, turno_id, ?, 'QR', ?, 'APROBADO', 'mp:PAY1', 0, created_at FROM pago WHERE venta_id = ? LIMIT 1`,
		e.cuenta, totalQR, a.ID); err != nil {
		t.Fatal(err)
	}
	espia := &qrCuentaVinculos{PagosQR: pospagos.Nuevo(e.pagos)}
	e.pos.ConCobroQR(espia, func() servicio.ConfigQR { return e.cfg }, e.avisos)
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: totalQR, CuentaCobroID: &e.cuenta})
	if espia.vinculos != 0 {
		t.Fatalf("VincularPagoManual llamado %d veces; quiero 0 (el pago ya está en otra venta)", espia.vinculos)
	}
	if n := e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY1'"); n != 1 {
		t.Fatalf("PAGO con mp:PAY1 = %d; quiero 1", n)
	}
}
