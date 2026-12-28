package servicio_test

import (
	"context"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
)

// RN-16, RN-23.5 (auditoría 2026-12-25, I26): la factura del cobro está pedida pero sin hacer; se anota la venta en una
// cuenta de otro CUIT y se elige ese cobro. Sale una sola factura, con el CUIT de la cuenta que cobró.
func TestElegirCobroDeOtroCuit_FacturaElQueCobro(t *testing.T) {
	const cuitOtro, monto = "20111111112", 400_000
	for _, caso := range []string{"mercado pago no responde", "a mano sin punto de venta", "ya facturado"} {
		t.Run(caso, func(t *testing.T) {
			e := nuevoEntornoCierre(t)
			e.svc.ConVentanaVinculo(ventanaRN03)
			if _, err := e.svc.CrearCuit(e.ctx, dominio.DatosCuitMonotributo{CUIT: cuitOtro, RazonSocial: "Otro"}, pin); err != nil {
				t.Fatal(err)
			}
			e.sql(`UPDATE cuit_monotributo SET punto_venta = 5 WHERE cuit = ?`, cuitOtro)
			otra, err := e.svc.CrearCuenta(e.ctx, dominio.DatosCuentaCobro{CUIT: cuitOtro, Tipo: dominio.TipoCuentaManual,
				Nombre: "Banco otro", AdmiteTransferencia: true}, pin)
			if err != nil {
				t.Fatal(err)
			}
			errMP := func(err error) {
				e.mpPagos.mu.Lock()
				defer e.mpPagos.mu.Unlock()
				e.mpPagos.err = err
			}
			cobro := e.cvu(101, monto)
			switch caso {
			case "mercado pago no responde":
				errMP(context.DeadlineExceeded)
				e.cerrar()
			case "a mano sin punto de venta":
				e.sql(`UPDATE cuit_monotributo SET punto_venta = NULL WHERE cuit = ?`, cuit1)
				if err := e.svc.FacturarCobroAMano(e.ctx, cobro, false, pin); err != nil {
					t.Fatal(err)
				}
			default:
				e.cerrar()
			}
			e.procesar()
			e.reloj.Avanzar(10 * time.Minute)
			e.ventaAMano(900, "TRANSFERENCIA", otra.ID, monto)
			e.vincular(900)
			e.facturarVenta(900)
			if err := e.svc.ElegirTransferencia(e.ctx, 900, &cobro, pin); err != nil {
				t.Fatal(err)
			}
			errMP(nil)
			e.sql(`UPDATE cuit_monotributo SET punto_venta = 4 WHERE cuit = ?`, cuit1)
			for range 3 {
				e.reloj.Avanzar(10 * time.Minute)
				e.procesar()
			}
			bien := e.n(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11 AND cuit = ?`, cuit1)
			if total := e.totalCbtes(); bien != 1 || total != 1 {
				t.Fatalf("facturas = %d, con el CUIT que cobró %d; quiero una sola y de ese CUIT", total, bien)
			}
		})
	}
}
