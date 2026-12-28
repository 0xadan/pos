package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-14 RF-63 CP-102 (propuesta 0146): «2 por $3.500» al lado del precio, solo si le gana al precio de hoy.
func TestMejorPorCantidad(t *testing.T) {
	de := func(id int64, tipo dominio.TipoOferta, cantidad int64, precio dinero.Centavos) dominio.OfertaTicket {
		return dominio.OfertaTicket{ID: id, Tipo: tipo, CantidadMinima: cantidad, PrecioCentavos: precio, Vigente: true,
			Items: []dominio.ItemOfertaTicket{{ProductoID: 5, Rol: dominio.RolItem, CantidadMilesimas: 1000}}}
	}
	dosPor := de(1, dominio.OfertaCantidad, 2, 350_000)
	casos := []struct {
		nombre  string
		ofertas []dominio.OfertaTicket
		id      int64
		tipo    string
		pack    bool
		quiere  int64
	}{
		{"la única", []dominio.OfertaTicket{dosPor}, 5, "NORMAL", false, 1},
		{"la que deja la unidad más barata", []dominio.OfertaTicket{dosPor, de(2, dominio.OfertaCantidad, 3, 480_000)}, 5, "NORMAL", false, 2},
		{"empate: la más reciente", []dominio.OfertaTicket{dosPor, de(3, dominio.OfertaCantidad, 4, 700_000)}, 5, "NORMAL", false, 3},
		{"no baja el precio normal", []dominio.OfertaTicket{de(4, dominio.OfertaCantidad, 2, 400_000)}, 5, "NORMAL", false, 0},
		{"no le gana a la oferta de precio", []dominio.OfertaTicket{dosPor, de(5, dominio.OfertaPrecio, 0, 170_000)}, 5, "NORMAL", false, 0},
		{"un combo no cuenta", []dominio.OfertaTicket{de(6, dominio.OfertaCombo, 0, 100_000)}, 5, "NORMAL", false, 0},
		{"otro producto", []dominio.OfertaTicket{dosPor}, 6, "NORMAL", false, 0},
		{"pack", []dominio.OfertaTicket{dosPor}, 5, "NORMAL", true, 0},
		{"por peso", []dominio.OfertaTicket{dosPor}, 5, "PESABLE", false, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var id int64
			if o := dominio.MejorPorCantidad(c.ofertas, c.id, c.tipo, ptrCentavos(200_000), c.pack); o != nil {
				id = o.OfertaID
			}
			if id != c.quiere {
				t.Fatalf("oferta %d, quiero %d", id, c.quiere)
			}
		})
	}
}
