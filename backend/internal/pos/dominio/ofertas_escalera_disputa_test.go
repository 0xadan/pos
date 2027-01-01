// RN-18, RF-14 (T-NUE-158): la escalera en disputa con las demás ofertas. Cada unidad entra en una sola y la caja
// cobra lo mismo que la mejor de todas las combinaciones (mejorAMano).
package dominio_test

import (
	"math/rand/v2"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

func escaleraCon(id int64, escalones ...dominio.Escalon) dominio.OfertaTicket {
	o := ofEscalera(id)
	o.Escalones = escalones
	return o
}

// RN-18: $2.000 el yogur; la escalera es 2 a $1.750, 3 a $1.650 y 6 a $1.490.
func TestEscalera_EnDisputa(t *testing.T) {
	salsa := dominio.ItemOfertaTicket{ProductoID: ofSalsa, Rol: dominio.RolItem, CantidadMilesimas: 1000, PrecioNormalCentavos: 150_000}
	combo := func(precio int64) dominio.OfertaTicket {
		return dominio.OfertaTicket{ID: 2, Titulo: "Combo", Tipo: dominio.OfertaCombo, Vigente: true, PrecioCentavos: dinero.Centavos(precio),
			Items: []dominio.ItemOfertaTicket{ofItem(ofYogur, dominio.RolItem, 1000, 200_000), salsa}}
	}
	cruzada := dominio.OfertaTicket{ID: 2, Titulo: "Con pan", Tipo: dominio.OfertaCruzada, Vigente: true, DescuentoCentavos: 60_000,
		Items: []dominio.ItemOfertaTicket{ofItem(ofPan, dominio.RolDisparador, 1000, 100_000), ofItem(ofYogur, dominio.RolComplemento, 1000, 200_000)}}
	precio := ofPrecio(2, ofYogur, 170_000)
	precio.Vigente = true
	cuatro := escaleraCon(1, escalonT(4, 170_000))
	cuatroBarata := ofEscalera(1)

	casos := []struct {
		nombre         string
		a, b           dominio.OfertaTicket
		yogures        int64
		otro, precioDe int64 // otro producto del ticket (1 unidad); 0 = ninguno
		quiero         int64
	}{
		{"precio: 1 unidad", cuatroBarata, precio, 1, 0, 0, 170_000},
		{"precio: 2 unidades", cuatroBarata, precio, 2, 0, 0, 340_000},
		{"precio: 3 al escalón", cuatroBarata, precio, 3, 0, 0, 495_000},
		{"por cantidad 2 x $3.400: 4", cuatroBarata, ofLleva(2, ofYogur, 2, 340_000), 4, 0, 0, 660_000},
		{"por cantidad 2 x $3.000: 4", cuatroBarata, ofLleva(2, ofYogur, 2, 300_000), 4, 0, 0, 600_000},
		{"por cantidad 2 x $3.000: 5 = juego + escalón de 3", cuatroBarata, ofLleva(2, ofYogur, 2, 300_000), 5, 0, 0, 795_000},
		{"combo: 5, conviene dejarle una", cuatro, combo(300_000), 5, ofSalsa, 150_000, 980_000},
		{"combo flojo: las 5 en la escalera", cuatro, combo(340_000), 5, ofSalsa, 150_000, 1_000_000},
		{"cruzada: 5, conviene dejarle una", cuatro, cruzada, 5, ofPan, 100_000, 920_000},
		{"otra escalera: 3", cuatroBarata, escaleraCon(2, escalonT(4, 150_000)), 3, 0, 0, 495_000},
		{"otra escalera: 4", cuatroBarata, escaleraCon(2, escalonT(4, 150_000)), 4, 0, 0, 600_000},
		{"otra escalera: 6", cuatroBarata, escaleraCon(2, escalonT(4, 150_000)), 6, 0, 0, 894_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			ofertas := []dominio.OfertaTicket{c.a, c.b}
			lineas := []dominio.ItemVenta{ofLinea(1, ofYogur, nil, c.yogures, 200_000)}
			libres, precios := map[int64]int64{ofYogur: c.yogures}, map[int64]int64{ofYogur: 200_000}
			normal := c.yogures * 200_000
			if c.otro != 0 {
				lineas = append(lineas, ofLinea(2, c.otro, nil, 1, c.precioDe))
				libres[c.otro], precios[c.otro] = 1, c.precioDe
				normal += c.precioDe
			}
			if mano := normal - mejorAMano(ofertas, libres, precios); mano != c.quiero {
				t.Fatalf("la tabla está mal: a mano da %d y dice %d", mano, c.quiero)
			}
			v := ofVenta(t, lineas...)
			aplicar(t, v, ofertas)
			total(t, v, c.quiero)
			cambios, err := v.AplicarOfertas(ofertas, ofAhora)
			ofSinCambios(t, cambios, err)
		})
	}
}

