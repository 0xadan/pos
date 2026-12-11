// T-PC2-07, F4 ronda 1 de revisión: pruebas Point de los hallazgos 2 y 3.
// TerminalPoint falsa, reloj falso, SQLite temporal, sin red.
package servicio_test

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	pagosdominio "pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

// RF-53, RF-77, RN-14, ADR 0031, CU-01 Alt. D @PC-2, hallazgo 2: con Mercado Pago respondiendo normal y
// la orden conocida, un Point pasado a Manual se cancela y consulta en la PRIMERA vuelta del poller
// (sin esperar vence_en + 30 s) y libera la terminal.
func TestPointPasadoManual_CierraEnPrimeraVuelta_Hallazgo2(t *testing.T) {
	t.Run("MP responde y no pagó: primera vuelta -> Cancelado y la terminal queda libre", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-action-1")
		v := e.escanear(codPoint, 1)
		e.iniciarPoint(495_000, 1, 0)
		e.seguir() // action_required
		if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		e.seguir() // primera vuelta: sin avanzar el reloj hasta vence_en
		e.quieroEstados(v.ID, "EnCurso/Cancelado")

		e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(495_000)})
		e.escanear(codPoint, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1}); err != nil {
			t.Fatalf("la terminal tendría que estar libre en la venta siguiente: %v", err)
		}
	})

	t.Run("la consulta tras cancelar devuelve processed: entra por D6, no va a Cancelado", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-action-1")
		e.conTerminalManual()
		v := e.escanear(codPoint, 1)
		e.iniciarPoint(495_000, 1, 0)
		e.seguir()
		if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		var cancelada atomic.Bool
		e.tp.mu.Lock()
		e.tp.overrideCan = func(ctx context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
			cancelada.Store(true)
			return e.tp.TerminalPoint.Cancelar(ctx, p)
		}
		e.tp.overrideCon = func(ctx context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
			if !cancelada.Load() {
				return e.tp.TerminalPoint.Consultar(ctx, p)
			}
			ext := "mp:PAY-H2"
			return pagosdominio.RespuestaTerminal{Estado: pagosdominio.TerminalAprobado, OrdenID: p.OrdenID, PagoID: "PAY-H2",
				IDExterno: &ext, MontoCentavos: 495_000, StatusMP: "processed", Cuotas: 1}, nil
		}
		e.tp.mu.Unlock()

		e.seguir() // primera vuelta: cancela, consulta y MP informa processed
		if !cancelada.Load() {
			t.Fatal("la primera vuelta no canceló la orden")
		}
		e.quieroEstados(v.ID, "EnCurso/Timeout") // D6: sigue abierto hasta cobrar con esa cuenta
		if l, err := e.pos.PagosQRSinCobrar(conCaja(t)); err != nil || len(l) != 1 || l[0].VentaID != v.ID || l[0].MontoCentavos != 495_000 {
			t.Fatalf("D6 = %+v, %v; quiero 1 aviso por 495000", l, err)
		}
		e.cobrar(e.tarjetaManual(495_000, 1, 0))
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY-H2' AND aprobado_manual = 1") != 1 ||
			e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("tiene que quedar 1 PAGO vinculado con id_externo y 1 outbox")
		}
	})
}

