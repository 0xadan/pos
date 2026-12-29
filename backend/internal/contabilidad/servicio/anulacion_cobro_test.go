// RF-21 RF-86 RN-01 RN-12 RN-21 RN-22 CP-80 HU-07 (T-NUE-123, propuesta 0122, ADR 0126): anular un cobro de cuenta mal
// cargado. La deuda vuelve con su fecha, la caja deja de contar esa plata y nada se borra.
package servicio_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

func anulacion(clave string) dominio.PedidoAnulacionCobro {
	return dominio.PedidoAnulacionCobro{Motivo: "Cliente equivocado", ClaveSolicitud: clave, PIN: "1234"}
}

func conPIN(t *testing.T, cargos ...int64) *ccDigital {
	t.Helper()
	e := nuevoCCDigital(t, cargos...)
	e.svc.ConPIN(pinFijo{e.dueno})
	return e
}

func (e *ccDigital) anular(pago int64) dominio.ResultadoAnulacionCobro {
	e.t.Helper()
	e.avanzar()
	r, err := e.svc.AnularCobroCC(conCaja(e.t), e.cliente, pago, anulacion("anular-"+e.reloj.Ahora().Format(time.RFC3339Nano)))
	if err != nil {
		e.t.Fatalf("anular el pago %d: %v", pago, err)
	}
	return r
}

func (e *ccDigital) noAnula(que string, pago int64, quiero error) {
	e.t.Helper()
	antes := e.contar(`SELECT (SELECT count(*) FROM movimiento_cc) + (SELECT count(*) FROM log_auditoria)`)
	if _, err := e.svc.AnularCobroCC(conCaja(e.t), e.cliente, pago, anulacion("no")); !errors.Is(err, quiero) {
		e.t.Errorf("%s: error = %v; quiero %v", que, err, quiero)
	}
	if n := e.contar(`SELECT (SELECT count(*) FROM movimiento_cc) + (SELECT count(*) FROM log_auditoria)`); n != antes {
		e.t.Errorf("%s: el rechazo dejó algo escrito", que)
	}
}

// imputacionesCierran exige que lo imputado que cuenta deje pendiente lo mismo que dice el saldo.
func (e *ccDigital) imputacionesCierran() {
	e.t.Helper()
	if n := e.contar(`SELECT (SELECT COALESCE(SUM(m.monto_centavos - (SELECT COALESCE(SUM(i.monto_centavos), 0) FROM imputacion_cc_vigente i WHERE i.cargo_movimiento_id = m.id)), 0)
			FROM movimiento_cc m WHERE m.monto_centavos > 0 AND m.id NOT IN (SELECT movimiento_id FROM movimiento_cc_anulado))
		- (SELECT COALESCE(SUM(-m.monto_centavos - (SELECT COALESCE(SUM(i.monto_centavos), 0) FROM imputacion_cc_vigente i WHERE i.abono_movimiento_id = m.id)), 0)
			FROM movimiento_cc m WHERE m.monto_centavos < 0 AND m.id NOT IN (SELECT movimiento_id FROM movimiento_cc_anulado))
		- (SELECT COALESCE(SUM(monto_centavos), 0) FROM movimiento_cc)`); n != 0 {
		e.t.Errorf("deuda abierta − saldo a favor − saldo = %d; quiero 0", n)
	}
}

