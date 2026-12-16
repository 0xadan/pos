// RF-19, RN-05 (T-PC6-04, tanda 1): qué líneas de una venta o devolución mueven stock y cuánto.
//
// Contrato esperado (02-plan.md, funciones puras):
//
//	type LineaStock struct { ItemID, ProductoID int64; DeltaMilesimas dinero.Milesimas }
//	func LineasStockVenta(v *Venta) []LineaStock                              // delta = -(cantidad × max(1, pack))
//	func LineasStockDevolucion(v *Venta, items []ItemADevolver) []LineaStock  // delta = +(cantidad devuelta × max(1, pack))
//
// Una línea cuyo delta desborda int64 se saltea (nunca error ni pánico). Cada línea sale
// por separado (el encadenado de saldos por producto lo hace el servicio). Mismo orden que v.Items
// (la devolución, el de los ítems pedidos).
package dominio_test

import (
	"math"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

func idPtr(n int64) *int64 { return &n }

func itemStock(id int64, tipo dominio.TipoItem, prod *int64, cant dinero.Milesimas, pack int64) dominio.ItemVenta {
	return dominio.ItemVenta{ID: id, Tipo: tipo, ProductoID: prod, CantidadMilesimas: cant, UnidadesPorPack: pack}
}

// RF-19 @PC-6: pack, pesable, mismo producto en dos líneas y líneas que no mueven.
func TestLineasStockVenta_RF19(t *testing.T) {
	casos := []struct {
		nombre string
		items  []dominio.ItemVenta
		quiero []dominio.LineaStock
	}{
		{"producto suelto", []dominio.ItemVenta{itemStock(1, dominio.ItemProducto, idPtr(7), 2000, 1)},
			[]dominio.LineaStock{{ItemID: 1, ProductoID: 7, DeltaMilesimas: -2000}}},
		{"pack de 12 × 3 packs = 36 unidades", []dominio.ItemVenta{itemStock(1, dominio.ItemProducto, idPtr(7), 3000, 12)},
			[]dominio.LineaStock{{ItemID: 1, ProductoID: 7, DeltaMilesimas: -36000}}},
		{"pack 0 se toma como 1", []dominio.ItemVenta{itemStock(1, dominio.ItemProducto, idPtr(7), 2000, 0)},
			[]dominio.LineaStock{{ItemID: 1, ProductoID: 7, DeltaMilesimas: -2000}}},
		{"pesable 250 g de jamón", []dominio.ItemVenta{itemStock(1, dominio.ItemPesable, idPtr(9), 250, 1)},
			[]dominio.LineaStock{{ItemID: 1, ProductoID: 9, DeltaMilesimas: -250}}},
		{"dos pesables del mismo producto, dos líneas", []dominio.ItemVenta{
			itemStock(1, dominio.ItemPesable, idPtr(9), 250, 1), itemStock(2, dominio.ItemPesable, idPtr(9), 1200, 1)},
			[]dominio.LineaStock{{ItemID: 1, ProductoID: 9, DeltaMilesimas: -250}, {ItemID: 2, ProductoID: 9, DeltaMilesimas: -1200}}},
		{"genérico, ajuste, seña y envase no mueven", []dominio.ItemVenta{
			itemStock(1, dominio.ItemGenerico, idPtr(5), 1000, 1), itemStock(2, dominio.ItemAjuste, nil, 1000, 1),
			itemStock(3, dominio.ItemSena, nil, 1000, 1), itemStock(4, dominio.ItemEnvase, nil, 1000, 1)}, nil},
		{"suprimido (cantidad ≤ 0) no mueve", []dominio.ItemVenta{
			itemStock(1, dominio.ItemProducto, idPtr(7), 0, 1), itemStock(2, dominio.ItemProducto, idPtr(7), -1000, 1)}, nil},
		{"sin producto no mueve", []dominio.ItemVenta{itemStock(1, dominio.ItemProducto, nil, 1000, 1)}, nil},
		{"combo: líneas de producto reales más el ajuste, sin explotar componentes", []dominio.ItemVenta{
			itemStock(1, dominio.ItemProducto, idPtr(3), 1000, 1), itemStock(2, dominio.ItemProducto, idPtr(4), 1000, 1),
			{ID: 3, Tipo: dominio.ItemAjuste, CantidadMilesimas: 1000, UnidadesPorPack: 1, OfertaID: idPtr(1), ItemAjustadoID: idPtr(2)}},
			[]dominio.LineaStock{{ItemID: 1, ProductoID: 3, DeltaMilesimas: -1000}, {ItemID: 2, ProductoID: 4, DeltaMilesimas: -1000}}},
		{"desborde de la multiplicación: se saltea y las demás siguen", []dominio.ItemVenta{
			itemStock(1, dominio.ItemProducto, idPtr(7), math.MaxInt64/2, 12), itemStock(2, dominio.ItemProducto, idPtr(8), 1000, 1)},
			[]dominio.LineaStock{{ItemID: 2, ProductoID: 8, DeltaMilesimas: -1000}}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			igualesLineas(t, dominio.LineasStockVenta(&dominio.Venta{Items: c.items}), c.quiero)
		})
	}
}

