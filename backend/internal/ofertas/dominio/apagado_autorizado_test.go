// RN-25 (FIX-20270101-oferta-con-pin): el PIN aprobó los costos de ese día; solo un costo más alto apaga la oferta.
package dominio_test

import (
	"testing"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestBajoCostoSinAutorizar_RN25(t *testing.T) {
	type costos = map[int64]dinero.Centavos
	item := func(id, costo int64) dominio.ItemOferta {
		return conCosto(itemNormal(id, dominio.RolItem, 1000, 400_000), costo)
	}
	estimado := func(id int64) dominio.ItemOferta {
		it := item(id, 999_999)
		it.CostoReal = false
		return it
	}
	porCantidad := baseOferta(dominio.TipoCantidad) // 2 x $3.500
	porCantidad.Items[0] = conCosto(porCantidad.Items[0], 200_000)
	id := porCantidad.Items[0].ProductoID
	uno := galletitas(170_000).Items[0].ProductoID
	casos := []struct {
		nombre string
		o      dominio.Oferta
		aut    costos
		bajo   bool
		prod   int64
		costo  dinero.Centavos
	}{
		{"sin autorización", galletitas(170_000), nil, true, uno, 170_000},
		{"costo igual al aprobado", galletitas(170_000), costos{uno: 170_000}, false, 0, 0},
		{"costo más bajo que el aprobado", galletitas(169_999), costos{uno: 170_000}, false, 0, 0},
		{"un centavo más que el aprobado", galletitas(170_001), costos{uno: 170_000}, true, uno, 170_001},
		{"aprobada sobre el costo, sube sin pasar el precio", galletitas(165_000), costos{uno: 160_000}, false, 0, 0},
		{"aprobada sobre el costo, sube y lo pasa", galletitas(165_001), costos{uno: 160_000}, true, uno, 165_001},
		{"autorizada con otro producto: no cubre a este", galletitas(170_000), costos{uno + 1: 190_000}, true, uno, 170_000},
		{"por cantidad, igual", porCantidad, costos{id: 200_000}, false, 0, 0},
		{"por cantidad, subió", porCantidad, costos{id: 199_999}, true, id, 400_000},
		{"grupo: sube el otro", deGrupo(dominio.TipoPrecio, 190_000, 185_000), costos{50: 190_000, 53: 150_000}, true, 53, 185_000},
		{"grupo: el que entra después trae el costo aprobado", deGrupo(dominio.TipoPrecio, 190_000, 190_000), costos{50: 190_000}, false, 0, 0},
		{"grupo: el que entra después cuesta más", deGrupo(dominio.TipoPrecio, 190_000, 190_001), costos{50: 190_000}, true, 53, 190_001},
		{"combo: uno sube y otro baja lo mismo", comboCon(item(1, 200_000), item(2, 150_000)), costos{1: 150_000, 2: 200_000}, false, 0, 0},
		{"combo: el conjunto sube", comboCon(item(1, 200_001), item(2, 150_000)), costos{1: 150_000, 2: 200_000}, true, 0, 350_001},
		{"combo: el estimado de hoy no tapa la suba del real", comboCon(item(1, 310_000), estimado(2)), costos{1: 305_000, 2: 200_000}, true, 0, 310_000},
		{"combo: el estimado aprobado se carga igual", comboCon(item(1, 200_000), item(2, 150_000)), costos{1: 200_000, 2: 150_000}, false, 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			a, bajo, err := dominio.BajoCostoSinAutorizar(c.o, c.aut)
			if err != nil || bajo != c.bajo || a.ProductoID != c.prod || a.CostoCentavos != c.costo {
				t.Errorf("= %+v, %v, %v; quiero bajo %v, producto %d, costo %d", a, bajo, err, c.bajo, c.prod, c.costo)
			}
		})
	}
}
