// RF-16 RF-14 T-PC5-03 (tanda 2) "Cartel A4": textos del cartel por tipo de oferta (función pura).
//
// API que dev-backend tiene que crear en ofertas/dominio (cartel.go y porcentaje.go):
//
//	type Cartel struct { Comercio, Titulo string; Productos []string; Destacado, Detalle, Vigencia string }
//	func ArmarCartel(o Oferta, comercio string, zona *time.Location) (Cartel, error)
//	func FormatearPorcentaje(pb dinero.PuntosBasicos) string
//
// Decisiones de qa-pruebas donde el plan no fija el detalle: Productos lista los ítems en el orden de o.Items
// (en CRUZADA, disparadores y después complementos, cada uno con su cantidad); Detalle va vacío salvo en CRUZADA;
// en CRUZADA el complemento del Detalle se escribe igual que en Productos («100 g de Queso»).
package dominio_test

import (
	"reflect"
	"testing"
	"time"
	_ "time/tzdata"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

func zonaBA(t *testing.T) *time.Location {
	t.Helper()
	z, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		t.Fatal(err)
	}
	return z
}

func utc(s string) time.Time {
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return v
}

func TestFormatearPorcentaje(t *testing.T) {
	for pb, quiero := range map[dinero.PuntosBasicos]string{1500: "15 %", 1250: "12,5 %", 1205: "12,05 %", 500: "5 %", 10000: "100 %"} {
		if got := dominio.FormatearPorcentaje(pb); got != quiero {
			t.Errorf("FormatearPorcentaje(%d) = %q; quiero %q", pb, got, quiero)
		}
	}
}

func item(nombre string, rol dominio.Rol, cant dinero.Milesimas, tipo string) dominio.ItemOferta {
	return dominio.ItemOferta{Nombre: nombre, Rol: rol, CantidadMilesimas: cant, TipoProducto: tipo}
}

var (
	cDesde = utc("2026-12-20T03:00:00Z") // 00:00 del 20/12 en Buenos Aires
	cHasta = utc("2027-01-01T02:59:59Z") // 23:59:59 del 31/12/2026 en Buenos Aires
	cVig   = "Del 20/12/2026 al 31/12/2026"
)

