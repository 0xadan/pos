// RF-81 RN-19 RN-23 @PC-3 (auditoría 2026-12-26, B-015 y N-12): un pedido de factura que espera porque al CUIT le
// falta el punto de venta depende de una persona. Figura en «Facturación pendiente» también cuando es de un cobro
// recibido sin venta (lo pidió el Dueño con «Facturar» o el Cierre Z) y avisa desde el primer momento, no a las 24 h.
package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

func TestPendientes_CobroRecibidoSinPuntoVenta_B015(t *testing.T) {
	for _, manual := range []bool{true, false} {
		nombre := "pedida por el Cierre Z"
		if manual {
			nombre = "pedida a mano"
		}
		t.Run(nombre, func(t *testing.T) {
			c := nuevoCt(t)
			cuenta := c.CuentaCobro(cuitB)
			f := db.Fecha(c.Reloj.Ahora())
			c.SQL(`UPDATE cuenta_cobro SET facturar_automatico = 1, facturar_desde = ?, rubro_id = 1 WHERE id = ?`,
				db.Fecha(c.Reloj.Ahora().Add(-24*time.Hour)), cuenta)
			c.SinPuntoVenta(cuitB)
			c.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
				VALUES (?, 'mp:9001', 1300000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, cuenta, f, f)
			var cobro int64
			if err := c.Base.Lector().QueryRowContext(c.Ctx, `SELECT max(id) FROM cobro_recibido`).Scan(&cobro); err != nil {
				t.Fatal(err)
			}
			ev := c.publicar(servicio.EventoCobroRecibidoFacturacionPedida,
				map[string]any{"cobro_recibido_id": cobro, "manual": manual, "tope_centavos": 2_000_000})
			c.procesar() // sin punto de venta: el evento sigue abierto y espera

			p := c.pendientes()
			if len(p.Eventos) != 1 || p.Eventos[0].ID != ev {
				t.Fatalf("eventos = %+v; quiero el pedido del cobro recibido %d", p.Eventos, ev)
			}
			e := p.Eventos[0]
			if e.Motivo != "SIN_PUNTO_VENTA" || !e.Alerta || e.Estado != "PENDIENTE" {
				t.Errorf("evento = %+v; quiero SIN_PUNTO_VENTA con alerta desde el primer momento", e)
			}
			if e.CobroRecibidoID == nil || *e.CobroRecibidoID != cobro || e.VentaID != nil || e.PagoID != nil {
				t.Errorf("evento = %+v; quiero el cobro recibido %d, sin venta ni pago", e, cobro)
			}
			if e.MontoCentavos != 1_300_000 || e.Medio != "Transferencia" || e.CuentaNombre == nil || *e.CuentaNombre != "Cuenta "+cuitB {
				t.Errorf("datos = %+v; quiero $13.000 por Transferencia en «Cuenta %s»", e.DatosSinFactura, cuitB)
			}
			if p.Alertas != 1 {
				t.Errorf("alertas = %d; quiero 1", p.Alertas)
			}
			if n := c.Contar(`SELECT count(*) FROM comprobante_fiscal`); n != 0 {
				t.Errorf("comprobantes = %d; sin punto de venta no se crea ninguno", n)
			}
		})
	}
}

// N-12: la venta sin punto de venta también avisa en el acto.
func TestPendientes_VentaSinPuntoVentaAvisaEnElActo_N12(t *testing.T) {
	c := nuevoCt(t)
	c.SinPuntoVenta(cuitB)
	v := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 100_000, Cuit: cuitB})
	ev := c.pedirVenta(v.ID, nil)
	c.procesar()
	if e := c.pendientesEvento(ev); e.Motivo != "SIN_PUNTO_VENTA" || !e.Alerta {
		t.Errorf("evento = %+v; quiero SIN_PUNTO_VENTA con alerta", e)
	}
	if p := c.pendientes(); p.Alertas != 1 {
		t.Errorf("alertas = %d; quiero 1", p.Alertas)
	}
}

// N-08 (D20): con una parte devuelta, lo que falta facturar es lo que quedó.
func TestPendientes_CobroDevueltoEnParte_N08(t *testing.T) {
	c := nuevoCt(t)
	cuenta := c.CuentaCobro(cuitB)
	f := db.Fecha(c.Reloj.Ahora())
	c.SQL(`UPDATE cuenta_cobro SET rubro_id = 1 WHERE id = ?`, cuenta)
	c.SinPuntoVenta(cuitB)
	c.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, monto_devuelto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (?, 'mp:9002', 1300000, 300000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, cuenta, f, f)
	var cobro int64
	if err := c.Base.Lector().QueryRowContext(c.Ctx, `SELECT max(id) FROM cobro_recibido`).Scan(&cobro); err != nil {
		t.Fatal(err)
	}
	ev := c.publicar(servicio.EventoCobroRecibidoFacturacionPedida,
		map[string]any{"cobro_recibido_id": cobro, "manual": true, "tope_centavos": 2_000_000})
	c.procesar()
	if e := c.pendientesEvento(ev); e.MontoCentavos != 1_000_000 {
		t.Errorf("monto = %d; quiero 1000000", e.MontoCentavos)
	}
}
