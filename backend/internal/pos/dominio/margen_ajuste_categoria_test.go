package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RN-31 (T-NUE-159): el aviso de margen al descontar a mano vale para el renglón con % de categoría. Se devuelve el
// nombre del renglón, como en las otras ofertas.
func TestOfertasBajoMargen_CategoriaYSinOferta_RN31(t *testing.T) {
	// Yogur a $2.000 con 10 % de categoría: neto $1.800; costo $1.500 y margen 10 %, mínimo $1.650.
	ofertas := []dominio.OfertaTicket{ofCategoria(7, 1000, enCategoria(ofYogur, 200_000))}
	margenes := map[int64]dinero.PuntosBasicos{7: 1000}
	casos := []struct {
		nombre    string
		linea     int64
		descuento int64
		quiero    []string
	}{
		{"justo en el margen", 1, 15_000, nil},
		{"un centavo abajo", 1, 15_001, []string{"Yogur"}},
		{"producto sin oferta, bajo su costo", 2, 50_000, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := ofVenta(t, conNombre(ofLinea(1, ofYogur, nil, 1, 200_000), "Yogur", 150_000),
				conNombre(ofLinea(2, ofPan, nil, 1, 350_000), "Pan", 340_000))
			aplicar(t, v, ofertas)
			total(t, v, 530_000) // $1.800 + $3.500
			previa := *v
			previa.Items = slices.Clone(v.Items)
			pedido := dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, Valor: c.descuento, ItemID: &c.linea}
			if _, err := v.AgregarAjuste(pedido, ofAhora); err != nil {
				t.Fatal(err)
			}
			got, err := v.OfertasBajoMargen(&previa, margenes)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, c.quiero) {
				t.Errorf("%q; quiero %q", got, c.quiero)
			}
		})
	}
}
