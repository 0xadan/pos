// RF-33, RN-03, RN-12, RN-21, RN-23 (T-AND1-02; Dueño, 2026-12-29): con cancelar_igual la PC también cancela la venta de
// un celular cuyo pago no coincide, y ese pago queda avisado. SQLite temporal y Mercado Pago falso.
package servicio_test

import (
	"testing"

	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

var (
	pedidoSinIgual = servicio.PedidoCancelarCelular{CancelarCobro: true}
	pedidoConIgual = servicio.PedidoCancelarCelular{CancelarCobro: true, CancelarIgual: true}
)

// barrer corre el barrido de cobros recibidos con el pago del intento del celular y uno suelto de control.
func (e *entornoQR) barrer(venta int64) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), "UPDATE cuenta_cobro SET ver_cobros = 1 WHERE id = ?", e.cuenta); err != nil {
		e.t.Fatal(err)
	}
	mp := pagosfalso.NuevosPagosMP(e.reloj)
	p := pagosdominio.PagoMP{ID: 77, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer", MedioPago: "cvu",
		Operacion: "account_fund", Monto: 1_000, Creado: e.reloj.Ahora().UTC(),
		ExternalReference: e.texto("SELECT external_reference FROM intento_cobro WHERE venta_id = ?", venta)}
	mp.Inyectar(p)
	p.ID, p.ExternalReference = 88, ""
	mp.Inyectar(p)
	if err := e.pagos.ConPagosMP(mp).ActualizarCobrosRecibidos(e.t.Context()); err != nil {
		e.t.Fatal(err)
	}
	// Solo entra el de control: el del intento no llega a Cobros recibidos, así que no se factura desde ahí.
	if total, control := e.contar("SELECT count(*) FROM cobro_recibido"),
		e.contar("SELECT count(*) FROM cobro_recibido WHERE id_externo = 'mp:88'"); total != 1 || control != 1 {
		e.t.Errorf("cobros recibidos = %d, de control = %d; quiero 1 y 1", total, control)
	}
}

func TestCancelarCelular_PagoConOtroMonto(t *testing.T) {
	for nombre, monto := range map[string]int64{"menor": totalQR - 100, "mayor": totalQR + 100} {
		for _, cuando := range []string{"ya avisado por el poller", "se entera al cancelar"} {
			t.Run(nombre+", "+cuando, func(t *testing.T) {
				e, v := ventaQRDeCelular(t)
				e.mp.fijar(func() {
					e.mp.status, e.mp.pagoID, e.mp.monto = "processed", "77", monto
					e.mp.errCancelar = pagosdominio.ErrMPSinConexion
				})
				if cuando == "ya avisado por el poller" {
					e.seguir()
				}
				_, err := e.cancelarDesdePC(v.ID, pedidoSinIgual)
				e.quieroIntacta(err, "pago_no_coincide", v.ID, "EsperandoPago/Timeout")
				if l := e.sinVenta(); len(l) != 0 {
					t.Fatalf("sin cancelar_igual avisó sin venta: %+v", l)
				}

				c, err := e.cancelarDesdePC(v.ID, pedidoConIgual)
				e.quieroCancelada(c, err, v.ID)
				quieroAviso := func() {
					t.Helper()
					e.quieroEstados(v.ID, "Cancelada/Aprobado")
					l := e.sinVenta()
					if len(l) != 1 || l[0].VentaID != v.ID || int64(l[0].MontoCentavos) != monto {
						t.Errorf("aviso sin venta = %+v; quiero 1 de %d", l, monto)
					}
					for accion, n := range map[string]int{servicio.AccionPagoQRSinVenta: 1, servicio.AccionPagoQRNoCoincide: 1,
						servicio.AccionTicketCancelado: 1} {
						if hay := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", accion); hay != n {
							t.Errorf("auditorías %s = %d; quiero %d", accion, hay, n)
						}
					}
					if p, o := e.contar("SELECT count(*) FROM pago"), e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'"); p != 0 || o != 0 {
						t.Errorf("pagos = %d, VentaConfirmada = %d; quiero 0 y 0 (ni se aplica ni se factura)", p, o)
					}
				}
				quieroAviso()
				if n := len(e.avisos.de("cobro_qr_sin_venta")); n != 1 {
					t.Errorf("avisos por WebSocket = %d; quiero 1", n)
				}

				// El poller, otra vez tras un reinicio, y el barrido lo vuelven a encontrar.
				e.vuelveMP("processed")
				e.seguir()
				e.reiniciar()
				e.seguir()
				e.barrer(v.ID)
				quieroAviso()

				e.cont.ConOutbox(e.outbox)
				if _, err := e.cont.CerrarZ(conCaja(t), 2_000_000, 2_000_000); err != nil {
					t.Fatalf("Cierre Z: %v", err)
				}
				quieroAviso()
			})
		}
	}
}

