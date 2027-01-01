// RF-14, RF-84, RN-18, RN-31, CP-136, CP-137, CP-145 (T-NUE-160, tanda 1a): el descuento por monto en el ticket.
//
// Contrato para el programador (el plan no fijaba estas firmas):
//
//	const OfertaMonto TipoOferta = "MONTO"
//	OfertaTicket.MontoMinimoCentavos dinero.Centavos   // DescuentoPB es el porcentaje; Items va vacío
//	type MarcasMonto string                            // comparable: ItemVenta se compara con == (ticket_test.go)
//	func MarcarMonto(ofertaIDs ...int64) MarcasMonto   // sin IDs es ""; el orden de los IDs no importa
//	ProductoTicket.MontoOfertas MarcasMonto            // MONTO vigentes en las que participa al cargarlo
//	ItemVenta.MontoOfertas MarcasMonto                 // la marca; AgregarProducto y AgregarPesablePorGramos la copian
//		// pack, CostoReal=false, genérico y pesable por importe NO la copian.
//	ItemVenta.MontoMinimoCentavos dinero.Centavos      // la regla, solo en el AJUSTE del monto
//	ItemVenta.MontoDescuentoPB dinero.PuntosBasicos    // ídem
//	ItemVenta.EnPausa bool                             // descuento a mano al total que no suma: cantidad e importe 0,
//		// el valor queda en PrecioUnitarioCentavos (negativo)
//	func (v *Venta) AplicarMonto(montos []OfertaTicket, ahora time.Time) ([]ItemVenta, error)
//		// último paso de AplicarOfertas (que separa las MONTO al entrar). Si falla, la venta no cambia.
//	func (v *Venta) AgregarAjuste(req PedidoAjuste, ahora time.Time, montos ...OfertaTicket) (ItemVenta, error)
//		// con montos aplica AplicarMonto y rechaza si el cliente pagaría más (D2)
//	type DescuentoMonto struct{ OfertaID int64; DescuentoPB dinero.PuntosBasicos
//		MontoMinimoCentavos, BaseCentavos, ImporteCentavos dinero.Centavos }
//		// BaseCentavos es el «sobre $22.950»: la suma de los renglones que reciben. ImporteCentavos es negativo.
//	func (v *Venta) DescuentoMonto() *DescuentoMonto   // nil si no hay ninguno puesto
//	AvisoCruzada.FaltaCentavos dinero.Centavos
//	func (v *Venta) AvisoMonto(montos []OfertaTicket, desdePB dinero.PuntosBasicos, pasa func(ofertaID int64) bool) *AvisoCruzada
//	RenglonesConOfertas: los AJUSTE del monto van juntos en un OfertaRenglon, el último del último renglón, y no salen
//		en «ajustes». Descripción: «Descuento 5 % por llevar $30.000 o más, sobre $22.950».
package dominio_test

import (
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

const (
	mtA = 700 // participa
	mtB = 701 // participa
	mtC = 702 // no participa
)

const mtSeguro = "Con ese descuento el cliente pagaría más: pierde el descuento por monto."

// mtOferta es «pb % llevando min o más».
func mtOferta(id, pb, min int64) dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: id, Titulo: "Por monto", Tipo: dominio.OfertaMonto, Vigente: true,
		DescuentoPB: dinero.PuntosBasicos(pb), MontoMinimoCentavos: dinero.Centavos(min),
		VigenciaDesde: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}
}

// mt5 es la de los CP: 5 % desde $30.000.
func mt5() dominio.OfertaTicket { return mtOferta(1, 500, 3_000_000) }

func mtLista(o ...dominio.OfertaTicket) []dominio.OfertaTicket { return o }

// marcado deja el renglón como participante de esas ofertas por monto.
func marcado(l dominio.ItemVenta, ids ...int64) dominio.ItemVenta {
	if len(ids) == 0 {
		ids = []int64{1}
	}
	l.MontoOfertas = dominio.MarcarMonto(ids...)
	return l
}

func mtProd(id, precio int64, ofertas ...int64) dominio.ProductoTicket {
	p := prod(id, precio)
	p.CostoCentavos, p.CostoReal, p.MontoOfertas = dinero.Centavos(precio/2), true, dominio.MarcarMonto(ofertas...)
	return p
}

func conPrecioOferta(l dominio.ItemVenta, tipo dominio.TipoOferta) dominio.ItemVenta {
	l.OfertaTipo = tipo
	return l
}

func mtQuiero(t *testing.T, v *dominio.Venta, ofertaID, importe, totalFinal int64) {
	t.Helper()
	var suma int64
	for _, a := range ofAjustes(v, ofertaID) {
		suma += int64(a.ImporteCentavos)
	}
	if suma != importe {
		t.Fatalf("descuento por monto %d; quiero %d (líneas %+v)", suma, importe, v.Items)
	}
	total(t, v, totalFinal)
}

