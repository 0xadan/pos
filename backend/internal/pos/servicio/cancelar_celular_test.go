// RF-33, RN-03, RN-21, CP-36, 7.4 (T-AND1-02, tanda 1; riesgo R2; ajustes 2, 13 y 17): la PC cancela la venta que un
// celular dejó a medio hacer. SQLite temporal y Mercado Pago falso.
//
// Contrato (pos/servicio):
//
//	type PedidoCancelarCelular struct{ Motivo string; CancelarCobro, CancelarIgual bool }
//	func (s *Servicio) CancelarTicketCelular(ctx, ventaID int64, p PedidoCancelarCelular) (dominio.Venta, error)
//	Códigos de *dominio.Error: venta_no_encontrada, cobro_en_curso, venta_ya_cobrada, mp_no_contesta,
//	cobro_parcial, pago_sin_cerrar.
package servicio_test

import (
	"strings"
	"sync"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

const (
	motivoPC     = "el celular quedó sin batería"
	auditCancel  = "SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_CANCELADO'"
	estadoVentaQ = "SELECT estado FROM venta WHERE id = ?"
)

func (e *entornoCobro) cancelarDesdePC(id int64, p servicio.PedidoCancelarCelular) (dominio.Venta, error) {
	if p.Motivo == "" {
		p.Motivo = motivoPC
	}
	return e.pos.CancelarTicketCelular(conCaja(e.t), id, p)
}

func (e *entornoCobro) estadoDeVenta(id int64) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), estadoVentaQ, id).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

// quieroCancelada: la respuesta y la base dicen Cancelada, sin plata y auditada una vez.
func (e *entornoCobro) quieroCancelada(v dominio.Venta, err error, id int64) {
	e.t.Helper()
	if err != nil {
		e.t.Fatalf("CancelarTicketCelular: %v", err)
	}
	if v.ID != id || v.Estado != dominio.VentaCancelada || e.estadoDeVenta(id) != "Cancelada" {
		e.t.Errorf("venta = %+v, en la base %s; quiero Cancelada", v, e.estadoDeVenta(id))
	}
	if p, a := e.contar("SELECT count(*) FROM pago"), e.contar(auditCancel); p != 0 || a != 1 {
		e.t.Errorf("pagos = %d, auditorías = %d; quiero 0 y 1", p, a)
	}
}

// quieroIntacta: el error pedido y nada cambiado.
func (e *entornoQR) quieroIntacta(err error, codigo string, venta int64, estados string) {
	e.t.Helper()
	if codigoPos(err) != codigo {
		e.t.Fatalf("error = %v; quiero %s", err, codigo)
	}
	e.quieroEstados(venta, estados)
	if p, a := e.contar("SELECT count(*) FROM pago"), e.contar(auditCancel); p != 0 || a != 0 {
		e.t.Errorf("pagos = %d, auditorías = %d; quiero 0 y 0", p, a)
	}
}

