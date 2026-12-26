package dominio_test

import (
	"reflect"
	"testing"

	"pos/backend/internal/pos/dominio"
)

// RF-14, RF-04, RN-18 (CP-100): lo que entró en la misma oferta va junto y el descuento, una sola vez.
func TestRenglonesConOfertas(t *testing.T) {
	id := int64(9)
	v := ofVenta(t, ofLinea(1, ofComun, &id, 2, 200_000), ofLinea(2, ofYogur, nil, 1, 100_000), ofLinea(3, ofZero, &id, 1, 200_000), ofLinea(4, ofLight, &id, 1, 200_000))
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{ofGrupo2x(id, true)}, ofAhora); err != nil {
		t.Fatal(err)
	}
	rs, ajustes := dominio.RenglonesConOfertas(v.Items)
	var orden []int64
	for i, r := range rs {
		orden = append(orden, r.Item.ID)
		var quiero []dominio.OfertaRenglon
		if i == 2 {
			quiero = []dominio.OfertaRenglon{{Descripcion: "Oferta: 2 gaseosas (2 veces)", ImporteCentavos: -100_000}}
		}
		if !reflect.DeepEqual(r.Ofertas, quiero) {
			t.Errorf("renglón %d: ofertas %+v; quiero %+v", i, r.Ofertas, quiero)
		}
	}
	if !reflect.DeepEqual(orden, []int64{1, 3, 4, 2}) || len(ajustes) != 0 {
		t.Errorf("orden %v, ajustes %+v", orden, ajustes)
	}
}

// Una sola vez no lo dice, y con el producto a dos precios no se adivina.
func TestVecesDeOferta(t *testing.T) {
	id := int64(9)
	for _, c := range []struct{ precioZero, quiero int64 }{{200_000, 1}, {210_000, 0}} {
		v := ofVenta(t, ofLinea(1, ofComun, &id, 1, 200_000), ofLinea(2, ofZero, &id, 1, c.precioZero))
		if _, err := v.AplicarOfertas([]dominio.OfertaTicket{ofGrupo2x(id, true)}, ofAhora); err != nil {
			t.Fatal(err)
		}
		if n := dominio.VecesDeOferta(v.Items, id); n != c.quiero {
			t.Errorf("a %d: %d veces; quiero %d", c.precioZero, n, c.quiero)
		}
	}
}
