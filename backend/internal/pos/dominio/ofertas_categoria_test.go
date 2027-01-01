// RF-14, RN-31, RN-06, CP-134, CP-135, CP-146 (T-NUE-159): la oferta por categoría en el ticket.
//
// Contrato:
//
//	const OfertaCategoria TipoOferta = "CATEGORIA"
//	ItemOfertaTicket.Fuera bool // entró alguna vez y ya no participa: conserva lo puesto y no toma nada nuevo
//	OfertaTicket.DescuentoPB es el porcentaje; Items son los que participan y los Fuera (Rol ITEM, 1000 milésimas,
//		PrecioNormalCentavos de hoy, por unidad o por kg; Pesable).
//	AJUSTE por línea = dinero.DescuentoTruncado(importe); la línea queda sin OfertaID y a precio normal.
//	Por importe: ConOfertaPorKilo(ofertas, true) pone PrecioKgCentavos rebajado, OfertaID y OfertaTipo CATEGORIA.
package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

const (
	catA = 900 // costo $700, vale $1.000
	catB = 901 // el que queda afuera
)

// ofCategoria es «10 % menos»: cada ítem va con el precio de hoy.
func ofCategoria(id, pb int64, items ...dominio.ItemOfertaTicket) dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: id, Titulo: "Lácteos", Tipo: dominio.OfertaCategoria, Vigente: true,
		DescuentoPB: dinero.PuntosBasicos(pb), Items: items}
}

func enCategoria(producto, precio int64) dominio.ItemOfertaTicket {
	return ofItem(producto, dominio.RolItem, 1000, precio)
}

func fuera(it dominio.ItemOfertaTicket) dominio.ItemOfertaTicket {
	it.Fuera = true
	return it
}

func porPeso(it dominio.ItemOfertaTicket) dominio.ItemOfertaTicket {
	it.Pesable = true
	return it
}

func prod(id, precio int64) dominio.ProductoTicket {
	return dominio.ProductoTicket{ProductoID: id, Nombre: "P", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(precio), UnidadesPorPack: 1}
}

func queso(precioKg int64) dominio.ProductoTicket {
	return dominio.ProductoTicket{ProductoID: ofQueso, Nombre: "Queso", Tipo: "PESABLE", PrecioKgCentavos: ptrCentavos(precioKg)}
}

// RF-14, RN-31, CP-134: A recibe el 10 % y B no; la línea queda a precio normal con el AJUSTE aparte.
func TestCategoria_CP134(t *testing.T) {
	ofertas := []dominio.OfertaTicket{ofCategoria(5, 1000, enCategoria(catA, 100_000))}
	v := ofVenta(t)
	escanear(t, v, prod(catA, 100_000), 1, ofertas)
	escanear(t, v, prod(catB, 100_000), 1, ofertas)
	total(t, v, 190_000)
	controlarAjustes(t, v, 5, map[int64]int64{v.Items[0].ID: -10_000})
	if v.Items[0].OfertaID != nil || v.Items[0].PrecioUnitarioCentavos != 100_000 || v.Items[0].ImporteCentavos != 100_000 {
		t.Fatalf("la línea queda libre a precio normal: %+v", v.Items[0])
	}
	a := ofAjustes(v, 5)[0]
	if a.OfertaTipo != dominio.OfertaCategoria || a.Descripcion != "Oferta: Lácteos" || a.OfertaPideMilesimas != 0 {
		t.Errorf("ajuste %+v", a)
	}
	cambios, err := v.AplicarOfertas(ofertas, ofAhora)
	ofSinCambios(t, cambios, err)
}

// RF-14, RN-31: el porcentaje se trunca sobre el precio de una unidad y se multiplica por las de la línea.
func TestCategoria_TruncaPorUnidad(t *testing.T) {
	ofertas := []dominio.OfertaTicket{ofCategoria(5, 1000, enCategoria(catA, 10_009))}
	for unidades, descuento := range map[int64]int64{1: 1_000, 2: 2_000, 10: 10_000} {
		v := ofVenta(t, ofLinea(1, catA, nil, unidades, 10_009))
		aplicar(t, v, ofertas)
		total(t, v, unidades*10_009-descuento)
	}
}