func mtAjustar(t *testing.T, v *dominio.Venta, tipo dominio.TipoAjuste, modo dominio.ModoAjuste, valor int64, linea *int64) dominio.ItemVenta {
	t.Helper()
	it, err := v.AgregarAjuste(dominio.PedidoAjuste{Tipo: tipo, Modo: modo, Valor: valor, ItemID: linea}, ofAhora, mt5())
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func mtItem(t *testing.T, v *dominio.Venta, id int64) dominio.ItemVenta {
	t.Helper()
	i := slices.IndexFunc(v.Items, func(it dominio.ItemVenta) bool { return it.ID == id })
	if i < 0 {
		t.Fatalf("no está el renglón %d", id)
	}
	return v.Items[i]
}

func mtPausado(t *testing.T, v *dominio.Venta, id, valor int64) {
	t.Helper()
	it := mtItem(t, v, id)
	if !it.EnPausa || it.CantidadMilesimas != 0 || it.ImporteCentavos != 0 || int64(it.PrecioUnitarioCentavos) != -valor {
		t.Fatalf("en pausa por %d; es %+v", valor, it)
	}
}

func mtActivo(t *testing.T, v *dominio.Venta, id, valor int64) {
	t.Helper()
	it := mtItem(t, v, id)
	if it.EnPausa || it.CantidadMilesimas != 1000 || int64(it.ImporteCentavos) != -valor {
		t.Fatalf("activo por %d; es %+v", valor, it)
	}
}

// ticketCP136: $32.000 con $12.000 en oferta, $5.000 que no participa y $15.000 que participa.
func ticketCP136(t *testing.T) *dominio.Venta {
	of := int64(9)
	return ofVenta(t,
		conPrecioOferta(marcado(ofLinea(1, mtA, &of, 1, 1_200_000)), dominio.OfertaPrecio),
		ofLinea(2, mtC, nil, 1, 500_000),
		marcado(ofLinea(3, mtB, nil, 1, 1_500_000)))
}

// RN-18, CP-136: $750 solo sobre los $15.000 que participan.
func TestMonto_CP136(t *testing.T) {
	v := ticketCP136(t)
	cambios, err := v.AplicarOfertas(mtLista(mt5()), ofAhora)
	if err != nil {
		t.Fatal(err)
	}
	if len(cambios) != 1 {
		t.Fatalf("cambios %+v", cambios)
	}
	mtQuiero(t, v, 1, -75_000, 3_125_000)
	controlarAjustes(t, v, 1, map[int64]int64{3: -75_000})
	a := ofAjustes(v, 1)[0]
	if a.OfertaTipo != dominio.OfertaMonto || a.MontoMinimoCentavos != 3_000_000 || a.MontoDescuentoPB != 500 || a.EnPausa {
		t.Errorf("el ajuste lleva la regla: %+v", a)
	}
	if mtItem(t, v, 3).TieneAjuste {
		t.Error("el descuento por monto no marca la línea con ajuste")
	}
	d := v.DescuentoMonto()
	if d == nil || *d != (dominio.DescuentoMonto{OfertaID: 1, DescuentoPB: 500, MontoMinimoCentavos: 3_000_000,
		BaseCentavos: 1_500_000, ImporteCentavos: -75_000}) {
		t.Errorf("descuento %+v", d)
	}
	cambios, err = v.AplicarOfertas(mtLista(mt5()), ofAhora)
	ofSinCambios(t, cambios, err)
	cambios, err = v.AplicarMonto(mtLista(mt5()), ofAhora)
	ofSinCambios(t, cambios, err)
}

// RN-18: el ticket de la lámina: $1.147,50 sobre $22.950 y se cobra $30.202,50; en el ticket, un solo renglón.
func TestMonto_TicketDeLaLamina_RN18(t *testing.T) {
	queso := marcado(ofPesable(2, mtB, nil, 1500, 630_000)) // $9.450
	dosPor := ofLleva(9, mtC, 2, 700_000)
	of := int64(9)
	v := ofVenta(t,
		marcado(ofLinea(1, mtA, nil, 2, 450_000)),
		queso,
		marcado(ofLinea(3, 703, nil, 3, 150_000)),
		conPrecioOferta(marcado(ofLinea(4, mtC, &of, 2, 400_000)), dominio.OfertaCantidad),
		ofLinea(5, 704, nil, 1, 140_000))
	ofertas := mtLista(mt5(), dosPor)
	aplicar(t, v, ofertas)
	mtQuiero(t, v, 1, -114_750, 3_020_250)
	controlarAjustes(t, v, 1, map[int64]int64{1: -45_000, 2: -47_250, 3: -22_500})
	if d := v.DescuentoMonto(); d == nil || d.BaseCentavos != 2_295_000 {
		t.Fatalf("descuento %+v", d)
	}

	renglones, ajustes := dominio.RenglonesConOfertas(v.Items)
	if len(ajustes) != 0 || len(renglones) != 5 {
		t.Fatalf("renglones %+v, ajustes %+v", renglones, ajustes)
	}
	var deMonto []dominio.OfertaRenglon
	for _, r := range renglones {
		for _, o := range r.Ofertas {
			if o.ImporteCentavos == -114_750 {
				deMonto = append(deMonto, o)
			}
		}
	}
	ultimas := renglones[4].Ofertas
	quiero := dominio.OfertaRenglon{Descripcion: "Descuento 5 % por llevar $30.000 o más, sobre $22.950", ImporteCentavos: -114_750}
	if len(deMonto) != 1 || len(ultimas) == 0 || ultimas[len(ultimas)-1] != quiero {
		t.Fatalf("último %+v; quiero %+v", ultimas, quiero)
	}
	for _, r := range renglones[:4] {
		for _, o := range r.Ofertas {
			if o.Descripcion != "Oferta: Lleva" {
				t.Errorf("el descuento por monto no va debajo de cada línea: %+v", r.Ofertas)
			}
		}
	}
}

// RN-18: el monto es «igual o superior»; un centavo menos no alcanza, y el descuento cae solo.
func TestMonto_BaseJustaYUnCentavoMenos_RN18(t *testing.T) {
	for precio, descuento := range map[int64]int64{2_999_999: 0, 3_000_000: 150_000, 3_000_001: 150_000} {
		v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, precio)))
		aplicar(t, v, mtLista(mt5()))
		mtQuiero(t, v, 1, -descuento, precio-descuento)
		if (v.DescuentoMonto() == nil) != (descuento == 0) {
			t.Errorf("base %d: %+v", precio, v.DescuentoMonto())
		}
	}
	v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 2_000_000)), marcado(ofLinea(2, mtB, nil, 1, 1_000_000)))
	aplicar(t, v, mtLista(mt5()))
	mtQuiero(t, v, 1, -150_000, 2_850_000)
	if _, err := v.QuitarItem(2); err != nil {
		t.Fatal(err)
	}
	aplicar(t, v, mtLista(mt5()))
	mtQuiero(t, v, 1, 0, 2_000_000)
}

