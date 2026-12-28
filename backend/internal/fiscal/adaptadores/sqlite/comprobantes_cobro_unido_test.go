// RF-55 RF-38 RN-23.3 ADR 0047 ADR 0048 (auditoría I30): la factura de un cobro recibido unido después al pago de una
// venta se ve en esa venta, igual que la ve la devolución (LeerNC).
package sqlite_test

import (
	"testing"

	"pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/fiscaltest"
)

func TestListarComprobantesVenta_CobroUnido(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	v := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: fiscaltest.CuitA})
	otra := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: fiscaltest.CuitA})
	e.CobroRecibidoFacturado(v.Pagos[0], fiscaltest.CuitA)
	var fac int64
	if err := e.Base.Lector().QueryRowContext(t.Context(), `SELECT id FROM comprobante_fiscal WHERE cobro_recibido_id IS NOT NULL`).Scan(&fac); err != nil {
		t.Fatal(err)
	}
	e.Facturar(fac, 1)
	nc := e.NuevaNC(fac, 100_000)
	// Como InsertarNC: la nota copia el cobro de la factura y no lleva venta.
	e.SQL(`UPDATE comprobante_fiscal SET cobro_recibido_id = (SELECT cobro_recibido_id FROM comprobante_fiscal WHERE id = ?) WHERE id = ?`, fac, nc)

	r := &sqlite.Repositorio{}
	cs, err := r.ListarComprobantesVenta(t.Context(), e.Base.Lector(), v.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 2 || cs[0].ID != fac || cs[1].ID != nc {
		t.Fatalf("comprobantes = %+v; quiero la factura %d y su nota %d", cs, fac, nc)
	}
	// Sin medio ni pago, la pantalla no la toma como la factura que anula la devolución.
	if c := cs[0]; c.Medio != "TRANSFERENCIA" || c.PagoID != v.Pagos[0] || c.VentaID != v.ID {
		t.Errorf("factura: medio %q, pago %d, venta %d; quiero TRANSFERENCIA, %d, %d", c.Medio, c.PagoID, c.VentaID, v.Pagos[0], v.ID)
	}
	if c := cs[1]; c.Medio != "" || c.PagoID != 0 || c.VentaID != v.ID {
		t.Errorf("nota: medio %q, pago %d, venta %d; quiero sin medio ni pago, venta %d", c.Medio, c.PagoID, c.VentaID, v.ID)
	}
	if cs, err = r.ListarComprobantesVenta(t.Context(), e.Base.Lector(), otra.ID); err != nil || len(cs) != 0 {
		t.Errorf("otra venta: %+v, %v; quiero ninguno", cs, err)
	}
}
