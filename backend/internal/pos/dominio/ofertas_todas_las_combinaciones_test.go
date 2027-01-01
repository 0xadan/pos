// RF-14, RN-18 (FIX-20261229-simulacion-3, M2): con ofertas que se pisan, la caja cobra lo mismo que la mejor de todas las
// combinaciones posibles, también cuando a una oferta le conviene tomar menos juegos de los que puede.
package dominio_test

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

const otroProducto = 900 // productos de las pruebas al azar: 900, 901, 902

func ofLleva(id, producto, cantidad, precio int64) dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: id, Titulo: "Lleva", Tipo: dominio.OfertaCantidad, Vigente: true, CantidadMinima: cantidad,
		PrecioCentavos: dinero.Centavos(precio), Items: []dominio.ItemOfertaTicket{ofItem(producto, dominio.RolItem, 1000, 0)}}
}

func TestAplicarOfertas_MenosJuegosConvieneMas(t *testing.T) {
	ofertas := []dominio.OfertaTicket{ofLleva(1, otroProducto, 3, 200_000), ofLleva(2, otroProducto, 2, 138_000)}
	for unidades, quiero := range map[int64]int64{1: 100_000, 2: 138_000, 3: 200_000, 4: 276_000, 5: 338_000, 6: 400_000,
		7: 476_000, 8: 538_000, 9: 600_000, 10: 676_000} {
		v := ofVenta(t, ofLinea(1, otroProducto, nil, unidades, 100_000))
		if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil {
			t.Fatal(err)
		}
		if int64(v.TotalFinalCentavos) != quiero {
			t.Errorf("%d unidades: %d; quiero %d", unidades, v.TotalFinalCentavos, quiero)
		}
		cambios, err := v.AplicarOfertas(ofertas, ofAhora)
		ofSinCambios(t, cambios, err)
	}
}

// Una cruzada que terminó con el ticket abierto conserva lo puesto y nada más: no compite con descuentos que después no da.
func TestAplicarOfertas_CruzadaTerminadaNoTapaLaMejor(t *testing.T) {
	cruzada := dominio.OfertaTicket{ID: 2, Tipo: dominio.OfertaCruzada, Vigente: true, DescuentoCentavos: 49_300,
		Items: []dominio.ItemOfertaTicket{ofItem(901, dominio.RolDisparador, 1000, 120_000), ofItem(900, dominio.RolComplemento, 1000, 170_000)}}
	ofertas := []dominio.OfertaTicket{ofLleva(1, 901, 4, 331_200), cruzada}
	v := ofVenta(t, ofLinea(1, 901, nil, 1, 120_000), ofLinea(2, 900, nil, 1, 170_000))
	if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil || v.TotalFinalCentavos != 240_700 {
		t.Fatalf("vigente: %d, %v; quiero 240700", v.TotalFinalCentavos, err)
	}
	ofertas[1].Vigente = false
	v.Items[0].CantidadMilesimas, v.Items[0].ImporteCentavos = 8000, 960_000
	v.Items[1].CantidadMilesimas, v.Items[1].ImporteCentavos = 5000, 850_000
	if err := v.RecalcularTotales(); err != nil {
		t.Fatal(err)
	}
	if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil || v.TotalFinalCentavos != 1_512_400 {
		t.Errorf("terminada, 8 y 5: %d, %v; quiero 1512400 (dos juegos de 4)", v.TotalFinalCentavos, err)
	}
}

// En una oferta de grupo importa de qué producto salen las unidades, no en qué orden se escanearon.
func TestAplicarOfertas_GrupoNoDependeDelOrdenDeEscaneo(t *testing.T) {
	surtido := ofLleva(1, 900, 3, 204_000)
	surtido.Mezcla = true
	surtido.Items = append(surtido.Items, ofItem(901, dominio.RolItem, 1000, 0))
	ofertas := []dominio.OfertaTicket{surtido, ofPrecio(2, 900, 93_000)}
	for _, orden := range [][2]int64{{900, 901}, {901, 900}} {
		v := ofVenta(t, ofLinea(1, orden[0], nil, 2, 100_000), ofLinea(2, orden[1], nil, 2, 100_000))
		if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil || v.TotalFinalCentavos != 297_000 {
			t.Errorf("orden %v: %d, %v; quiero 297000", orden, v.TotalFinalCentavos, err)
		}
	}
}