// RN-18: la base se mide después de las otras ofertas y de los descuentos por renglón.
func TestMonto_OtraOfertaOUnDescuentoDeRenglonBajanLaBase_RN18(t *testing.T) {
	t.Run("otra oferta", func(t *testing.T) {
		of := int64(9) // el renglón 2 se cargó con el «2 por» puesto
		v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 2_500_000)), ofLinea(2, mtC, &of, 2, 300_000))
		aplicar(t, v, mtLista(mt5()))
		mtQuiero(t, v, 1, -125_000, 2_975_000) // base $31.000
		aplicar(t, v, mtLista(mt5(), ofLleva(9, mtC, 2, 450_000)))
		mtQuiero(t, v, 1, 0, 2_950_000) // base $29.500
	})
	t.Run("descuento a mano de un renglón que no recibe", func(t *testing.T) {
		v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 2_900_000)), ofLinea(2, mtC, nil, 1, 300_000))
		aplicar(t, v, mtLista(mt5()))
		mtQuiero(t, v, 1, -145_000, 3_055_000)
		dos := int64(2)
		mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoImporte, 200_000, &dos) // base justa: $30.000
		mtQuiero(t, v, 1, -145_000, 2_855_000)
	})
}

// RN-31: renglones que suman para llegar al monto pero no reciben descuento.
func TestMonto_RenglonesQueNoReciben_RN31(t *testing.T) {
	const grande = 3_000_000 // el renglón 1 ($30.000) asegura la base y recibe $1.500
	otra := int64(9)
	dosPor := ofLleva(9, mtC, 2, 150_000)
	cruzada := ofCruzada(9, 30_000, 0)
	pesableImporte := ofPesable(2, mtC, nil, 200, 1_000_000)
	pesableImporte.PorImporte = true
	generico := ofLinea(2, mtC, nil, 1, 100_000)
	generico.Tipo = dominio.ItemGenerico
	pack := ofLinea(2, mtC, nil, 1, 500_000)
	pack.UnidadesPorPack = 6
	casos := []struct {
		nombre  string
		lineas  []dominio.ItemVenta
		ofertas []dominio.OfertaTicket
		recibe  []int64
	}{
		{"precio de oferta en el renglón", []dominio.ItemVenta{conPrecioOferta(marcado(ofLinea(2, mtC, &otra, 1, 100_000)), dominio.OfertaPrecio)}, nil, []int64{1}},
		{"«2 por» sin completar: recibe", []dominio.ItemVenta{conPrecioOferta(marcado(ofLinea(2, mtC, &otra, 1, 100_000)), dominio.OfertaCantidad)}, mtLista(dosPor), []int64{1, 2}},
		{"«2 por» completo", []dominio.ItemVenta{conPrecioOferta(marcado(ofLinea(2, mtC, &otra, 2, 100_000)), dominio.OfertaCantidad)}, mtLista(dosPor), []int64{1}},
		{"«2 por» con una suelta: tampoco (D4)", []dominio.ItemVenta{conPrecioOferta(marcado(ofLinea(2, mtC, &otra, 3, 100_000)), dominio.OfertaCantidad)}, mtLista(dosPor), []int64{1}},
		{"cruzada aplicada: ni disparador ni complemento (D4)", []dominio.ItemVenta{marcado(ofLinea(2, ofPan, nil, 1, 100_000)), marcado(ofLinea(3, ofQueso, nil, 1, 120_000))}, mtLista(cruzada), []int64{1}},
		{"disparador de una cruzada que no descuenta: recibe", []dominio.ItemVenta{marcado(ofLinea(2, ofPan, nil, 1, 100_000))}, mtLista(cruzada), []int64{1, 2}},
		{"pack", []dominio.ItemVenta{pack}, nil, []int64{1}},
		{"importe libre", []dominio.ItemVenta{generico}, nil, []int64{1}},
		{"etiqueta con importe o importe tecleado (D1)", []dominio.ItemVenta{pesableImporte}, nil, []int64{1}},
		{"sin marca: sin costo, no participa o cargado antes de «Sumarlo» (D5)", []dominio.ItemVenta{ofLinea(2, mtC, nil, 1, 100_000)}, nil, []int64{1}},
		{"marcado solo para otra oferta por monto", []dominio.ItemVenta{marcado(ofLinea(2, mtC, nil, 1, 100_000), 2)}, nil, []int64{1}},
		{"seña y envase", []dominio.ItemVenta{
			{ID: 2, Tipo: dominio.ItemSena, CantidadMilesimas: 1000, PrecioUnitarioCentavos: 100_000, ImporteCentavos: 100_000},
			{ID: 3, Tipo: dominio.ItemEnvase, CantidadMilesimas: 1000, PrecioUnitarioCentavos: 100_000, ImporteCentavos: 100_000}}, nil, []int64{1}},
		{"por gramos: recibe", []dominio.ItemVenta{marcado(ofPesable(2, mtC, nil, 500, 1_000_000))}, nil, []int64{1, 2}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := ofVenta(t, append([]dominio.ItemVenta{marcado(ofLinea(1, mtA, nil, 1, grande))}, c.lineas...)...)
			aplicar(t, v, append(mtLista(mt5()), c.ofertas...))
			got := slices.Sorted(maps.Keys(ajustesPorLinea(v, 1)))
			if !slices.Equal(got, c.recibe) {
				t.Fatalf("reciben %v; quiero %v (%+v)", got, c.recibe, v.Items)
			}
		})
	}
	t.Run("descuento propio", func(t *testing.T) {
		v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, grande)), marcado(ofLinea(2, mtB, nil, 1, 500_000)))
		dos := int64(2)
		mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoImporte, 100_000, &dos)
		controlarAjustes(t, v, 1, map[int64]int64{1: -150_000})
		total(t, v, 3_250_000)
	})
}

