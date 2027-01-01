// RF-14, RN-18, RN-08 (T-NUE-158): la oferta por escalera sola en el ticket. Todas las unidades llevan el precio del
// escalón alcanzado, como AJUSTE exacto por línea; una sola paga el normal.
//
// Contrato:
//
//	const OfertaEscalera TipoOferta = "ESCALERA"
//	type Escalon struct{ CantidadDesde int64; PrecioCentavos dinero.Centavos }
//	OfertaTicket.Escalones []Escalon // ordenados; Mezcla = true en una de grupo
//	type PorEscalera struct{ OfertaID, CantidadDesde int64; PrecioCentavos dinero.Centavos }
//	func MejorEscalon(ofertas []OfertaTicket, productoID int64, tipo string, precioVenta *dinero.Centavos, esPack bool) *PorEscalera
package dominio_test

import (
	"slices"
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

func escalonT(desde, precio int64) dominio.Escalon {
	return dominio.Escalon{CantidadDesde: desde, PrecioCentavos: dinero.Centavos(precio)}
}

// ofEscalera es del yogur (normal $2.000,00): 2 a $1.750, 3 a $1.650 y 6 a $1.490.
func ofEscalera(id int64) dominio.OfertaTicket {
	return dominio.OfertaTicket{ID: id, Titulo: "Escalera", Tipo: dominio.OfertaEscalera, Vigente: true,
		Escalones: []dominio.Escalon{escalonT(2, 175_000), escalonT(3, 165_000), escalonT(6, 149_000)},
		Items:     []dominio.ItemOfertaTicket{ofItem(ofYogur, dominio.RolItem, 1000, 200_000)}}
}

func ofEscaleraGrupo(id int64) dominio.OfertaTicket {
	o := ofEscalera(id)
	o.Mezcla = true
	o.Items = []dominio.ItemOfertaTicket{ofItem(ofComun, dominio.RolItem, 1000, 200_000), ofItem(ofZero, dominio.RolItem, 1000, 200_000),
		ofItem(ofLight, dominio.RolItem, 1000, 200_000)}
	return o
}

// ajustesPorLinea son los AJUSTE activos de la oferta, por línea ajustada.
func ajustesPorLinea(v *dominio.Venta, ofertaID int64) map[int64]int64 {
	m := map[int64]int64{}
	for _, a := range ofAjustes(v, ofertaID) {
		m[*a.ItemAjustadoID] += int64(a.ImporteCentavos)
	}
	return m
}

func controlarAjustes(t *testing.T, v *dominio.Venta, ofertaID int64, quiero map[int64]int64) {
	t.Helper()
	got := ajustesPorLinea(v, ofertaID)
	if len(got) != len(quiero) || len(ofAjustes(v, ofertaID)) != len(quiero) {
		t.Fatalf("ajustes %v; quiero %v", got, quiero)
	}
	for linea, monto := range quiero {
		if got[linea] != monto {
			t.Fatalf("ajustes %v; quiero %v", got, quiero)
		}
	}
}

// RF-14: el escalón alcanzado vale para todas las unidades.
func TestEscalera_TodasAlEscalonAlcanzado(t *testing.T) {
	o := ofEscalera(4)
	for unidades, quiero := range map[int64]int64{1: 200_000, 2: 350_000, 3: 495_000, 5: 825_000, 6: 894_000, 7: 1_043_000} {
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(4), unidades, 200_000))
		aplicar(t, v, []dominio.OfertaTicket{o})
		total(t, v, quiero)
		ajuste := map[int64]int64{}
		if d := quiero - unidades*200_000; d != 0 {
			ajuste[1] = d
		}
		controlarAjustes(t, v, 4, ajuste)
		for _, a := range ofAjustes(v, 4) { // no son juegos: no dice «(N veces)»
			if a.OfertaTipo != dominio.OfertaEscalera || a.OfertaPideMilesimas != 0 || a.Descripcion != "Oferta: Escalera" {
				t.Errorf("ajuste %+v", a)
			}
		}
		cambios, err := v.AplicarOfertas([]dominio.OfertaTicket{o}, ofAhora)
		ofSinCambios(t, cambios, err)
	}
}

