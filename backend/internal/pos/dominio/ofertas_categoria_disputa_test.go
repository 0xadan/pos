// RF-14, RN-18, CP-147 (T-NUE-159): la categoría compite con las demás ofertas; cada unidad va en una sola, la que más
// conviene, y no une en un solo grupo de disputa a las que no comparten productos.
package dominio_test

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RN-18, CP-147: el disparador de una cruzada aplicada no recibe el porcentaje.
func TestCategoria_Cruzada_CP147(t *testing.T) {
	cat := ofCategoria(7, 1000, enCategoria(ofPan, 100_000))
	cruzada := ofCruzada(5, 30_000, 0)
	pan := prod(ofPan, 100_000)
	agregarQueso := func(t *testing.T, v *dominio.Venta, ofertas []dominio.OfertaTicket) {
		t.Helper()
		if _, err := v.AgregarPesablePorGramos(queso(1_200_000).ConOfertaPorKilo(ofertas, false), 100, ofAhora); err != nil {
			t.Fatal(err)
		}
		aplicar(t, v, ofertas)
	}
	ofertas := []dominio.OfertaTicket{cat, cruzada}

	t.Run("sin complemento lo lleva y lo pierde al aplicarse la cruzada", func(t *testing.T) {
		v := ofVenta(t)
		escanear(t, v, pan, 1, ofertas)
		total(t, v, 90_000)
		agregarQueso(t, v, ofertas)
		total(t, v, 190_000)
		if descuentoDe(v, 7) != 0 || descuentoDe(v, 5) != 30_000 {
			t.Fatalf("líneas %+v", v.Items)
		}
	})
	t.Run("si la cruzada conviene menos, va el porcentaje", func(t *testing.T) {
		chica := []dominio.OfertaTicket{cat, ofCruzada(5, 5_000, 0)}
		v := ofVenta(t)
		escanear(t, v, pan, 1, chica)
		agregarQueso(t, v, chica)
		total(t, v, 210_000)
		if descuentoDe(v, 7) != 10_000 || descuentoDe(v, 5) != 0 {
			t.Fatalf("líneas %+v", v.Items)
		}
	})
	t.Run("el pan que sobra del juego sí lo lleva", func(t *testing.T) {
		v := ofVenta(t)
		escanear(t, v, pan, 2, ofertas)
		total(t, v, 180_000)
		agregarQueso(t, v, ofertas)
		total(t, v, 280_000)
		if descuentoDe(v, 7) != 10_000 || descuentoDe(v, 5) != 30_000 {
			t.Fatalf("líneas %+v", v.Items)
		}
	})
}

// RN-18: contra precio, por cantidad, escalera, combo y otra categoría gana lo que más le conviene al cliente.
func TestCategoria_Compite_RN18(t *testing.T) {
	yog := func(pb int64) dominio.OfertaTicket { return ofCategoria(7, pb, enCategoria(ofYogur, 200_000)) }
	vig := func(o dominio.OfertaTicket) []dominio.OfertaTicket {
		return []dominio.OfertaTicket{yog(1000), vigente(o)}
	}
	casos := []struct {
		nombre  string
		ofertas []dominio.OfertaTicket
		n       int64
		quiero  int64
	}{
		{"precio mejor que el 10 %", vig(ofPrecio(2, ofYogur, 170_000)), 1, 170_000},
		{"precio peor que el 10 %", vig(ofPrecio(2, ofYogur, 190_000)), 1, 180_000},
		{"precio peor, dos unidades", vig(ofPrecio(2, ofYogur, 190_000)), 2, 360_000},
		{"por cantidad y la que sobra con el 10 %", vig(ofYogures(1, 350_000)), 3, 530_000},
		{"escalera: una sola va con el 10 %", vig(ofEscalera(4)), 1, 180_000},
		{"escalera: con dos gana la escalera", vig(ofEscalera(4)), 2, 350_000},
		{"escalera: tres", vig(ofEscalera(4)), 3, 495_000},
		{"dos categorías: la mayor, sin sumarse", []dominio.OfertaTicket{yog(1000), ofCategoria(8, 1500, enCategoria(ofYogur, 200_000))}, 2, 340_000},
		{"dos categorías iguales: una sola", []dominio.OfertaTicket{yog(1000), ofCategoria(8, 1000, enCategoria(ofYogur, 200_000))}, 2, 360_000},
		{"fuera de la categoría: queda la de precio", []dominio.OfertaTicket{ofCategoria(7, 1000, fuera(enCategoria(ofYogur, 200_000))), vigente(ofPrecio(2, ofYogur, 190_000))}, 1, 190_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := ofVenta(t)
			escanear(t, v, yogur(), c.n, c.ofertas)
			total(t, v, c.quiero)
			cambios, err := v.AplicarOfertas(c.ofertas, ofAhora)
			ofSinCambios(t, cambios, err)
		})
	}
}