// RN-31: la participación se fija al cargar y viaja en el renglón.
func TestMonto_LaMarcaSeFijaAlCargar_RN31(t *testing.T) {
	ofertas := mtLista(mt5())
	t.Run("se agrupa y el descuento es por unidad", func(t *testing.T) {
		v := ofVenta(t)
		escanear(t, v, mtProd(mtA, 2_000_000, 1), 1, ofertas)
		escanear(t, v, mtProd(mtA, 2_000_000, 1), 1, ofertas)
		if len(v.Items) < 2 || v.Items[0].CantidadMilesimas != 2000 || v.Items[0].MontoOfertas != dominio.MarcarMonto(1) {
			t.Fatalf("líneas %+v", v.Items)
		}
		mtQuiero(t, v, 1, -200_000, 3_800_000)
		if _, err := v.SuprimirItem(1); err != nil {
			t.Fatal(err)
		}
		aplicar(t, v, ofertas)
		mtQuiero(t, v, 1, 0, 2_000_000)
	})
	t.Run("el que salió va en otro renglón y no recibe", func(t *testing.T) {
		v := ofVenta(t)
		escanear(t, v, mtProd(mtA, 2_000_000, 1), 1, ofertas)
		escanear(t, v, mtProd(mtA, 2_000_000), 1, ofertas)
		controlarAjustes(t, v, 1, map[int64]int64{1: -100_000}) // el cargado antes de salir sí, aunque llegue después
		total(t, v, 3_900_000)
		if v.Items[0].CantidadMilesimas != 1000 {
			t.Fatalf("no se tenía que agrupar: %+v", v.Items)
		}
	})
	t.Run("después de «Sumarlo», el de antes sigue sin recibir (D5)", func(t *testing.T) {
		v := ofVenta(t)
		escanear(t, v, mtProd(mtA, 2_000_000), 1, ofertas)
		escanear(t, v, mtProd(mtA, 2_000_000, 1), 1, ofertas)
		controlarAjustes(t, v, 1, map[int64]int64{2: -100_000})
	})
	t.Run("por gramos se marca; por importe, no", func(t *testing.T) {
		p := jamonPesable()
		p.MontoOfertas = dominio.MarcarMonto(1)
		v := ofVenta(t)
		g, err := v.AgregarPesablePorGramos(p, 500, ofAhora)
		if err != nil {
			t.Fatal(err)
		}
		i, err := v.AgregarPesablePorImporte(p, 200_000, ofAhora)
		if err != nil {
			t.Fatal(err)
		}
		if g.MontoOfertas != dominio.MarcarMonto(1) || i.MontoOfertas != "" {
			t.Errorf("gramos %q, importe %q", g.MontoOfertas, i.MontoOfertas)
		}
	})
	t.Run("pack, sin costo y genérico no se marcan", func(t *testing.T) {
		pack := mtProd(mtA, 100_000, 1)
		pack.UnidadesPorPack, pack.PrecioPackCentavos = 6, ptrCentavos(500_000)
		sinCosto := mtProd(mtB, 100_000, 1)
		sinCosto.CostoReal = false
		pan := panGenerico()
		pan.MontoOfertas = dominio.MarcarMonto(1)
		v := ofVenta(t)
		for _, p := range []dominio.ProductoTicket{pack, sinCosto} {
			it, _, err := v.AgregarProducto(p, 1, true, ofAhora)
			if err != nil || it.MontoOfertas != "" {
				t.Errorf("%+v, %v", it, err)
			}
		}
		if it, err := v.AgregarGenerico(pan, 100_000, 1, ofAhora); err != nil || it.MontoOfertas != "" {
			t.Errorf("genérico %+v, %v", it, err)
		}
	})
}

