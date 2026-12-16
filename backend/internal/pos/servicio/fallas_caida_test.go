// RNF-08 RNF-13 RN-12 CP-22 @PC-2 T-PC6-11 §1 b′ "Aprobado durante la caída": Mercado Pago
// aprobó mientras el POS estaba apagado. Al volver, el intento sigue abierto: el efectivo se
// rechaza sin crear nada y el seguidor registra exactamente 1 PAGO. Mismo proceso (entre
// procesos el falso pierde la orden); QR y Point.
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
)

// integrado es un cobro QR o Point abierto sobre su entorno, con lo mínimo para repetir las
// mismas pruebas de falla en las dos vías.
type integrado struct {
	*entornoCobro
	ventaID   int64
	conAjuste bool // Point con recargo: 1 AJUSTE al aprobar
	aprobar   func()
	reiniciar func()
	seguirErr func() error
	estados   func() string
}

func (i *integrado) seguir() {
	i.t.Helper()
	if err := i.seguirErr(); err != nil {
		i.t.Fatalf("SeguirCobrosQR: %v", err)
	}
}

// nuevoIntegrado deja una venta de $4.950 con el cobro abierto ("QR" o "Point") y la orden sin aprobar.
func nuevoIntegrado(t *testing.T, via string) *integrado {
	t.Helper()
	switch via {
	case "QR":
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		return &integrado{
			entornoCobro: e.entornoCobro, ventaID: v.ID,
			aprobar:   func() { e.mp.fijar(func() { e.mp.status = "processed" }) },
			reiniciar: e.reiniciar,
			seguirErr: func() error { return e.pos.SeguirCobrosQR(t.Context()) },
			estados:   func() string { return e.estados(v.ID) },
		}
	case "Point":
		e := nuevoEntornoPoint(t, "")
		v := e.escanear(codPoint, 1)
		e.iniciarPoint(495_000, 3, 1500)
		return &integrado{
			entornoCobro: e.entornoCobro, ventaID: v.ID, conAjuste: true,
			aprobar:   func() { e.reloj.Avanzar(10 * time.Second) }, // la terminal falsa aprueba a los 10 s
			reiniciar: e.reiniciar,
			seguirErr: func() error { return e.pos.SeguirCobrosQR(t.Context()) },
			estados:   func() string { return e.estados(v.ID) },
		}
	}
	t.Fatalf("vía %q desconocida", via)
	return nil
}

var vias = []string{"QR", "Point"}

func (i *integrado) efectivo() error {
	_, err := i.pos.CobrarTicket(conCaja(i.t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)}}, Imprimir: ptr(false)})
	return err
}

// pagos, confirmadas y ajustes cuentan lo que importa sin contar el relleno de las pruebas de disco.
func (i *integrado) pagos() int { return i.contar("SELECT count(*) FROM pago") }
func (i *integrado) confirmadas() int {
	return i.contar("SELECT count(*) FROM outbox WHERE evento = ?", servicio.EventoVentaConfirmada)
}
func (i *integrado) ajustes() int {
	return i.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", i.ventaID)
}

func (i *integrado) quieroAbierto(motivo string) {
	i.t.Helper()
	if got := i.estados(); got != "EsperandoPago/EsperandoPago" {
		i.t.Fatalf("%s: venta/intento = %s; quiero EsperandoPago/EsperandoPago", motivo, got)
	}
	if p, c, a := i.pagos(), i.confirmadas(), i.ajustes(); p != 0 || c != 0 || a != 0 {
		i.t.Fatalf("%s: pagos = %d, VentaConfirmada = %d, ajustes = %d; quiero 0", motivo, p, c, a)
	}
}

func (i *integrado) efectivoRechazado(motivo string) {
	i.t.Helper()
	if err := i.efectivo(); codigoPos(err) != "cobro_en_curso" {
		i.t.Fatalf("%s: efectivo con el intento abierto = %v; quiero cobro_en_curso", motivo, err)
	}
	i.quieroAbierto(motivo)
}

func (i *integrado) quieroConfirmadoUnaVez(motivo string) {
	i.t.Helper()
	if got := i.estados(); got != "Confirmada/Aprobado" {
		i.t.Fatalf("%s: venta/intento = %s; quiero Confirmada/Aprobado", motivo, got)
	}
	if n := i.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND id_externo IS NOT NULL AND id_externo <> ''", i.ventaID); n != 1 || i.pagos() != 1 {
		i.t.Fatalf("%s: pagos con id_externo = %d, pagos = %d; quiero 1 y 1", motivo, n, i.pagos())
	}
	if c := i.confirmadas(); c != 1 {
		i.t.Fatalf("%s: VentaConfirmada = %d; quiero 1", motivo, c)
	}
	quiero := 0
	if i.conAjuste {
		quiero = 1
	}
	if a := i.ajustes(); a != quiero {
		i.t.Fatalf("%s: ajustes = %d; quiero %d", motivo, a, quiero)
	}
}