// mejorAMano prueba, sin nada del código de la caja, todas las cantidades de juegos de cada oferta. Las unidades que
// quedan sueltas van con la oferta de precio más barata.
func mejorAMano(ofertas []dominio.OfertaTicket, libres map[int64]int64, precio map[int64]int64) int64 {
	if len(ofertas) == 0 {
		return 0
	}
	o, resto := ofertas[0], ofertas[1:]
	mejor := mejorAMano(resto, libres, precio)
	tomar := func(producto, n int64) map[int64]int64 {
		m := map[int64]int64{}
		for k, v := range libres {
			m[k] = v
		}
		m[producto] -= n
		return m
	}
	switch o.Tipo {
	case dominio.OfertaPrecio: // cada unidad por separado: con ella o sin ella
		p := o.Items[0].ProductoID
		for n := int64(1); n <= libres[p]; n++ {
			mejor = max(mejor, n*(precio[p]-int64(o.PrecioCentavos))+mejorAMano(resto, tomar(p, n), precio))
		}
	case dominio.OfertaCantidad:
		if o.Mezcla { // todas las formas de juntar unidades de sus productos
			var elegir func(i int, m map[int64]int64, juntas int64)
			elegir = func(i int, m map[int64]int64, juntas int64) {
				if i == len(o.Items) {
					if n := juntas / o.CantidadMinima; n > 0 && juntas%o.CantidadMinima == 0 {
						normal := juntas * precio[o.Items[0].ProductoID]
						mejor = max(mejor, normal-n*int64(o.PrecioCentavos)+mejorAMano(resto, m, precio))
					}
					return
				}
				p := o.Items[i].ProductoID
				for q := int64(0); q <= libres[p]; q++ {
					sig := map[int64]int64{}
					for k, v := range m {
						sig[k] = v
					}
					sig[p] -= q
					elegir(i+1, sig, juntas+q)
				}
			}
			elegir(0, libres, 0)
			break
		}
		p := o.Items[0].ProductoID
		for n := int64(1); n*o.CantidadMinima <= libres[p]; n++ {
			mejor = max(mejor, n*(o.CantidadMinima*precio[p]-int64(o.PrecioCentavos))+mejorAMano(resto, tomar(p, n*o.CantidadMinima), precio))
		}
	case dominio.OfertaEscalera: // cualquier cantidad de sus productos, toda al escalón que alcance
		var juntar func(i int, m map[int64]int64, juntas int64)
		juntar = func(i int, m map[int64]int64, juntas int64) {
			if i == len(o.Items) {
				var cada, baja int64
				for _, e := range o.Escalones {
					if juntas >= e.CantidadDesde {
						cada = int64(e.PrecioCentavos)
					}
				}
				if cada == 0 {
					return
				}
				for _, it := range o.Items {
					p := it.ProductoID
					baja += (libres[p] - m[p]) * max(0, precio[p]-cada)
				}
				mejor = max(mejor, baja+mejorAMano(resto, m, precio))
				return
			}
			p := o.Items[i].ProductoID
			for q := int64(0); q <= libres[p]; q++ {
				sig := map[int64]int64{}
				for k, v := range m {
					sig[k] = v
				}
				sig[p] -= q
				juntar(i+1, sig, juntas+q)
			}
		}
		juntar(0, libres, 0)
	case dominio.OfertaCategoria:
		// Van al final de la lista: sobre lo que dejan las demás, cada unidad toma la mayor categoría que la incluye.
		var baja int64
		for p, n := range libres {
			var pb int64
			for _, c := range ofertas { // todas categorías
				if slices.ContainsFunc(c.Items, func(it dominio.ItemOfertaTicket) bool { return it.ProductoID == p }) {
					pb = max(pb, int64(c.DescuentoPB))
				}
			}
			baja += n * (precio[p] * pb / 10_000)
		}
		return baja
	case dominio.OfertaCombo:
		a, b := o.Items[0].ProductoID, o.Items[1].ProductoID
		for n := int64(1); n <= libres[a] && n <= libres[b]; n++ {
			m := tomar(a, n)
			m[b] -= n
			mejor = max(mejor, n*(precio[a]+precio[b]-int64(o.PrecioCentavos))+mejorAMano(resto, m, precio))
		}
	case dominio.OfertaCruzada: // n disparadores bajan n complementos
		d, c := o.Items[0].ProductoID, o.Items[1].ProductoID
		for n := int64(1); n <= libres[d] && n <= libres[c]; n++ {
			m := tomar(d, n)
			m[c] -= n
			mejor = max(mejor, n*int64(o.DescuentoCentavos)+mejorAMano(resto, m, precio))
		}
	}
	return mejor
}

