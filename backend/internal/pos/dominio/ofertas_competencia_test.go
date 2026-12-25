package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

func ofPrecio(id, prod, precio int64) dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: id, Titulo: "Yogur barato", Tipo: dominio.OfertaPrecio, Vigente: true,
		PrecioCentavos: dinero.Centavos(precio), Items: []dominio.ItemOfertaTicket{ofItem(prod, dominio.RolItem, 1000, 200_000)}}
}

func descuentoDe(v *dominio.Venta, oferta int64) (total int64) {
	for _, a := range ofAjustes(v, oferta) {
		total += int64(a.ImporteCentavos)
	}
	return -total
}

// RF-14, RN-08, RN-18: ofertas que se pisan; gana la que más descuenta, sin acumular y con reparto exacto.
func TestAplicarOfertas_SePisan(t *testing.T) {
	// «2 yogures a $3.500» (ahorra 500) contra yogur a $1.800 (ahorra 200 cada uno).
	cantidad := ofYogures(1, 350_000)
	cantidad.Vigente = true
	casos := []struct {
		nombre   string
		lineas   []int64 // unidades por línea, a $2.000
		precio   int64
		porPrec  int64
		porCant  int64
		totalFin int64
	}{
		{"una unidad: solo alcanza el precio", []int64{1}, 180_000, 20_000, 0, 180_000},
		{"dos: conviene 2 x", []int64{2}, 180_000, 0, 50_000, 350_000},
		{"tres: 2 x y la tercera a precio de oferta", []int64{3}, 180_000, 20_000, 50_000, 530_000},
		{"dos líneas de una", []int64{1, 1}, 180_000, 0, 50_000, 350_000},
		{"el precio conviene más que el 2 x", []int64{4}, 150_000, 200_000, 0, 600_000},
		{"cinco: dos juegos y una suelta", []int64{2, 3}, 180_000, 20_000, 100_000, 880_000},
		{"empate: gana la más reciente y nunca las dos", []int64{2}, 175_000, 0, 50_000, 350_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var items []dominio.ItemVenta
			for i, n := range c.lineas {
				items = append(items, ofLinea(int64(i+1), ofYogur, nil, n, 200_000))
			}
			v := ofVenta(t, items...)
			precio := ofPrecio(2, ofYogur, c.precio)
			cant := cantidad
			cant.ID = 3 // más reciente por ID
			ofertas := []dominio.OfertaTicket{precio, cant}
			if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil {
				t.Fatal(err)
			}
			if p, q := descuentoDe(v, 2), descuentoDe(v, 3); p != c.porPrec || q != c.porCant || int64(v.TotalFinalCentavos) != c.totalFin {
				t.Fatalf("precio %d, cantidad %d, total %d; quiero %d, %d, %d", p, q, v.TotalFinalCentavos, c.porPrec, c.porCant, c.totalFin)
			}
			cambios, err := v.AplicarOfertas(ofertas, ofAhora) // idempotente
			ofSinCambios(t, cambios, err)
		})
	}
}

// RF-14: el producto disputado entra sin oferta puesta; al terminar la otra, la que quedó sigue aplicando.
func TestOfertasQueSePisan_LineaLibre(t *testing.T) {
	precio, cant := ofPrecio(2, ofYogur, 180_000), ofYogures(3, 350_000)
	cant.Vigente = true
	p := dominio.ProductoTicket{ProductoID: ofYogur, Nombre: "Yogur", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(200_000), UnidadesPorPack: 1}
	if po := p.ConOferta([]dominio.OfertaTicket{precio, cant}); po.OfertaID != nil || *po.PrecioVentaCentavos != 200_000 {
		t.Fatalf("disputado: oferta %v a %d; quiero sin oferta y a precio normal", po.OfertaID, *po.PrecioVentaCentavos)
	}
	v := ofVenta(t, ofLinea(1, ofYogur, nil, 1, 200_000))
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{precio, cant}, ofAhora); err != nil || descuentoDe(v, 2) != 20_000 {
		t.Fatalf("con las dos: %d, %v", descuentoDe(v, 2), err)
	}
	precio.Vigente = false
	cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{precio}, ofAhora)
	ofSinCambios(t, cambios, err)
}