// RF-14, RN-08, RF-93: suma las unidades de todos sus renglones; cada uno baja lo suyo, sin resto que prorratear.
func TestEscalera_VariosRenglones(t *testing.T) {
	t.Run("grupo: tres sabores hacen el escalón de 6", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofComun, ptrID(4), 1, 200_000), ofLinea(2, ofZero, ptrID(4), 2, 200_000), ofLinea(3, ofLight, ptrID(4), 3, 200_000))
		aplicar(t, v, []dominio.OfertaTicket{ofEscaleraGrupo(4)})
		total(t, v, 894_000)
		controlarAjustes(t, v, 4, map[int64]int64{1: -51_000, 2: -102_000, 3: -153_000})
	})
	t.Run("grupo: una de cada uno", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofComun, ptrID(4), 1, 200_000), ofLinea(2, ofZero, ptrID(4), 1, 200_000))
		aplicar(t, v, []dominio.OfertaTicket{ofEscaleraGrupo(4)})
		total(t, v, 350_000)
	})
	t.Run("un renglón ya más barato que el escalón no baja, pero cuenta", func(t *testing.T) {
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(4), 2, 200_000), ofLinea(2, ofYogur, ptrID(4), 1, 160_000))
		aplicar(t, v, []dominio.OfertaTicket{ofEscalera(4)})
		total(t, v, 490_000)
		controlarAjustes(t, v, 4, map[int64]int64{1: -70_000})
	})
	t.Run("un pack no cuenta", func(t *testing.T) {
		pack := ofLinea(2, ofYogur, nil, 1, 1_000_000)
		pack.UnidadesPorPack = 6
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(4), 1, 200_000), pack)
		aplicar(t, v, []dominio.OfertaTicket{ofEscalera(4)})
		total(t, v, 1_200_000)
		controlarAjustes(t, v, 4, map[int64]int64{})
	})
}

// RF-14: si bajó el precio normal, el escalón que no le conviene al cliente no se aplica.
func TestEscalera_BajoElPrecioNormal(t *testing.T) {
	for unidades, quiero := range map[int64]int64{2: 340_000, 3: 495_000, 6: 894_000} {
		v := ofVenta(t, ofLinea(1, ofYogur, ptrID(4), unidades, 170_000))
		aplicar(t, v, []dominio.OfertaTicket{ofEscalera(4)})
		total(t, v, quiero)
	}
}

// RF-14, RN-18: la línea nace a precio normal y marcada con la oferta, si algún escalón le gana al precio de hoy.
func TestEscalera_ConOferta(t *testing.T) {
	ofertas := []dominio.OfertaTicket{ofEscalera(4)}
	for precio, marca := range map[int64]bool{200_000: true, 160_000: true, 149_000: false, 100_000: false} {
		p := yogur()
		p.PrecioVentaCentavos = ptrCentavos(precio)
		p = p.ConOferta(ofertas)
		if (p.OfertaID != nil) != marca || (marca && p.OfertaTipo != dominio.OfertaEscalera) || int64(*p.PrecioVentaCentavos) != precio {
			t.Errorf("precio %d: oferta %v %q a %d", precio, p.OfertaID, p.OfertaTipo, *p.PrecioVentaCentavos)
		}
	}
}

// RF-14, RF-30: el primer escalón que mejora el precio de hoy, para la búsqueda, el panel y la consulta de precio.
func TestMejorEscalon(t *testing.T) {
	conPrecio := []dominio.OfertaTicket{ofEscalera(4), ofPrecio(2, ofYogur, 170_000)}
	conPrecio[1].Vigente = true
	sola := []dominio.OfertaTicket{ofEscalera(4)}
	casos := []struct {
		nombre        string
		ofertas       []dominio.OfertaTicket
		producto      int64
		tipo          string
		precio        int64
		pack          bool
		desde, quiero int64 // desde 0 = nada
	}{
		{"el primero", sola, ofYogur, "NORMAL", 200_000, false, 2, 175_000},
		{"bajó el precio: el segundo", sola, ofYogur, "NORMAL", 170_000, false, 3, 165_000},
		{"solo el último", sola, ofYogur, "NORMAL", 150_000, false, 6, 149_000},
		{"ninguno mejora", sola, ofYogur, "NORMAL", 149_000, false, 0, 0},
		{"contra la oferta de precio de hoy", conPrecio, ofYogur, "NORMAL", 200_000, false, 3, 165_000},
		{"pack", sola, ofYogur, "NORMAL", 200_000, true, 0, 0},
		{"pesable", sola, ofYogur, "PESABLE", 200_000, false, 0, 0},
		{"otro producto", sola, ofPan, "NORMAL", 200_000, false, 0, 0},
		{"apagada", []dominio.OfertaTicket{apagar(ofEscalera(4))}, ofYogur, "NORMAL", 200_000, false, 0, 0},
	}
	for _, c := range casos {
		got := dominio.MejorEscalon(c.ofertas, c.producto, c.tipo, ptrCentavos(c.precio), c.pack)
		if c.desde == 0 {
			if got != nil {
				t.Errorf("%s: %+v; quiero nada", c.nombre, *got)
			}
			continue
		}
		if got == nil || *got != (dominio.PorEscalera{OfertaID: 4, CantidadDesde: c.desde, PrecioCentavos: dinero.Centavos(c.quiero)}) {
			t.Errorf("%s: %+v; quiero %d o más a %d", c.nombre, got, c.desde, c.quiero)
		}
	}
	if got := dominio.MejorEscalon(sola, ofYogur, "NORMAL", nil, false); got != nil {
		t.Errorf("sin precio: %+v", *got)
	}
}