// RF-53, RF-77, RN-12, RN-14, CU-01 Alt. D @PC-2, hallazgo 3: un Point cuyo pago no coincide (Timeout con
// Revisar) se puede pasar a Manual conservando Revisar; la venta se cierra con Efectivo y el pago no coincidente
// termina en D1 auditado, sin vincularse.
func TestPointPagoNoCoincide_PasarAManualYCerrarEnEfectivo_Hallazgo3(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1) // $10.000
	e.iniciarPoint(1_000_000, 1, 0)
	ext := "mp:PAY-MONTO-MAL"
	e.tp.mu.Lock()
	e.tp.overrideCon = func(_ context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
		return pagosdominio.RespuestaTerminal{Estado: pagosdominio.TerminalAprobado, OrdenID: p.OrdenID, PagoID: "PAY-MONTO-MAL",
			IDExterno: &ext, MontoCentavos: 100, StatusMP: "processed", Cuotas: 1}, nil
	}
	e.tp.mu.Unlock()
	e.seguir()
	e.quieroEstados(v.ID, "EsperandoPago/Timeout")
	if n := e.contar("SELECT count(*) FROM intento_cobro WHERE json_extract(respuesta_json, '$.revisar') = 1"); n != 1 {
		t.Fatalf("intentos con revisar = %d; quiero 1", n)
	}

	if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
		t.Fatalf("Pasar a Manual con el pago no coincidente: %v", err)
	}
	if n := e.contar(`SELECT count(*) FROM intento_cobro WHERE estado = 'Timeout' AND json_extract(respuesta_json, '$.pasado_manual') = 1
		AND json_extract(respuesta_json, '$.revisar') = 1`); n != 1 {
		t.Fatalf("intentos Timeout con pasado_manual y revisar = %d; quiero 1", n)
	}

	res := e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 1_000_000, EfectivoRecibidoCentavos: cent(1_000_000)})
	if res.Venta.Estado != dominio.VentaConfirmada {
		t.Fatalf("venta = %+v; quiero Confirmada", res.Venta)
	}
	e.reloj.Avanzar(10 * time.Second)
	e.seguir()
	e.seguir()
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 {
		t.Fatalf("D1 auditados = %d; quiero 1", n)
	}
	if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo IS NOT NULL") != 0 ||
		e.contar("SELECT count(*) FROM outbox") != 1 {
		t.Fatal("quiero 1 PAGO en Efectivo sin id_externo y 1 outbox")
	}
}

// RF-53, RF-77, RN-14, RN-23, ADR 0035 dec. 5 y 9, CU-01 Alt. D @PC-2, cajero 4b: un Point pasado a mano
// con la venta vaciada (Supr) y cancelada (F11) no se bloquea; si MP informa processed después, la
// venta cancelada no se reabre: queda D1 auditado con aviso y el poller cierra (cancela) la orden.
func TestPointPasadoManual_VentaVaciadaYCancelada_ProcessedTardio_D1(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-action-1")
	e.conTerminalManual()
	v := e.escanear(codPoint, 1)
	e.iniciarPoint(495_000, 1, 0)
	e.seguir() // action_required
	if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.SuprimirItem(conCaja(t), v.Items[0].ID); err != nil {
		t.Fatalf("Supr con Point pasado a mano sin pago llegado: %v", err)
	}
	if _, err := e.pos.CancelarTicket(conCaja(t), ""); err != nil {
		t.Fatalf("F11 con Point pasado a mano sin pago llegado: %v", err)
	}
	e.quieroEstados(v.ID, "Cancelada/Timeout")

	var canceladas atomic.Int32
	var consultadas atomic.Bool
	e.tp.mu.Lock()
	e.tp.overrideCan = func(ctx context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
		canceladas.Add(1)
		return e.tp.TerminalPoint.Cancelar(ctx, p)
	}
	e.tp.overrideCon = func(ctx context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
		if canceladas.Load() == 0 {
			return e.tp.TerminalPoint.Consultar(ctx, p)
		}
		consultadas.Store(true)
		ext := "mp:PAY-4B"
		return pagosdominio.RespuestaTerminal{Estado: pagosdominio.TerminalAprobado, OrdenID: p.OrdenID, PagoID: "PAY-4B",
			IDExterno: &ext, MontoCentavos: 495_000, StatusMP: "processed", Cuotas: 1}, nil
	}
	e.tp.mu.Unlock()

	e.seguir()
	e.seguir()
	if canceladas.Load() == 0 || !consultadas.Load() {
		t.Fatalf("el poller tenía que cancelar y consultar la orden (cancelaciones %d)", canceladas.Load())
	}
	e.quieroEstados(v.ID, "Cancelada/Aprobado")
	if e.contar("SELECT count(*) FROM pago") != 0 {
		t.Fatal("la venta cancelada no puede quedar con PAGO")
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 {
		t.Fatalf("D1 auditados = %d; quiero 1", n)
	}
}