// RN-18, RN-31: por unidad se trunca el descuento de una y se multiplica; por gramos, sobre el importe.
func TestMonto_Truncado_RN31(t *testing.T) {
	v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 3, 10_009)), marcado(ofPesable(2, mtB, nil, 333, 1_000_900)),
		marcado(ofLinea(3, 703, nil, 1, 3_000_000)))
	aplicar(t, v, mtLista(mt5()))
	// 3 × trunc(500,45) = 1.500 (sobre el importe daría 1.501); 333.300 × 5 % = 16.665.
	controlarAjustes(t, v, 1, map[int64]int64{1: -1_500, 2: -16_665, 3: -150_000})
}

// RN-18: con dos montos vale el que más descuenta; en un empate, el más reciente. Nunca los dos.
func TestMonto_DosMontos_RN18(t *testing.T) {
	ofertas := mtLista(mt5(), mtOferta(2, 800, 5_000_000))
	for unidades, quiero := range map[int64]struct{ oferta, descuento int64 }{4: {1, 200_000}, 6: {2, 480_000}} {
		v := ofVenta(t, marcado(ofLinea(1, mtA, nil, unidades, 1_000_000), 1, 2))
		aplicar(t, v, ofertas)
		mtQuiero(t, v, quiero.oferta, -quiero.descuento, unidades*1_000_000-quiero.descuento)
		if d := v.DescuentoMonto(); d == nil || d.OfertaID != quiero.oferta || len(ofAjustes(v, 3-quiero.oferta)) != 0 {
			t.Errorf("%d unidades: %+v", unidades, d)
		}
	}
	nueva := mtOferta(2, 500, 3_000_000)
	nueva.VigenciaDesde = nueva.VigenciaDesde.Add(time.Hour)
	for _, orden := range [][]dominio.OfertaTicket{{mt5(), nueva}, {nueva, mt5()}} {
		v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 3_000_000), 1, 2))
		aplicar(t, v, orden)
		mtQuiero(t, v, 2, -150_000, 2_850_000)
		if len(ofAjustes(v, 1)) != 0 {
			t.Error("quedaron los dos")
		}
	}
}

// RN-18, CP-137: uno solo, el que más le conviene al cliente.
func TestMonto_DescuentoAMano_CP137(t *testing.T) {
	casos := []struct {
		nombre        string
		manos         []int64
		ganaMano      bool
		totalFinal    int64
		descuentoAuto int64
	}{
		{"$1.000 le gana", []int64{100_000}, true, 3_100_000, 0},
		{"$500 no", []int64{50_000}, false, 3_125_000, -75_000},
		{"empate: el de monto", []int64{75_000}, false, 3_125_000, -75_000},
		{"un centavo más que el de monto", []int64{75_001}, true, 3_124_999, 0},
		{"dos de $500 suman y ganan", []int64{50_000, 50_000}, true, 3_100_000, 0},
		{"dos de $300 no", []int64{30_000, 30_000}, false, 3_125_000, -75_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := ticketCP136(t)
			aplicar(t, v, mtLista(mt5()))
			var ids []int64
			for _, m := range c.manos {
				ids = append(ids, mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoImporte, m, nil).ID)
			}
			mtQuiero(t, v, 1, c.descuentoAuto, c.totalFinal)
			for i, id := range ids {
				if c.ganaMano {
					mtActivo(t, v, id, c.manos[i])
				} else {
					mtPausado(t, v, id, c.manos[i])
				}
			}
			cambios, err := v.AplicarOfertas(mtLista(mt5()), ofAhora)
			ofSinCambios(t, cambios, err)
		})
	}
}

// RN-18: el porcentaje a mano se calcula sin el de monto; el recargo, sobre el total ya descontado.
func TestMonto_PorcentajeYRecargoAMano_RN18(t *testing.T) {
	t.Run("10 % son $3.200, no $3.125", func(t *testing.T) {
		v := ticketCP136(t)
		aplicar(t, v, mtLista(mt5()))
		it := mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoPorcentaje, 1000, nil)
		mtActivo(t, v, it.ID, 320_000)
		mtQuiero(t, v, 1, 0, 2_880_000)
	})
	t.Run("2 % queda en pausa por $640", func(t *testing.T) {
		v := ticketCP136(t)
		aplicar(t, v, mtLista(mt5()))
		it := mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoPorcentaje, 200, nil)
		mtPausado(t, v, it.ID, 64_000)
		mtQuiero(t, v, 1, -75_000, 3_125_000)
	})
	t.Run("recargo del 10 % sobre $31.250", func(t *testing.T) {
		v := ticketCP136(t)
		aplicar(t, v, mtLista(mt5()))
		it := mtAjustar(t, v, dominio.AjusteRecargo, dominio.ModoPorcentaje, 1000, nil)
		if it.ImporteCentavos != 312_500 {
			t.Fatalf("recargo %d", it.ImporteCentavos)
		}
		mtQuiero(t, v, 1, -75_000, 3_437_500)
	})
}

