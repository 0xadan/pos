package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-33, RN-08 (auditoría 2026-12-22, M5): una venta con todos los productos a $0 y un recargo se puede devolver.
func TestValidarDevolucion_TodoACeroConRecargo(t *testing.T) {
	nueva := func() *dominio.Venta {
		return &dominio.Venta{ID: 90, NumeroTicket: 90, Estado: dominio.VentaConfirmada, TotalBrutoCentavos: 50_000, TotalFinalCentavos: 50_000,
			Items: []dominio.ItemVenta{
				{ID: 1, Tipo: dominio.ItemProducto, Descripcion: "Muestra A", CantidadMilesimas: 1000},
				{ID: 2, Tipo: dominio.ItemProducto, Descripcion: "Muestra B", CantidadMilesimas: 1000},
				{ID: 3, Tipo: dominio.ItemAjuste, Descripcion: "Recargo", CantidadMilesimas: 1000, ImporteCentavos: 50_000},
			}}
	}
	disp := map[dominio.MedioPago]dinero.Centavos{dominio.MedioEfectivo: 50_000}
	res, err := dominio.ValidarDevolucion(nueva(), 0, disp, dominio.PedidoDevolucion{Motivo: "Error", Total: true})
	if err != nil {
		t.Fatalf("devolución total: %v", err)
	}
	if res.MontoCentavos != 50_000 || res.NuevoEstado != dominio.VentaAnulada || len(res.Items) != 2 ||
		res.Items[0].MontoCentavos != 50_000 || res.Items[1].MontoCentavos != 0 {
		t.Errorf("total = %+v", res)
	}
	partes, err := dominio.ProrratearItemsVenta(nueva())
	if err != nil || len(partes) != 2 || partes[0].ValorTotalCentavos != 50_000 || partes[1].ValorTotalCentavos != 0 {
		t.Errorf("prorrateo = %+v, %v", partes, err)
	}
}
