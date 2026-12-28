// RF-89 RN-01 (T-NUE-123, propuesta 0122, ADR 0126): un cobro de cuenta anulado resta en el mes en que se anuló, no pide
// factura y, si Mercado Pago había confirmado la plata, se muestra aparte.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
)

func (e *entornoConc) anularCobro(pago int64, en string) {
	e.T.Helper()
	anularCobroCC(e.Entorno, pago, en)
}

// anularCobroCC anula el cobro como lo guarda contabilidad.
func anularCobroCC(e *fiscaltest.Entorno, pago int64, en string) {
	e.T.Helper()
	e.SQL(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		SELECT m.cliente_id, m.turno_id, m.usuario_id, 'AJUSTE', p.monto_centavos, 0, ?, ? FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id WHERE p.id = ?`, en, en, pago)
	e.SQL(`INSERT INTO anulacion_cobro_cc (pago_id, movimiento_cc_id, turno_id, monto_centavos, motivo, usuario_id, autorizado_por, clave_solicitud, created_at)
		SELECT p.id, (SELECT max(id) FROM movimiento_cc), p.turno_id, p.monto_centavos, 'x', ?, ?, 'k' || p.id, ? FROM pago p WHERE p.id = ?`, e.Dueno, e.Dueno, en, pago)
	e.SQL(`INSERT INTO imputacion_cc_anulada (imputacion_id, anulacion_id, created_at)
		SELECT i.id, a.id, a.created_at FROM anulacion_cobro_cc a JOIN pago p ON p.id = a.pago_id JOIN imputacion_cc i ON i.abono_movimiento_id = p.movimiento_cc_id WHERE p.id = ?`, pago)
}

// deuda agrega un CARGO del cliente del cobro y lo imputa como facturable.
func (e *entornoConc) deuda(pago, monto int64) {
	e.T.Helper()
	f := e.Reloj.Ahora().UTC().Format(iso)
	e.SQL(`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
		SELECT m.cliente_id, m.turno_id, m.usuario_id, 'CARGO', ?, 0, ?, ? FROM pago p JOIN movimiento_cc m ON m.id = p.movimiento_cc_id WHERE p.id = ?`, monto, f, f, pago)
	e.SQL(`INSERT INTO imputacion_cc (abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at)
		SELECT p.movimiento_cc_id, (SELECT max(id) FROM movimiento_cc), ?, 1, ? FROM pago p WHERE p.id = ?`, monto, f, pago)
}

func TestConciliacion_CobroDeCuentaAnulado(t *testing.T) {
	e := nuevoEntornoConc(t)
	pago := e.NuevoPagoCC(fiscaltest.CuitA, 50_000)
	e.deuda(pago, 50_000)
	mes := e.Reloj.Ahora().UTC().Format("2006-01")
	if c := e.conciliar(mes, ""); len(c.Inconsistencias) != 1 || c.Inconsistencias[0].Tipo != dominio.IncSinComprobante {
		t.Fatalf("antes de anular = %v; quiero que pida la factura", tipos(c))
	}
	e.Reloj.Avanzar(31 * 24 * time.Hour)
	otro := e.Reloj.Ahora().UTC().Format("2006-01")
	e.anularCobro(pago, e.Reloj.Ahora().UTC().Format(iso))

	c := e.conciliar(mes, fiscaltest.CuitA)
	if len(c.Inconsistencias) != 0 || c.Cuits[0].CobradoDigital != 50_000 || len(c.CobrosAnulados) != 0 {
		t.Errorf("mes del cobro: %v, cobrado %d, anulados %+v; quiero nada, 50000 y nada", tipos(c), c.Cuits[0].CobradoDigital, c.CobrosAnulados)
	}
	c = e.conciliar(otro, fiscaltest.CuitA)
	if len(c.Inconsistencias) != 0 || c.Cuits[0].CobradoDigital != -50_000 || len(c.CobrosAnulados) != 0 {
		t.Errorf("mes de la anulación: %v, cobrado %d, anulados %+v; quiero -50000 y nada aparte", tipos(c), c.Cuits[0].CobradoDigital, c.CobrosAnulados)
	}
	var medios int64
	for _, m := range c.Medios {
		medios += int64(m.Cobrado)
	}
	if medios != -50_000 {
		t.Errorf("cobrado por medio = %d; quiero -50000", medios)
	}
}

func TestConciliacion_CobroAnulado_LaPlataEntro(t *testing.T) {
	e := nuevoEntornoConc(t)
	conID, conCobro := e.NuevoPagoCC(fiscaltest.CuitA, 50_000), e.NuevoPagoCC(fiscaltest.CuitA, 30_000)
	f := e.Reloj.Ahora().UTC().Format(iso)
	e.SQL(`UPDATE pago SET id_externo = 'mp:1' WHERE id = ?`, conID)
	e.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, created_at)
		SELECT cuenta_cobro_id, 'mp:2', 30000, ?, 'TRANSFERENCIA_CVU', 'Recibido', id, ? FROM pago WHERE id = ?`, f, f, conCobro)
	e.anularCobro(conID, f)
	e.anularCobro(conCobro, f)
	mes := f[:7]
	c := e.conciliar(mes, fiscaltest.CuitA)
	if len(c.CobrosAnulados) != 2 || c.CobrosAnulados[0].PagoID != conID || c.CobrosAnulados[0].Monto != 50_000 || c.CobrosAnulados[0].Cliente != "Juan Pérez" ||
		c.CobrosAnulados[1].PagoID != conCobro || c.Cuits[0].CobradoDigital != 0 {
		t.Errorf("anulados con plata = %+v, cobrado %d; quiero los dos y 0", c.CobrosAnulados, c.Cuits[0].CobradoDigital)
	}
	if c := e.conciliar(mes, fiscaltest.CuitB); len(c.CobrosAnulados) != 0 {
		t.Errorf("con otro CUIT = %+v", c.CobrosAnulados)
	}
}

// RN-09 RF-21: el cobro que quedó sin factura por falta de receptor deja de listarse al anularlo; y si se anula antes de que
// salga su pedido, no nace ningún comprobante.
func TestCobroDeCuentaAnulado_NoPideFactura(t *testing.T) {
	c := nuevoCt(t)
	pago := c.cobroCC(topeCCFx)
	c.pedirCC(pago, topeCCFx)
	c.procesar()
	if o := c.pendientes().Omitidos; len(o) != 1 || o[0].PagoID == nil || *o[0].PagoID != pago {
		t.Fatalf("omitidos = %+v; quiero el cobro %d", o, pago)
	}
	anularCobroCC(c.Entorno, pago, c.Reloj.Ahora().UTC().Format(iso))
	if o := c.pendientes().Omitidos; len(o) != 0 {
		t.Errorf("omitidos del cobro anulado = %+v; quiero ninguno", o)
	}

	otro := c.cobroCC(topeCCFx - 1)
	c.SQL(`INSERT INTO cobro_cc_excedente (pago_id, excedente_centavos, facturado, created_at) VALUES (?, 1, 1, ?)`, otro, c.Reloj.Ahora().UTC().Format(iso))
	anularCobroCC(c.Entorno, otro, c.Reloj.Ahora().UTC().Format(iso))
	ev := c.pedirCC(otro, topeCCFx)
	c.procesar()
	if estado, ultimo := c.cierre(ev); estado != "PROCESADO" || ultimo != "" || len(c.comprobantes()) != 0 {
		t.Errorf("pedido de un cobro anulado = %s/%q con %+v; quiero PROCESADO y ningún comprobante", estado, ultimo, c.comprobantes())
	}
}