func TestAplicarOfertas_IgualQueTodasLasCombinaciones(t *testing.T) {
	azar := rand.New(rand.NewPCG(20261229, 3))
	for caso := range 4000 {
		precio, libres := map[int64]int64{}, map[int64]int64{}
		for p := int64(otroProducto); p < otroProducto+3; p++ {
			precio[p] = (5 + azar.Int64N(26)) * 10_000
		}
		// En la mitad de los casos, 2 o 3 productos son de un grupo de precio y puede haber ofertas de todo el grupo.
		var grupo []int64
		if azar.IntN(2) == 0 {
			for p := int64(otroProducto); p < otroProducto+2+azar.Int64N(2); p++ {
				grupo, precio[p] = append(grupo, p), precio[otroProducto]
			}
		}
		// Descuentos de 5 a 45 % para que ninguna línea llegue a $0.
		rebaja := func(normal int64) int64 { return normal * (55 + azar.Int64N(41)) / 100 }
		var ofertas []dominio.OfertaTicket
		for id := int64(1); id <= 2+azar.Int64N(3); id++ {
			a := otroProducto + azar.Int64N(3)
			b := otroProducto + (a-otroProducto+1+azar.Int64N(2))%3
			o := dominio.OfertaTicket{ID: id, Vigente: true}
			switch azar.IntN(5) {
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
				if slices.Contains(grupo, a) && azar.IntN(3) > 0 {
					o.Mezcla, o.Items = true, nil
					for _, p := range grupo {
						o.Items = append(o.Items, ofItem(p, dominio.RolItem, 1000, 0))
					}
				}
			}
			for i := range o.Items {
				o.Items[i].PrecioNormalCentavos = dinero.Centavos(precio[o.Items[i].ProductoID])
			}
			ofertas = append(ofertas, o)
		}
		var items []dominio.ItemVenta
		var normal int64
		for p := int64(otroProducto); p < otroProducto+3; p++ {
			// La línea nace como en la caja: con la oferta puesta si es la única del producto.
			con := dominio.ProductoTicket{ProductoID: p, Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(precio[p]), UnidadesPorPack: 1}.ConOferta(ofertas)
			for range 1 + azar.IntN(2) { // en una o dos líneas
				n := 1 + azar.Int64N(5)
				libres[p] += n
				normal += n * precio[p]
				items = append(items, ofLinea(int64(len(items)+1), p, con.OfertaID, n, int64(*con.PrecioVentaCentavos)))
			}
		}
		base := slices.Clone(items)
		v := ofVenta(t, items...)
		if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil {
			t.Fatal(err)
		}
		if got, quiero := normal-int64(v.TotalFinalCentavos), mejorAMano(ofertas, libres, precio); got != quiero {
			t.Fatalf("caso %d: descuenta %d; la mejor combinación, %d\nlibres %v\nprecios %v\nofertas %+v", caso, got, quiero, libres, precio, ofertas)
		}
		controlarMontoAlFinal(t, caso, ofertas, base, v) // T-NUE-160: la oferta por monto no cambia a las demás
	}
}

// RNF-01: lo mismo con ofertas de grupo, que además prueban de qué producto salen las unidades.
func TestAplicarOfertas_GrupoEnormeEsRapido(t *testing.T) {
	var items []dominio.ItemVenta
	var ofertas []dominio.OfertaTicket
	for i := range int64(4) {
		o := ofLleva(1+i, otroProducto, 2+i, (2+i)*(88_000-2_000*i))
		o.Mezcla, o.Items = true, nil
		for p := range int64(10) {
			o.Items = append(o.Items, ofItem(otroProducto+p, dominio.RolItem, 1000, 0))
		}
		ofertas = append(ofertas, o)
	}
	for p := range int64(10) {
		items = append(items, ofLinea(p+1, otroProducto+p, nil, 20, 100_000))
		ofertas = append(ofertas, ofLleva(10+p, otroProducto+p, 3, 240_000-1_000*p))
	}
	v := ofVenta(t, items...)
	mejor := time.Hour
	for range 5 {
		antes := time.Now()
		if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil {
			t.Fatal(err)
		}
		mejor = min(mejor, time.Since(antes))
	}
	t.Logf("%s", mejor)
	if mejor > 100*time.Millisecond {
		t.Errorf("tardó %s; quiero menos de 100 ms", mejor)
	}
}

// RNF-01: un ticket enorme con muchas ofertas encadenadas no frena la caja (tope de 300 ms por escaneo; el cálculo es una
// parte y la PC del local es varias veces más lenta que la de desarrollo).
func TestAplicarOfertas_TicketEnormeEsRapido(t *testing.T) {
	var ofertas []dominio.OfertaTicket
	var items []dominio.ItemVenta
	for i := range int64(10) {
		a, b := otroProducto+i, otroProducto+(i+1)%10
		items = append(items, ofLinea(i+1, a, nil, 50, 100_000))
		combo := dominio.OfertaTicket{ID: 100 + i, Tipo: dominio.OfertaCombo, Vigente: true, PrecioCentavos: 170_000,
			Items: []dominio.ItemOfertaTicket{ofItem(a, dominio.RolItem, 1000, 0), ofItem(b, dominio.RolItem, 1000, 0)}}
		ofertas = append(ofertas, ofLleva(1+i, a, 3, 230_000), ofLleva(50+i, a, 2, 160_000), combo)
	}
	v := ofVenta(t, items...)
	mejor := time.Hour
	for range 5 { // el mejor de cinco: no mide lo que hace el resto de la PC
		antes := time.Now()
		if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil {
			t.Fatal(err)
		}
		mejor = min(mejor, time.Since(antes))
	}
	t.Logf("%s", mejor)
	if mejor > 100*time.Millisecond {
		t.Errorf("tardó %s; quiero menos de 100 ms", mejor)
	}
}