// ventaQRDeCelularConPagoUsado: el PAY1 que Mercado Pago informa para el celular ya está en otra venta de la PC o, con
// enCuenta, en un cobro de cuenta.
func ventaQRDeCelularConPagoUsado(t *testing.T, enCuenta bool) (*entornoQR, dominio.Venta) {
	t.Helper()
	e := nuevoEntornoQR(t)
	if enCuenta {
		e.cobroDeCuentaCon("mp:PAY1")
	} else {
		e.vender()
		e.mp.fijar(func() { e.mp.status = "processed" })
		e.seguir()
		e.mp.fijar(func() { e.mp.status = "created" })
	}
	cel := e.ctxCelular(e.celular("Celu"))
	v := e.escanearEn(cel, "7791111111111")
	e.iniciarEn(cel)
	return e, v
}

func (e *entornoQR) cobroDeCuentaCon(idExterno string) {
	e.t.Helper()
	f := db.Fecha(e.reloj.Ahora())
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO cliente (id, nombre, limite_centavos, activo, created_at, updated_at) VALUES (90, 'Marta', 0, 1, ?, ?)`, []any{f, f}},
		{`INSERT INTO intento_cobro_cc (id, cliente_id, cuenta_cobro_id, medio, monto_centavos, clave_solicitud, idempotency_key,
			external_reference, estado, vence_en, respuesta_json, tope_centavos, a_favor, imprimir, usuario_id, dispositivo_id, tardio,
			created_at) VALUES (1, 90, ?, 'QR', ?, 'clave-cc', 'idem-cc', 'cuenta-1', 'Aprobado', ?, json_object('id_externo', ?), 0, 0, 0,
			?, ?, 'PENDIENTE', ?)`, []any{e.cuenta, int64(totalQR), f, idExterno, e.dueno, cajaPC.ID, f}},
	} {
		if _, err := e.base.Escritor().ExecContext(e.t.Context(), q.sql, q.args...); err != nil {
			e.t.Fatal(err)
		}
	}
}

const avisoOtraVenta = "El pago que informó Mercado Pago ya está en otra venta. Revisalo."

// otraVenta es lo que no se puede tocar: las ventas de la PC, los pagos y lo que salió a facturar.
func (e *entornoQR) otraVenta() string {
	e.t.Helper()
	return e.texto(`SELECT COALESCE((SELECT group_concat(id || estado || total_final_centavos) FROM venta WHERE dispositivo_id = ?), '') || '|'
		|| COALESCE((SELECT group_concat(id || venta_id || monto_centavos || COALESCE(id_externo, '')) FROM pago), '') || '|'
		|| (SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada')`, cajaPC.ID)
}

// quieroAvisoOtraVenta: un solo aviso, sin plata que devolver, auditado y sin tocar la otra venta.
func (e *entornoQR) quieroAvisoOtraVenta(venta int64, antes string, noCoincide int) {
	e.t.Helper()
	e.quieroEstados(venta, "Cancelada/Cancelado")
	l := e.sinVenta()
	if len(l) != 1 || l[0].VentaID != venta || l[0].Mensaje != avisoOtraVenta || !l[0].EnOtraVenta || l[0].MontoCentavos != totalQR {
		e.t.Errorf("aviso = %+v; quiero uno «ya está en otra venta»", l)
	}
	n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ? AND detalle_json LIKE '%pago_en_otra_venta%'",
		servicio.AccionPagoQRNoCoincide)
	total := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRNoCoincide)
	sin := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta)
	if n != 1 || total != noCoincide || sin != 0 {
		e.t.Errorf("auditorías: en otra venta = %d, no coincide = %d, sin venta = %d; quiero 1, %d y 0", n, total, sin, noCoincide)
	}
	if got := e.otraVenta(); got != antes {
		e.t.Errorf("cambió lo de la otra venta: %s; antes %s", got, antes)
	}
}