// RN-31, CP-146: el pack se cobra a su precio; las unidades sueltas del mismo producto, con el 10 %.
func TestCategoria_Pack_CP146(t *testing.T) {
	ofertas := []dominio.OfertaTicket{ofCategoria(5, 1000, enCategoria(catA, 100_000))}
	pack := prod(catA, 100_000)
	pack.UnidadesPorPack, pack.PrecioPackCentavos = 6, ptrCentavos(500_000)
	v := ofVenta(t)
	escanear(t, v, pack, 1, ofertas)
	total(t, v, 500_000)
	if len(ofAjustes(v, 5)) != 0 {
		t.Fatalf("el pack no lleva descuento: %+v", v.Items)
	}
	escanear(t, v, prod(catA, 100_000), 1, ofertas)
	total(t, v, 590_000)
}

// RN-31, CP-135: el producto que salió conserva lo puesto; la unidad nueva va en otra línea y paga el normal.
func TestCategoria_ElProductoSale_CP135(t *testing.T) {
	dentro := []dominio.OfertaTicket{ofCategoria(5, 1000, enCategoria(catA, 100_000))}
	salio := []dominio.OfertaTicket{ofCategoria(5, 1000, fuera(enCategoria(catA, 100_000)))}
	ticket := func(t *testing.T, unidades int64) *dominio.Venta {
		v := ofVenta(t)
		escanear(t, v, prod(catA, 100_000), unidades, dentro)
		total(t, v, unidades*90_000)
		return v
	}
	t.Run("la cargada conserva $900 y la nueva paga $1.000", func(t *testing.T) {
		v := ticket(t, 1)
		aplicar(t, v, salio)
		total(t, v, 90_000)
		escanear(t, v, prod(catA, 100_000), 1, salio) // también es el «+»: ItemSumable y AgregarProducto
		total(t, v, 190_000)
		if v.Items[0].CantidadMilesimas != 1000 {
			t.Fatalf("no se tenía que agrupar: %+v", v.Items)
		}
		controlarAjustes(t, v, 5, map[int64]int64{v.Items[0].ID: -10_000})
		cambios, err := v.AplicarOfertas(salio, ofAhora)
		ofSinCambios(t, cambios, err)
	})
	t.Run("tras retomar de la espera", func(t *testing.T) {
		v := ticket(t, 1)
		if err := v.Pausar(ofAhora); err != nil {
			t.Fatal(err)
		}
		if err := v.Retomar(ofAhora); err != nil {
			t.Fatal(err)
		}
		escanear(t, v, prod(catA, 100_000), 1, salio)
		total(t, v, 190_000)
	})
	t.Run("Supr baja una unidad y lo que queda conserva su descuento", func(t *testing.T) {
		v := ticket(t, 3)
		aplicar(t, v, salio)
		total(t, v, 270_000)
		if _, err := v.SuprimirItem(v.Items[0].ID); err != nil {
			t.Fatal(err)
		}
		aplicar(t, v, salio)
		total(t, v, 180_000)
	})
	t.Run("quitar y deshacer", func(t *testing.T) {
		v := ticket(t, 2)
		aplicar(t, v, salio)
		quitarYDeshacer(t, v, v.Items[0].ID, salio)
		total(t, v, 180_000)
	})
	t.Run("sin haber tenido descuento no toma ninguno", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, catA, nil, 2, 100_000))
		aplicar(t, v, salio)
		total(t, v, 200_000)
	})
}

