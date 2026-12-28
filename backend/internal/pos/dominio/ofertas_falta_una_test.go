package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
)

// RF-84 (CP-101, propuesta 0145): avisa cuando falta exactamente una para completar la oferta por cantidad.
func TestAvisoFaltaUna(t *testing.T) {
	todas := func(int64) bool { return true }
	id := int64(9)
	tresPor := ofGrupo2x(id, true)
	tresPor.CantidadMinima, tresPor.PrecioCentavos = 3, 500_000
	otroCara := ofPrecio(3, ofComun, 190_000)
	otroBarata := ofPrecio(3, ofComun, 170_000)
	casos := []struct {
		nombre   string
		ofertas  []dominio.OfertaTicket
		lineas   [][3]int64 // producto, unidades y 1 si lleva la oferta puesta
		ahorro   int64      // 0 = sin aviso
		producto int64
	}{
		{"una de dos", []dominio.OfertaTicket{ofGrupo2x(id, true)}, [][3]int64{{ofComun, 1, 1}}, 50_000, ofComun},
		{"ya completó el par", []dominio.OfertaTicket{ofGrupo2x(id, true)}, [][3]int64{{ofComun, 1, 1}, {ofZero, 1, 1}}, 0, 0},
		{"la tercera no insiste", []dominio.OfertaTicket{ofGrupo2x(id, true)}, [][3]int64{{ofComun, 3, 1}}, 0, 0},
		{"3 por, con una faltan dos", []dominio.OfertaTicket{tresPor}, [][3]int64{{ofComun, 1, 1}}, 0, 0},
		{"3 por, mezclando", []dominio.OfertaTicket{tresPor}, [][3]int64{{ofComun, 1, 1}, {ofZero, 1, 1}}, 100_000, ofZero},
		{"otro producto", []dominio.OfertaTicket{ofGrupo2x(id, true)}, [][3]int64{{ofYogur, 1, 0}}, 0, 0},
		{"se pisa con un precio: el ahorro es sobre ese precio", []dominio.OfertaTicket{ofGrupo2x(id, true), otroCara}, [][3]int64{{ofComun, 1, 0}}, 30_000, ofComun},
		{"conviene más el precio: no avisa", []dominio.OfertaTicket{ofGrupo2x(id, true), otroBarata}, [][3]int64{{ofComun, 1, 0}}, 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var items []dominio.ItemVenta
			for i, l := range c.lineas {
				var of *int64
				if l[2] == 1 {
					of = &id
				}
				items = append(items, ofLinea(int64(i+1), l[0], of, l[1], 200_000))
			}
			v := ofVenta(t, items...)
			if _, err := v.AplicarOfertas(c.ofertas, ofAhora); err != nil {
				t.Fatal(err)
			}
			n, total := len(v.Items), v.TotalFinalCentavos
			a := v.AvisoFaltaUna(c.ofertas, todas)
			if len(v.Items) != n || v.TotalFinalCentavos != total {
				t.Error("el aviso cambió el ticket")
			}
			if c.ahorro == 0 {
				if a != nil {
					t.Fatalf("aviso %+v; quiero ninguno", a)
				}
				return
			}
			if a == nil || a.OfertaID != id || int64(a.DescuentoCentavos) != c.ahorro || a.ComplementoProductoID != c.producto {
				t.Fatalf("aviso %+v; quiero ahorro %d con el producto %d", a, c.ahorro, c.producto)
			}
		})
	}
	v := ofVenta(t, ofLinea(1, ofComun, &id, 1, 200_000))
	if v.AvisoFaltaUna([]dominio.OfertaTicket{ofGrupo2x(id, true)}, func(int64) bool { return false }) != nil {
		t.Error("una oferta cerrada no se vuelve a avisar")
	}
	v.Estado = dominio.VentaEsperandoPago
	if v.AvisoFaltaUna([]dominio.OfertaTicket{ofGrupo2x(id, true)}, todas) != nil {
		t.Error("con el cobro abierto no se avisa")
	}
}

// N-38: lo anunciado es lo que se ahorra de verdad, contando las otras ofertas por cantidad y los combos.
func TestAvisoFaltaUna_ContraLasOtrasOfertas_N38(t *testing.T) {
	todas := func(int64) bool { return true }
	dos := ofGrupo2x(9, true) // 2 por $3.500
	otra := ofGrupo2x(7, true)
	otra.PrecioCentavos = 380_000 // 2 por $3.800
	combo := ofCombo()
	combo.PrecioCentavos = 560_000
	combo.Items = []dominio.ItemOfertaTicket{ofItem(ofComun, dominio.RolItem, 2000, 200_000), ofItem(ofYogur, dominio.RolItem, 1000, 200_000)}
	yogures := ofYogures(7, 350_000)
	yogures.Vigente = true
	gaseosas, yogur := int64(9), int64(7)
	casos := []struct {
		nombre  string
		ofertas []dominio.OfertaTicket
		lineas  []dominio.ItemVenta
		ahorro  int64
		id      int64 // 0 = la 9
	}{
		// Con la segunda, sin la de $3.500 entra la de $3.800: se ahorra $300, no $500.
		{"otra por cantidad", []dominio.OfertaTicket{dos, otra}, []dominio.ItemVenta{ofLinea(1, ofComun, nil, 1, 200_000)}, 30_000, 0},
		// Con la segunda, sin la oferta entra el combo ($5.600): con ella $5.500, se ahorra $100 y no $500.
		{"un combo", []dominio.OfertaTicket{dos, combo},
			[]dominio.ItemVenta{ofLinea(1, ofComun, nil, 1, 200_000), ofLinea(2, ofYogur, nil, 1, 200_000)}, 10_000, 0},
		// Las gaseosas ya tienen puesta su «2 x $3.500»; el aviso del yogur, con la suya igual, es de $500 y no $1.000.
		{"la misma promo en otro producto", []dominio.OfertaTicket{dos, yogures},
			[]dominio.ItemVenta{ofLinea(1, ofComun, &gaseosas, 2, 200_000), ofLinea(2, ofYogur, &yogur, 1, 200_000)}, 50_000, 7},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := ofVenta(t, c.lineas...)
			if _, err := v.AplicarOfertas(c.ofertas, ofAhora); err != nil {
				t.Fatal(err)
			}
			a := v.AvisoFaltaUna(c.ofertas, todas)
			id := c.id
			if id == 0 {
				id = 9
			}
			if a == nil || a.OfertaID != id || int64(a.DescuentoCentavos) != c.ahorro {
				t.Fatalf("aviso %+v; quiero la oferta %d con %d", a, id, c.ahorro)
			}
		})
	}
}