// vuelveAEncontrarlo: el poller, un reinicio y el barrido; después, el Cierre Z.
func (e *entornoQR) vuelveAEncontrarlo(venta int64, antes string, noCoincide int) {
	e.t.Helper()
	e.vuelveMP("processed")
	e.seguir()
	e.reiniciar()
	e.seguir()
	e.barrer(venta)
	e.quieroAvisoOtraVenta(venta, antes, noCoincide)
	e.cont.ConOutbox(e.outbox)
	if _, err := e.cont.CerrarZ(conCaja(e.t), 2_000_000, 2_000_000); err != nil {
		e.t.Fatalf("Cierre Z: %v", err)
	}
	e.quieroAvisoOtraVenta(venta, antes, noCoincide)
}

// RN-12: el pago ya está en otra venta o en un cobro de cuenta. Con cancelar_igual se cancela y queda el aviso.
func TestCancelarCelular_PagoYaUsado(t *testing.T) {
	for nombre, enCuenta := range map[string]bool{"en otra venta": false, "en un cobro de cuenta": true} {
		for _, cuando := range []string{"ya avisado por el poller", "se entera al cancelar"} {
			t.Run(nombre+", "+cuando, func(t *testing.T) {
				e, v := ventaQRDeCelularConPagoUsado(t, enCuenta)
				antes := e.otraVenta()
				e.mp.fijar(func() { e.mp.status, e.mp.errCancelar = "processed", pagosdominio.ErrMPSinConexion })
				if cuando == "ya avisado por el poller" {
					e.seguir()
				}
				_, err := e.cancelarDesdePC(v.ID, pedidoSinIgual)
				if codigoPos(err) != "pago_no_coincide" {
					t.Fatalf("error = %v; quiero pago_no_coincide", err)
				}
				e.quieroEstados(v.ID, "EsperandoPago/Timeout")
				if n, l := e.contar(auditCancel), e.sinVenta(); n != 0 || len(l) != 0 {
					t.Fatalf("sin cancelar_igual: cancelaciones = %d, avisos = %+v", n, l)
				}

				c, err := e.cancelarDesdePC(v.ID, pedidoConIgual)
				if err != nil || c.Estado != dominio.VentaCancelada || e.contar(auditCancel) != 1 {
					t.Fatalf("cancelar_igual = %+v, %v", c, err)
				}
				e.quieroAvisoOtraVenta(v.ID, antes, 2) // al detectarlo y al cancelar
				if n := len(e.avisos.de("cobro_qr_sin_venta")); n != 1 {
					t.Errorf("avisos por WebSocket = %d; quiero 1", n)
				}
				e.vuelveAEncontrarlo(v.ID, antes, 2)
			})
		}
	}
}

// Cancelada sin internet (ajuste 2), el pago usado llega después: mismo aviso, una sola vez.
func TestCancelarCelular_PagoYaUsadoQueLlegaDespues(t *testing.T) {
	e, v := ventaQRDeCelularConPagoUsado(t, false)
	antes := e.otraVenta()
	e.mp.fijar(func() {
		e.mp.errConsultar, e.mp.errCancelar = pagosdominio.ErrMPSinConexion, pagosdominio.ErrMPSinConexion
	})
	c, err := e.cancelarDesdePC(v.ID, pedidoConIgual)
	if err != nil || c.Estado != dominio.VentaCancelada {
		t.Fatalf("cancelar sin respuesta = %+v, %v", c, err)
	}
	if l := e.sinVenta(); len(l) != 0 {
		t.Fatalf("aviso antes de saber del pago = %+v", l)
	}
	e.vuelveMP("processed")
	e.seguir()
	e.quieroAvisoOtraVenta(v.ID, antes, 1)
	e.vuelveAEncontrarlo(v.ID, antes, 1)
}

// La caja de la PC sigue igual: un pago ya usado que llega tarde se cierra sin aviso.
func TestCancelarCelular_PagoYaUsadoEnLaCajaSigueIgual(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.vender()
	e.mp.fijar(func() { e.mp.status = "processed" })
	e.seguir()
	e.mp.fijar(func() { e.mp.status = "created" })
	v, _ := e.vender()
	e.sinRespuesta()
	e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: totalQR, EfectivoRecibidoCentavos: cent(totalQR)})
	e.vuelveMP("processed")
	e.seguir()
	e.quieroEstados(v.ID, "Confirmada/Cancelado")
	if l := e.sinVenta(); len(l) != 0 {
		t.Errorf("aviso en la caja = %+v", l)
	}
}