// RF-14: con el producto participando, la segunda unidad se junta en la línea y lleva el descuento.
func TestCategoria_AgrupaMientrasParticipa(t *testing.T) {
	ofertas := []dominio.OfertaTicket{ofCategoria(5, 1000, enCategoria(catA, 100_000))}
	v := ofVenta(t)
	escanear(t, v, prod(catA, 100_000), 1, ofertas)
	escanear(t, v, prod(catA, 100_000), 1, ofertas)
	total(t, v, 180_000)
	if v.Items[0].CantidadMilesimas != 2000 {
		t.Fatalf("líneas %+v", v.Items)
	}
}

// RF-14: terminada la oferta, lo puesto queda (también con Supr) y lo nuevo paga el normal.
func TestCategoria_TerminadaConSupr(t *testing.T) {
	o := ofCategoria(5, 1000, enCategoria(catA, 100_000))
	v := ofVenta(t)
	escanear(t, v, prod(catA, 100_000), 2, []dominio.OfertaTicket{o})
	o.Vigente = false
	terminada := []dominio.OfertaTicket{o}
	aplicar(t, v, terminada)
	total(t, v, 180_000)
	if _, err := v.SuprimirItem(v.Items[0].ID); err != nil {
		t.Fatal(err)
	}
	aplicar(t, v, terminada)
	total(t, v, 90_000)
	escanear(t, v, prod(catA, 100_000), 1, terminada)
	total(t, v, 190_000)
}

// RN-31: una línea toma el descuento solo si su precio no es menor al de hoy; lo ya puesto no se pierde.
func TestCategoria_PrecioDeLaLinea_RN31(t *testing.T) {
	de := func(hoy int64) []dominio.OfertaTicket {
		return []dominio.OfertaTicket{ofCategoria(5, 1000, enCategoria(catA, hoy))}
	}
	t.Run("subió con la línea cargada y descontada: conserva", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, catA, nil, 1, 100_000))
		aplicar(t, v, de(100_000))
		aplicar(t, v, de(110_000))
		total(t, v, 90_000)
	})
	t.Run("«Sumarlo» después de que subió: la línea vieja no toma nada", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, catA, nil, 1, 100_000))
		aplicar(t, v, []dominio.OfertaTicket{ofCategoria(5, 1000, fuera(enCategoria(catA, 100_000)))})
		aplicar(t, v, de(110_000))
		total(t, v, 100_000)
		escanear(t, v, prod(catA, 110_000), 1, de(110_000))
		total(t, v, 199_000)
	})
	t.Run("bajó el precio: la línea más cara sí lo toma", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, catA, nil, 1, 120_000))
		aplicar(t, v, de(100_000))
		total(t, v, 108_000)
	})
}

// RN-06, RN-18: por gramos el AJUSTE va sobre el importe de la línea.
func TestCategoria_PorGramos_RN06(t *testing.T) {
	ofertas := []dominio.OfertaTicket{ofCategoria(5, 1000, porPeso(enCategoria(ofQueso, 1_000_900)))}
	v := ofVenta(t, ofPesable(1, ofQueso, nil, 333, 1_000_900))
	aplicar(t, v, ofertas)
	// 333 g a $10.009 = 333.300 (redondeado); 10 % truncado = 33.330.
	total(t, v, 299_970)
	controlarAjustes(t, v, 5, map[int64]int64{1: -33_330})
	if p := queso(1_000_900).ConOfertaPorKilo(ofertas, false); p.OfertaID != nil || *p.PrecioKgCentavos != 1_000_900 {
		t.Errorf("por gramos la línea nace a precio normal: %+v", p)
	}
}