// RN-18: 2000 tickets al azar con una o dos escaleras contra precio, por cantidad, combo y cruzada, con y sin grupo.
func TestEscalera_IgualQueTodasLasCombinaciones(t *testing.T) {
	azar := rand.New(rand.NewPCG(20261231, 158))
	for caso := range 2000 {
		precio, libres := map[int64]int64{}, map[int64]int64{}
		for p := int64(otroProducto); p < otroProducto+3; p++ {
			precio[p] = (5 + azar.Int64N(26)) * 10_000
		}
		var grupo []int64
		if azar.IntN(2) == 0 {
			grupo, precio[otroProducto+1] = []int64{otroProducto, otroProducto + 1}, precio[otroProducto]
		}
		rebaja := func(normal int64) int64 { return normal * (55 + azar.Int64N(41)) / 100 }
		escaleraDe := func(id, a int64, enGrupo bool) dominio.OfertaTicket {
			o := dominio.OfertaTicket{ID: id, Titulo: "Escalera", Tipo: dominio.OfertaEscalera, Vigente: true,
				Items: []dominio.ItemOfertaTicket{ofItem(a, dominio.RolItem, 1000, 0)}}
			if enGrupo {
				o.Mezcla, o.Items = true, nil
				for _, p := range grupo {
					o.Items = append(o.Items, ofItem(p, dominio.RolItem, 1000, 0))
				}
			}
			desde, cada := int64(1), precio[a]
			for range 1 + azar.IntN(3) {
				desde += 1 + azar.Int64N(2)
				cada = cada * (85 + azar.Int64N(12)) / 100
				o.Escalones = append(o.Escalones, escalonT(desde, cada))
			}
			return o
		}
		deGrupo := grupo != nil && azar.IntN(2) == 0
		primero := otroProducto + azar.Int64N(3)
		if deGrupo {
			primero = otroProducto
		}
		ofertas := []dominio.OfertaTicket{escaleraDe(1, primero, deGrupo)}
		for id := int64(2); id <= 2+azar.Int64N(3); id++ {
			a := otroProducto + azar.Int64N(3)
			b := otroProducto + (a-otroProducto+1+azar.Int64N(2))%3
			o := dominio.OfertaTicket{ID: id, Vigente: true}
			switch azar.IntN(5) {
			case 0:
				o = ofPrecio(id, a, rebaja(precio[a]))
				o.Vigente = true
			case 1:
				o.Tipo, o.PrecioCentavos = dominio.OfertaCombo, dinero.Centavos(rebaja(precio[a]+precio[b]))
				o.Items = []dominio.ItemOfertaTicket{ofItem(a, dominio.RolItem, 1000, 0), ofItem(b, dominio.RolItem, 1000, 0)}
			case 2:
				o.Tipo, o.DescuentoCentavos = dominio.OfertaCruzada, dinero.Centavos(precio[b]-rebaja(precio[b]))
				o.Items = []dominio.ItemOfertaTicket{ofItem(a, dominio.RolDisparador, 1000, 0), ofItem(b, dominio.RolComplemento, 1000, 0)}
			case 3:
				n := 2 + azar.Int64N(3)
				o = ofLleva(id, a, n, rebaja(n*precio[a]))
			default:
				o = escaleraDe(id, a, false)
			}
			for i := range o.Items {
				o.Items[i].PrecioNormalCentavos = dinero.Centavos(precio[o.Items[i].ProductoID])
			}
			ofertas = append(ofertas, o)
		}
		for i := range ofertas[0].Items {
			ofertas[0].Items[i].PrecioNormalCentavos = dinero.Centavos(precio[ofertas[0].Items[i].ProductoID])
		}
		var items []dominio.ItemVenta
		var normal int64
		for p := int64(otroProducto); p < otroProducto+3; p++ {
			con := dominio.ProductoTicket{ProductoID: p, Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(precio[p]), UnidadesPorPack: 1}.ConOferta(ofertas)
			for range 1 + azar.IntN(2) {
				n := 1 + azar.Int64N(4)
				libres[p] += n
				normal += n * precio[p]
				items = append(items, ofLinea(int64(len(items)+1), p, con.OfertaID, n, int64(*con.PrecioVentaCentavos)))
			}
		}
		v := ofVenta(t, items...)
		aplicar(t, v, ofertas)
		if got, quiero := normal-int64(v.TotalFinalCentavos), mejorAMano(ofertas, libres, precio); got != quiero {
			t.Fatalf("caso %d: descuenta %d; la mejor combinación, %d\nlibres %v\nprecios %v\nofertas %+v", caso, got, quiero, libres, precio, ofertas)
		}
	}
}

