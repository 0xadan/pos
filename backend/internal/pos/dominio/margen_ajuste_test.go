// RN-31 (T-NUE-158): si un descuento a mano deja un renglón con oferta bajo el margen mínimo, la caja lo dice antes.
//
// Contrato: func (v *Venta) OfertasBajoMargen(antes *Venta, margenes map[int64]dinero.PuntosBasicos) ([]string, error)
// v es la copia del ticket ya con el descuento y antes es el ticket sin él; margenes es el margen mínimo de cada oferta
// (por su ID). Devuelve los nombres (Descripcion) de los renglones con precio o AJUSTE de oferta a los que ese descuento
// les baja el neto y que, repartidos los descuentos como en la devolución, quedan bajo costo + margen; en el orden del
// ticket y sin costos. No cambia ninguna de las dos ventas.
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

func conNombre(l dominio.ItemVenta, nombre string, costo int64) dominio.ItemVenta {
	l.Descripcion, l.CostoUnitarioCentavos = nombre, dinero.Centavos(costo)
	return l
}

func TestOfertasBajoMargen_RN31(t *testing.T) {
	margenes := map[int64]dinero.PuntosBasicos{1: 1000, 2: 1000, 4: 1000}
	// 2 yogures en «2 x $3.500», costo $1.500 c/u: neto $3.500, mínimo $3.300.
	cantidad := func(t *testing.T, otros ...dominio.ItemVenta) *dominio.Venta {
		v := ofVenta(t, append([]dominio.ItemVenta{conNombre(ofLinea(1, ofYogur, ptrID(1), 2, 200_000), "Yogur", 150_000)}, otros...)...)
		aplicar(t, v, []dominio.OfertaTicket{ofYogures(1, 350_000)})
		return v
	}
	pan := conNombre(ofLinea(2, ofPan, nil, 1, 350_000), "Pan", 340_000) // ya bajo el margen, pero sin oferta
	precio := func(t *testing.T) *dominio.Venta {
		return ofVenta(t, conNombre(ofLinea(1, ofYogur, ptrID(2), 1, 180_000), "Leche", 150_000))
	}
	escalera := func(t *testing.T) *dominio.Venta {
		v := ofVenta(t, conNombre(ofLinea(1, ofYogur, ptrID(4), 3, 200_000), "Yogur", 140_000))
		aplicar(t, v, []dominio.OfertaTicket{ofEscalera(4)}) // neto $4.950, mínimo $4.620
		return v
	}
	dos := func(t *testing.T) *dominio.Venta {
		v := ofVenta(t, conNombre(ofLinea(1, ofYogur, ptrID(2), 1, 180_000), "Leche", 150_000),
			conNombre(ofLinea(2, ofSalsa, ptrID(2), 1, 180_000), "Crema", 150_000))
		return v
	}
	// Leche forzada: costo $1.700, mínimo $1.870 y se vende a $1.800, ya bajo el margen antes de cualquier descuento.
	forzada := func(otro dominio.ItemVenta) func(t *testing.T) *dominio.Venta {
		return func(t *testing.T) *dominio.Venta {
			return ofVenta(t, conNombre(ofLinea(1, ofYogur, ptrID(2), 1, 180_000), "Leche", 170_000), otro)
		}
	}
	crema := conNombre(ofLinea(2, ofSalsa, ptrID(2), 1, 180_000), "Crema", 150_000) // sana: mínimo $1.650
	casos := []struct {
		nombre    string
		venta     func(t *testing.T) *dominio.Venta
		linea     int64 // 0 = al total
		descuento int64
		quiero    []string
	}{
		{"justo en el margen", func(t *testing.T) *dominio.Venta { return cantidad(t) }, 0, 20_000, nil},
		{"un centavo abajo", func(t *testing.T) *dominio.Venta { return cantidad(t) }, 0, 20_001, []string{"Yogur"}},
		{"al total se reparte: a cada uno la mitad", func(t *testing.T) *dominio.Venta { return cantidad(t, pan) }, 0, 40_000, nil},
		{"al total repartido, bajo", func(t *testing.T) *dominio.Venta { return cantidad(t, pan) }, 0, 40_002, []string{"Yogur"}},
		{"al renglón con oferta", func(t *testing.T) *dominio.Venta { return cantidad(t, pan) }, 1, 20_001, []string{"Yogur"}},
		{"al renglón sin oferta", func(t *testing.T) *dominio.Venta { return cantidad(t, pan) }, 2, 20_001, nil},
		{"oferta de precio, justo", precio, 0, 15_000, nil},
		{"oferta de precio, abajo", precio, 0, 15_001, []string{"Leche"}},
		{"escalera, justo", escalera, 0, 33_000, nil},
		{"escalera, abajo", escalera, 0, 33_001, []string{"Yogur"}},
		{"dos renglones, en el orden del ticket", dos, 0, 40_000, []string{"Leche", "Crema"}},
		{"ya estaba bajo: descuento a otro renglón", forzada(pan), 2, 20_000, nil},
		{"ya estaba bajo: descuento al mismo", forzada(pan), 1, 1_000, []string{"Leche"}},
		{"ya estaba bajo: al total lo toca", forzada(pan), 0, 10_000, []string{"Leche"}},
		{"ya estaba bajo: solo se nombra la que baja", forzada(crema), 2, 20_000, []string{"Crema"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := c.venta(t)
			pedido := dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, Valor: c.descuento}
			if c.linea != 0 {
				pedido.ItemID = &c.linea
			}
			previa := *v
			previa.Items = slices.Clone(v.Items)
			if _, err := v.AgregarAjuste(pedido, ofAhora); err != nil {
				t.Fatal(err)
			}
			antes, total := slices.Clone(v.Items), v.TotalFinalCentavos
			got, err := v.OfertasBajoMargen(&previa, margenes)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, c.quiero) {
				t.Errorf("%q; quiero %q", got, c.quiero)
			}
			if v.TotalFinalCentavos != total || len(v.Items) != len(antes) {
				t.Error("no tenía que cambiar la venta")
			}
		})
	}
}

// RN-31: vale para todos los tipos; en una venta cruzada cuenta el complemento, que es el que tiene el AJUSTE.
func TestOfertasBajoMargen_CruzadaSoloElComplemento(t *testing.T) {
	cruzada := dominio.OfertaTicket{ID: 7, Tipo: dominio.OfertaCruzada, Vigente: true, DescuentoCentavos: 60_000,
		Items: []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolDisparador, 1000, 100_000), ofItem(ofYogur, dominio.RolComplemento, 1000, 200_000)}}
	v := ofVenta(t, conNombre(ofLinea(1, ofPan, nil, 1, 100_000), "Pan", 99_000), conNombre(ofLinea(2, ofYogur, nil, 1, 200_000), "Yogur", 130_000))
	aplicar(t, v, []dominio.OfertaTicket{cruzada}) // yogur neto $1.400, mínimo $1.430
	previa := *v
	previa.Items = slices.Clone(v.Items)
	if _, err := v.AgregarAjuste(dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, Valor: 300}, ofAhora); err != nil {
		t.Fatal(err)
	}
	got, err := v.OfertasBajoMargen(&previa, map[int64]dinero.PuntosBasicos{7: 1000})
	if err != nil || !slices.Equal(got, []string{"Yogur"}) {
		t.Errorf("%q, %v; quiero Yogur", got, err)
	}
}