// RF-14, RN-18: cruzada contra precio sobre el mismo complemento, sin acumular.
func TestAplicarOfertas_CruzadaSePisaConPrecio(t *testing.T) {
	cruz := ofCruzada(9, 30_000, 0) // pan $1.000 dispara; 100 g de queso con $300 menos
	queso := dominio.OfertaTicket{ID: 10, Titulo: "Pan en oferta", Tipo: dominio.OfertaPrecio, Vigente: true, PrecioCentavos: 80_000,
		Items: []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolItem, 1000, 100_000)}}
	v := ofVenta(t, ofLinea(1, ofPan, nil, 1, 100_000), ofPesable(2, ofQueso, nil, 100, 1_200_000))
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{cruz, queso}, ofAhora); err != nil {
		t.Fatal(err)
	}
	// El pan alcanza para una sola de las dos: la cruzada ahorra 300 y el precio 200.
	if descuentoDe(v, 9) != 30_000 || descuentoDe(v, 10) != 0 || v.TotalFinalCentavos != 190_000 {
		t.Fatalf("cruzada %d, precio %d, total %d", descuentoDe(v, 9), descuentoDe(v, 10), v.TotalFinalCentavos)
	}
}

// RN-08: combo que se pisa con un 2 x, el prorrateo suma exacto al centavo.
func TestAplicarOfertas_ComboSePisaProrratea(t *testing.T) {
	combo := ofCombo() // 1 fideo + 1 salsa a $3.000,01 (normal $3.300)
	combo.Vigente = true
	fideos := dominio.OfertaTicket{ID: 20, Titulo: "Fideos", Tipo: dominio.OfertaPrecio, Vigente: true, PrecioCentavos: 170_000,
		Items: []dominio.ItemOfertaTicket{ofItem(ofFideo, dominio.RolItem, 1000, 180_000)}}
	v := ofVenta(t, ofLinea(1, ofFideo, nil, 1, 180_000), ofLinea(2, ofSalsa, ptrID(8), 1, 150_000))
	if _, err := v.AplicarOfertas([]dominio.OfertaTicket{combo, fideos}, ofAhora); err != nil {
		t.Fatal(err)
	}
	if descuentoDe(v, 8) != 29_999 || descuentoDe(v, 20) != 0 || v.TotalFinalCentavos != 300_001 {
		t.Fatalf("combo %d, precio %d, total %d", descuentoDe(v, 8), descuentoDe(v, 20), v.TotalFinalCentavos)
	}
}

// RF-14, RN-18: con más ofertas de las que se comparan, ninguna deja de aplicarse si es la que conviene.
func TestAplicarOfertas_MuchasSePisan(t *testing.T) {
	combo := func(id, a, b int64) dominio.OfertaTicket {
		return dominio.OfertaTicket{ID: id, Titulo: "Combo", Tipo: dominio.OfertaCombo, Vigente: true, PrecioCentavos: 190_000,
			Items: []dominio.ItemOfertaTicket{ofItem(a, dominio.RolItem, 1000, 100_000), ofItem(b, dominio.RolItem, 1000, 100_000)}}
	}
	// Ocho ofertas más nuevas que «Pan a $800»: con el mismo pan, o encadenadas por otros productos.
	var mismoPan, cadena []dominio.OfertaTicket
	var pan1, todos2 []dominio.ItemVenta
	pan1 = append(pan1, ofLinea(1, ofPan, nil, 1, 100_000))
	todos2 = append(todos2, ofLinea(1, ofPan, nil, 2, 100_000))
	anterior := int64(ofPan)
	for i := range int64(8) {
		otro := 500 + i
		mismoPan = append(mismoPan, combo(10+i, ofPan, otro))
		cadena = append(cadena, combo(10+i, anterior, otro))
		anterior = otro
		pan1 = append(pan1, ofLinea(2+i, otro, nil, 1, 100_000))
		todos2 = append(todos2, ofLinea(2+i, otro, nil, 2, 100_000))
	}
	pan := ofPrecio(1, ofPan, 80_000)
	casos := []struct {
		nombre    string
		ofertas   []dominio.OfertaTicket
		items     []dominio.ItemVenta
		porPan    int64
		descuento int64
	}{
		{"un pan solo, ocho con el mismo pan", append(mismoPan, pan), pan1[:1], 20_000, 20_000},
		{"un pan solo, ocho encadenadas", append(cadena, pan), pan1[:1], 20_000, 20_000},
		{"las ocho se cumplen y conviene la más vieja", append(mismoPan, pan), pan1, 20_000, 20_000},
		{"las ocho entran juntas", cadena, todos2, 0, 80_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := ofVenta(t, slices.Clone(c.items)...)
			normal := int64(v.TotalFinalCentavos)
			if _, err := v.AplicarOfertas(c.ofertas, ofAhora); err != nil {
				t.Fatal(err)
			}
			if p, d := descuentoDe(v, 1), normal-int64(v.TotalFinalCentavos); p != c.porPan || d != c.descuento {
				t.Fatalf("el pan descuenta %d y el ticket %d; quiero %d y %d", p, d, c.porPan, c.descuento)
			}
			cambios, err := v.AplicarOfertas(c.ofertas, ofAhora) // idempotente
			ofSinCambios(t, cambios, err)
		})
	}
}
