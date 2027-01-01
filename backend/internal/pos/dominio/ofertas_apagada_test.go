// RN-25, CP-150 (T-NUE-157): la oferta apagada por quedar bajo el costo conserva lo puesto y no toma unidades nuevas.
//
// Contrato: OfertaTicket.Apagada (llega con Vigente=false). El servicio le pasa a ConOferta y ConOfertaPorKilo también
// las apagadas: no las ponen, y con eso AgregarProducto sabe que no tiene que juntar en una línea que ellas ajustan.
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

func apagar(o dominio.OfertaTicket) dominio.OfertaTicket {
	o.Vigente, o.Apagada = false, true
	return o
}

func vigente(o dominio.OfertaTicket) dominio.OfertaTicket {
	o.Vigente = true
	return o
}

func yogur() dominio.ProductoTicket {
	return dominio.ProductoTicket{ProductoID: ofYogur, Nombre: "Yogur", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(200_000), UnidadesPorPack: 1}
}

// escanear hace lo que hace la caja: pone la oferta que toca, agrega agrupando y recalcula las ofertas.
func escanear(t *testing.T, v *dominio.Venta, p dominio.ProductoTicket, n int64, ofertas []dominio.OfertaTicket) {
	t.Helper()
	if _, _, err := v.AgregarProducto(p.ConOferta(ofertas), n, true, ofAhora); err != nil {
		t.Fatal(err)
	}
	aplicar(t, v, ofertas)
}

func aplicar(t *testing.T, v *dominio.Venta, ofertas []dominio.OfertaTicket) {
	t.Helper()
	if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil {
		t.Fatal(err)
	}
}

func total(t *testing.T, v *dominio.Venta, quiero int64) {
	t.Helper()
	if v.TotalFinalCentavos != dinero.Centavos(quiero) {
		t.Fatalf("total %d; quiero %d (líneas %+v)", v.TotalFinalCentavos, quiero, v.Items)
	}
}

// RN-25 CP-150: la apagada no se pone en lo que se carga después, ni por unidad ni por kilo.
func TestOfertaApagada_NoSePoneEnLineasNuevas_CP150(t *testing.T) {
	o := apagar(ofPrecio(2, ofYogur, 180_000))
	if p := yogur().ConOferta([]dominio.OfertaTicket{o}); p.OfertaID != nil || *p.PrecioVentaCentavos != 200_000 {
		t.Fatalf("unidad: oferta %v a %d", p.OfertaID, *p.PrecioVentaCentavos)
	}
	queso := dominio.ProductoTicket{ProductoID: ofQueso, Nombre: "Queso", Tipo: "PESABLE", PrecioKgCentavos: ptrCentavos(1_200_000)}
	kilo := apagar(ofPrecio(3, ofQueso, 1_000_000))
	kilo.Items[0].Pesable = true
	for _, porImporte := range []bool{false, true} {
		if p := queso.ConOfertaPorKilo([]dominio.OfertaTicket{kilo}, porImporte); p.OfertaID != nil || *p.PrecioKgCentavos != 1_200_000 {
			t.Fatalf("kilo (por importe %v): oferta %v a %d", porImporte, p.OfertaID, *p.PrecioKgCentavos)
		}
	}
}

// RN-25 CP-150: lo ya cargado no cambia de precio; la unidad nueva va a precio normal en otra línea.
func TestOfertaApagada_PrecioConservaLoPuesto_CP150(t *testing.T) {
	o := vigente(ofPrecio(2, ofYogur, 180_000))
	v := ofVenta(t)
	escanear(t, v, yogur(), 1, []dominio.OfertaTicket{o})
	total(t, v, 180_000)
	o = apagar(o)
	aplicar(t, v, []dominio.OfertaTicket{o})
	total(t, v, 180_000)
	escanear(t, v, yogur(), 1, []dominio.OfertaTicket{o})
	total(t, v, 380_000)
	if len(v.Items) != 2 || v.Items[0].CantidadMilesimas != 1000 || v.Items[1].OfertaID != nil {
		t.Fatalf("líneas %+v", v.Items)
	}
}