func TestCancelarCelular_EnCurso(t *testing.T) {
	preparar := func(t *testing.T) (*entornoCobro, sesion.Dispositivo, dominio.Venta) {
		e := nuevoEntornoCobro(t)
		e.prepararProducto("Yerba", 250_000, "7790000000017")
		d := e.celular("Celu de Ana")
		return e, d, e.escanearEn(e.ctxCelular(d), "7790000000017")
	}
	t.Run("con motivo, y el celular puede seguir vendiendo", func(t *testing.T) {
		e, d, v := preparar(t)
		c, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{})
		e.quieroCancelada(c, err, v.ID)
		if c.NumeroTicket != v.NumeroTicket {
			t.Errorf("numero_ticket = %d; quiero %d", c.NumeroTicket, v.NumeroTicket)
		}
		if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_CANCELADO' AND entidad_id = ?
			AND dispositivo_id = ? AND detalle_json LIKE '%Celu de Ana%' AND detalle_json LIKE '%sin batería%'`, v.ID, cajaPC.ID); n != 1 {
			t.Error("la auditoría no dice quién canceló, el celular y el motivo")
		}
		if _, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{}); codigoPos(err) != "venta_no_encontrada" {
			t.Errorf("cancelar dos veces = %v", err)
		}
		e.escanearEn(e.ctxCelular(d), "7790000000017")
	})
	t.Run("motivo vacío o de 501", func(t *testing.T) {
		e, _, v := preparar(t)
		for _, motivo := range []string{"   ", strings.Repeat("x", 501)} {
			_, err := e.pos.CancelarTicketCelular(conCaja(t), v.ID, servicio.PedidoCancelarCelular{Motivo: motivo})
			if _, ok := errorPos(err); !ok {
				t.Errorf("motivo de %d = %v; quiero un error de datos", len(motivo), err)
			}
		}
		if s := e.estadoDeVenta(v.ID); s != "EnCurso" || e.contar(auditCancel) != 0 {
			t.Errorf("venta = %s, auditorías = %d", s, e.contar(auditCancel))
		}
	})
	t.Run("solo ventas de un celular", func(t *testing.T) {
		e, _, _ := preparar(t)
		pc := e.escanear("7790000000017", 1)
		for _, id := range []int64{pc.ID, 999_999} {
			_, err := e.cancelarDesdePC(id, servicio.PedidoCancelarCelular{CancelarCobro: true})
			if codigoPos(err) != "venta_no_encontrada" || mensajePos(err) != "Esa venta ya no está abierta en un celular." {
				t.Errorf("cancelar %d = %v", id, err)
			}
		}
		if s := e.estadoDeVenta(pc.ID); s != "EnCurso" {
			t.Errorf("la venta de la PC quedó %s", s)
		}
	})
	t.Run("celular dado de baja", func(t *testing.T) {
		e, d, v := preparar(t)
		if _, err := e.base.Escritor().ExecContext(t.Context(),
			"UPDATE dispositivo SET activo = 0, deleted_at = created_at WHERE id = ?", d.ID); err != nil {
			t.Fatal(err)
		}
		c, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{})
		e.quieroCancelada(c, err, v.ID)
	})
	t.Run("también un Cajero, sin PIN", func(t *testing.T) {
		e, _, v := preparar(t)
		r, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO usuario (nombre, rol, intentos_fallidos, activo, created_at, updated_at)
			SELECT 'Marta', 'CAJERO', 0, 1, created_at, updated_at FROM usuario WHERE id = ?`, e.dueno)
		if err != nil {
			t.Fatal(err)
		}
		marta, _ := r.LastInsertId()
		ctx := operador.Con(conCaja(t), operador.Operador{UsuarioID: marta, Rol: operador.RolCajero, DispositivoID: cajaPC.ID})
		c, err := e.pos.CancelarTicketCelular(ctx, v.ID, servicio.PedidoCancelarCelular{Motivo: motivoPC})
		e.quieroCancelada(c, err, v.ID)
		if e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_CANCELADO' AND usuario_id = ?", marta) != 1 {
			t.Error("la auditoría no quedó a nombre de la Cajera")
		}
	})
}

func errorPos(err error) (string, bool) {
	c := codigoPos(err)
	return c, err != nil && c != err.Error()
}

// ventaQRDeCelular deja un cobro QR esperando en un celular.
func ventaQRDeCelular(t *testing.T) (*entornoQR, dominio.Venta) {
	t.Helper()
	e := nuevoEntornoQR(t)
	cel := e.ctxCelular(e.celular("Celu"))
	v := e.escanearEn(cel, "7791111111111")
	e.iniciarEn(cel)
	return e, v
}

func (e *entornoQR) cancelaciones() int {
	e.mp.mu.Lock()
	defer e.mp.mu.Unlock()
	return len(e.mp.cancelaciones)
}