// RF-19 @PC-6: la devolución repone cantidad devuelta × pack, solo de ítems que mueven.
func TestLineasStockDevolucion_RF19(t *testing.T) {
	v := &dominio.Venta{Items: []dominio.ItemVenta{
		itemStock(1, dominio.ItemProducto, idPtr(7), 3000, 12),
		itemStock(2, dominio.ItemPesable, idPtr(9), 1500, 1),
		itemStock(3, dominio.ItemGenerico, idPtr(5), 1000, 1),
		itemStock(4, dominio.ItemAjuste, nil, 1000, 1),
		itemStock(5, dominio.ItemProducto, idPtr(7), math.MaxInt64/2, 12),
	}}
	casos := []struct {
		nombre string
		items  []dominio.ItemADevolver
		quiero []dominio.LineaStock
	}{
		{"parcial de un pack de 12", []dominio.ItemADevolver{{ItemID: 1, CantidadMilesimas: 1000}},
			[]dominio.LineaStock{{ItemID: 1, ProductoID: 7, DeltaMilesimas: 12000}}},
		{"total del ítem", []dominio.ItemADevolver{{ItemID: 1, CantidadMilesimas: 3000}},
			[]dominio.LineaStock{{ItemID: 1, ProductoID: 7, DeltaMilesimas: 36000}}},
		{"pesable parcial", []dominio.ItemADevolver{{ItemID: 2, CantidadMilesimas: 500}},
			[]dominio.LineaStock{{ItemID: 2, ProductoID: 9, DeltaMilesimas: 500}}},
		{"genérico y ajuste no reponen", []dominio.ItemADevolver{{ItemID: 3, CantidadMilesimas: 1000}, {ItemID: 4, CantidadMilesimas: 1000}}, nil},
		{"ítem que no es de la venta", []dominio.ItemADevolver{{ItemID: 99, CantidadMilesimas: 1000}}, nil},
		{"cantidad cero o negativa no repone", []dominio.ItemADevolver{{ItemID: 1, CantidadMilesimas: 0}, {ItemID: 2, CantidadMilesimas: -500}}, nil},
		{"desborde: se saltea", []dominio.ItemADevolver{{ItemID: 5, CantidadMilesimas: math.MaxInt64 / 2}, {ItemID: 2, CantidadMilesimas: 1500}},
			[]dominio.LineaStock{{ItemID: 2, ProductoID: 9, DeltaMilesimas: 1500}}},
		{"dos ítems en el mismo pedido", []dominio.ItemADevolver{{ItemID: 1, CantidadMilesimas: 1000}, {ItemID: 2, CantidadMilesimas: 1500}},
			[]dominio.LineaStock{{ItemID: 1, ProductoID: 7, DeltaMilesimas: 12000}, {ItemID: 2, ProductoID: 9, DeltaMilesimas: 1500}}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			igualesLineas(t, dominio.LineasStockDevolucion(v, c.items), c.quiero)
		})
	}
}

func igualesLineas(t *testing.T, got, quiero []dominio.LineaStock) {
	t.Helper()
	if len(got) != len(quiero) {
		t.Fatalf("líneas = %+v; quiero %+v", got, quiero)
	}
	for i := range got {
		if got[i] != quiero[i] {
			t.Errorf("línea %d = %+v; quiero %+v", i, got[i], quiero[i])
		}
	}
}