// RF-14, RF-30: entre dos escaleras del mismo producto gana la que pide menos unidades; a igual cantidad, la más
// barata; a igual precio, la de vigencia más nueva y después la de ID mayor. No depende del orden de la lista.
func TestMejorEscalon_DosEscaleras(t *testing.T) {
	nueva := func(id, desde, precio int64, dia int) dominio.OfertaTicket {
		o := escaleraCon(id, escalonT(desde, precio))
		o.VigenciaDesde = time.Date(2026, 12, dia, 0, 0, 0, 0, time.UTC)
		return o
	}
	casos := []struct {
		nombre string
		a, b   dominio.OfertaTicket
		quiero dominio.PorEscalera
	}{
		{"menos unidades, aunque sea más cara", nueva(4, 2, 175_000, 1), nueva(9, 3, 160_000, 20),
			dominio.PorEscalera{OfertaID: 4, CantidadDesde: 2, PrecioCentavos: 175_000}},
		{"igual cantidad: la más barata", nueva(4, 3, 160_000, 1), nueva(9, 3, 165_000, 20),
			dominio.PorEscalera{OfertaID: 4, CantidadDesde: 3, PrecioCentavos: 160_000}},
		{"igual todo: la vigencia más nueva", nueva(4, 2, 175_000, 20), nueva(9, 2, 175_000, 1),
			dominio.PorEscalera{OfertaID: 4, CantidadDesde: 2, PrecioCentavos: 175_000}},
		{"igual vigencia: el ID mayor", nueva(4, 2, 175_000, 1), nueva(9, 2, 175_000, 1),
			dominio.PorEscalera{OfertaID: 9, CantidadDesde: 2, PrecioCentavos: 175_000}},
	}
	for _, c := range casos {
		for _, ofertas := range [][]dominio.OfertaTicket{{c.a, c.b}, {c.b, c.a}} {
			got := dominio.MejorEscalon(ofertas, ofYogur, "NORMAL", ptrCentavos(200_000), false)
			if got == nil || *got != c.quiero {
				t.Errorf("%s (primera %d): %+v; quiero %+v", c.nombre, ofertas[0].ID, got, c.quiero)
			}
		}
	}
}

// RF-14, RN-18: en un grupo, el producto que ya está más barato que todos los escalones suma unidades igual y queda a
// su precio (hallazgo D1). A vale $2.000, B $1.700 y la escalera es «2 o más a $1.750».
func TestEscalera_GrupoConProductoMasBaratoQueElEscalon(t *testing.T) {
	o := escaleraCon(4, escalonT(2, 175_000))
	o.Mezcla = true
	o.Items = []dominio.ItemOfertaTicket{ofItem(ofComun, dominio.RolItem, 1000, 200_000), ofItem(ofZero, dominio.RolItem, 1000, 170_000)}
	ofertas := []dominio.OfertaTicket{o}
	a := dominio.ProductoTicket{ProductoID: ofComun, Nombre: "A", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(200_000), UnidadesPorPack: 1}
	b := dominio.ProductoTicket{ProductoID: ofZero, Nombre: "B", Tipo: "NORMAL", PrecioVentaCentavos: ptrCentavos(170_000), UnidadesPorPack: 1}
	casos := []struct {
		nombre    string
		productos []dominio.ProductoTicket
		total     int64
		ajustes   []int64
	}{
		{"1 A", []dominio.ProductoTicket{a}, 200_000, nil},
		{"1 B", []dominio.ProductoTicket{b}, 170_000, nil},
		{"1 A + 1 B", []dominio.ProductoTicket{a, b}, 345_000, []int64{-25_000}},
		{"1 B + 1 A", []dominio.ProductoTicket{b, a}, 345_000, []int64{-25_000}},
		{"2 B", []dominio.ProductoTicket{b, b}, 340_000, nil},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			v := ofVenta(t)
			for _, p := range c.productos {
				escanear(t, v, p, 1, ofertas)
			}
			total(t, v, c.total)
			var got []int64
			for _, aj := range ofAjustes(v, 4) {
				got = append(got, int64(aj.ImporteCentavos))
			}
			if !slices.Equal(got, c.ajustes) {
				t.Errorf("ajustes %v; quiero %v", got, c.ajustes)
			}
		})
	}
}