func TestCancelarCelular_QRImpago(t *testing.T) {
	e, v := ventaQRDeCelular(t)
	_, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{})
	e.quieroIntacta(err, "cobro_en_curso", v.ID, "EsperandoPago/EsperandoPago")
	if mensajePos(err) != "Ese celular está esperando un cobro. Hay que cancelarlo primero." {
		t.Errorf("mensaje = %q", mensajePos(err))
	}
	if n := e.cancelaciones(); n != 0 {
		t.Fatalf("sin cancelar_cobro se llamó %d veces a Mercado Pago", n)
	}
	// Ajuste 17: un solo paso cancela el cobro y la venta.
	c, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{CancelarCobro: true})
	e.quieroCancelada(c, err, v.ID)
	e.quieroEstados(v.ID, "Cancelada/Cancelado")
	if n := e.cancelaciones(); n != 1 {
		t.Errorf("cancelaciones en Mercado Pago = %d; quiero 1", n)
	}
}

// RN-03, CP-36: si al cancelar resulta que pagó, la venta queda cobrada.
func TestCancelarCelular_QRPagado(t *testing.T) {
	for nombre, igual := range map[string]bool{"cancelar": false, "ni con cancelar_igual": true} {
		t.Run(nombre, func(t *testing.T) {
			e, v := ventaQRDeCelular(t)
			e.mp.fijar(func() { e.mp.status, e.mp.errCancelar = "processed", pagosdominio.ErrMPSinConexion })
			_, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{CancelarCobro: true, CancelarIgual: igual})
			if codigoPos(err) != "venta_ya_cobrada" || mensajePos(err) != "El pago llegó: la venta quedó cobrada." {
				t.Fatalf("error = %v; quiero venta_ya_cobrada", err)
			}
			e.quieroEstados(v.ID, "Confirmada/Aprobado")
			if p, a := e.contar("SELECT count(*) FROM pago"), e.contar(auditCancel); p != 1 || a != 0 {
				t.Errorf("pagos = %d, auditorías de cancelación = %d; quiero 1 y 0", p, a)
			}
			e.registrarRepartidor(nil)
			for e.procesar() {
			}
			e.sinTicketNiCajon()
		})
	}
}

// Ajuste 2: sin respuesta de Mercado Pago no cambia nada; con cancelar_igual queda Timeout pasado a mano, el Cierre Z
// sale sin internet y el pago que llega después avisa «sin venta» una sola vez, sin PAGO ni factura.
func TestCancelarCelular_QRSinRespuesta(t *testing.T) {
	e, v := ventaQRDeCelular(t)
	e.mp.fijar(func() {
		e.mp.errConsultar, e.mp.errCancelar = pagosdominio.ErrMPSinConexion, pagosdominio.ErrMPSinConexion
	})
	_, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{CancelarCobro: true})
	e.quieroIntacta(err, "mp_no_contesta", v.ID, "EsperandoPago/EsperandoPago")
	if mensajePos(err) != "Mercado Pago no contesta. No sabemos si pagó." {
		t.Errorf("mensaje = %q", mensajePos(err))
	}

	c, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{CancelarCobro: true, CancelarIgual: true})
	e.quieroCancelada(c, err, v.ID)
	e.quieroEstados(v.ID, "Cancelada/Timeout")
	if n := e.contar("SELECT count(*) FROM intento_cobro WHERE json_extract(respuesta_json, '$.pasado_manual') = 1"); n != 1 {
		t.Error("el intento no quedó pasado a mano")
	}

	e.cont.ConOutbox(e.outbox)
	if _, err := e.cont.CerrarZ(conCaja(t), 2_000_000, 2_000_000); err != nil {
		t.Fatalf("Cierre Z sin Mercado Pago: %v", err)
	}

	e.vuelveMP("processed")
	e.seguir()
	e.seguir()
	e.quieroEstados(v.ID, "Cancelada/Aprobado")
	if l := e.sinVenta(); len(l) != 1 || l[0].VentaID != v.ID || l[0].MontoCentavos != totalQR {
		t.Errorf("aviso sin venta = %+v; quiero 1", l)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 {
		t.Errorf("auditorías PAGO_QR_SIN_VENTA = %d; quiero 1", n)
	}
	if p, o := e.contar("SELECT count(*) FROM pago"), e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'"); p != 0 || o != 0 {
		t.Errorf("pagos = %d, VentaConfirmada = %d; quiero 0 (no se factura)", p, o)
	}
}