// RN-18: combo de fideos y salsa ($3.000,01; ahorra $299,99).
func TestCategoria_Combo_RN18(t *testing.T) {
	fideo, salsa := enCategoria(ofFideo, 180_000), enCategoria(ofSalsa, 150_000)
	casos := []struct {
		nombre         string
		items          []dominio.ItemOfertaTicket
		fideos, quiero int64
	}{
		{"el 10 % en los dos conviene más", []dominio.ItemOfertaTicket{fideo, salsa}, 1, 297_000},
		{"solo en fideos: va el combo", []dominio.ItemOfertaTicket{fideo}, 1, 300_001},
		{"combo y el fideo que sobra con el 10 %", []dominio.ItemOfertaTicket{fideo}, 2, 462_001},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ofertas := []dominio.OfertaTicket{ofCategoria(7, 1000, c.items...), vigente(ofCombo())}
			v := ofVenta(t)
			escanear(t, v, prod(ofFideo, 180_000), c.fideos, ofertas)
			escanear(t, v, prod(ofSalsa, 150_000), 1, ofertas)
			total(t, v, c.quiero)
		})
	}
}

// RF-14, RN-18: lo mismo que la mejor de todas las combinaciones, con una o dos categorías entre las demás ofertas.
func TestCategoria_IgualQueTodasLasCombinaciones(t *testing.T) {
	azar := rand.New(rand.NewPCG(20261231, 159))
	for caso := range 3000 {
		precio, libres := map[int64]int64{}, map[int64]int64{}
		for p := int64(otroProducto); p < otroProducto+3; p++ {
			precio[p] = (5 + azar.Int64N(26)) * 10_000
		}
		rebaja := func(normal int64) int64 { return normal * (55 + azar.Int64N(41)) / 100 }
		var ofertas []dominio.OfertaTicket
		for id := int64(1); id <= 1+azar.Int64N(3); id++ {
			a := otroProducto + azar.Int64N(3)
			b := otroProducto + (a-otroProducto+1+azar.Int64N(2))%3
			o := dominio.OfertaTicket{ID: id, Vigente: true}
			switch azar.IntN(4) {
			case 0:
				o = ofPrecio(id, a, rebaja(precio[a]))
			case 1:
				o.Tipo, o.PrecioCentavos = dominio.OfertaCombo, dinero.Centavos(rebaja(precio[a]+precio[b]))
				o.Items = []dominio.ItemOfertaTicket{ofItem(a, dominio.RolItem, 1000, 0), ofItem(b, dominio.RolItem, 1000, 0)}
			case 2:
				o.Tipo, o.DescuentoCentavos = dominio.OfertaCruzada, dinero.Centavos(precio[b]-rebaja(precio[b]))
				o.Items = []dominio.ItemOfertaTicket{ofItem(a, dominio.RolDisparador, 1000, 0), ofItem(b, dominio.RolComplemento, 1000, 0)}
			default:
				n := 2 + azar.Int64N(3)
				o = ofLleva(id, a, n, rebaja(n*precio[a]))
			}
			for i := range o.Items {
				o.Items[i].PrecioNormalCentavos = dinero.Centavos(precio[o.Items[i].ProductoID])
			}
			ofertas = append(ofertas, o)
		}
		for c := int64(0); c < 1+azar.Int64N(2); c++ {
			var items []dominio.ItemOfertaTicket
			for p := int64(otroProducto); p < otroProducto+3; p++ {
				if azar.IntN(3) > 0 {
					items = append(items, enCategoria(p, precio[p]))
				}
			}
			ofertas = append(ofertas, ofCategoria(20+c, (5+azar.Int64N(30))*100, items...))
		}
		var lineas []dominio.ItemVenta
		var normal int64
		for p := int64(otroProducto); p < otroProducto+3; p++ {
			con := prod(p, precio[p]).ConOferta(ofertas)
			for range 1 + azar.IntN(2) {
				n := 1 + azar.Int64N(5)
				libres[p] += n
				normal += n * precio[p]
				lineas = append(lineas, ofLinea(int64(len(lineas)+1), p, con.OfertaID, n, int64(*con.PrecioVentaCentavos)))
			}
		}
		v := ofVenta(t, lineas...)
		if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil {
			t.Fatal(err)
		}
		if got, quiero := normal-int64(v.TotalFinalCentavos), mejorAMano(ofertas, libres, precio); got != quiero {
			t.Fatalf("caso %d: descuenta %d; la mejor combinación, %d\nlibres %v\nprecios %v\nofertas %+v", caso, got, quiero, libres, precio, ofertas)
		}
	}
}

