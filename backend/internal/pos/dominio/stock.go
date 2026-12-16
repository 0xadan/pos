package dominio

import "pos/backend/internal/shared/dinero"

// Stock opcional (RF-19, T-PC6-04): qué líneas mueven stock y cuánto.

// LineaStock es el movimiento de stock de una línea de venta o devolución.
type LineaStock struct {
	ItemID         int64
	ProductoID     int64
	DeltaMilesimas dinero.Milesimas
}

func mueveStock(it ItemVenta) bool {
	return (it.Tipo == ItemProducto || it.Tipo == ItemPesable) && it.ProductoID != nil && it.CantidadMilesimas > 0
}

// milesimasPorPack multiplica la cantidad por las unidades del pack; ok=false si desborda.
func milesimasPorPack(cant dinero.Milesimas, pack int64) (dinero.Milesimas, bool) {
	if pack < 1 {
		pack = 1
	}
	v, err := dinero.MultiplicarDividir(int64(cant), pack, 1)
	if err != nil {
		return 0, false
	}
	return dinero.Milesimas(v), true
}

// LineasStockVenta devuelve el descuento de cada línea que mueve stock (delta negativo).
func LineasStockVenta(v *Venta) []LineaStock {
	var out []LineaStock
	for _, it := range v.Items {
		if !mueveStock(it) {
			continue
		}
		m, ok := milesimasPorPack(it.CantidadMilesimas, it.UnidadesPorPack)
		if !ok || m <= 0 {
			continue
		}
		out = append(out, LineaStock{ItemID: it.ID, ProductoID: *it.ProductoID, DeltaMilesimas: -m})
	}
	return out
}

// LineasStockDevolucion devuelve la reposición de cada ítem devuelto (delta positivo).
func LineasStockDevolucion(v *Venta, items []ItemADevolver) []LineaStock {
	var out []LineaStock
	for _, d := range items {
		if d.CantidadMilesimas <= 0 {
			continue
		}
		for _, it := range v.Items {
			if it.ID != d.ItemID {
				continue
			}
			if !mueveStock(it) {
				break
			}
			m, ok := milesimasPorPack(d.CantidadMilesimas, it.UnidadesPorPack)
			if ok && m > 0 {
				out = append(out, LineaStock{ItemID: it.ID, ProductoID: *it.ProductoID, DeltaMilesimas: m})
			}
			break
		}
	}
	return out
}
