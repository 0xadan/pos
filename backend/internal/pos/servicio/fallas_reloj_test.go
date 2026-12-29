// RNF-15 RNF-08 ADR-0018 CP-04 @PC-1 T-PC6-11 §7 "Reloj corrido": con el reloj atrasado 2 h o
// adelantado 1 día en medio de las ventas, cada venta se guarda con la hora UTC que dio el
// reloj, no se duplica nada y el outbox entrega todo cuando el reloj llega al próximo intento, o ya mismo si
// ese intento quedó de una hora que se corrigió (FIX-20261229-simulacion-3, M1 y M7).
// Un ticket que se procesa pasada su ventana (120 s) se descarta sin tocar la venta.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

func (e *entornoCobro) cobrarEfectivoConTicket(cod string) dominio.Venta {
	e.t.Helper()
	e.escanear(cod, 1)
	res, err := e.pos.CobrarTicket(conCaja(e.t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(500_000)}}, Imprimir: ptr(true)})
	if err != nil {
		e.t.Fatalf("CobrarTicket: %v", err)
	}
	return res.Venta
}

func (e *entornoCobro) derivadosDe(venta int64) (cajon, ticket int) {
	e.t.Helper()
	q := "SELECT count(*) FROM outbox WHERE evento = ? AND json_extract(payload_json, '$.venta_id') = ?"
	return e.contar(q, servicio.EventoCajonAperturaPedida, venta), e.contar(q, servicio.EventoTicketImpresionPedida, venta)
}

func (e *entornoCobro) drenar() int {
	e.t.Helper()
	n := 0
	for e.procesar() {
		n++
	}
	return n
}

func (e *entornoCobro) estadoDeConfirmada(venta int64) string {
	e.t.Helper()
	return e.texto1("SELECT estado FROM outbox WHERE evento = ? AND json_extract(payload_json, '$.venta_id') = ?",
		servicio.EventoVentaConfirmada, venta)
}

func (e *entornoCobro) texto1(q string, args ...any) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&s); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return s
}

// RNF-15 RNF-08 ADR-0018 @PC-1: reloj corrido entre dos ventas.
func TestFallas_RelojCorrido_Ventas(t *testing.T) {
	casos := []struct {
		nombre string
		salto  time.Duration
		// Cómo queda la venta 1 antes de que el reloj vuelva a su hora.
		mientras string
	}{
		{"atrasado menos que una espera", -outbox.EsperaMaxima / 2, "PENDIENTE"},
		// Más lejos que cualquier espera: la hora de antes estaba adelantada y se corrigió; sale ya (outbox.DeHoraCorregida).
		{"atrasado 2 h", -2 * time.Hour, "PROCESADO"},
		{"adelantado 1 día", 24 * time.Hour, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoCobro(t)
			e.registrarRepartidor(nil)
			e.prepararProducto("Aceite Natura 1,5 L", 495_000, "7790060000016")

			t0 := e.reloj.Ahora()
			v1 := e.cobrarEfectivoConTicket("7790060000016")
			e.reloj.Avanzar(c.salto)
			t1 := e.reloj.Ahora()
			v2 := e.cobrarEfectivoConTicket("7790060000016")

			// Cada venta lleva la hora UTC que dio el reloj en ese momento.
			for _, x := range []struct {
				id int64
				t  time.Time
			}{{v1.ID, t0}, {v2.ID, t1}} {
				if got := e.texto1("SELECT fecha_hora FROM venta WHERE id = ?", x.id); got != db.Fecha(x.t) {
					t.Fatalf("venta %d fecha_hora = %s; quiero %s", x.id, got, db.Fecha(x.t))
				}
			}
			if v1.NumeroTicket == v2.NumeroTicket {
				t.Fatalf("mismo número de ticket %d en dos ventas", v1.NumeroTicket)
			}
			if p, c := e.contar("SELECT count(*) FROM pago"), e.contar("SELECT count(*) FROM outbox WHERE evento = ?", servicio.EventoVentaConfirmada); p != 2 || c != 2 {
				t.Fatalf("pagos = %d, VentaConfirmada = %d; quiero 2 y 2", p, c)
			}

			// El outbox entrega lo que ya venció para el reloj de ahora y lo que quedó de una hora corregida.
			e.drenar()
			if c.salto < 0 {
				if got := e.estadoDeConfirmada(v1.ID); got != c.mientras {
					t.Fatalf("con el reloj atrasado la venta 1 está %s; quiero %s", got, c.mientras)
				}
				if got := e.estadoDeConfirmada(v2.ID); got != "PROCESADO" {
					t.Fatalf("venta 2 = %s; quiero PROCESADO", got)
				}
				e.reloj.Avanzar(-c.salto) // el reloj vuelve a la hora de la venta 1
				e.drenar()
			}
			for _, id := range []int64{v1.ID, v2.ID} {
				if got := e.estadoDeConfirmada(id); got != "PROCESADO" {
					t.Fatalf("VentaConfirmada de %d = %s; quiero PROCESADO", id, got)
				}
			}
			// Efecto una sola vez: nunca más de un cajón y un ticket por venta.
			for _, id := range []int64{v1.ID, v2.ID} {
				if cajon, ticket := e.derivadosDe(id); cajon > 1 || ticket > 1 {
					t.Fatalf("venta %d: cajón %d, ticket %d; quiero a lo sumo 1 de cada", id, cajon, ticket)
				}
			}
			if e.contar("SELECT count(*) FROM outbox WHERE estado = 'ERROR'") != 0 {
				t.Fatal("hay eventos en ERROR")
			}
			// Nada de lo confirmado cambió.
			for _, id := range []int64{v1.ID, v2.ID} {
				if got := e.estadoVenta(id); got != "Confirmada" {
					t.Fatalf("venta %d = %s; quiero Confirmada", id, got)
				}
			}
		})
	}
}

// ADR-0018 RNF-15 RN-13 @PC-1: con el reloj adelantado más de 120 s antes de procesar la venta,
// el ticket y el cajón se descartan (ventana vencida) y la venta queda intacta.
func TestFallas_RelojAdelantado_TicketVencidoVentaIntacta(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.registrarRepartidor(nil)
	e.prepararProducto("Aceite Natura 1,5 L", 495_000, "7790060000016")
	v := e.cobrarEfectivoConTicket("7790060000016")

	e.reloj.Avanzar(servicio.VentanaTicket + time.Second)
	if !e.procesar() {
		t.Fatal("no procesó VentaConfirmada")
	}
	if cajon, ticket := e.derivadosDe(v.ID); cajon != 0 || ticket != 0 {
		t.Fatalf("derivados fuera de la ventana: cajón %d, ticket %d; quiero 0 y 0", cajon, ticket)
	}
	if got := e.estadoDeConfirmada(v.ID); got != "PROCESADO" {
		t.Fatalf("VentaConfirmada = %s; quiero PROCESADO (no queda reintentando)", got)
	}
	if got := e.estadoVenta(v.ID); got != "Confirmada" || e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", v.ID) != 1 {
		t.Fatalf("venta %s; quiero Confirmada con 1 pago", got)
	}
}
