// RF-14 RF-30 RN-06 RN-18 (propuesta 0130, ADR 0125): qué oferta por kilo toma la línea y qué precio se muestra.
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

func TestConOfertaPorKilo(t *testing.T) {
	const tomate = 77
	p := dominio.ProductoTicket{ProductoID: tomate, Tipo: "PESABLE", PrecioKgCentavos: ptrCentavos(200_000)}
	o17, o15, o15b, o25 := ofPrecio(1, tomate, 170_000), ofPrecio(2, tomate, 150_000), ofPrecio(3, tomate, 150_000), ofPrecio(4, tomate, 250_000)
	for _, c := range []struct {
		nombre     string
		ofertas    []dominio.OfertaTicket
		porImporte bool
		precio     dinero.Centavos
		oferta     int64 // 0 = ninguna
	}{
		{"gramos, una", []dominio.OfertaTicket{o17}, false, 170_000, 1},
		{"gramos, dos: decide AplicarOfertas", []dominio.OfertaTicket{o17, o15}, false, 200_000, 0},
		{"importe, dos: la más barata", []dominio.OfertaTicket{o17, o15}, true, 150_000, 2},
		{"importe, empate: la más reciente", []dominio.OfertaTicket{o15b, o15}, true, 150_000, 3},
		{"más cara que el precio normal", []dominio.OfertaTicket{o25}, false, 200_000, 0},
		{"sin ofertas", nil, true, 200_000, 0},
	} {
		got := p.ConOfertaPorKilo(c.ofertas, c.porImporte)
		id := int64(0)
		if got.OfertaID != nil {
			id = *got.OfertaID
		}
		if *got.PrecioKgCentavos != c.precio || id != c.oferta {
			t.Errorf("%s: %d con oferta %d; quiero %d con %d", c.nombre, *got.PrecioKgCentavos, id, c.precio, c.oferta)
		}
	}
	if *p.PrecioKgCentavos != 200_000 {
		t.Error("cambió el precio del producto original")
	}
}

// Un pack no muestra precio de oferta: la oferta es de la unidad.
func TestEnOferta_Pack(t *testing.T) {
	of := []dominio.OfertaTicket{ofPrecio(1, 5, 100_000)}
	if o := dominio.EnOferta(of, 5, "NORMAL", ptrCentavos(200_000), nil, true); o != nil {
		t.Errorf("pack: %+v", o)
	}
	if o := dominio.EnOferta(of, 5, "NORMAL", ptrCentavos(200_000), nil, false); o == nil || o.PrecioCentavos != 100_000 || o.OfertaID != 1 {
		t.Errorf("unidad: %+v", o)
	}
}

// RF-30: el texto del consultor es el de la oferta de precio más barata, la que cobra la caja, y por kilo lo dice.
func TestOfertaDelProducto_LaMasBarataPorKilo(t *testing.T) {
	a, b := ofPrecio(1, 77, 170_000), ofPrecio(2, 77, 150_000)
	b.Items[0].Pesable = true
	b.VigenciaHasta = time.Date(2027, 1, 3, 3, 0, 0, 0, time.UTC)
	o, ok := dominio.OfertaDelProducto([]dominio.OfertaTicket{a, b}, 77)
	if got := dominio.TextoOfertaConsultor(o, "", reloj.ZonaAR()); !ok || got != "$1.500 el kilo hasta el 02/01" {
		t.Errorf("texto = %q", got)
	}
}