// RN-18, RNF-01: ocho productos con sus propias ofertas y dos combos ajenos, todos en la misma categoría: cada conflicto
// se resuelve por separado, exacto y rápido.
func TestCategoria_NoUneGrupos_RN18(t *testing.T) {
	var ofertas []dominio.OfertaTicket
	var items []dominio.ItemVenta
	var enCat []dominio.ItemOfertaTicket
	for i := range int64(8) {
		p := otroProducto + i
		enCat = append(enCat, enCategoria(p, 100_000))
		items = append(items, ofLinea(i+1, p, nil, 4, 100_000))
		ofertas = append(ofertas, ofLleva(1+i, p, 3, 200_000), ofLleva(50+i, p, 2, 138_000))
	}
	for i := range int64(2) {
		a, b := otroProducto+20+2*i, otroProducto+21+2*i
		enCat = append(enCat, enCategoria(a, 100_000), enCategoria(b, 100_000))
		items = append(items, ofLinea(9+2*i, a, nil, 1, 100_000), ofLinea(10+2*i, b, nil, 1, 100_000))
		ofertas = append(ofertas, dominio.OfertaTicket{ID: 100 + i, Tipo: dominio.OfertaCombo, Vigente: true, PrecioCentavos: 170_000,
			Items: []dominio.ItemOfertaTicket{ofItem(a, dominio.RolItem, 1000, 0), ofItem(b, dominio.RolItem, 1000, 0)}})
	}
	ofertas = append(ofertas, ofCategoria(200, 500, enCat...))
	mejor := time.Hour
	var v *dominio.Venta
	for range 5 {
		v = ofVenta(t, items...)
		antes := time.Now()
		aplicar(t, v, ofertas)
		mejor = min(mejor, time.Since(antes))
	}
	// 4 unidades: dos «2 x $1.380» le ganan a «3 x $2.000» más una con el 5 %.
	total(t, v, 8*276_000+2*170_000)
	if mejor > 100*time.Millisecond {
		t.Errorf("tardó %s; quiero menos de 100 ms", mejor)
	}
}

// RNF-01: un ticket grande con una categoría sobre todo no frena la caja ni cobra de más.
func TestCategoria_TicketEnormeEsRapido(t *testing.T) {
	var ofertas []dominio.OfertaTicket
	var items []dominio.ItemVenta
	var enCat []dominio.ItemOfertaTicket
	for i := range int64(10) {
		a, b := otroProducto+i, otroProducto+(i+1)%10
		items = append(items, ofLinea(i+1, a, nil, 50, 100_000))
		enCat = append(enCat, enCategoria(a, 100_000))
		combo := dominio.OfertaTicket{ID: 100 + i, Tipo: dominio.OfertaCombo, Vigente: true, PrecioCentavos: 170_000,
			Items: []dominio.ItemOfertaTicket{ofItem(a, dominio.RolItem, 1000, 0), ofItem(b, dominio.RolItem, 1000, 0)}}
		ofertas = append(ofertas, ofLleva(1+i, a, 3, 230_000), ofLleva(50+i, a, 2, 160_000), combo)
	}
	sin := ofVenta(t, items...)
	conCategoria := append(slices.Clone(ofertas), ofCategoria(200, 500, enCat...))
	v := ofVenta(t, items...)
	// Se miden intercalados el mismo ticket sin la categoría y con ella: con la máquina cargada (todas las suites a
	// la vez) los dos se frenan igual, y lo que importa es cuánto agrega la categoría.
	mejorSin, mejor := time.Hour, time.Hour
	for range 5 {
		antes := time.Now()
		aplicar(t, sin, ofertas)
		mejorSin = min(mejorSin, time.Since(antes))
		antes = time.Now()
		aplicar(t, v, conCategoria)
		mejor = min(mejor, time.Since(antes))
	}
	t.Logf("sin la categoría %s, con ella %s", mejorSin, mejor)
	// Sumar una categoría nunca puede hacer que el cliente pague más.
	if v.TotalFinalCentavos > sin.TotalFinalCentavos {
		t.Errorf("total %d; sin la categoría, %d", v.TotalFinalCentavos, sin.TotalFinalCentavos)
	}
	// Con categorías se prueban dos repartos (con ellas y sin ellas), así que a lo sumo tarda el doble. Falla si pasa
	// los 100 ms y además tarda más del doble que el mismo ticket sin la categoría.
	if mejor > 100*time.Millisecond && mejor > 2*mejorSin {
		t.Errorf("tardó %s (sin la categoría, %s); quiero menos de 100 ms o a lo sumo el doble", mejor, mejorSin)
	}
}
