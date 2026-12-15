// RF-57 RF-73 @PC-5 HU-11 HU-22 T-PC5-02: texto propuesto y vigencia escrita de la imagen de una oferta.
//
// API que dev-backend tiene que crear (ofertas/dominio/publicacion.go, funciones puras):
//
//	func TextoPropuesto(o Oferta, loc *time.Location) string
//	func TextoVigencia(desde, hasta time.Time, loc *time.Location) string
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

var ba = time.FixedZone("America/Argentina/Buenos_Aires", -3*3600)

// Del 18/12 00:00 BA al 20/12 23:59:59.999 BA (UTC-3), como lo guarda el ABM.
var (
	desde18 = time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC)
	hasta20 = time.Date(2026, 12, 21, 2, 59, 59, int(999*time.Millisecond), time.UTC)
)

func it(nombre string, cant int64, rol dominio.Rol, tipo string) dominio.ItemOferta {
	return dominio.ItemOferta{Nombre: nombre, CantidadMilesimas: dinero.Milesimas(cant), Rol: rol, TipoProducto: tipo}
}

// RF-57 RF-73 HU-11 HU-22 «Fiambre/yogur por importe»: un texto por tipo, tres líneas.
func TestTextoPropuesto(t *testing.T) {
	const vig = "Válido del 18/12 al 20/12."
	norm, pes := dominio.TipoProductoNormal, dominio.TipoProductoPesable
	casos := []struct {
		nombre string
		o      dominio.Oferta
		quiero string
	}{
		{"PRECIO", dominio.Oferta{Titulo: "Hamburguesa en oferta", Tipo: dominio.TipoPrecio, PrecioCentavos: 150000,
			Items: []dominio.ItemOferta{it("Hamburguesa", 1000, dominio.RolItem, norm)}},
			"¡Oferta! Hamburguesa en oferta\nHamburguesa a $1.500.\n" + vig},
		{"CANTIDAD ejemplo HU-11", dominio.Oferta{Titulo: "2 Yogures Tregar 900ml a $3.500", Tipo: dominio.TipoCantidad,
			CantidadMinima: 2, PrecioCentavos: 350000,
			Items: []dominio.ItemOferta{it("Tregar Yogur Bebible 900ml", 1000, dominio.RolItem, norm)}},
			"¡Oferta! 2 Yogures Tregar 900ml a $3.500\n2 Tregar Yogur Bebible 900ml por $3.500.\n" + vig},
		{"COMBO 2 ítems", dominio.Oferta{Titulo: "Combo hamburguesa", Tipo: dominio.TipoCombo, PrecioCentavos: 230000,
			Items: []dominio.ItemOferta{it("Hamburguesa", 1000, dominio.RolItem, norm), it("Pan", 1000, dominio.RolItem, norm)}},
			"¡Oferta! Combo hamburguesa\nHamburguesa + Pan por $2.300.\n" + vig},
		{"COMBO 3 ítems con cantidad mayor a 1 y decimal", dominio.Oferta{Titulo: "Merienda", Tipo: dominio.TipoCombo, PrecioCentavos: 450000,
			Items: []dominio.ItemOferta{it("Hamburguesa", 1000, dominio.RolItem, norm), it("Pan lactal", 2000, dominio.RolItem, norm),
				it("Yogur frutilla", 1500, dominio.RolItem, norm)}},
			"¡Oferta! Merienda\nHamburguesa + 2 Pan lactal + 1,5 Yogur frutilla por $4.500.\n" + vig},
		{"CRUZADA en pesos, complemento pesable 100 g", dominio.Oferta{Titulo: "Hamburguesa + cheddar", Tipo: dominio.TipoCruzada,
			DescuentoCentavos: 30000,
			Items:             []dominio.ItemOferta{it("Hamburguesa", 1000, dominio.RolDisparador, norm), it("Cheddar", 100, dominio.RolComplemento, pes)}},
			"¡Oferta! Hamburguesa + cheddar\nLlevando Hamburguesa, 100 g de Cheddar con $300 menos.\n" + vig},
		{"CRUZADA en %, dos disparadores y complemento 1,5 kg", dominio.Oferta{Titulo: "Hamburguesas y pan", Tipo: dominio.TipoCruzada,
			DescuentoPB: 1250,
			Items: []dominio.ItemOferta{it("Hamburguesa", 2000, dominio.RolDisparador, norm), it("Pan", 1000, dominio.RolDisparador, norm),
				it("Cheddar", 1500, dominio.RolComplemento, pes)}},
			"¡Oferta! Hamburguesas y pan\nLlevando 2 Hamburguesa + Pan, 1,5 kg de Cheddar con 12,5 % menos.\n" + vig},
		{"CRUZADA 15 % entero y 1 kg justo", dominio.Oferta{Titulo: "Queso", Tipo: dominio.TipoCruzada, DescuentoPB: 1500,
			Items: []dominio.ItemOferta{it("Pan", 1000, dominio.RolDisparador, norm), it("Cheddar", 1000, dominio.RolComplemento, pes)}},
			"¡Oferta! Queso\nLlevando Pan, 1 kg de Cheddar con 15 % menos.\n" + vig},
		{"precio con centavos", dominio.Oferta{Titulo: "Especial", Tipo: dominio.TipoPrecio, PrecioCentavos: 125050,
			Items: []dominio.ItemOferta{it("Queso en barra", 1000, dominio.RolItem, norm)}},
			"¡Oferta! Especial\nQueso en barra a $1.250,50.\n" + vig},
		{"producto dado de baja", dominio.Oferta{Titulo: "Viejo", Tipo: dominio.TipoPrecio, PrecioCentavos: 100000,
			Items: []dominio.ItemOferta{it("Producto dado de baja", 1000, dominio.RolItem, norm)}},
			"¡Oferta! Viejo\nProducto dado de baja a $1.000.\n" + vig},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			c.o.VigenciaDesde, c.o.VigenciaHasta = desde18, hasta20
			if got := dominio.TextoPropuesto(c.o, ba); got != c.quiero {
				t.Errorf("TextoPropuesto =\n%q\nquiero\n%q", got, c.quiero)
			}
		})
	}
}

// RF-57: fechas dd/mm en hora argentina; el último día es el de hasta − 1 ms.
func TestTextoVigencia(t *testing.T) {
	ms := time.Millisecond
	casos := []struct {
		nombre       string
		desde, hasta time.Time
		quiero       string
	}{
		{"varios días", desde18, hasta20, "Válido del 18/12 al 20/12."},
		{"mismo día: solo el", desde18, time.Date(2026, 12, 19, 2, 59, 59, int(999*ms), time.UTC), "Válido solo el 18/12."},
		{"fin a las 23:59:59.999 BA", desde18, time.Date(2026, 12, 20, 2, 59, 59, int(999*ms), time.UTC), "Válido del 18/12 al 19/12."},
		{"fin justo a las 00:00 BA no muestra el día siguiente", desde18, time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC), "Válido del 18/12 al 20/12."},
		{"inicio 23:00 BA del día anterior (ya es día siguiente en UTC)", time.Date(2026, 12, 18, 2, 0, 0, 0, time.UTC), hasta20, "Válido del 17/12 al 20/12."},
		{"cruce de año", time.Date(2026, 12, 30, 3, 0, 0, 0, time.UTC), time.Date(2027, 1, 3, 3, 0, 0, 0, time.UTC), "Válido del 30/12 al 02/01."},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.TextoVigencia(c.desde, c.hasta, ba); got != c.quiero {
				t.Errorf("TextoVigencia = %q; quiero %q", got, c.quiero)
			}
		})
	}
}