// RN-18: el descuento a mano en pausa vuelve cuando el de monto cae, se vuelve a pausar y se puede quitar.
func TestMonto_PausaVuelveYSeQuita_RN18(t *testing.T) {
	ticket := func(t *testing.T) (*dominio.Venta, int64) {
		v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 3_000_000)), ofLinea(2, mtC, nil, 1, 500_000))
		aplicar(t, v, mtLista(mt5()))
		id := mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoImporte, 100_000, nil).ID
		mtPausado(t, v, id, 100_000)
		return v, id
	}
	t.Run("cae el de monto y vuelve; con el renglón de nuevo, otra vez en pausa", func(t *testing.T) {
		v, id := ticket(t)
		huella := v.Huella()
		previos := slices.Clone(v.Items)
		if _, err := v.QuitarItem(1); err != nil {
			t.Fatal(err)
		}
		aplicar(t, v, mtLista(mt5()))
		mtActivo(t, v, id, 100_000)
		total(t, v, 400_000)
		if err := v.RestaurarItems(1, previos); err != nil {
			t.Fatal(err)
		}
		aplicar(t, v, mtLista(mt5()))
		mtPausado(t, v, id, 100_000)
		mtQuiero(t, v, 1, -150_000, 3_350_000)
		if v.Huella() != huella {
			t.Errorf("huella %q; quiero %q", v.Huella(), huella)
		}
	})
	t.Run("la huella distingue la pausa", func(t *testing.T) {
		v, id := ticket(t)
		con := v.Huella()
		v.Items[slices.IndexFunc(v.Items, func(it dominio.ItemVenta) bool { return it.ID == id })].EnPausa = false
		if v.Huella() == con {
			t.Error("la huella no cambió")
		}
	})
	t.Run("quitado en pausa no vuelve", func(t *testing.T) {
		v, id := ticket(t)
		if _, err := v.QuitarItem(id); err != nil {
			t.Fatal(err)
		}
		if it := mtItem(t, v, id); it.EnPausa || it.CantidadMilesimas != 0 {
			t.Fatalf("%+v", it)
		}
		if _, err := v.QuitarItem(1); err != nil {
			t.Fatal(err)
		}
		aplicar(t, v, mtLista(mt5()))
		total(t, v, 500_000)
	})
	t.Run("Supr también lo quita", func(t *testing.T) {
		v, id := ticket(t)
		if _, err := v.SuprimirItem(id); err != nil {
			t.Fatal(err)
		}
		if mtItem(t, v, id).EnPausa {
			t.Error("sigue en pausa")
		}
	})
	t.Run("sin productos se anula", func(t *testing.T) {
		v, id := ticket(t)
		for _, linea := range []int64{1, 2} {
			if _, err := v.QuitarItem(linea); err != nil {
				t.Fatal(err)
			}
		}
		aplicar(t, v, mtLista(mt5()))
		total(t, v, 0)
		if mtItem(t, v, id).EnPausa {
			t.Error("sigue en pausa")
		}
	})
}

// RN-18: si al volver el descuento a mano deja el ticket en $0 o menos, se rechaza y nada cambia.
func TestMonto_AlVolverDejaCero_RN18(t *testing.T) {
	v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 3_000_000)), ofLinea(2, mtC, nil, 1, 10_000))
	aplicar(t, v, mtLista(mt5()))
	mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoImporte, 50_000, nil)
	if _, err := v.QuitarItem(1); err != nil {
		t.Fatal(err)
	}
	antes := slices.Clone(v.Items)
	totalAntes := v.TotalFinalCentavos
	_, err := v.AplicarOfertas(mtLista(mt5()), ofAhora)
	var e *dominio.Error
	if !errors.As(err, &e) {
		t.Fatalf("err = %v; quiero datos inválidos", err)
	}
	if v.TotalFinalCentavos != totalAntes || len(v.Items) != len(antes) {
		t.Errorf("la venta cambió: %+v", v.Items)
	}
}

// RN-18, D2: un descuento a mano con el que el cliente pagaría más se rechaza; igual o menos, se acepta.
func TestMonto_RechazaSiPagariaMas_RN18(t *testing.T) {
	de := func(t *testing.T, precios ...int64) *dominio.Venta {
		var lineas []dominio.ItemVenta
		for i, p := range precios {
			lineas = append(lineas, marcado(ofLinea(int64(i+1), int64(mtA+i), nil, 1, p)))
		}
		v := ofVenta(t, lineas...)
		aplicar(t, v, mtLista(mt5()))
		return v
	}
	uno := int64(1)
	for nombre, c := range map[string]struct {
		precios  []int64
		valor    int64
		acepta   bool
		quedaria int64
	}{
		"pierde el monto":              {[]int64{3_000_000}, 10_000, false, 2_850_000},
		"el renglón deja de recibir":   {[]int64{2_000_000, 2_000_000}, 50_000, false, 3_800_000},
		"paga lo mismo":                {[]int64{2_000_000, 2_000_000}, 100_000, true, 3_800_000},
		"paga menos":                   {[]int64{2_000_000, 2_000_000}, 150_000, true, 3_750_000},
		"pierde el monto y paga menos": {[]int64{3_000_000}, 200_000, true, 2_800_000},
	} {
		t.Run(nombre, func(t *testing.T) {
			v := de(t, c.precios...)
			items := len(v.Items)
			_, err := v.AgregarAjuste(dominio.PedidoAjuste{Tipo: dominio.AjusteDescuento, Modo: dominio.ModoImporte,
				Valor: c.valor, ItemID: &uno}, ofAhora, mt5())
			if c.acepta {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				var e *dominio.Error
				if !errors.As(err, &e) || e.Mensaje != mtSeguro {
					t.Fatalf("err = %v; quiero %q", err, mtSeguro)
				}
				if len(v.Items) != items || v.Items[0].TieneAjuste {
					t.Errorf("la venta cambió: %+v", v.Items)
				}
			}
			total(t, v, c.quedaria)
		})
	}
}