// facturar agrega la Factura C del cobro (o del cobro recibido), la lleva a ese estado y cierra su evento.
func (e *ccDigital) facturar(pago, cobro int64, estado string) int64 {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	var p, c any = pago, nil
	if cobro != 0 {
		p, c = nil, cobro
	}
	e.exec(`UPDATE outbox SET estado = 'EN_PROCESO' WHERE estado = 'PENDIENTE' AND evento = 'CobroCCFacturacionPedida'`)
	e.exec(`UPDATE outbox SET estado = 'PROCESADO', procesado_en = ? WHERE estado = 'EN_PROCESO' AND evento = 'CobroCCFacturacionPedida'`, f)
	id := e.exec(`INSERT INTO comprobante_fiscal (pago_id, cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro,
		condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
		VALUES (?, ?, ?, 1, 11, 99, '0', 5, (SELECT monto_centavos FROM pago WHERE id = ?), 'PendienteCAE', 0, ?, ?)`, p, c, cuitContB, pago, f, f)
	switch estado {
	case "RechazadaARCA":
		e.exec(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, id)
	case "Descartado":
		e.exec(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, id)
		e.exec(`UPDATE comprobante_fiscal SET estado = 'Descartado' WHERE id = ?`, id)
	case "FacturadaCAE", "ConNCParcial", "AnuladaConNC":
		e.exec(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-01' WHERE id = ?`, id, id)
		e.exec(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '12345678901234', cae_vto = '2026-12-21' WHERE id = ?`, id)
		if estado != "FacturadaCAE" {
			menos := map[string]int{"ConNCParcial": 1}[estado]
			nc := e.exec(`INSERT INTO comprobante_fiscal (pago_id, cobro_recibido_id, cuit, punto_venta, tipo_cbte, cbte_asociado_id, doc_tipo, doc_nro,
				condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
				SELECT pago_id, cobro_recibido_id, cuit, punto_venta, 13, id, doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos - ?, 'PendienteCAE', 0, ?, ?
				FROM comprobante_fiscal WHERE id = ?`, menos, f, f, id)
			e.exec(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-01' WHERE id = ?`, nc, nc)
			e.exec(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '12345678901235', cae_vto = '2026-12-21' WHERE id = ?`, nc)
			e.exec(`UPDATE comprobante_fiscal SET estado = ? WHERE id = ?`, estado, id)
		}
	}
	return id
}

// CP-80 RN-22 RF-86: la deuda vuelve con su fecha, el efectivo esperado baja, repetir la clave no repite y la segunda vez
// se rechaza.
func TestAnularCobro_CP80(t *testing.T) {
	e := conPIN(t)
	e.movAntes(e.cliente, "CARGO", 1_000_000, 40, nil)
	e.movAntes(e.cliente, "CARGO", 500_000, 5, nil)
	inicio := e.esperado()
	cobro := e.cobrar(e.efectivo(1_200_000, 1_200_000))
	if got := e.esperado(); got != inicio+1_200_000 {
		t.Fatalf("esperado con el cobro = %d", got)
	}
	pulsos := e.pulsos()

	p := anulacion("k1")
	p.Motivo = "  Cliente equivocado "
	r, err := e.svc.AnularCobroCC(conCaja(t), e.cliente, cobro.Pago.ID, p)
	if err != nil {
		t.Fatal(err)
	}
	if r.SaldoAnteriorCentavos != 300_000 || r.SaldoActualCentavos != 1_500_000 || r.Repetida || r.OtroTurno ||
		r.Movimiento.Tipo != dominio.MovAjuste || r.Movimiento.MontoCentavos != 1_200_000 || r.Anulacion.Motivo != "Cliente equivocado" {
		t.Errorf("anulación = %+v", r)
	}
	exigirTramos(t, r.Cliente.Antiguedad, 500_000, 1_000_000, 0, int64(r.Cliente.Antiguedad.VencidoCentavos), 40)
	if got := e.esperado(); got != inicio {
		t.Errorf("esperado = %d; quiero %d", got, inicio)
	}
	if n := e.pulsos(); n != pulsos {
		t.Errorf("anular abrió el cajón")
	}
	e.cierran(1_500_000)
	e.imputacionesCierran()

	antes := e.contar(`SELECT count(*) FROM movimiento_cc`)
	otra, err := e.svc.AnularCobroCC(conCaja(t), e.cliente, cobro.Pago.ID, p)
	if err != nil || !otra.Repetida || otra.Anulacion.ID != r.Anulacion.ID || otra.SaldoAnteriorCentavos != 300_000 || otra.SaldoActualCentavos != 1_500_000 {
		t.Errorf("misma clave = %+v, %v; quiero la misma anulación", otra, err)
	}
	p.Motivo = "Otro"
	if _, err := e.svc.AnularCobroCC(conCaja(t), e.cliente, cobro.Pago.ID, p); !errors.Is(err, dominio.ErrClaveAnulacionRepetida) {
		t.Errorf("misma clave con otro motivo: %v", err)
	}
	e.noAnula("segunda vez", cobro.Pago.ID, dominio.ErrCobroAnulado)
	if n := e.contar(`SELECT count(*) FROM movimiento_cc`); n != antes {
		t.Errorf("movimientos = %d; quiero %d", n, antes)
	}

	auds := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_CC_ANULADO' AND autorizado_por = ? AND entidad = 'cliente' AND entidad_id = ?
		AND json_extract(detalle_json, '$.pago_id') = ? AND json_extract(detalle_json, '$.cliente_id') = ? AND json_extract(detalle_json, '$.medio') = 'EFECTIVO'
		AND json_extract(detalle_json, '$.monto_centavos') = 1200000 AND json_extract(detalle_json, '$.turno_original_id') = ?
		AND json_extract(detalle_json, '$.motivo') = 'Cliente equivocado'`, e.dueno, e.cliente, cobro.Pago.ID, e.cliente, cobro.Pago.TurnoID)
	if total := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_CC_ANULADO'`); auds != 1 || total != 1 {
		t.Errorf("auditorías = %d de %d; quiero una sola con todo el detalle", auds, total)
	}
}

// RN-21: siempre con el PIN del Dueño, motivo y clave.
func TestAnularCobro_PINyDatos(t *testing.T) {
	e := conPIN(t, 800_000)
	pago := e.cobrar(e.efectivo(300_000, 300_000)).Pago.ID
	sin := anulacion("k1")
	sin.PIN = ""
	_, err := e.svc.AnularCobroCC(conCaja(t), e.cliente, pago, sin)
	exigirCodigo(t, err, "pin_requerido")
	sin.PIN = "9999"
	_, err = e.svc.AnularCobroCC(conCaja(t), e.cliente, pago, sin)
	exigirCodigo(t, err, "pin_incorrecto")
	for nombre, p := range map[string]dominio.PedidoAnulacionCobro{
		"sin clave":    {Motivo: "x", PIN: "1234"},
		"sin motivo":   {ClaveSolicitud: "k", Motivo: "  ", PIN: "1234"},
		"motivo largo": {ClaveSolicitud: "k", Motivo: strings.Repeat("ñ", 121), PIN: "1234"},
	} {
		if _, err := e.svc.AnularCobroCC(conCaja(t), e.cliente, pago, p); !esDatosInvalidos(err) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	e.noAnula("pago que no existe", 999, dominio.ErrPagoCCNoExiste)
	otro, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Otro"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.AnularCobroCC(conCaja(t), otro.ID, pago, anulacion("k")); !errors.Is(err, dominio.ErrPagoCCNoExiste) {
		t.Errorf("de otro cliente: %v", err)
	}
	if n := e.contar(`SELECT count(*) FROM anulacion_cobro_cc`); n != 0 {
		t.Errorf("anulaciones = %d", n)
	}
}

// RN-22: el cobro de ayer se descuenta hoy y el cierre de ayer no cambia. Sin caja abierta o con el cliente de baja, no.
func TestAnularCobro_TurnoCerradoYCliente(t *testing.T) {
	e := conPIN(t, 5_000_000)
	cobro := e.cobrar(e.efectivo(5_000_000, 5_000_000))
	ayer := cobro.Pago.TurnoID
	resumenDe := func(turno int64) dominio.ResumenTurno {
		t.Helper()
		var r dominio.ResumenTurno
		if err := e.base.EnLectura(t.Context(), func(q db.Ejecutor) (err error) {
			r, err = e.repo().ResumenTurno(t.Context(), q, turno, e.reloj.Ahora())
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return r
	}
	esperadoAyer := resumenDe(ayer).EsperadoCentavos()
	e.cerrar(ayer)
	e.noAnula("sin turno", cobro.Pago.ID, dominio.ErrSinTurno)
	e.avanzar()
	hoy := e.abrir(1_000_000)
	if err := e.svc.DarDeBajaCliente(conCaja(t), e.cliente); err != nil {
		t.Fatal(err)
	}
	e.noAnula("cliente de baja", cobro.Pago.ID, dominio.ErrClienteInactivo)
	if err := e.svc.ReactivarCliente(conCaja(t), e.cliente); err != nil {
		t.Fatal(err)
	}
	r := e.anular(cobro.Pago.ID)
	if !r.OtroTurno || r.Anulacion.TurnoID != hoy.ID {
		t.Errorf("otro turno = %v, turno %d; quiero true y %d", r.OtroTurno, r.Anulacion.TurnoID, hoy.ID)
	}
	if got := e.esperado(); got != 1_000_000-5_000_000 {
		t.Errorf("esperado de hoy = %d; quiero -4000000", got)
	}
	if got := resumenDe(ayer); got.EsperadoCentavos() != esperadoAyer || len(got.CobrosAnulados) != 0 {
		t.Errorf("el turno de ayer cambió: %d (era %d), %+v", got.EsperadoCentavos(), esperadoAyer, got.CobrosAnulados)
	}
	if a := resumenDe(hoy.ID).CobrosAnulados; len(a) != 1 || a[0].Medio != "EFECTIVO" || a[0].Cantidad != 1 || a[0].MontoCentavos != 5_000_000 {
		t.Errorf("anulados de hoy = %+v", a)
	}
}

// RF-21: con factura, primero la Nota de Crédito por el total; en trámite, rechazada o a elegir, no.
func TestAnularCobro_ConFactura(t *testing.T) {
	for _, conCobro := range []bool{false, true} {
		for estado, quiero := range map[string]error{
			"PendienteCAE": dominio.ErrAnularEnTramite, "RechazadaARCA": dominio.ErrAnularRechazada, "FacturadaCAE": dominio.ErrAnularConFactura,
			"ConNCParcial": dominio.ErrAnularConFactura, "AnuladaConNC": nil, "Descartado": nil,
		} {
			nombre := estado + " del pago"
			if conCobro {
				nombre = estado + " del cobro recibido"
			}
			t.Run(nombre, func(t *testing.T) {
				e := conPIN(t, 800_000)
				pago := e.cobrar(e.qr(500_000)).Pago.ID
				var cobro int64
				if conCobro {
					cobro = e.cobroRecibido(pago)
				}
				e.facturar(pago, cobro, estado)
				if quiero != nil {
					e.noAnula(estado, pago, quiero)
					var d *dominio.Error
					if got := e.movDe(pago).BloqueoAnulacion; !errors.As(quiero, &d) || got != d.Codigo {
						t.Errorf("bloqueo en la ficha = %q; quiero %v", got, quiero)
					}
					return
				}
				e.anular(pago)
			})
		}
	}
	t.Run("pedida y sin crear", func(t *testing.T) {
		e := conPIN(t, 800_000)
		pago := e.cobrar(e.qr(500_000)).Pago.ID
		e.noAnula("evento pendiente", pago, dominio.ErrAnularEnTramite)
	})
	t.Run("a elegir transferencia", func(t *testing.T) {
		e := conPIN(t, 800_000)
		pago := e.cobrar(e.qr(500_000)).Pago.ID
		e.exec(`INSERT INTO transferencia_a_elegir (pago_id, created_at) VALUES (?, ?)`, pago, db.Fecha(apertura))
		e.noAnula("a elegir", pago, dominio.ErrAnularElegirCobro)
	})
	for estado, quiero := range map[string]error{"PendienteCAE": dominio.ErrAnularNCEnTramite, "RechazadaARCA": dominio.ErrAnularNCRechazada} {
		t.Run("nota de crédito "+estado, func(t *testing.T) {
			e := conPIN(t, 800_000)
			pago := e.cobrar(e.qr(500_000)).Pago.ID
			factura := e.facturar(pago, 0, "FacturadaCAE")
			f := db.Fecha(apertura)
			e.exec(`INSERT INTO comprobante_fiscal (pago_id, cuit, punto_venta, tipo_cbte, cbte_asociado_id, doc_tipo, doc_nro, condicion_iva_receptor,
				monto_centavos, estado, intentos, created_at, updated_at) VALUES (?, ?, 1, 13, ?, 99, '0', 5, 500000, 'PendienteCAE', 0, ?, ?)`, pago, cuitContB, factura, f, f)
			e.exec(`UPDATE comprobante_fiscal SET estado = ? WHERE tipo_cbte = 13`, estado)
			e.noAnula("NC "+estado, pago, quiero)
		})
	}
}

func (e *ccDigital) cobroRecibido(pago int64) int64 {
	e.t.Helper()
	f := db.Fecha(apertura)
	return e.exec(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, created_at)
		SELECT cuenta_cobro_id, 'mp:' || id, monto_centavos, ?, 'TRANSFERENCIA_CVU', 'AFacturar', id, ? FROM pago WHERE id = ?`, f, f, pago)
}

// RN-01 RN-04: la compra que había pagado y facturado el cobro anulado se factura entera con el cobro correcto, aunque
// movimiento_cc.facturado no vuelva a 0. Sirve igual si la habían pagado entre dos cobros.
func TestAnularCobro_VuelveASerFacturable(t *testing.T) {
	e := conPIN(t, 800_000)
	uno := e.cobrar(e.qr(500_000)).Pago.ID
	dos := e.cobrar(e.qr(300_000)).Pago.ID
	e.facturar(uno, 0, "AnuladaConNC")
	e.facturar(dos, 0, "FacturadaCAE")
	e.anular(uno)
	cli, movs, err := e.svc.MovimientosCliente(conCaja(t), e.cliente)
	if err != nil {
		t.Fatal(err)
	}
	if cli.SaldoCentavos != 500_000 {
		t.Errorf("saldo = %d", cli.SaldoCentavos)
	}
	for _, m := range movs {
		if m.Tipo == dominio.MovCargo && m.Facturado {
			t.Error("la compra sigue figurando como facturada")
		}
		if m.PagoID != nil && *m.PagoID == uno && (m.Anulacion == nil || m.Factura == nil) {
			t.Errorf("el cobro anulado no lo dice: %+v", m)
		}
	}
	nuevo := e.cobrar(e.qr(500_000))
	if nuevo.FacturableCentavos != 500_000 {
		t.Errorf("facturable del cobro correcto = %d; quiero 500000", nuevo.FacturableCentavos)
	}
	if n := e.contar(`SELECT facturado FROM cargo_cc_facturacion WHERE movimiento_id = ?`, e.cargos[0]); n != 1 {
		t.Error("la compra pagada y facturada de nuevo no figura como facturada")
	}
	e.imputacionesCierran()
}

// ADR 0040 punto 7: una compra que facturó la «C» sigue facturada; el cobro correcto no la factura otra vez.
func TestAnularCobro_CompraFacturadaConC(t *testing.T) {
	e := conPIN(t)
	cargo := e.cargo(800_000, true, time.Minute)
	pago := e.cobrar(e.qr(800_000)).Pago.ID
	e.anular(pago)
	if n := e.contar(`SELECT facturado FROM cargo_cc_facturacion WHERE movimiento_id = ?`, cargo); n != 1 {
		t.Error("la compra facturada con «C» dejó de estarlo")
	}
	if r := e.cobrar(e.qr(800_000)); r.FacturableCentavos != 0 {
		t.Errorf("facturable = %d; quiero 0", r.FacturableCentavos)
	}
	e.imputacionesCierran()
}

// ADR 0097: el cobro dejó saldo a favor y ya se usó en otra compra; anularlo abre las dos.
func TestAnularCobro_ConSaldoAFavorUsado(t *testing.T) {
	e := conPIN(t, 300_000)
	p := e.efectivo(1_000_000, 1_000_000)
	p.AFavor = true
	pago := e.cobrar(p).Pago.ID
	e.fiar(400_000) // el saldo a favor la cubre
	if n := e.contar(`SELECT count(*) FROM imputacion_cc_vigente`); n != 2 {
		t.Fatalf("imputaciones = %d; quiero 2", n)
	}
	e.anular(pago)
	e.cierran(700_000)
	e.imputacionesCierran()
	if n := e.contar(`SELECT count(*) FROM imputacion_cc_vigente`); n != 0 {
		t.Errorf("imputaciones que cuentan = %d; quiero 0", n)
	}
}

// ADR 0097 0109: el saldo a favor de otro cobro cubre la deuda que se vuelve a abrir, aunque ya la hubiera pagado en parte.
func TestAnularCobro_OtroSaldoAFavorCubreLaDeuda(t *testing.T) {
	e := conPIN(t, 1_000_000)
	pago := e.cobrar(e.qr(600_000)).Pago.ID
	p := e.qr(700_000)
	p.AFavor = true
	otro := e.cobrar(p) // paga $4.000 y deja $3.000 a favor, facturados
	e.facturar(pago, 0, "AnuladaConNC")
	e.facturar(otro.Pago.ID, 0, "FacturadaCAE")
	e.anular(pago)
	e.cierran(300_000)
	e.imputacionesCierran()
	if n := e.contar(`SELECT SUM(monto_centavos) FROM imputacion_cc_vigente WHERE abono_movimiento_id = ? AND cargo_movimiento_id = ?`, otro.Movimiento.ID, e.cargos[0]); n != 700_000 {
		t.Errorf("imputado del otro cobro = %d; quiero 700000", n)
	}
	det, err := e.svc.DetallePagoCC(conCaja(t), e.cliente, otro.Pago.ID)
	if err != nil || det.FacturableCentavos != 700_000 {
		t.Errorf("la factura del otro cobro es por %d, %v; quiero 700000 (lo que sobró no se cuenta dos veces)", det.FacturableCentavos, err)
	}
	if r := e.cobrar(e.qr(300_000)); r.FacturableCentavos != 300_000 {
		t.Errorf("facturable de lo que falta = %d; quiero 300000", r.FacturableCentavos)
	}
}

// RF-38: si la compra se devolvió después de cobrarla, el saldo a favor de la devolución vuelve primero a esa compra.
func TestAnularCobro_CompraDevuelta(t *testing.T) {
	e := conPIN(t)
	vieja := e.cargo(500_000, false, time.Minute)
	venta, cargo := e.cargoDeVenta(800_000, false, 2*time.Minute)
	pago := e.cobrar(e.efectivo(1_300_000, 1_300_000)).Pago.ID
	e.avanzar()
	e.devolverFiado(venta, 800_000)
	e.anular(pago)
	cli := e.cierran(500_000)
	if cli.Antiguedad.Tramo0a30Centavos != 500_000 {
		t.Errorf("antigüedad = %+v", cli.Antiguedad)
	}
	e.imputacionesCierran()
	if a, b := e.pendiente(vieja), e.pendiente(cargo); a != 500_000 || b != 0 {
		t.Errorf("pendiente de la vieja %d y de la devuelta %d; quiero 500000 y 0", a, b)
	}
}

func (e *ccDigital) pendiente(cargo int64) int {
	e.t.Helper()
	return e.contar(`SELECT m.monto_centavos - (SELECT COALESCE(SUM(i.monto_centavos), 0) FROM imputacion_cc_vigente i WHERE i.cargo_movimiento_id = m.id)
		FROM movimiento_cc m WHERE m.id = ?`, cargo)
}

// Convive con la corrección de la deuda inicial (ADR 0120) en cualquier orden.
func TestAnularCobro_ConDeudaInicialCorregida(t *testing.T) {
	for nombre, pasos := range map[string]func(e *ccDigital, pago int64){
		"primero la corrección": func(e *ccDigital, pago int64) { e.corregir(5_000_000, 500_000); e.anular(pago) },
		"primero la anulación":  func(e *ccDigital, pago int64) { e.anular(pago); e.corregir(5_000_000, 500_000) },
	} {
		t.Run(nombre, func(t *testing.T) {
			e := conInicial(t, 5_000_000)
			compra := e.cargo(200_000, false, time.Hour)
			pago := e.cobrar(e.efectivo(1_000_000, 1_000_000)).Pago.ID
			pasos(e, pago)
			cli := e.cierran(700_000)
			if cli.DeudaInicialCentavos != 500_000 || cli.DeudaInicialPagadaCentavos != 0 {
				t.Errorf("deuda inicial = %d, pagada %d; quiero 500000 y 0", cli.DeudaInicialCentavos, cli.DeudaInicialPagadaCentavos)
			}
			e.imputacionesCierran()
			if a, b := e.pendiente(e.inicial()), e.pendiente(compra); a != 500_000 || b != 200_000 {
				t.Errorf("pendiente de la inicial %d y de la compra %d; quiero 500000 y 200000", a, b)
			}
		})
	}
}

// RN-12: el cupón de un cobro anulado se puede volver a cargar, y una sola vez. RN-22: resta de su cuenta y de su lote.
func TestAnularCobro_TarjetaYLote(t *testing.T) {
	e := conPIN(t, 5_000_000)
	pago := e.cobrar(e.tarjeta(300_000)).Pago.ID
	e.facturar(pago, 0, "AnuladaConNC")
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.tarjeta(300_000)); !esCuponRepetido(err) {
		t.Fatalf("cupón repetido sin anular: %v", err)
	}
	e.anular(pago)
	var r dominio.ResumenTurno
	leer := func() {
		t.Helper()
		if err := e.base.EnLectura(t.Context(), func(q db.Ejecutor) (err error) {
			r, err = e.repo().ResumenTurno(t.Context(), q, e.turnoAbierto(), e.reloj.Ahora())
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	if leer(); len(r.LotesTarjeta) != 0 || len(r.VentasPorCuenta) != 0 || r.Componentes.CobrosCCAnuladosCentavos != 0 {
		t.Errorf("lotes %+v, cuentas %+v, efectivo anulado %d; quiero nada", r.LotesTarjeta, r.VentasPorCuenta, r.Componentes.CobrosCCAnuladosCentavos)
	}
	if a := r.CobrosAnulados; len(a) != 1 || a[0].Medio != "TARJETA" || a[0].CuentaCobroID == nil || *a[0].CuentaCobroID != e.cuenta || a[0].MontoCentavos != 300_000 {
		t.Errorf("anulados = %+v", a)
	}
	// RF-20: la deuda cobrada se sigue viendo entera; lo anulado va aparte.
	if d := r.CobrosDigitales; len(d) != 1 || d[0].Medio != "TARJETA" || d[0].MontoCentavos != 300_000 {
		t.Errorf("deudas cobradas = %+v; quiero 300000 con tarjeta", d)
	}
	e.cobrar(e.tarjeta(200_000))
	if leer(); len(r.LotesTarjeta) != 1 || r.LotesTarjeta[0].EsperadoCentavos != 200_000 || r.LotesTarjeta[0].CantidadPagos != 1 {
		t.Errorf("lotes = %+v; quiero uno de 200000 con un pago", r.LotesTarjeta)
	}
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), e.cliente, e.tarjeta(100_000)); !esCuponRepetido(err) {
		t.Errorf("cupón repetido después de volver a cargarlo: %v", err)
	}
}

func esCuponRepetido(err error) bool {
	var c *dominio.CuponRepetido
	return errors.Is(err, dominio.ErrCuponRepetido) || errors.As(err, &c)
}

// La ficha muestra el cobro anulado y el movimiento que lo anula; no se reimprime como si valiera.
func TestAnularCobro_SeVeEnLaFicha(t *testing.T) {
	e := conPIN(t, 800_000)
	e.reloj.Avanzar(time.Hour)
	pago := e.cobrar(e.efectivo(300_000, 300_000)).Pago.ID
	e.anular(pago)
	_, movs, err := e.svc.MovimientosCliente(conCaja(t), e.cliente)
	if err != nil {
		t.Fatal(err)
	}
	if len(movs) != 3 || movs[0].Tipo != dominio.MovAjuste || movs[1].Tipo != dominio.MovPago {
		t.Fatalf("movimientos = %+v", movs)
	}
	for _, m := range movs[:2] {
		if m.Anulacion == nil || m.Anulacion.PagoID != pago || m.Anulacion.Motivo != "Cliente equivocado" || m.Anulacion.AutorizoNombre == "" ||
			!m.Anulacion.FechaCobro.Equal(movs[1].FechaHora) || m.BloqueoAnulacion != "" {
			t.Errorf("%s: anulación = %+v, bloqueo %q", m.Tipo, m.Anulacion, m.BloqueoAnulacion)
		}
	}
	if err := e.svc.ReimprimirCobroCC(conCaja(t), e.cliente, pago); !errors.Is(err, dominio.ErrCobroAnulado) {
		t.Errorf("reimprimir: %v; quiero %v", err, dominio.ErrCobroAnulado)
	}
	det, err := e.svc.DetallePagoCC(conCaja(t), e.cliente, pago)
	if err != nil || det.Anulacion == nil || det.FacturableCentavos != 0 {
		t.Errorf("detalle = %+v, %v", det.Anulacion, err)
	}
}

func (e *ccDigital) repo() *sqlite.Repositorio { return sqlite.NuevoRepositorio(e.base) }

func (e *ccDigital) turnoAbierto() int64 {
	e.t.Helper()
	return int64(e.contar(`SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`))
}

// fiar confirma una venta fiada del cliente.
func (e *ccDigital) fiar(monto int64) {
	e.t.Helper()
	e.fiarVenta(monto, false)
}

// fiarVenta es fiar, con o sin «C», y devuelve la venta.
func (e *ccDigital) fiarVenta(monto int64, conC bool) int64 {
	e.t.Helper()
	e.avanzar()
	venta := e.venta(e.turnoAbierto(), monto, "Confirmada")
	if err := e.base.EnTransaccion(conCaja(e.t), func(tx db.Ejecutor) error {
		_, err := e.svc.RegistrarCobroVentaEnTx(conCaja(e.t), tx, dominio.PedidoCobroVentaTx{VentaID: venta, TurnoID: e.turnoAbierto(), UsuarioID: e.dueno,
			ClienteID: &e.cliente, FacturarManual: conC, TotalFinalCentavos: dineroDe(monto), Tramos: []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: dineroDe(monto)}}})
		return err
	}); err != nil {
		e.t.Fatal(err)
	}
	return venta
}

func exigirCodigo(t *testing.T, err error, codigo string) {
	t.Helper()
	var d *dominio.Error
	if !errors.As(err, &d) || d.Codigo != codigo {
		t.Errorf("error = %v; quiero %s", err, codigo)
	}
}

// movDe es el movimiento de ese cobro en la ficha del cliente.
func (e *ccDigital) movDe(pago int64) dominio.MovimientoCC {
	e.t.Helper()
	_, movs, err := e.svc.MovimientosCliente(conCaja(e.t), e.cliente)
	if err != nil {
		e.t.Fatal(err)
	}
	for _, m := range movs {
		if m.PagoID != nil && *m.PagoID == pago {
			return m
		}
	}
	e.t.Fatalf("el cobro %d no está en la ficha", pago)
	return dominio.MovimientoCC{}
}

// qrAFavor cobra con QR un monto que puede pasarse de la deuda.
func (e *ccDigital) qrAFavor(monto int64) dominio.ResultadoCobroCC {
	e.t.Helper()
	e.avanzar()
	p := e.qr(monto)
	p.AFavor = true
	return e.cobrar(p)
}

// facturaC guarda la «C» autorizada de la venta; con anulada, también su Nota de Crédito por el total.
func (e *ccDigital) facturaC(venta, monto int64, anulada bool) {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	cbte := func(tipo int, asociado any) int64 {
		id := e.exec(`INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, cbte_asociado_id, doc_tipo, doc_nro,
			condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
			VALUES (?, ?, 1, ?, ?, 99, '0', 5, ?, 'PendienteCAE', 0, ?, ?)`, venta, cuitContB, tipo, asociado, monto, f, f)
		e.exec(`UPDATE comprobante_fiscal SET numero = ?, fecha_cbte = '2026-12-01' WHERE id = ?`, id, id)
		e.exec(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '12345678901234', cae_vto = '2026-12-21' WHERE id = ?`, id)
		return id
	}
	c := cbte(11, nil)
	if !anulada {
		return
	}
	nc := cbte(13, c)
	e.exec(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE id = ?`, c)
	e.exec(`INSERT INTO nota_credito_venta (venta_id, comprobante_id, nota_credito_id, monto_centavos, total, motivo, clave_solicitud,
		usuario_id, autorizado_por, created_at) VALUES (?, ?, ?, ?, 1, 'x', 'nc', ?, ?, ?)`, venta, c, nc, monto, e.dueno, e.dueno, f)
}

// RN-01 ADR 0097 0109: una compra con «C» que había usado un adelanto ya facturado. Anulado ese cobro, el correcto factura
// lo que la «C» no llevó; si la «C» también se anuló, la compra entera y ni un peso más.
func TestAnularCobro_AdelantoEnCompraConC(t *testing.T) {
	for nombre, c := range map[string]struct {
		cAnulada bool
		quiero   int64
	}{"con la «C» vigente": {false, 300_000}, "con la «C» anulada": {true, 1_000_000}} {
		t.Run(nombre, func(t *testing.T) {
			e := conPIN(t, 200_000)
			adelanto := e.qrAFavor(500_000) // paga $2.000 y deja $3.000 a favor, facturados
			venta := e.fiarVenta(1_000_000, true)
			e.facturaC(venta, 700_000, c.cAnulada) // la «C» no lleva el adelanto
			e.facturar(adelanto.Pago.ID, 0, "AnuladaConNC")
			e.anular(adelanto.Pago.ID)
			if n := e.contar(`SELECT COALESCE((SELECT monto_centavos FROM venta_refacturable WHERE venta_id = ?), 0)`, venta); c.cAnulada && int64(n) != c.quiero {
				t.Errorf("para volver a facturar de la venta = %d; quiero %d", n, c.quiero)
			}
			nuevo := e.cobrar(e.qr(1_200_000))
			if int64(nuevo.FacturableCentavos) != 200_000+c.quiero {
				t.Errorf("facturable del cobro correcto = %d; quiero %d", nuevo.FacturableCentavos, 200_000+c.quiero)
			}
			e.facturar(nuevo.Pago.ID, 0, "FacturadaCAE")
			if n := e.contar(`SELECT COALESCE(SUM(refacturable_centavos), 0) FROM cargo_cc_facturacion`); n != 0 {
				t.Errorf("queda por facturar %d; quiero 0", n)
			}
			e.imputacionesCierran()
		})
	}
}

// RN-04 ADR 0126 (T-NUE-140): si el adelanto cubría el fiado entero, ese fiado lo factura siempre el cobro. La «C» de una venta
// mixta, vuelta a facturar, lleva solo su efectivo, en cualquier orden.
func TestAnularCobro_AdelantoEnteroEnVentaMixtaConC(t *testing.T) {
	for _, cobroPrimero := range []bool{true, false} {
		t.Run(fmt.Sprintf("cobro primero %t", cobroPrimero), func(t *testing.T) {
			e := conPIN(t, 300_000)
			adelanto := e.qrAFavor(600_000) // paga $3.000 y deja $3.000 a favor, facturados
			venta := e.fiarVenta(300_000, true)
			e.facturaC(venta, 300_000, true) // solo el efectivo de la venta
			e.facturar(adelanto.Pago.ID, 0, "AnuladaConNC")
			e.anular(adelanto.Pago.ID)
			cobrar := func() {
				t.Helper()
				if n := e.cobrar(e.qr(600_000)); n.FacturableCentavos != 600_000 {
					t.Errorf("facturable del cobro correcto = %d; quiero 600000", n.FacturableCentavos)
				}
			}
			if cobroPrimero {
				cobrar()
			}
			if n := e.contar(`SELECT monto_centavos FROM venta_refacturable WHERE venta_id = ?`, venta); n != 300_000 {
				t.Errorf("para volver a facturar de la venta = %d; quiero 300000", n)
			}
			if !cobroPrimero {
				e.facturaC(venta, 300_000, false)
				cobrar()
			}
			e.imputacionesCierran()
		})
	}
}

// RN-04 ADR 0109: una compra facturada en parte se devuelve y deja saldo a favor. Si se anula el cobro que la había
// facturado, lo que queda de ese saldo ya no está facturado: el fiado nuevo que lo usa tampoco.
func TestAnularCobro_SaldoDeUnaDevolucionYaFacturada(t *testing.T) {
	for nombre, anula := range map[string]bool{"sin anular": false, "anulado": true} {
		t.Run(nombre, func(t *testing.T) {
			e := conPIN(t)
			venta, _ := e.cargoDeVenta(800_000, false, time.Minute)
			pago := e.cobrar(e.qr(500_000)).Pago.ID
			e.cobrar(e.efectivo(300_000, 300_000))
			e.avanzar()
			e.devolverFiado(venta, 800_000)
			quiero := 1
			if anula {
				quiero = 0
				e.facturar(pago, 0, "AnuladaConNC")
				e.anular(pago)
				e.cierran(-300_000)
			}
			nueva := e.fiarVenta(300_000, false)
			if n := e.contar(`SELECT f.facturado FROM cargo_cc_facturacion f JOIN movimiento_cc m ON m.id = f.movimiento_id WHERE m.venta_id = ?`, nueva); n != quiero {
				t.Errorf("la compra nueva facturada = %d; quiero %d", n, quiero)
			}
			e.imputacionesCierran()
		})
	}
}

// RN-04 ADR 0097: el sobrante de otro cobro ya se facturó, una sola vez; no puede pasar a una compra que ya tiene su «C».
// Se anula primero ese otro cobro y, al cargarlo de nuevo, la mercadería queda facturada justa.
func TestAnularCobro_SaldoFacturadoNoCaeEnCompraConC(t *testing.T) {
	e := conPIN(t)
	e.cargo(1_000_000, true, time.Minute)
	efectivo := e.cobrar(e.efectivo(1_000_000, 1_000_000)).Pago.ID
	e.fiar(200_000)
	otro := e.qrAFavor(700_000).Pago.ID // $2.000 de la compra y $5.000 adelantados, todo facturado
	e.facturar(otro, 0, "FacturadaCAE")
	e.noAnula("el adelanto ya facturado caería en la compra con «C»", efectivo, dominio.ErrAnularSaldoFacturado)

	e.exec(`INSERT INTO comprobante_fiscal (pago_id, cuit, punto_venta, tipo_cbte, cbte_asociado_id, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) SELECT pago_id, cuit, 1, 13, id, 99, '0', 5, monto_centavos, 'PendienteCAE', 0, created_at, created_at
		FROM comprobante_fiscal WHERE pago_id = ?`, otro)
	e.exec(`UPDATE comprobante_fiscal SET numero = 1, fecha_cbte = '2026-12-01' WHERE tipo_cbte = 13`)
	e.exec(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '12345678901235', cae_vto = '2026-12-21' WHERE tipo_cbte = 13`)
	e.exec(`UPDATE comprobante_fiscal SET estado = 'AnuladaConNC' WHERE pago_id = ? AND tipo_cbte = 11`, otro)
	e.anular(otro)
	e.anular(efectivo)
	e.cierran(1_200_000)
	if r := e.cobrar(e.qr(1_200_000)); r.FacturableCentavos != 200_000 {
		t.Errorf("facturable = %d; quiero 200000: la otra ya tiene su «C»", r.FacturableCentavos)
	}
	e.imputacionesCierran()
}