// RF-16 RF-14 @PC-5 HU-02 "Cartel de cada tipo de oferta": producto, precio o regla y vigencia.
func TestArmarCartel_PorTipo(t *testing.T) {
	n, p := dominio.TipoProductoNormal, dominio.TipoProductoPesable
	casos := []struct {
		nombre   string
		oferta   dominio.Oferta
		comercio string
		quiero   dominio.Cartel
	}{
		{"PRECIO", dominio.Oferta{Titulo: "Yogur de oferta", Tipo: dominio.TipoPrecio, PrecioCentavos: 125050,
			VigenciaDesde: cDesde, VigenciaHasta: cHasta, Items: []dominio.ItemOferta{item("Tregar Yogur Bebible 900ml", dominio.RolItem, 1000, n)}},
			"El Molino", dominio.Cartel{Comercio: "El Molino", Titulo: "Yogur de oferta", Productos: []string{"Tregar Yogur Bebible 900ml"},
				Destacado: "$1.250,50", Vigencia: cVig}},
		{"PRECIO sin comercio", dominio.Oferta{Titulo: "Pan", Tipo: dominio.TipoPrecio, PrecioCentavos: 100000,
			VigenciaDesde: cDesde, VigenciaHasta: cHasta, Items: []dominio.ItemOferta{item("Pan", dominio.RolItem, 1000, n)}},
			"", dominio.Cartel{Titulo: "Pan", Productos: []string{"Pan"}, Destacado: "$1.000", Vigencia: cVig}},
		{"CANTIDAD", dominio.Oferta{Titulo: "2 Yogures a $3.500", Tipo: dominio.TipoCantidad, CantidadMinima: 2, PrecioCentavos: 350000,
			VigenciaDesde: cDesde, VigenciaHasta: cHasta, Items: []dominio.ItemOferta{item("Tregar Yogur Bebible 900ml", dominio.RolItem, 1000, n)}},
			"El Molino", dominio.Cartel{Comercio: "El Molino", Titulo: "2 Yogures a $3.500", Productos: []string{"Tregar Yogur Bebible 900ml"},
				Destacado: "2 x $3.500", Vigencia: cVig}},
		{"COMBO", dominio.Oferta{Titulo: "Combo merienda", Tipo: dominio.TipoCombo, PrecioCentavos: 250000,
			VigenciaDesde: cDesde, VigenciaHasta: cHasta, Items: []dominio.ItemOferta{
				item("Hamburguesa", dominio.RolItem, 1000, n), item("Yogur", dominio.RolItem, 2000, n)}},
			"El Molino", dominio.Cartel{Comercio: "El Molino", Titulo: "Combo merienda", Productos: []string{"Hamburguesa", "2 x Yogur"},
				Destacado: "$2.500", Vigencia: cVig}},
		{"CRUZADA en pesos con pesable", dominio.Oferta{Titulo: "Hamburguesa + queso", Tipo: dominio.TipoCruzada, DescuentoCentavos: 42000,
			VigenciaDesde: cDesde, VigenciaHasta: cHasta, Items: []dominio.ItemOferta{
				item("Hamburguesa", dominio.RolDisparador, 1000, n), item("Queso", dominio.RolComplemento, 100, p)}},
			"El Molino", dominio.Cartel{Comercio: "El Molino", Titulo: "Hamburguesa + queso", Productos: []string{"Hamburguesa", "100 g de Queso"},
				Destacado: "$420 menos", Detalle: "Llevando Hamburguesa: $420 menos en 100 g de Queso", Vigencia: cVig}},
		{"CRUZADA en porcentaje con dos disparadores", dominio.Oferta{Titulo: "Lleve y ahorre", Tipo: dominio.TipoCruzada, DescuentoPB: 1250,
			VigenciaDesde: cDesde, VigenciaHasta: cHasta, Items: []dominio.ItemOferta{
				item("Hamburguesa", dominio.RolDisparador, 1000, n), item("Pan", dominio.RolDisparador, 1000, n), item("Yogur", dominio.RolComplemento, 1000, n)}},
			"El Molino", dominio.Cartel{Comercio: "El Molino", Titulo: "Lleve y ahorre", Productos: []string{"Hamburguesa", "Pan", "Yogur"},
				Destacado: "12,5 % menos", Detalle: "Llevando Hamburguesa y Pan: 12,5 % menos en Yogur", Vigencia: cVig}},
		{"CRUZADA con tres disparadores y 15 %", dominio.Oferta{Titulo: "Tres", Tipo: dominio.TipoCruzada, DescuentoPB: 1500,
			VigenciaDesde: cDesde, VigenciaHasta: cHasta, Items: []dominio.ItemOferta{
				item("A", dominio.RolDisparador, 1000, n), item("B", dominio.RolDisparador, 1000, n),
				item("C", dominio.RolDisparador, 1000, n), item("Queso", dominio.RolComplemento, 1500, p)}},
			"", dominio.Cartel{Titulo: "Tres", Productos: []string{"A", "B", "C", "1,5 kg de Queso"},
				Destacado: "15 % menos", Detalle: "Llevando A, B y C: 15 % menos en 1,5 kg de Queso", Vigencia: cVig}},
		// T-NUE-158 (hallazgo A3): los escalones van todos en el destacado, sin un precio de oferta suelto.
		{"ESCALERA", dominio.Oferta{Titulo: "Leche por escalera", Tipo: dominio.TipoEscalera, VigenciaDesde: cDesde, VigenciaHasta: cHasta,
			Escalones: []dominio.Escalon{{CantidadDesde: 2, PrecioCentavos: 175_000}, {CantidadDesde: 3, PrecioCentavos: 165_000},
				{CantidadDesde: 6, PrecioCentavos: 149_000}},
			Items: []dominio.ItemOferta{{Nombre: "Leche 1 L", Rol: dominio.RolItem, CantidadMilesimas: 1000, TipoProducto: n, PrecioNormalCentavos: 185_000}}},
			"El Molino", dominio.Cartel{Comercio: "El Molino", Titulo: "Leche por escalera", Productos: []string{"Leche 1 L"},
				Destacado: "2 o más a $1.750 c/u, 3 o más a $1.650 c/u, 6 o más a $1.490 c/u",
				Detalle:   "Llevando 1: $1.850", Vigencia: cVig}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dominio.ArmarCartel(c.oferta, c.comercio, zonaBA(t))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.quiero) {
				t.Errorf("ArmarCartel =\n%+v\nquiero\n%+v", got, c.quiero)
			}
		})
	}
}

