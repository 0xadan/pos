// RF-10 RN-04 RN-09 @PC-3 (auditoría 2026-12-26, B-001; ADR 0137): el receptor guardado en la venta vale para todos sus
// comprobantes, también cuando ninguno llega al tope.
package dominio_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
)

func TestPoliticaDigitales_ReceptorBajoElTope_B001(t *testing.T) {
	tope := int64(1_000_000_000)
	cliente := dominio.Receptor{DocTipo: dominio.DocCUIT, DocNro: cuitB, CondicionIVA: 6}
	t.Run("venta chica por transferencia: la factura sale a su nombre", func(t *testing.T) {
		got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, TopeCentavos: &tope, Receptor: &cliente,
			Pagos: []dominio.PagoAFacturar{pago(1, "TRANSFERENCIA", 5_000_000, cuitA)}})
		exigir(t, got, []dominio.ComprobanteAPedir{{VentaID: 9, PagoID: 1, CUIT: cuitA, MontoCentavos: 5_000_000, Receptor: cliente}})
	})
	t.Run("cobro mixto chico: uno solo para los dos comprobantes y para la C", func(t *testing.T) {
		got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, TopeCentavos: &tope, Receptor: &cliente, FacturarManual: true,
			CuitFactura: cuitA, Pagos: []dominio.PagoAFacturar{pago(1, "QR", 2_000_000, cuitA), pago(2, "TARJETA", 3_000_000, cuitB),
				pago(3, "EFECTIVO", 1_000_000, "")}})
		exigir(t, got, []dominio.ComprobanteAPedir{
			{VentaID: 9, PagoID: 1, CUIT: cuitA, MontoCentavos: 2_000_000, Receptor: cliente},
			{VentaID: 9, PagoID: 2, CUIT: cuitB, MontoCentavos: 3_000_000, Receptor: cliente},
			{VentaID: 9, CUIT: cuitA, MontoCentavos: 1_000_000, Receptor: cliente}})
	})
	t.Run("sin receptor sigue saliendo a Consumidor Final", func(t *testing.T) {
		got := politica(t).Decidir(dominio.VentaAFacturar{VentaID: 9, TopeCentavos: &tope,
			Pagos: []dominio.PagoAFacturar{pago(1, "TRANSFERENCIA", 5_000_000, cuitA)}})
		exigir(t, got, []dominio.ComprobanteAPedir{{VentaID: 9, PagoID: 1, CUIT: cuitA, MontoCentavos: 5_000_000, Receptor: consumidorFinal}})
	})
}
