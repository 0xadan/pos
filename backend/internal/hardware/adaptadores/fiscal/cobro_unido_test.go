// RF-55 RN-13 RN-23.3 (auditoría I30): la factura de un cobro recibido unido a la venta no cambia lo que sale solo con el
// ticket (ni lo que espera), pero sí sale al reimprimir y con «Imprimir factura».
package fiscal_test

import (
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
)

func TestFuente_FacturaDelCobroUnido(t *testing.T) {
	x := nuevoFx(t)
	v := x.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: fiscaltest.CuitA})
	x.CobroRecibidoFacturado(v.Pagos[0], fiscaltest.CuitA)
	var fac int64
	if err := x.Base.Lector().QueryRowContext(t.Context(), `SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id IS NOT NULL`).Scan(&fac); err != nil {
		t.Fatal(err)
	}
	ev := x.publicar("VentaFacturacionPedida", map[string]int64{"venta_id": v.ID})
	// Sola, con el ticket: ni se espera su CAE ni se imprime.
	automatica := func(cuando string) {
		t.Helper()
		r, err := x.f.FacturasDeVenta(t.Context(), v.ID, ev)
		if err != nil || r.Pendientes != 0 || r.ConError || len(r.Facturas) != 0 {
			t.Errorf("impresión automática %s = %+v, %v; quiero sin facturas ni pendientes", cuando, r, err)
		}
	}
	automatica("sin CAE")
	x.Facturar(fac, 1)
	automatica("con CAE")

	r, err := x.f.FacturasDeVenta(t.Context(), v.ID, 0)
	if err != nil || len(r.Facturas) != 1 || r.Facturas[0].ComprobanteID != fac {
		t.Errorf("reimpresión = %+v, %v; quiero la factura %d", r, err, fac)
	}
	f, err := x.f.Factura(t.Context(), fac)
	if err != nil || f.ComprobanteID != fac || f.Datos.NumeroTicket == 0 {
		t.Errorf("Imprimir factura = %+v, %v; quiero la factura %d con su ticket", f, err, fac)
	}
}