func TestArmarCartel_CantidadPesable(t *testing.T) {
	for cant, quiero := range map[dinero.Milesimas]string{100: "100 g de Queso", 999: "999 g de Queso", 1000: "1 kg de Queso",
		1500: "1,5 kg de Queso", 2250: "2,25 kg de Queso", 2000: "2 kg de Queso"} {
		o := dominio.Oferta{Titulo: "t", Tipo: dominio.TipoCruzada, DescuentoCentavos: 1000, VigenciaDesde: cDesde, VigenciaHasta: cHasta,
			Items: []dominio.ItemOferta{item("Pan", dominio.RolDisparador, 1000, dominio.TipoProductoNormal), item("Queso", dominio.RolComplemento, cant, dominio.TipoProductoPesable)}}
		got, err := dominio.ArmarCartel(o, "", zonaBA(t))
		if err != nil {
			t.Fatal(err)
		}
		if got.Productos[1] != quiero {
			t.Errorf("%d g -> %q; quiero %q", cant, got.Productos[1], quiero)
		}
	}
}

// RF-16 convención de fechas: se muestran en Buenos Aires aunque se guarden en UTC.
func TestArmarCartel_Vigencia(t *testing.T) {
	casos := []struct{ nombre, cDesde, cHasta, quiero string }{
		{"fin de día en Buenos Aires (02:59:59Z del 1/1)", "2026-12-20T03:00:00Z", "2027-01-01T02:59:59Z", "Del 20/12/2026 al 31/12/2026"},
		{"las 03:00:00Z (00:00 AR) cierra el día anterior: hasta inclusiva, PC-5 H5", "2026-12-20T03:00:00Z", "2027-01-01T03:00:00Z", "Del 20/12/2026 al 31/12/2026"},
		{"un segundo antes del inicio local", "2026-12-20T02:59:59Z", "2026-12-25T10:00:00Z", "Del 19/12/2026 al 25/12/2026"},
		{"mismo día", "2026-12-20T03:00:00Z", "2026-12-21T02:59:59.999Z", "Válida el 20/12/2026"},
		{"mismo día a media jornada", "2026-12-20T13:00:00Z", "2026-12-20T20:00:00Z", "Válida el 20/12/2026"},
		{"cambio de año", "2026-12-31T15:00:00Z", "2027-01-02T15:00:00Z", "Del 31/12/2026 al 02/01/2027"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			o := dominio.Oferta{Titulo: "t", Tipo: dominio.TipoPrecio, PrecioCentavos: 100, VigenciaDesde: utc(c.cDesde), VigenciaHasta: utc(c.cHasta),
				Items: []dominio.ItemOferta{item("Pan", dominio.RolItem, 1000, dominio.TipoProductoNormal)}}
			got, err := dominio.ArmarCartel(o, "", zonaBA(t))
			if err != nil {
				t.Fatal(err)
			}
			if got.Vigencia != c.quiero {
				t.Errorf("Vigencia = %q; quiero %q", got.Vigencia, c.quiero)
			}
		})
	}
}

func TestArmarCartel_TipoDesconocido(t *testing.T) {
	_, err := dominio.ArmarCartel(dominio.Oferta{Titulo: "x", Tipo: "RARO", VigenciaDesde: cDesde, VigenciaHasta: cHasta}, "", zonaBA(t))
	if err == nil {
		t.Fatal("un tipo desconocido tiene que dar error")
	}
}
