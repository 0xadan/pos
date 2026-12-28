package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
)

// RF-02: restaurar devuelve el renglón quitado junto con el descuento que se anuló con él.
func TestRestaurarItems(t *testing.T) {
	v := dominio.Venta{ID: 1, Estado: dominio.VentaEnCurso}
	linea := dominio.ItemVenta{ID: 10, VentaID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 2000,
		PrecioUnitarioCentavos: 50_000, ImporteCentavos: 100_000}
	id := linea.ID
	descuento := dominio.ItemVenta{ID: 11, VentaID: 1, Tipo: dominio.ItemAjuste, ItemAjustadoID: &id,
		CantidadMilesimas: 1000, ImporteCentavos: -10_000}
	v.Items = []dominio.ItemVenta{linea, descuento}
	if err := v.RecalcularTotales(); err != nil {
		t.Fatal(err)
	}
	antes := v.Huella()
	v.Items = nil // como queda al releer el ticket: las líneas en cero no se cargan
	if err := v.RestaurarItems(10, []dominio.ItemVenta{descuento, linea}); err != nil {
		t.Fatal(err)
	}
	if v.TotalFinalCentavos != 90_000 || v.Huella() != antes || v.UltimoItemID == nil || *v.UltimoItemID != 10 {
		t.Errorf("restaurada = %+v", v)
	}
	v.Estado = dominio.VentaPausada
	if err := v.RestaurarItems(10, nil); err == nil {
		t.Error("restauró un ticket en espera")
	}
}