// RN-18: una escalera terminada no descuenta de más cuando a una línea ya marcada se le suman unidades.
func TestEscalera_TerminadaNoDescuentaLasUnidadesSumadas(t *testing.T) {
	vigentes := []dominio.OfertaTicket{ofEscalera(4)}
	v := ofVenta(t)
	escanear(t, v, yogur(), 2, vigentes)
	total(t, v, 350_000)
	// La línea marcada pasa de 2 a 6 unidades.
	if _, _, err := v.AgregarProducto(yogur().ConOferta(vigentes), 4, true, ofAhora); err != nil {
		t.Fatal(err)
	}
	if v.Items[0].CantidadMilesimas != 6000 || v.Items[0].OfertaID == nil {
		t.Fatalf("la línea marcada tenía que quedar en 6: %+v", v.Items)
	}
	terminada := ofEscalera(4)
	terminada.Vigente = false
	aplicar(t, v, []dominio.OfertaTicket{terminada})
	total(t, v, 1_150_000) // conserva los $500 puestos; vigente serían $8.940
	controlarAjustes(t, v, 4, map[int64]int64{v.Items[0].ID: -50_000})
}

// RF-14, RF-02: «+», Supr de una unidad, deshacer y la espera recalculan el escalón sobre lo que queda.
func TestEscalera_SumarQuitarDeshacerYEspera(t *testing.T) {
	ofertas := []dominio.OfertaTicket{ofEscalera(4)}
	v := ofVenta(t)
	for _, quiero := range []int64{200_000, 350_000, 495_000} {
		escanear(t, v, yogur(), 1, ofertas)
		total(t, v, quiero)
	}
	if len(ofAjustes(v, 4)) != 1 || v.Items[0].CantidadMilesimas != 3000 {
		t.Fatalf("líneas %+v", v.Items)
	}
	linea := v.Items[0].ID
	quitar := func(quiero int64) {
		t.Helper()
		if _, err := v.SuprimirItem(linea); err != nil {
			t.Fatal(err)
		}
		aplicar(t, v, ofertas)
		total(t, v, quiero)
	}
	antes := slices.Clone(v.Items)
	quitar(350_000)
	if err := v.RestaurarItems(linea, antes); err != nil {
		t.Fatal(err)
	}
	aplicar(t, v, ofertas)
	total(t, v, 495_000)
	quitar(350_000)
	quitar(200_000)
	controlarAjustes(t, v, 4, map[int64]int64{})

	escanear(t, v, yogur(), 5, ofertas)
	total(t, v, 894_000)
	if err := v.Pausar(ofAhora); err != nil {
		t.Fatal(err)
	}
	if err := v.Retomar(ofAhora); err != nil {
		t.Fatal(err)
	}
	cambios, err := v.AplicarOfertas(ofertas, ofAhora)
	ofSinCambios(t, cambios, err)
	total(t, v, 894_000)
}

// RN-18, RN-25: terminada o apagada conserva lo puesto, no toma nada nuevo y al quitar baja de escalón.
func TestEscalera_TerminadaOApagada(t *testing.T) {
	terminar := func(o dominio.OfertaTicket) dominio.OfertaTicket { o.Vigente = false; return o }
	for nombre, fin := range map[string]func(dominio.OfertaTicket) dominio.OfertaTicket{"terminada": terminar, "apagada": apagar} {
		t.Run(nombre, func(t *testing.T) {
			vigentes := []dominio.OfertaTicket{ofEscalera(4)}
			v := ofVenta(t)
			escanear(t, v, yogur(), 3, vigentes)
			total(t, v, 495_000)
			ofertas := []dominio.OfertaTicket{fin(ofEscalera(4))}
			aplicar(t, v, ofertas)
			total(t, v, 495_000)
			// La caja ya no le pasa la terminada a ConOferta; la apagada sí, y no se pone.
			nuevas := []dominio.OfertaTicket{}
			if ofertas[0].Apagada {
				nuevas = ofertas
			}
			if _, _, err := v.AgregarProducto(yogur().ConOferta(nuevas), 3, true, ofAhora); err != nil {
				t.Fatal(err)
			}
			aplicar(t, v, ofertas)
			total(t, v, 1_095_000) // no llega al escalón de 6
			primera := v.Items[0].ID
			for _, quiero := range []int64{950_000, 800_000} { // 2 al escalón de 2; 1 a precio normal
				if _, err := v.SuprimirItem(primera); err != nil {
					t.Fatal(err)
				}
				aplicar(t, v, ofertas)
				total(t, v, quiero)
			}
		})
	}
}
