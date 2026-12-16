// RNF-08 RNF-13 RN-12 CP-22 @PC-2 T-PC6-11 §1 b′ "Aprobado durante la caída": Mercado Pago
// aprobó mientras el POS estaba apagado. Al volver, el intento sigue abierto: el efectivo se
// rechaza sin crear nada y el seguidor registra exactamente 1 PAGO. Mismo proceso (entre
// procesos el falso pierde la orden); QR y Point.
package servicio_test

import (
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
