// RF-14, RN-18, RN-31 (T-NUE-159, revisión ronda 1): la categoría nunca encarece el ticket ni deja una unidad bajo el piso.
package dominio_test

import (
	"math/rand/v2"
	"slices"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// delGrupo es una oferta de grupo: sus productos se suman entre sí.
func delGrupo(o dominio.OfertaTicket, precio int64, productos ...int64) dominio.OfertaTicket {
	o.Mezcla, o.Items = true, nil
	for _, p := range productos {
		o.Items = append(o.Items, ofItem(p, dominio.RolItem, 1000, precio))
	}
	return o
}

func escaleraDesde(id, cantidad, precio int64) dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: id, Tipo: dominio.OfertaEscalera, Vigente: true,
		Escalones: []dominio.Escalon{{CantidadDesde: cantidad, PrecioCentavos: dinero.Centavos(precio)}}}
}

func totalCon(t *testing.T, ofertas []dominio.OfertaTicket, lineas []dominio.ItemVenta) int64 {
	t.Helper()
	v := ofVenta(t, slices.Clone(lineas)...)
	if _, err := v.AplicarOfertas(ofertas, ofAhora); err != nil {
		t.Fatal(err)
	}
	return int64(v.TotalFinalCentavos)
}

// RN-18: la búsqueda llega al tope de repartos; con las categorías el ticket no puede salir más caro que sin ellas.
func TestCategoria_NoEncarece_RN18(t *testing.T) {
	const a, b, c, precio = otroProducto, otroProducto + 1, otroProducto + 2, 80_000
	sin := []dominio.OfertaTicket{
		delGrupo(ofLleva(1, a, 2, 104_000), precio, a, b, c),
		delGrupo(escaleraDesde(2, 3, 60_000), precio, a, b, c),
		delGrupo(ofLleva(3, a, 2, 152_000), precio, a, b, c),
	}
	con := append(slices.Clone(sin),
		ofCategoria(20, 2400, enCategoria(a, precio), enCategoria(b, precio)),
		ofCategoria(21, 1200, enCategoria(b, precio)))
	lineas := []dominio.ItemVenta{ofLinea(1, a, nil, 3, precio), ofLinea(4, c, nil, 1, precio), ofLinea(3, b, nil, 5, precio),
		ofLinea(2, a, nil, 3, precio), ofLinea(5, c, nil, 3, precio)}
	if got := totalCon(t, sin, lineas); got != 804_000 {
		t.Fatalf("sin categorías: %d; quiero 804000", got)
	}
	if got := totalCon(t, con, lineas); got != 804_000 {
		t.Errorf("con categorías: %d; quiero 804000, nunca más que sin ellas", got)
	}
}

// RN-18: sobre tickets con ofertas de grupo, agregar categorías nunca sube el total.
func TestCategoria_NuncaEncarece_Propiedad_RN18(t *testing.T) {
	azar := rand.New(rand.NewPCG(20270101, 159))
	productos := []int64{otroProducto, otroProducto + 1, otroProducto + 2}
	for caso := range 1500 {
		const precio = 80_000
		rebaja := func(n int64) int64 { return n * (55 + azar.Int64N(41)) / 100 }
		var sin []dominio.OfertaTicket
		for id := int64(1); id <= 2+azar.Int64N(2); id++ {
			if azar.IntN(3) == 0 {
				sin = append(sin, delGrupo(escaleraDesde(id, 2+azar.Int64N(2), rebaja(precio)), precio, productos...))
				continue
			}
			n := 2 + azar.Int64N(3)
			sin = append(sin, delGrupo(ofLleva(id, productos[0], n, rebaja(n*precio)), precio, productos...))
		}
		con := slices.Clone(sin)
		for k := range 1 + azar.Int64N(2) {
			var items []dominio.ItemOfertaTicket
			for _, p := range productos {
				if azar.IntN(3) > 0 {
					items = append(items, enCategoria(p, precio))
				}
			}
			con = append(con, ofCategoria(20+k, (5+azar.Int64N(30))*100, items...))
		}
		var lineas []dominio.ItemVenta
		for _, p := range productos {
			for range 1 + azar.IntN(2) {
				lineas = append(lineas, ofLinea(int64(len(lineas)+1), p, nil, 1+azar.Int64N(5), precio))
			}
		}
		azar.Shuffle(len(lineas), func(i, j int) { lineas[i], lineas[j] = lineas[j], lineas[i] })
		if c, s := totalCon(t, con, lineas), totalCon(t, sin, lineas); c > s {
			t.Fatalf("caso %d: con categorías %d, sin ellas %d\nofertas %+v", caso, c, s, con)
		}
	}
}

// RN-31: por unidad el porcentaje se trunca sobre el precio de una, así cien unidades no quedan bajo el piso
// ($1.000,09 con 10 % y costo $900,09: cada una queda a $900,09).
func TestCategoria_TruncaPorUnidad_RN31(t *testing.T) {
	ofertas := []dominio.OfertaTicket{ofCategoria(5, 1000, enCategoria(catA, 100_009))}
	v := ofVenta(t, ofLinea(1, catA, nil, 100, 100_009))
	aplicar(t, v, ofertas)
	total(t, v, 100*90_009)
}
