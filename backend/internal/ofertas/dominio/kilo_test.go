// RF-14 RF-16 RF-85 RN-18 RN-25 CP-88 @PC-5 HU-11, propuesta 0130 (T-NUE-135): oferta de precio por kilo.
package dominio_test

import (
	"testing"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

// tomate es la oferta de CP-88: $2.000/kg, costo $1.000/kg, piso 15 %.
func tomate(precio dinero.Centavos, rubro string) dominio.Oferta {
	return dominio.Oferta{Titulo: "Tomate de oferta", Tipo: dominio.TipoPrecio, PrecioCentavos: precio, MargenMinimoPB: 1500,
		VigenciaDesde: cDesde, VigenciaHasta: cHasta,
		Items: []dominio.ItemOferta{{ProductoID: 9, Nombre: "Tomate", RubroNombre: rubro, Rol: dominio.RolItem, CantidadMilesimas: 1000,
			TipoProducto: dominio.TipoProductoPesable, PrecioNormalCentavos: 200_000, CostoCentavos: 100_000, CostoReal: true}}}
}

// CP-88: el piso es por kilo: $1.150 pasa y $1.149 no.
func TestCP88_PisoPorKilo(t *testing.T) {
	for _, c := range []struct {
		precio dinero.Centavos
		cumple bool
	}{{115_000, true}, {114_900, false}} {
		o := tomate(c.precio, "")
		if err := o.Validar(); err != nil {
			t.Fatalf("Validar: %v", err)
		}
		ev, err := dominio.Evaluar(o)
		if err != nil {
			t.Fatal(err)
		}
		if ev.CumplePiso != c.cumple || ev.MargenCentavos != c.precio-100_000 {
			t.Errorf("$%d/kg: %+v; quiero cumple = %v", c.precio, ev, c.cumple)
		}
	}
}

// RF-16: el cartel de una oferta por kilo dice «el kilo», sin «1 kg de».
func TestArmarCartel_PorKilo(t *testing.T) {
	c, err := dominio.ArmarCartel(tomate(150_000, ""), "", zonaBA(t))
	if err != nil {
		t.Fatal(err)
	}
	if c.Destacado != "$1.500 el kilo" || len(c.Productos) != 1 || c.Productos[0] != "Tomate" {
		t.Errorf("cartel = %q %v", c.Destacado, c.Productos)
	}
}

// RF-16 (lámina 0130-3): la verdulería muestra grande el kilo y la fiambrería los 100 g, con su «antes».
func TestPartesCartel_PorKiloDestaca(t *testing.T) {
	for rubro, destacar := range map[string]string{"Verdulería": "KG", "Fiambrería": "100", "FIAMBRERIA": "100", "": "KG"} {
		u := armar(t, entrada(t, tomate(150_000, rubro))).PrecioUnidad
		if u == nil || u.Destacar == nil || *u.Destacar != destacar || u.PorUnidadCentavos != 150_000 || u.Por100Centavos != 15_000 ||
			u.AntesPor100Centavos == nil || *u.AntesPor100Centavos != 20_000 ||
			u.AhorroPor100Centavos == nil || *u.AhorroPor100Centavos != 5_000 {
			t.Errorf("%q: precio_unidad = %+v; quiero destacar %s, antes 20000 y ahorro 5000 los 100 g", rubro, u, destacar)
		}
	}
	// La versión cambia con el rubro (cambia lo impreso) y sin ahorro no hay «antes».
	if armar(t, entrada(t, tomate(150_000, "Verdulería"))).Version == armar(t, entrada(t, tomate(150_000, "Fiambrería"))).Version {
		t.Error("la versión no cambió al cambiar lo que va en grande")
	}
	if u := armar(t, entrada(t, tomate(200_000, ""))).PrecioUnidad; u.AntesPor100Centavos != nil {
		t.Errorf("sin ahorro: antes = %d", *u.AntesPor100Centavos)
	}
	// Un producto por unidad con contenido sigue igual.
	it := itemP(1, "Fideos", 100_000, 1000)
	it.ContenidoMilesimas, it.UnidadContenido = 500, "G"
	if u := armar(t, entrada(t, dominio.Oferta{Tipo: dominio.TipoPrecio, PrecioCentavos: 80_000, Items: []dominio.ItemOferta{it}})).PrecioUnidad; u == nil || u.Destacar != nil || u.AntesPor100Centavos != nil {
		t.Errorf("por unidad: %+v; quiero sin destacar ni antes", u)
	}
}

// RF-85 b (lámina 0130-1): por kilo «necesitás» se redondea al gramo, no al kilo entero.
func TestNecesitaPorDia_PorKilo(t *testing.T) {
	if n, ok := dominio.NecesitaPorDia(11_433, 100_000, 50_000, 1); !ok || n != 22_866 {
		t.Errorf("NecesitaPorDia = %d, %v; quiero 22866", n, ok)
	}
}