// RNF-08 RNF-13 RN-12 CP-22 @PC-2 "Aprobado durante la caída".
func TestFallas_AprobadoDuranteLaCaida(t *testing.T) {
	for _, via := range vias {
		t.Run(via, func(t *testing.T) {
			i := nuevoIntegrado(t, via)
			i.aprobar() // MP aprueba con el POS «caído»
			i.reiniciar()

			// Antes de que el seguidor lo vea, el efectivo no puede cerrar la venta.
			i.efectivoRechazado("antes de seguir")

			i.seguir()
			i.quieroConfirmadoUnaVez("tras seguir")

			// Nada se repite: otro seguimiento y otro cobro no agregan nada.
			i.seguir()
			if err := i.efectivo(); !errors.Is(err, dominio.ErrTicketVacioCobro) {
				t.Fatalf("cobrar después de confirmada = %v; quiero ErrTicketVacioCobro", err)
			}
			i.quieroConfirmadoUnaVez("tras repetir")
		})
	}
}

// RNF-08 RNF-13 RN-12 CP-22 @PC-2 T-PC6-11 §1 b′ (ronda 1, T2) "Dos vueltas con el mismo aprobado":
// mientras un proceso consulta la orden, otro (el reinicio, con su propio poller) ya registró el
// pago. La consulta del primero devuelve «aprobada» sobre un intento que ya está resuelto: no
// puede registrar otro PAGO, ni pasar el intento a «revisar» por un pago «ya usado».
func TestFallas_AprobadoDuranteLaCaida_DosVueltasMismoPago(t *testing.T) {
	e := nuevoEntornoPoller(t)
	v, _ := e.vender()
	viejo := e.pos
	e.mp.fijar(func() { e.mp.status, e.mp.pagoID = "processed", "PAYCAIDA" })
	e.reiniciar()
	nuevo := e.pos

	corrio := false
	e.espia.alConsultar = func() {
		if corrio {
			return
		}
		corrio = true // el otro proceso gana la carrera: registra el pago antes de que el viejo aplique
		if err := nuevo.SeguirCobrosQR(context.WithoutCancel(t.Context())); err != nil {
			t.Errorf("SeguirCobrosQR del proceso nuevo: %v", err)
		}
	}
	if err := viejo.SeguirCobrosQR(t.Context()); err != nil {
		t.Fatalf("SeguirCobrosQR del proceso viejo: %v", err)
	}
	if !corrio {
		t.Fatal("la carrera no se armó: el proceso viejo no consultó la orden")
	}
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if n := e.contar("SELECT count(*) FROM pago"); n != 1 {
		t.Fatalf("PAGO = %d; quiero 1", n)
	}
	if n := e.contar("SELECT count(*) FROM outbox WHERE evento = ?", servicio.EventoVentaConfirmada); n != 1 {
		t.Fatalf("VentaConfirmada = %d; quiero 1", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRNoCoincide); n != 0 {
		t.Fatalf("auditorías de pago que no coincide = %d; quiero 0 (el pago es el mismo, no «otra venta»)", n)
	}
}

// RN-12 CP-22 @PC-2 T-PC6-11 §1 b′ (ronda 1, T1): efectivo con un intento abierto y NINGÚN
// aprobado: rechazo cobro_en_curso y 0 PAGO. Y con un tramo aprobado más otro abierto (cobro
// parcial interrumpido por la caída) el efectivo tampoco cierra la venta.
func TestFallas_EfectivoConIntentoAbierto_SinAprobado_YConAprobado(t *testing.T) {
	t.Run("abierto sin aprobado", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		v, _ := e.vender()
		e.reiniciar()
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)}}})
		if codigoPos(err) != "cobro_en_curso" {
			t.Fatalf("efectivo = %v; quiero cobro_en_curso", err)
		}
		e.sinPagos()
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	})
	t.Run("un tramo aprobado y otro abierto", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		cuentaB := e.segundaCuentaQR("MP B", "almacen.b")
		v := e.escanear("7791111111111", 1)
		e.iniciarQR(e.cuenta, 200_000)
		e.aprobarTramo("PAY1")
		e.mp.fijar(func() { e.mp.status = "created" })
		e.iniciarQR(cuentaB, 100_000)
		e.reiniciar()
		_, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioEfectivo, MontoCentavos: 295_000, EfectivoRecibidoCentavos: cent(295_000)}}})
		if codigoPos(err) != "cobro_en_curso" {
			t.Fatalf("efectivo = %v; quiero cobro_en_curso", err)
		}
		e.sinPagos() // el tramo aprobado todavía no es PAGO: la venta no se cerró
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")
	})
}
