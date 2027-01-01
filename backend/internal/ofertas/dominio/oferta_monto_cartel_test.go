// RF-14, RF-16, RN-31 (T-NUE-160, tanda 1c): la oferta por monto en porcentaje, su cartel y su texto.
package dominio_test

import (
	"slices"
	"testing"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/reloj"
)

// RN-31: como la oferta por categoría, va producto por producto: no se fuerza con PIN ni se apaga entera.
func TestEnPorcentaje_RN31(t *testing.T) {
	for tipo, quiero := range map[dominio.TipoOferta]bool{
		dominio.TipoCategoria: true, dominio.TipoMonto: true, dominio.TipoPrecio: false,
		dominio.TipoCantidad: false, dominio.TipoCombo: false, dominio.TipoCruzada: false, dominio.TipoEscalera: false,
	} {
		if got := dominio.EnPorcentaje(tipo); got != quiero {
			t.Errorf("EnPorcentaje(%s) = %v", tipo, got)
		}
	}
	if !dominio.CartelPropio(dominio.TipoMonto) {
		t.Error("el monto tiene solo su cartel")
	}
}

// RF-16: «5 % menos llevando $30.000 o más, en productos participantes», sin precios ni productos.
func TestPartesCartelMonto_RF16(t *testing.T) {
	p := armar(t, entrada(t, porMonto()))
	if p.Banda != "OFERTA" || p.DescuentoPB == nil || *p.DescuentoPB != 500 ||
		p.MontoMinimoCentavos == nil || *p.MontoMinimoCentavos != 3_000_000 ||
		p.Condicion == nil || *p.Condicion != "en productos participantes" {
		t.Fatalf("%+v", p)
	}
	if len(p.Productos) != 0 || p.PrecioCentavos != nil || p.AntesCentavos != nil || p.AhorroCentavos != nil ||
		p.Porcentaje != nil || p.PrecioUnidad != nil || p.Categoria != nil {
		t.Fatalf("no lleva productos ni precios: %+v", p)
	}
	if !slices.Equal(p.Modelos.Vertical, []string{"monto"}) || !slices.Equal(p.Modelos.A4, []string{"monto"}) ||
		len(p.Modelos.Horizontal) != 0 || len(p.Modelos.Tira) != 0 {
		t.Fatalf("modelos %+v", p.Modelos)
	}
	otro := porMonto()
	otro.MontoMinimoCentavos++
	if armar(t, entrada(t, otro)).Version == p.Version {
		t.Error("cambiar el importe tiene que cambiar la versión del papel")
	}
}

// RF-16, RF-57: los textos del cartel y de WhatsApp.
func TestTextosMonto_RF16(t *testing.T) {
	c, err := dominio.ArmarCartel(porMonto(), "", reloj.ZonaAR())
	if err != nil {
		t.Fatal(err)
	}
	if c.Destacado != "5 % menos" || c.Detalle != "llevando $30.000 o más, en productos participantes" || len(c.Productos) != 0 {
		t.Fatalf("%+v", c)
	}
	if got := dominio.FraseMonto(500, 3_000_000); got != "*5 % menos* llevando $30.000 o más, en productos participantes" {
		t.Errorf("frase = %q", got)
	}
}