// RN-25: un juego armado se conserva; no se arma otro ni se completa uno incompleto.
func TestOfertaApagada_CantidadYCombo(t *testing.T) {
	cant := vigente(ofYogures(1, 350_000))
	t.Run("juego armado se conserva y no suma otro", func(t *testing.T) {
		v := ofVenta(t)
		escanear(t, v, yogur(), 2, []dominio.OfertaTicket{cant})
		escanear(t, v, yogur(), 2, []dominio.OfertaTicket{apagar(cant)})
		total(t, v, 750_000)
		if d := descuentoDe(v, 1); d != 50_000 {
			t.Fatalf("descuento %d", d)
		}
	})
	t.Run("juego incompleto no se completa", func(t *testing.T) {
		v := ofVenta(t)
		escanear(t, v, yogur(), 1, []dominio.OfertaTicket{cant})
		escanear(t, v, yogur(), 1, []dominio.OfertaTicket{apagar(cant)})
		total(t, v, 400_000)
	})
	t.Run("combo a medias no se completa", func(t *testing.T) {
		combo := vigente(ofCombo())
		salsa := dominio.ProductoTicket{ProductoID: ofSalsa, Nombre: "Salsa", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(150_000), UnidadesPorPack: 1}
		v := ofVenta(t, ofLinea(1, ofFideo, ptrID(8), 1, 180_000))
		escanear(t, v, salsa, 1, []dominio.OfertaTicket{apagar(combo)})
		total(t, v, 330_000)
	})
}

// RN-25 RF-14: con ofertas que se pisan, la línea va sin oferta puesta y el descuento es un AJUSTE: ahí la unidad nueva
// no se puede juntar ni agrandar el descuento de la apagada.
func TestOfertaApagada_QueSePisan_UnidadNuevaNoAgranda(t *testing.T) {
	precio := vigente(ofPrecio(2, ofYogur, 180_000))
	tres := vigente(ofYogures(3, 550_000))
	tres.CantidadMinima = 3

	t.Run("quedó sola: la unidad nueva va aparte y a precio normal", func(t *testing.T) {
		v := ofVenta(t)
		escanear(t, v, yogur(), 1, []dominio.OfertaTicket{precio, tres})
		total(t, v, 180_000)
		escanear(t, v, yogur(), 1, []dominio.OfertaTicket{apagar(precio)})
		total(t, v, 380_000)
		if len(v.Items) < 2 || v.Items[0].CantidadMilesimas != 1000 || descuentoDe(v, 2) != 20_000 {
			t.Fatalf("descuento %d, líneas %+v", descuentoDe(v, 2), v.Items)
		}
	})
	t.Run("con la otra vigente: escanear de a una y después la otra oferta compite", func(t *testing.T) {
		v := ofVenta(t)
		escanear(t, v, yogur(), 1, []dominio.OfertaTicket{precio, tres})
		ofertas := []dominio.OfertaTicket{apagar(precio), tres}
		escanear(t, v, yogur(), 1, ofertas)
		total(t, v, 380_000)
		escanear(t, v, yogur(), 1, ofertas) // la vigente «3 x $5.500» sigue valiendo
		total(t, v, 550_000)
	})
	t.Run("la apagada por cantidad no arma un juego con la unidad nueva", func(t *testing.T) {
		dos := vigente(ofYogures(3, 350_000))
		v := ofVenta(t)
		escanear(t, v, yogur(), 1, []dominio.OfertaTicket{precio, dos})
		escanear(t, v, yogur(), 1, []dominio.OfertaTicket{precio, apagar(dos)})
		total(t, v, 360_000)
		if d := descuentoDe(v, 3); d != 0 {
			t.Fatalf("la apagada descontó %d", d)
		}
	})
	t.Run("su juego puesto se conserva y la unidad nueva no lo agranda", func(t *testing.T) {
		dos := vigente(ofYogures(3, 350_000))
		v := ofVenta(t)
		escanear(t, v, yogur(), 2, []dominio.OfertaTicket{precio, dos})
		ofertas := []dominio.OfertaTicket{precio, apagar(dos)}
		escanear(t, v, yogur(), 1, ofertas)
		total(t, v, 530_000) // 3.500 + la nueva con la de precio
		if d := descuentoDe(v, 3); d != 50_000 || v.Items[0].CantidadMilesimas != 2000 {
			t.Fatalf("descuento %d, líneas %+v", d, v.Items)
		}
	})
	t.Run("sin ajuste suyo en la línea, se agrupa como siempre", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofYogur, nil, 1, 200_000))
		escanear(t, v, yogur(), 1, []dominio.OfertaTicket{apagar(precio)})
		total(t, v, 400_000)
		if len(v.Items) != 1 {
			t.Fatalf("líneas %+v", v.Items)
		}
	})
}

// cruzadaYogur: pan dispara, yogur de complemento, $300 menos (o el porcentaje) por juego.
func cruzadaYogur(descCent, descPB int64) dominio.OfertaTicket {
	o := ofCruzada(9, descCent, descPB)
	o.Items[1] = ofItem(ofYogur, dominio.RolComplemento, 1000, 200_000)
	return o
}

func ajusteDe(id, linea, oferta, monto int64) dominio.ItemVenta {
	return dominio.ItemVenta{ID: id, Tipo: dominio.ItemAjuste, OfertaID: ptrID(oferta), OfertaTipo: dominio.OfertaCruzada,
		ItemAjustadoID: ptrID(linea), CantidadMilesimas: 1000, UnidadesPorPack: 1,
		PrecioUnitarioCentavos: dinero.Centavos(-monto), ImporteCentavos: dinero.Centavos(-monto)}
}