// RN-06, RN-18: por importe se cobra lo pedido y suben los gramos.
func TestCategoria_PorImporte_RN06(t *testing.T) {
	cat := ofCategoria(5, 1000, porPeso(enCategoria(ofQueso, 1_000_000)))
	porKilo := func(id, precio int64) dominio.OfertaTicket {
		o := ofPrecio(id, ofQueso, precio)
		o.Items[0].Pesable = true
		return o
	}
	casos := []struct {
		nombre  string
		ofertas []dominio.OfertaTicket
		precio  int64
		oferta  int64
		gramos  int64
	}{
		{"sola", []dominio.OfertaTicket{cat}, 900_000, 5, 222},
		{"la oferta por kilo es más barata", []dominio.OfertaTicket{cat, porKilo(2, 800_000)}, 800_000, 2, 250},
		{"le gana a la oferta por kilo", []dominio.OfertaTicket{cat, porKilo(2, 950_000)}, 900_000, 5, 222},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := queso(1_000_000).ConOfertaPorKilo(c.ofertas, true)
			if p.OfertaID == nil || *p.OfertaID != c.oferta || int64(*p.PrecioKgCentavos) != c.precio {
				t.Fatalf("oferta %v a %d", p.OfertaID, *p.PrecioKgCentavos)
			}
			v := ofVenta(t)
			if _, err := v.AgregarPesablePorImporte(p, 200_000, ofAhora); err != nil {
				t.Fatal(err)
			}
			aplicar(t, v, c.ofertas)
			total(t, v, 200_000)
			if len(v.Items) != 1 || int64(v.Items[0].CantidadMilesimas) != c.gramos {
				t.Fatalf("líneas %+v", v.Items)
			}
		})
	}
	t.Run("fuera o terminada: precio normal", func(t *testing.T) {
		terminada := cat
		terminada.Vigente = false
		for _, o := range []dominio.OfertaTicket{ofCategoria(5, 1000, porPeso(fuera(enCategoria(ofQueso, 1_000_000)))), terminada} {
			if p := queso(1_000_000).ConOfertaPorKilo([]dominio.OfertaTicket{o}, true); p.OfertaID != nil || *p.PrecioKgCentavos != 1_000_000 {
				t.Errorf("oferta %v a %d", p.OfertaID, *p.PrecioKgCentavos)
			}
		}
	})
}

// RF-14, RF-30: búsqueda, panel y consulta muestran el precio rebajado; el que salió, no.
func TestCategoria_MejorPrecioOferta_RF30(t *testing.T) {
	cat := ofCategoria(5, 1000, enCategoria(catA, 10_009), fuera(enCategoria(catB, 10_009)))
	normal := ptrCentavos(10_009)
	m := dominio.MejorPrecioOferta([]dominio.OfertaTicket{cat}, catA, normal)
	if m == nil || m.OfertaID != 5 || m.PrecioCentavos != 9_009 {
		t.Fatalf("%+v", m)
	}
	if m := dominio.MejorPrecioOferta([]dominio.OfertaTicket{cat}, catB, normal); m != nil {
		t.Errorf("el que salió: %+v", m)
	}
	m = dominio.MejorPrecioOferta([]dominio.OfertaTicket{cat, ofPrecio(2, catA, 8_000)}, catA, normal)
	if m == nil || m.OfertaID != 2 {
		t.Errorf("gana la más barata: %+v", m)
	}
}

// RN-31: el descuento a mano avisa si deja el renglón de la categoría bajo su margen.
func TestOfertasBajoMargen_Categoria_RN31(t *testing.T) {
	margenes := map[int64]dinero.PuntosBasicos{5: 1000} // costo $700: mínimo $770
	for descuento, avisa := range map[int64]bool{13_000: false, 13_001: true} {
		v := ofVenta(t, conNombre(ofLinea(1, catA, nil, 1, 100_000), "Leche", 70_000))
		aplicar(t, v, []dominio.OfertaTicket{ofCategoria(5, 1000, enCategoria(catA, 100_000))})
		total(t, v, 90_000)
		previa := *v
		previa.Items = append([]dominio.ItemVenta(nil), v.Items...)
		pedido := dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte, Valor: descuento}
		if _, err := v.AgregarAjuste(pedido, ofAhora); err != nil {
			t.Fatal(err)
		}
		got, err := v.OfertasBajoMargen(&previa, margenes)
		if err != nil || (len(got) == 1) != avisa {
			t.Errorf("descuento %d: %q, %v", descuento, got, err)
		}
	}
}
