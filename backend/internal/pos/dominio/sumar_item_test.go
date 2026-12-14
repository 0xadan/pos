// RF-60, HU-01, CP-01: botón + de la línea seleccionada (T-DIS-05, decisiones 3 y 10).
package dominio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// T-DIS-05 1.2: ItemSumable decide qué líneas admiten «+».
func TestItemSumable_Tabla(t *testing.T) {
	pid := int64(7)
	nuevaVenta := func(estado dominio.EstadoVenta, tipo dominio.TipoItem, cant int64) *dominio.Venta {
		return &dominio.Venta{Estado: estado, Items: []dominio.ItemVenta{
			{ID: 1, Tipo: tipo, ProductoID: &pid, CantidadMilesimas: dinero.Milesimas(cant)},
		}}
	}
	casos := []struct {
		nombre  string
		venta   *dominio.Venta
		id      int64
		quiero  error
		mensaje string
	}{
		{"producto", nuevaVenta(dominio.VentaEnCurso, dominio.ItemProducto, 2000), 1, nil, ""},
		{"pesable", nuevaVenta(dominio.VentaEnCurso, dominio.ItemPesable, 250), 1, nil, "A un pesable no se le suma una unidad: pesalo de nuevo."},
		{"genérico", nuevaVenta(dominio.VentaEnCurso, dominio.ItemGenerico, 1000), 1, nil, "Un importe libre no se suma: cargalo de nuevo."},
		{"ajuste", nuevaVenta(dominio.VentaEnCurso, dominio.ItemAjuste, 1000), 1, nil, "Esa línea no se puede sumar."},
		{"seña", nuevaVenta(dominio.VentaEnCurso, dominio.ItemSena, 1000), 1, nil, "Esa línea no se puede sumar."},
		{"envase", nuevaVenta(dominio.VentaEnCurso, dominio.ItemEnvase, 1000), 1, nil, "Esa línea no se puede sumar."},
		{"producto sin ProductoID", &dominio.Venta{Estado: dominio.VentaEnCurso, Items: []dominio.ItemVenta{
			{ID: 1, Tipo: dominio.ItemProducto, CantidadMilesimas: 1000},
		}}, 1, nil, "Esa línea no se puede sumar."},
		{"en 0", nuevaVenta(dominio.VentaEnCurso, dominio.ItemProducto, 0), 1, dominio.ErrNoExiste, ""},
		{"inexistente", nuevaVenta(dominio.VentaEnCurso, dominio.ItemProducto, 1000), 99, dominio.ErrNoExiste, ""},
		{"venta no en curso", nuevaVenta(dominio.VentaEsperandoPago, dominio.ItemProducto, 1000), 1, dominio.ErrTransicionInvalida, ""},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			it, err := c.venta.ItemSumable(c.id)
			switch {
			case c.quiero != nil:
				if !errors.Is(err, c.quiero) {
					t.Fatalf("err = %v; quiero %v", err, c.quiero)
				}
			case c.mensaje != "":
				var de *dominio.Error
				if !errors.As(err, &de) || de.Mensaje != c.mensaje {
					t.Fatalf("err = %v; quiero mensaje %q", err, c.mensaje)
				}
			default:
				if err != nil || it.ID != 1 {
					t.Fatalf("it=%+v err=%v; quiero la línea", it, err)
				}
			}
		})
	}
}