// RN-25 RF-14: en disputa las líneas van sin oferta puesta. La apagada por cantidad o combo no puede armar un juego con
// esas líneas libres, aunque nunca las haya ajustado.
func TestOfertaApagada_EnDisputaNoTomaLineasLibres(t *testing.T) {
	cruz := vigente(cruzadaYogur(30_000, 0))
	t.Run("por cantidad: dos unidades nuevas", func(t *testing.T) {
		v := ofVenta(t)
		ofertas := []dominio.OfertaTicket{apagar(ofYogures(1, 350_000)), cruz}
		escanear(t, v, yogur(), 1, ofertas)
		escanear(t, v, yogur(), 1, ofertas)
		total(t, v, 400_000)
	})
	t.Run("por cantidad: el juego armado queda y no suma otro", func(t *testing.T) {
		dos := vigente(ofYogures(1, 350_000))
		v := ofVenta(t)
		escanear(t, v, yogur(), 2, []dominio.OfertaTicket{dos, cruz})
		total(t, v, 350_000)
		escanear(t, v, yogur(), 2, []dominio.OfertaTicket{apagar(dos), cruz})
		total(t, v, 750_000)
		if d := descuentoDe(v, 1); d != 50_000 {
			t.Fatalf("descuento %d; quiero 50000", d)
		}
	})
	t.Run("combo que comparte un producto con una cruzada", func(t *testing.T) {
		otra := vigente(ofCruzada(9, 30_000, 0))
		otra.Items[1] = ofItem(ofFideo, dominio.RolComplemento, 1000, 180_000)
		v := ofVenta(t, ofLinea(1, ofFideo, nil, 1, 180_000), ofLinea(2, ofSalsa, nil, 1, 150_000))
		aplicar(t, v, []dominio.OfertaTicket{apagar(ofCombo()), otra})
		total(t, v, 330_000)
	})
}

// RN-25 RN-18: la cruzada apagada se topea en lo que ya tenía; la terminada sigue como hoy (lo que crece, se cae).
func TestOfertaApagada_CruzadaTopeada(t *testing.T) {
	ticket := func(t *testing.T, puesto int64) *dominio.Venta {
		return ofVenta(t, ofLinea(1, ofPan, nil, 2, 100_000), ofLinea(2, ofYogur, nil, 2, 200_000), ajusteDe(3, 2, 9, puesto))
	}
	otraSobrePan := vigente(dominio.OfertaTicket{ID: 10, Titulo: "3 panes", Tipo: dominio.OfertaCantidad, CantidadMinima: 3,
		PrecioCentavos: 250_000, Items: []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolItem, 1000, 100_000)}})
	for _, c := range []struct {
		nombre string
		cruz   dominio.OfertaTicket
		puesto int64
		otras  []dominio.OfertaTicket
	}{
		{"en pesos", cruzadaYogur(30_000, 0), 30_000, nil},
		{"en porcentaje", cruzadaYogur(0, 1000), 20_000, nil},
		{"en pesos, con otra que se pisa", cruzadaYogur(30_000, 0), 30_000, []dominio.OfertaTicket{otraSobrePan}},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			v := ticket(t, c.puesto)
			ofertas := append([]dominio.OfertaTicket{apagar(c.cruz)}, c.otras...)
			aplicar(t, v, ofertas)
			total(t, v, 600_000-c.puesto)
			if d := descuentoDe(v, 9); d != c.puesto {
				t.Fatalf("descuento %d; quiero %d", d, c.puesto)
			}
			cambios, err := v.AplicarOfertas(ofertas, ofAhora)
			ofSinCambios(t, cambios, err)
		})
	}
	t.Run("terminada: como hoy, el descuento que crece se cae", func(t *testing.T) {
		cruz := cruzadaYogur(30_000, 0)
		cruz.Vigente = false
		v := ticket(t, 30_000)
		aplicar(t, v, []dominio.OfertaTicket{cruz})
		total(t, v, 600_000)
	})
	t.Run("sin descuento puesto no pone ninguno", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), ofLinea(2, ofYogur, nil, 1, 200_000))
		aplicar(t, v, []dominio.OfertaTicket{apagar(cruzadaYogur(30_000, 0))})
		total(t, v, 300_000)
	})
}