// Una transferencia se cierra sin consultar, como hoy.
func TestCancelarCelular_Transferencia(t *testing.T) {
	e := nuevoEntornoTransf(t)
	cel := e.ctxCelular(e.celular("Celu"))
	v := e.escanearEn(cel, codTransf)
	if _, err := e.pos.IniciarCobroTransferencia(cel, e.pedido()); err != nil {
		t.Fatal(err)
	}
	_, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{})
	e.quieroIntacta(err, "cobro_en_curso", v.ID, "EsperandoPago/EsperandoPago")
	antes := e.mpp.llamadas()
	c, err := e.cancelarDesdePC(v.ID, servicio.PedidoCancelarCelular{CancelarCobro: true})
	e.quieroCancelada(c, err, v.ID)
	if n := e.mpp.llamadas(); n != antes {
		t.Errorf("consultó a Mercado Pago %d veces al cancelar una transferencia", n-antes)
	}
}

func TestCancelarCelular_ParcialOPagoSinCerrar(t *testing.T) {
	ambos := []servicio.PedidoCancelarCelular{{}, {CancelarCobro: true}, {CancelarCobro: true, CancelarIgual: true}}
	parcial := func(t *testing.T) (*entornoQR, dominio.Venta, func(cuenta int64)) {
		e := nuevoEntornoQR(t)
		cel := e.ctxCelular(e.celular("Celu"))
		v := e.escanearEn(cel, "7791111111111")
		iniciar := func(cuenta int64) {
			e.t.Helper()
			p := e.pedido()
			p.CuentaCobroID, p.MontoCentavos = cuenta, 100_000
			if _, err := e.pos.IniciarCobroQR(cel, p); err != nil {
				e.t.Fatal(err)
			}
		}
		iniciar(e.cuenta)
		e.aprobarTramo("PAY1")
		e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
		return e, v, iniciar
	}
	t.Run("una parte cobrada", func(t *testing.T) {
		e, v, _ := parcial(t)
		for _, p := range ambos {
			_, err := e.cancelarDesdePC(v.ID, p)
			e.quieroIntacta(err, "cobro_parcial", v.ID, "EsperandoPago/Aprobado")
		}
	})
	t.Run("una parte cobrada y otra esperando", func(t *testing.T) {
		e, v, iniciar := parcial(t)
		e.mp.fijar(func() { e.mp.status = "created" })
		iniciar(e.segundaCuentaQR("MP 2", "segunda.mp"))
		for _, p := range ambos {
			_, err := e.cancelarDesdePC(v.ID, p)
			e.quieroIntacta(err, "cobro_parcial", v.ID, "EsperandoPago/EsperandoPago")
		}
		if n := e.cancelaciones(); n != 0 {
			t.Errorf("tocó Mercado Pago %d veces", n)
		}
	})
	t.Run("pago llegado sin cerrar", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		cel := e.ctxCelular(e.celular("Celu"))
		v := e.escanearEn(cel, "7791111111111")
		e.iniciarEn(cel)
		e.mp.fijar(func() {
			e.mp.errConsultar, e.mp.errCancelar = pagosdominio.ErrMPSinConexion, pagosdominio.ErrMPSinConexion
		})
		for range 3 {
			e.seguir()
		}
		if _, err := e.pos.PasarCobroQRAManual(cel); err != nil {
			t.Fatal(err)
		}
		e.vuelveMP("processed")
		e.seguir()
		for _, p := range ambos {
			_, err := e.cancelarDesdePC(v.ID, p)
			e.quieroIntacta(err, "pago_sin_cerrar", v.ID, "EnCurso/Timeout")
		}
	})
}

