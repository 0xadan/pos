// RN-23.3, RN-04 @PC-3 (auditoría 2026-12-22, M18; ADR 0084): un pago que espera que se elija su transferencia no se factura,
// el resto de la venta sí, y al resolverlo sale lo que corresponde.
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

func (c *ct) retener(pago int64) {
	c.T.Helper()
	c.SQL(`INSERT INTO transferencia_a_elegir (pago_id, created_at) VALUES (?, ?)`, pago, db.Fecha(c.Reloj.Ahora()))
}

func TestM18_RetieneSoloEsePago(t *testing.T) {
	for _, tc := range []struct {
		nombre  string
		ninguna bool
		quiero  int
	}{{"eligió un cobro ya facturado", false, 1}, {"no era ninguna", true, 2}} {
		t.Run(tc.nombre, func(t *testing.T) {
			c := nuevoCt(t)
			v := c.NuevaVentaConPagos(
				fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 100_000, Cuit: cuitB},
				fiscaltest.PagoFx{Medio: "QR", Monto: 50_000, Cuit: cuitA})
			retenido := v.Pagos[0]
			c.retener(retenido)
			ev := c.pedirVenta(v.ID, nil)
			c.procesar()

			if n := c.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE pago_id = ?`, retenido); n != 0 {
				t.Fatalf("el pago retenido tiene %d comprobantes; quiero 0", n)
			}
			if n := c.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE pago_id = ?`, v.Pagos[1]); n != 1 {
				t.Fatalf("el otro pago tiene %d comprobantes; quiero 1", n)
			}
			if est, _, _ := c.estadoEvento(ev); est != "PENDIENTE" {
				t.Fatalf("evento %s; quiero PENDIENTE (espera la elección)", est)
			}
			var visto bool
			for _, e := range c.pendientes().Eventos {
				visto = visto || (e.ID == ev && e.Motivo == "ELEGIR_TRANSFERENCIA" && e.Alerta)
			}
			if !visto {
				t.Errorf("pendientes = %+v; quiero ELEGIR_TRANSFERENCIA con alerta", c.pendientes().Eventos)
			}
			if tc.ninguna {
				c.SQL(`UPDATE transferencia_a_elegir SET ninguna_en = ? WHERE pago_id = ?`, db.Fecha(c.Reloj.Ahora()), retenido)
			} else {
				c.CobroRecibidoFacturado(retenido, cuitB)
				c.SQL(`DROP TRIGGER pago_inmutable`) // el fixture no crea pagos aprobados a mano
				c.SQL(`UPDATE pago SET id_externo = 'mp:777' WHERE id = ?`, retenido)
			}
			c.Reloj.Avanzar(servicio.EsperaTransferencia + time.Second)
			for range 6 {
				if hubo, err := c.o.ProcesarUno(c.Ctx); err != nil {
					t.Fatal(err)
				} else if !hubo {
					break
				}
			}
			if est, _, _ := c.estadoEvento(ev); est != "PROCESADO" {
				t.Errorf("evento %s; quiero PROCESADO", est)
			}
			if n := c.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE venta_id = ?`, v.ID); n != tc.quiero {
				t.Errorf("comprobantes de la venta = %d; quiero %d", n, tc.quiero)
			}
		})
	}
}

func TestM18_CobroDeCuentaRetenido(t *testing.T) {
	f := nuevoFz(t)
	pago := f.cobroCC(100_000)
	f.SQL(`INSERT INTO transferencia_a_elegir (pago_id, created_at) VALUES (?, ?)`, pago, db.Fecha(f.Reloj.Ahora()))
	ev := f.pedirCC(pago, nil)
	f.procesar()
	if n := len(f.comprobantes()); n != 0 {
		t.Fatalf("comprobantes = %d; quiero 0", n)
	}
	if est, _, _ := f.estadoEvento(ev); est != "PENDIENTE" {
		t.Fatalf("evento %s; quiero PENDIENTE", est)
	}
	f.SQL(`UPDATE transferencia_a_elegir SET ninguna_en = ? WHERE pago_id = ?`, db.Fecha(f.Reloj.Ahora()), pago)
	f.Reloj.Avanzar(servicio.EsperaTransferencia + time.Second)
	f.procesar()
	if n := len(f.comprobantes()); n != 1 {
		t.Errorf("comprobantes = %d; quiero 1", n)
	}
}

// La devolución espera la elección: si no, saldría sin Nota de Crédito de una factura que ya existe.
func TestM18_DevolucionPideElegir(t *testing.T) {
	c := nuevoCt(t)
	v := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 100_000, Cuit: cuitB})
	c.retener(v.Pagos[0])
	c.pedirVenta(v.ID, nil)
	c.procesar()
	err := c.Base.EnLectura(c.Ctx, func(q db.Ejecutor) error {
		return c.svc.PlanNCEnLectura(c.Ctx, q, servicio.PedidoNC{VentaID: v.ID, Total: true})
	})
	if !errors.Is(err, servicio.ErrElegirTransferencia) {
		t.Errorf("devolver = %v; quiero ErrElegirTransferencia", err)
	}
}
