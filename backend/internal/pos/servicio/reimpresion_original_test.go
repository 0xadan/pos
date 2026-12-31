// RF-47 (pedido del Dueño, 2026-12-31): la marca «REIMPRESIÓN» sale recién desde la segunda vez que se pide el ticket
// de una venta. El primer pedido por Alt+P o Alt+T es el original y no audita TICKET_REIMPRESO.
package servicio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/dinero"
)

// ultimoTicket es el payload del último TicketImpresionPedida.
func (e *entornoCobro) ultimoTicket() map[string]any {
	e.t.Helper()
	f := e.filasOutbox(servicio.EventoTicketImpresionPedida)
	if len(f) == 0 {
		e.t.Fatal("no hay TicketImpresionPedida")
	}
	return decodificarMapa(e.t, f[len(f)-1])
}

func (e *entornoCobro) repartir() {
	e.t.Helper()
	e.registrarRepartidor(nil)
	for e.procesar() {
	}
}

func (e *entornoCobro) venderCon(imprimir bool) dominio.Venta {
	e.t.Helper()
	e.prepararProducto("Leche", 100_000, "7790742000011")
	e.escanear("7790742000011", 1)
	res, err := e.pos.CobrarTicket(conCaja(e.t), servicio.CobrarPedido{Imprimir: &imprimir, Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: dinero.Centavos(100_000), EfectivoRecibidoCentavos: cent(100_000)},
	}})
	if err != nil {
		e.t.Fatal(err)
	}
	return res.Venta
}

func (e *entornoCobro) quieroPedido(marcado bool, auditorias int) {
	e.t.Helper()
	p := e.ultimoTicket()
	if p["reimpresion"] != marcado {
		e.t.Errorf("reimpresion = %v; quiero %v (%v)", p["reimpresion"], marcado, p)
	}
	if n := len(e.auditoriasReimpresion()); n != auditorias {
		e.t.Errorf("auditorías = %d; quiero %d", n, auditorias)
	}
}

func TestPrimerPedidoDeImpresion(t *testing.T) {
	t.Run("cobrada sin imprimir: el primero sale limpio y el segundo marcado", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.venderCon(false)
		e.repartir() // publica el pulso del cajón: no cuenta como ticket pedido
		if _, err := e.pos.ReimprimirUltimo(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		e.quieroPedido(false, 0)
		if e.ultimoTicket()["a_pedido"] != true {
			t.Errorf("el pedido a mano se tiene que distinguir del automático: %v", e.ultimoTicket())
		}
		if _, err := e.pos.ReimprimirUltimo(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		e.quieroPedido(true, 1)
	})

	t.Run("cobrada con impresión: ya está pedida", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		v := e.venderCon(true)
		e.repartir()
		if _, hay := e.ultimoTicket()["a_pedido"]; hay {
			t.Errorf("el ticket automático no es a pedido: %v", e.ultimoTicket())
		}
		if _, err := e.pos.ReimprimirVenta(conCaja(t), v.ID); err != nil {
			t.Fatal(err)
		}
		e.quieroPedido(true, 1)
	})

	t.Run("Alt+T: el original lleva desde_consulta", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		v := e.venderCon(false)
		if _, err := e.pos.ReimprimirVenta(conCaja(t), v.ID); err != nil {
			t.Fatal(err)
		}
		e.quieroPedido(false, 0)
		if e.ultimoTicket()["desde_consulta"] != true {
			t.Errorf("payload = %v", e.ultimoTicket())
		}
	})

	t.Run("Imprimir factura no cuenta como ticket pedido", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		v := e.venderCon(false)
		e.pos.ConComprobantes(comprobantesFalsos{501: {venta: v.ID, conCAE: true}})
		if _, err := e.pos.ReimprimirComprobante(conCaja(t), v.ID, 501); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.ReimprimirVenta(conCaja(t), v.ID); err != nil {
			t.Fatal(err)
		}
		e.quieroPedido(false, 1) // la auditoría es la del botón
	})

	t.Run("con facturación en curso, el original espera el CAE", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		v := e.venderCon(false)
		e.publicarCrudo(servicio.EventoVentaFacturacionPedida, map[string]any{"venta_id": v.ID})
		if _, err := e.pos.ReimprimirUltimo(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		p := e.ultimoTicket()
		if p["facturacion_evento_id"] == nil || p["espera_cae_hasta"] == nil {
			t.Errorf("payload = %v; quiero la espera del CAE", p)
		}
	})
}
