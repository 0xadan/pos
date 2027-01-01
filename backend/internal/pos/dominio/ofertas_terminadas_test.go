// RN-25 (T-NUE-157): foto de cómo se portan hoy las ofertas terminadas, para que apagar no las cambie.
package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
)

// Una de precio terminada que solo quedaba como AJUSTE (se pisaba con otra) se junta y alcanza a la unidad nueva.
func TestOfertaTerminada_PrecioEnLineaLibre_ComoHoy(t *testing.T) {
	precio := ofPrecio(2, ofYogur, 180_000)
	precio.Vigente = false
	v := ofVenta(t, ofLinea(1, ofYogur, nil, 2, 200_000))
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{precio, ofYogures(3, 390_000)}, ofAhora); err != nil {
		t.Fatal(err)
	}
	p := dominio.ProductoTicket{ProductoID: ofYogur, Nombre: "P", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(200_000), UnidadesPorPack: 1}
	if _, _, err := v.AgregarProducto(p, 1, true, ofAhora); err != nil {
		t.Fatal(err)
	}
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{precio}, ofAhora); err != nil {
		t.Fatal(err)
	}
	if v.Items[0].CantidadMilesimas != 3000 || descuentoDe(v, 2) != 60_000 || v.TotalFinalCentavos != 540_000 {
		t.Fatalf("descuento %d, total %d, líneas %+v", descuentoDe(v, 2), v.TotalFinalCentavos, v.Items)
	}
}