// quitarYDeshacer hace lo de la caja: Supr, recalcular, guardar cómo estaba todo lo que cambió y restaurarlo.
func quitarYDeshacer(t *testing.T, v *dominio.Venta, itemID int64, ofertas []dominio.OfertaTicket) {
	t.Helper()
	previos := slices.Clone(v.Items)
	if _, err := v.QuitarItem(itemID); err != nil {
		t.Fatal(err)
	}
	aplicar(t, v, ofertas)
	var cambiados []dominio.ItemVenta
	for _, p := range previos {
		i := slices.IndexFunc(v.Items, func(it dominio.ItemVenta) bool { return it.ID == p.ID })
		if v.Items[i].CantidadMilesimas != p.CantidadMilesimas || v.Items[i].ImporteCentavos != p.ImporteCentavos {
			cambiados = append(cambiados, p)
		}
	}
	if err := v.RestaurarItems(itemID, cambiados); err != nil {
		t.Fatal(err)
	}
	aplicar(t, v, ofertas)
}

// RN-25 T-NUE-03: deshacer el Supr vuelve al mismo total con la oferta ya apagada.
func TestOfertaApagada_DeshacerVuelveAlMismoTotal(t *testing.T) {
	t.Run("precio en la línea", func(t *testing.T) {
		o := vigente(ofPrecio(2, ofYogur, 180_000))
		v := ofVenta(t)
		escanear(t, v, yogur(), 2, []dominio.OfertaTicket{o})
		quitarYDeshacer(t, v, v.Items[0].ID, []dominio.OfertaTicket{apagar(o)})
		total(t, v, 360_000)
	})
	t.Run("ajuste de una que se pisaba", func(t *testing.T) {
		tres := vigente(ofYogures(3, 550_000))
		tres.CantidadMinima = 3
		precio := vigente(ofPrecio(2, ofYogur, 180_000))
		v := ofVenta(t)
		escanear(t, v, yogur(), 1, []dominio.OfertaTicket{precio, tres})
		quitarYDeshacer(t, v, v.Items[0].ID, []dominio.OfertaTicket{apagar(precio)})
		total(t, v, 180_000)
	})
	t.Run("cruzada: quitando el disparador", func(t *testing.T) {
		cruz := apagar(cruzadaYogur(30_000, 0))
		v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), ofLinea(2, ofYogur, nil, 1, 200_000), ajusteDe(3, 2, 9, 30_000))
		quitarYDeshacer(t, v, 1, []dominio.OfertaTicket{cruz})
		total(t, v, 270_000)
	})
}

// RN-25 CP-150: Supr baja una unidad. Lo que queda cuesta lo mismo que con la oferta vigente: la apagada solo afecta lo
// que se cargue después.
func TestOfertaApagada_BajarUnaUnidadConservaElDescuento_CP150(t *testing.T) {
	nueve := vigente(ofYogures(3, 1_500_000))
	nueve.CantidadMinima = 9
	precio := vigente(ofPrecio(2, ofYogur, 180_000))

	sePisan := func(t *testing.T) (*dominio.Venta, int64) {
		v := ofVenta(t)
		escanear(t, v, yogur(), 3, []dominio.OfertaTicket{precio, nueve})
		total(t, v, 540_000)
		return v, v.Items[0].ID
	}
	cruzada := func(puesto int64) func(t *testing.T) (*dominio.Venta, int64) {
		return func(t *testing.T) (*dominio.Venta, int64) {
			v := ofVenta(t, ofLinea(1, ofPan, nil, 2, 100_000), ofLinea(2, ofYogur, nil, 2, 200_000), ajusteDe(3, 2, 9, puesto))
			total(t, v, 600_000-puesto)
			return v, 2
		}
	}
	for _, c := range []struct {
		nombre  string
		ticket  func(t *testing.T) (*dominio.Venta, int64)
		vigente []dominio.OfertaTicket
		apagada []dominio.OfertaTicket
		quiero  int64
	}{
		{"precio que se pisa con un 9 x", sePisan,
			[]dominio.OfertaTicket{precio, nueve}, []dominio.OfertaTicket{apagar(precio), nueve}, 360_000},
		{"cruzada en pesos, baja el complemento", cruzada(60_000),
			[]dominio.OfertaTicket{cruzadaYogur(30_000, 0)}, []dominio.OfertaTicket{apagar(cruzadaYogur(30_000, 0))}, 370_000},
		{"cruzada en porcentaje, baja el complemento", cruzada(40_000),
			[]dominio.OfertaTicket{cruzadaYogur(0, 1000)}, []dominio.OfertaTicket{apagar(cruzadaYogur(0, 1000))}, 380_000},
	} {
		for _, caso := range []struct {
			nombre  string
			ofertas []dominio.OfertaTicket
		}{{"vigente", c.vigente}, {"apagada", c.apagada}} {
			t.Run(c.nombre+"/"+caso.nombre, func(t *testing.T) {
				v, linea := c.ticket(t)
				if _, err := v.SuprimirItem(linea); err != nil {
					t.Fatal(err)
				}
				aplicar(t, v, caso.ofertas)
				total(t, v, c.quiero)
				cambios, err := v.AplicarOfertas(caso.ofertas, ofAhora)
				ofSinCambios(t, cambios, err)
			})
		}
	}
}