// RN-18: con el cobro abierto el descuento queda fijo.
func TestMonto_CobroAbierto_RN18(t *testing.T) {
	v := ticketCP136(t)
	aplicar(t, v, mtLista(mt5()))
	v.Estado = dominio.VentaEsperandoPago
	if _, err := v.AplicarMonto(mtLista(mt5()), ofAhora); !errors.Is(err, dominio.ErrTransicionInvalida) {
		t.Fatalf("err = %v", err)
	}
	if _, err := v.AgregarRecargoCobro(100_000, 3, ofAhora); err != nil {
		t.Fatal(err)
	}
	mtQuiero(t, v, 1, -75_000, 3_225_000)
	if a := v.AvisoMonto(mtLista(mtOferta(2, 800, 3_300_000)), 9000, func(int64) bool { return true }); a != nil {
		t.Errorf("aviso con el cobro abierto: %+v", a)
	}
}

// RF-14, RN-18: terminada o apagada con el ticket abierto, lo que ya tenía descuento lo conserva mientras llegue.
func TestMonto_TerminadaConElTicketAbierto_RN18(t *testing.T) {
	terminada := mt5()
	terminada.Vigente = false
	ticket := func(t *testing.T) *dominio.Venta {
		v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 2_000_000)), marcado(ofLinea(2, mtB, nil, 1, 1_500_000)))
		aplicar(t, v, mtLista(mt5()))
		mtQuiero(t, v, 1, -175_000, 3_325_000)
		return v
	}
	t.Run("sigue y el nuevo no", func(t *testing.T) {
		v := ticket(t)
		cambios, err := v.AplicarOfertas(mtLista(terminada), ofAhora)
		ofSinCambios(t, cambios, err)
		escanear(t, v, mtProd(703, 1_000_000, 1), 1, mtLista(terminada))
		mtQuiero(t, v, 1, -175_000, 4_325_000)
	})
	t.Run("baja del monto y vuelve a subir", func(t *testing.T) {
		v := ticket(t)
		previos := slices.Clone(v.Items)
		if _, err := v.QuitarItem(2); err != nil {
			t.Fatal(err)
		}
		aplicar(t, v, mtLista(terminada))
		mtQuiero(t, v, 1, 0, 2_000_000)
		escanear(t, v, mtProd(703, 1_500_000, 1), 1, mtLista(terminada))
		mtQuiero(t, v, 1, -100_000, 3_400_000) // el renglón 1 lo recupera; el nuevo, no
		if err := v.RestaurarItems(2, previos); err != nil {
			t.Fatal(err)
		}
		aplicar(t, v, mtLista(terminada))
		controlarAjustes(t, v, 1, map[int64]int64{1: -100_000, 2: -75_000})
	})
	t.Run("nunca llegó antes de terminar: nada", func(t *testing.T) {
		v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 4, 1_000_000)))
		aplicar(t, v, mtLista(terminada))
		mtQuiero(t, v, 1, 0, 4_000_000)
	})
}

// RF-84: «Le faltan $X», desde el 90 % del monto.
func TestAvisoMonto_RF84(t *testing.T) {
	todas := func(int64) bool { return true }
	terminada := mt5()
	terminada.Vigente = false
	casos := []struct {
		nombre  string
		base    int64
		sinMark bool
		mano    int64
		ofertas []dominio.OfertaTicket
		pasa    func(int64) bool
		oferta  int64 // 0 = sin aviso
		falta   int64
		ahorro  int64
	}{
		{nombre: "le faltan $2.400", base: 2_760_000, ofertas: mtLista(mt5()), oferta: 1, falta: 240_000, ahorro: 138_000},
		{nombre: "justo el 90 %", base: 2_700_000, ofertas: mtLista(mt5()), oferta: 1, falta: 300_000, ahorro: 135_000},
		{nombre: "un centavo menos del 90 %", base: 2_699_999, ofertas: mtLista(mt5())},
		{nombre: "ya llegó", base: 3_000_000, ofertas: mtLista(mt5())},
		{nombre: "no descontaría nada", base: 2_900_000, sinMark: true, ofertas: mtLista(mt5())},
		{nombre: "el descuento a mano es mayor", base: 2_900_000, mano: 200_000, ofertas: mtLista(mt5())},
		{nombre: "el descuento a mano es menor", base: 2_900_000, mano: 50_000, ofertas: mtLista(mt5()), oferta: 1, falta: 100_000},
		{nombre: "«No, gracias»", base: 2_900_000, ofertas: mtLista(mt5()), pasa: func(int64) bool { return false }},
		{nombre: "oferta terminada", base: 2_900_000, ofertas: mtLista(terminada)},
		{nombre: "con dos, el que más ahorra", base: 2_800_000, ofertas: mtLista(mt5(), mtOferta(2, 1000, 3_100_000)), oferta: 2, falta: 300_000, ahorro: 280_000},
		{nombre: "con uno puesto avisa el mayor", base: 4_600_000, ofertas: mtLista(mt5(), mtOferta(2, 800, 5_000_000)), oferta: 2, falta: 400_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			l := ofLinea(1, mtA, nil, 1, c.base)
			if !c.sinMark {
				l = marcado(l, 1, 2)
			}
			v := ofVenta(t, l)
			aplicar(t, v, c.ofertas)
			if c.mano > 0 {
				mtAjustar(t, v, dominio.AjusteDescuento, dominio.ModoImporte, c.mano, nil)
			}
			pasa := c.pasa
			if pasa == nil {
				pasa = todas
			}
			n, antes := len(v.Items), v.TotalFinalCentavos
			a := v.AvisoMonto(c.ofertas, 9000, pasa)
			if len(v.Items) != n || v.TotalFinalCentavos != antes {
				t.Error("el aviso cambió el ticket")
			}
			if c.oferta == 0 {
				if a != nil {
					t.Fatalf("aviso %+v; quiero ninguno", a)
				}
				return
			}
			if a == nil || a.OfertaID != c.oferta || int64(a.FaltaCentavos) != c.falta || a.ComplementoProductoID != 0 || a.FaltaUna != nil {
				t.Fatalf("aviso %+v; quiero la %d, faltan %d", a, c.oferta, c.falta)
			}
			if c.ahorro != 0 && int64(a.DescuentoCentavos) != c.ahorro {
				t.Errorf("ahorro %d; quiero %d", a.DescuentoCentavos, c.ahorro)
			}
		})
	}
}