// R2: la PC cancela a la vez que el celular (o el poller) cobra. Termina Confirmada con un pago o Cancelada sin ninguno.
func TestCancelarCelular_CarreraConElCelular(t *testing.T) {
	correr := func(t *testing.T, e *entornoCobro, venta int64, rival func() error) {
		t.Helper()
		var (
			wg         sync.WaitGroup
			errPC      error
			largada    = make(chan struct{})
			canceladas = servicio.PedidoCancelarCelular{Motivo: motivoPC, CancelarCobro: true}
		)
		ctx := conCaja(t)
		wg.Add(2)
		go func() {
			defer wg.Done()
			<-largada
			_, errPC = e.pos.CancelarTicketCelular(ctx, venta, canceladas)
		}()
		go func() {
			defer wg.Done()
			<-largada
			_ = rival()
		}()
		close(largada)
		wg.Wait()
		estado, pagos := e.estadoDeVenta(venta), e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", venta)
		if !(estado == "Confirmada" && pagos == 1) && !(estado == "Cancelada" && pagos == 0) {
			t.Fatalf("venta %s con %d pagos (la PC: %v)", estado, pagos, errPC)
		}
		if (errPC == nil) != (estado == "Cancelada") {
			t.Fatalf("venta %s pero a la PC se le contestó %v", estado, errPC)
		}
		if a := e.contar(auditCancel); (a == 1) != (estado == "Cancelada") {
			t.Fatalf("venta %s con %d auditorías de cancelación", estado, a)
		}
	}
	const vueltas = 3
	t.Run("efectivo", func(t *testing.T) {
		t.Parallel()
		for range vueltas {
			e := nuevoEntornoCobro(t)
			e.prepararProducto("Yerba", 250_000, "7790000000017")
			cel := e.ctxCelular(e.celular("Celu"))
			v := e.escanearEn(cel, "7790000000017")
			correr(t, e, v.ID, func() error { _, err := e.pos.CobrarTicket(cel, cobroEfectivo250()); return err })
		}
	})
	for _, c := range []struct{ nombre, status string }{{"QR impago", "created"}, {"QR pagado", "processed"}} {
		t.Run("verificar "+c.nombre, func(t *testing.T) {
			t.Parallel()
			for range vueltas {
				e := nuevoEntornoQR(t)
				d := e.celular("Celu")
				cel := e.ctxCelular(d)
				v := e.escanearEn(cel, "7791111111111")
				e.iniciarEn(cel)
				e.mp.fijar(func() { e.mp.status = c.status })
				correr(t, e.entornoCobro, v.ID, func() error { _, err := e.pos.VerificarCobroQR(cel); return err })
			}
		})
		t.Run("poller "+c.nombre, func(t *testing.T) {
			t.Parallel()
			for range vueltas {
				e, v := ventaQRDeCelular(t)
				e.mp.fijar(func() { e.mp.status = c.status })
				ctx := t.Context()
				correr(t, e.entornoCobro, v.ID, func() error { return e.pos.SeguirCobrosQR(ctx) })
			}
		})
	}
	t.Run("confirmar transferencia", func(t *testing.T) {
		t.Parallel()
		for range vueltas {
			e := nuevoEntornoTransf(t)
			cel := e.ctxCelular(e.celular("Celu"))
			v := e.escanearEn(cel, codTransf)
			if _, err := e.pos.IniciarCobroTransferencia(cel, e.pedido()); err != nil {
				t.Fatal(err)
			}
			e.mpp.agregar(e.pago(6001, e.reloj.Ahora(), totalTransf))
			e.reloj.Avanzar(5 * time.Second)
			e.seguir()
			correr(t, e.entornoCobro, v.ID, func() error {
				_, err := e.pos.ConfirmarTransferencia(cel, servicio.PedidoConfirmarTransferencia{PagoID: 6001})
				return err
			})
		}
	})
}