// RN-18, RN-25: en disputa, la escalera terminada o apagada conserva lo puesto; la unidad nueva va a la otra oferta.
func TestEscalera_EnDisputaTerminadaNoTomaNuevas(t *testing.T) {
	precio := ofPrecio(2, ofYogur, 190_000)
	precio.Vigente = true
	terminar := func(o dominio.OfertaTicket) dominio.OfertaTicket { o.Vigente = false; return o }
	for nombre, fin := range map[string]func(dominio.OfertaTicket) dominio.OfertaTicket{"terminada": terminar, "apagada": apagar} {
		t.Run(nombre, func(t *testing.T) {
			ofertas := []dominio.OfertaTicket{ofEscalera(4), precio}
			v := ofVenta(t)
			escanear(t, v, yogur(), 2, ofertas)
			total(t, v, 350_000)
			ofertas[0] = fin(ofertas[0])
			aplicar(t, v, ofertas)
			total(t, v, 350_000)
			escanear(t, v, yogur(), 1, ofertas)
			total(t, v, 540_000)
		})
	}
}

// RNF-01: 60 unidades con escalera, por cantidad y combo encadenados.
func TestEscalera_SesentaUnidadesEsRapido(t *testing.T) {
	combo := dominio.OfertaTicket{ID: 3, Tipo: dominio.OfertaCombo, Vigente: true, PrecioCentavos: 300_000,
		Items: []dominio.ItemOfertaTicket{ofItem(ofYogur, dominio.RolItem, 1000, 200_000), ofItem(ofSalsa, dominio.RolItem, 1000, 150_000)}}
	ofertas := []dominio.OfertaTicket{ofEscalera(1), ofLleva(2, ofYogur, 3, 450_000), combo}
	v := ofVenta(t, ofLinea(1, ofYogur, nil, 40, 200_000), ofLinea(2, ofSalsa, nil, 20, 150_000))
	mejor := time.Hour
	for range 5 {
		antes := time.Now()
		aplicar(t, v, ofertas)
		mejor = min(mejor, time.Since(antes))
	}
	// Tope holgado: caza una explosión de combinaciones sin fallar con la máquina cargada.
	if mejor > 2*time.Second {
		t.Errorf("tardó %s; quiero menos de 2 s", mejor)
	}
}

// RN-18, RF-14 (hallazgo D1): grupo cuyos precios ya no son iguales (cambiaron después de armar la escalera), solo o
// con una oferta de precio en uno de ellos.
func TestEscalera_GrupoConPreciosDistintos_IgualQueTodasLasCombinaciones(t *testing.T) {
	azar := rand.New(rand.NewPCG(20261231, 1580))
	for caso := range 1000 {
		precio, libres := map[int64]int64{}, map[int64]int64{}
		o := dominio.OfertaTicket{ID: 1, Titulo: "Escalera", Tipo: dominio.OfertaEscalera, Vigente: true, Mezcla: true}
		var caro int64
		for p := int64(otroProducto); p < otroProducto+2+azar.Int64N(2); p++ {
			precio[p] = (15 + azar.Int64N(11)) * 10_000
			caro = max(caro, precio[p])
			o.Items = append(o.Items, ofItem(p, dominio.RolItem, 1000, precio[p]))
		}
		desde, cada := int64(1), caro
		for range 1 + azar.IntN(3) {
			desde += 1 + azar.Int64N(2)
			cada = cada * (80 + azar.Int64N(18)) / 100
			o.Escalones = append(o.Escalones, escalonT(desde, cada))
		}
		ofertas := []dominio.OfertaTicket{o}
		if azar.IntN(2) == 0 {
			p := o.Items[azar.IntN(len(o.Items))].ProductoID
			pr := ofPrecio(2, p, precio[p]*(80+azar.Int64N(18))/100)
			pr.Items[0].PrecioNormalCentavos = dinero.Centavos(precio[p])
			ofertas = append(ofertas, pr)
		}
		var items []dominio.ItemVenta
		var normal int64
		for _, it := range o.Items {
			p := it.ProductoID
			con := dominio.ProductoTicket{ProductoID: p, Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(precio[p]), UnidadesPorPack: 1}.ConOferta(ofertas)
			n := 1 + azar.Int64N(4)
			libres[p] = n
			normal += n * precio[p]
			items = append(items, ofLinea(int64(len(items)+1), p, con.OfertaID, n, int64(*con.PrecioVentaCentavos)))
		}
		v := ofVenta(t, items...)
		aplicar(t, v, ofertas)
		if got, quiero := normal-int64(v.TotalFinalCentavos), mejorAMano(ofertas, libres, precio); got != quiero {
			t.Fatalf("caso %d: descuenta %d; la mejor combinación, %d\nlibres %v\nprecios %v\nofertas %+v", caso, got, quiero, libres, precio, ofertas)
		}
	}
}