// RN-18, CP-145: los envases no suman para el monto.
func TestMonto_CP145(t *testing.T) {
	v := ofVenta(t, marcado(ofLinea(1, mtA, nil, 1, 2_000_000)))
	if _, err := v.AgregarSenaOEnvase(dominio.PedidoSenaEnvase{Tipo: dominio.ItemEnvase, MontoCentavos: 1_000_000}, ofAhora); err != nil {
		t.Fatal(err)
	}
	aplicar(t, v, mtLista(mt5()))
	mtQuiero(t, v, 1, 0, 3_000_000)
}

// Regla de no cambio: sin una MONTO que alcance, las demás ofertas dan lo mismo. Con una que alcanza, sus AJUSTE no
// cambian y el de monto no cae sobre una línea que ya tiene otro. La llama la prueba de todas las combinaciones.
func controlarMontoAlFinal(t *testing.T, caso int, ofertas []dominio.OfertaTicket, items []dominio.ItemVenta, sin *dominio.Venta) {
	t.Helper()
	const id = 99
	con := func(min int64, marcar bool) *dominio.Venta {
		copia := slices.Clone(items)
		if marcar {
			for i := range copia {
				copia[i] = marcado(copia[i], id)
			}
		}
		v := ofVenta(t, copia...)
		aplicar(t, v, append(slices.Clone(ofertas), mtOferta(id, 500, min)))
		return v
	}
	for _, v := range []*dominio.Venta{con(1_000_000_000, true), con(1, false)} {
		if v.TotalFinalCentavos != sin.TotalFinalCentavos || len(v.Items) != len(sin.Items) {
			t.Fatalf("caso %d: una oferta por monto que no alcanza cambió el ticket: %+v", caso, v.Items)
		}
	}
	v := con(1, true)
	for _, o := range ofertas {
		if !maps.Equal(ajustesPorLinea(v, o.ID), ajustesPorLinea(sin, o.ID)) {
			t.Fatalf("caso %d: el monto cambió los descuentos de la oferta %d", caso, o.ID)
		}
		for linea := range ajustesPorLinea(v, id) {
			if _, ya := ajustesPorLinea(v, o.ID)[linea]; ya {
				t.Fatalf("caso %d: la línea %d tiene dos ofertas", caso, linea)
			}
		}
	}
}

// RNF-01: un ticket enorme no se frena por sumar el descuento por monto.
func TestMonto_TicketEnormeEsRapido(t *testing.T) {
	var ofertas []dominio.OfertaTicket
	var items []dominio.ItemVenta
	for i := range int64(10) {
		a, b := otroProducto+i, otroProducto+(i+1)%10
		items = append(items, ofLinea(i+1, a, nil, 50, 100_000))
		combo := dominio.OfertaTicket{ID: 100 + i, Tipo: dominio.OfertaCombo, Vigente: true, PrecioCentavos: 170_000,
			Items: []dominio.ItemOfertaTicket{ofItem(a, dominio.RolItem, 1000, 0), ofItem(b, dominio.RolItem, 1000, 0)}}
		ofertas = append(ofertas, ofLleva(1+i, a, 3, 230_000), ofLleva(50+i, a, 2, 160_000), combo)
	}
	for i := range int64(60) {
		items = append(items, marcado(ofLinea(11+i, 2000+i, nil, 2, 100_000), 200))
	}
	sin := ofVenta(t, items...)
	v := ofVenta(t, items...)
	conMonto := append(slices.Clone(ofertas), mtOferta(200, 500, 3_000_000))
	mejorSin, mejor := time.Hour, time.Hour
	for range 5 { // intercalados: con la máquina cargada los dos se frenan igual
		antes := time.Now()
		aplicar(t, sin, ofertas)
		mejorSin = min(mejorSin, time.Since(antes))
		antes = time.Now()
		aplicar(t, v, conMonto)
		mejor = min(mejor, time.Since(antes))
	}
	t.Logf("sin el monto %s, con él %s", mejorSin, mejor)
	if v.TotalFinalCentavos != sin.TotalFinalCentavos-60*10_000 {
		t.Errorf("total %d; sin el monto %d", v.TotalFinalCentavos, sin.TotalFinalCentavos)
	}
	if mejor > 100*time.Millisecond && mejor > 2*mejorSin {
		t.Errorf("tardó %s (sin el monto, %s)", mejor, mejorSin)
	}
}
