// RF-15 CP-76 (T-PC6-21, tanda 1): textos de las seis marcas de un modelo y su
// versión. Contrato (catalogo/dominio):
//
//	type TextosEtiqueta struct{ Nombre, Precio, PrecioKilo, Precio100g, Antes, Fecha string }
//	func TextosDeEtiqueta(d DatosEtiqueta, antes *dinero.Centavos) TextosEtiqueta
//	func VersionEtiqueta(productoID int64, tipo Tipo, t TextosEtiqueta, codigoBarras string) string // 16 hex
//
// Precio y precio_kilo salen sin sufijo ("$12.345,05"): el «/kg» lo escribe el modelo.
package dominio_test

import (
	"regexp"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func pCent(c dinero.Centavos) *dinero.Centavos { return &c }

// RF-15: unidad, pesable (100 g = kg/10, mitad lejos de cero), antes y fecha de Buenos Aires.
func TestTextosEtiqueta(t *testing.T) {
	// 2026-11-30 02:30 UTC = 29/11/2026 23:30 en Buenos Aires.
	cuando := time.Date(2026, 11, 30, 2, 30, 0, 0, time.UTC)
	casos := []struct {
		nombre string
		d      dominio.DatosEtiqueta
		antes  *dinero.Centavos
		want   dominio.TextosEtiqueta
	}{
		{"unidad sin anterior", dominio.DatosEtiqueta{Nombre: "Yerba Playadito 1 kg", PrecioCentavos: 450_000, PrecioActualizadoEn: cuando}, nil,
			dominio.TextosEtiqueta{Nombre: "Yerba Playadito 1 kg", Precio: "$4.500", Fecha: "29/11/2026"}},
		{"unidad con anterior", dominio.DatosEtiqueta{Nombre: "Yerba", PrecioCentavos: 450_000, PrecioActualizadoEn: cuando}, pCent(420_050),
			dominio.TextosEtiqueta{Nombre: "Yerba", Precio: "$4.500", Antes: "$4.200,50", Fecha: "29/11/2026"}},
		{"anterior igual al actual queda vacío", dominio.DatosEtiqueta{Nombre: "Yerba", PrecioCentavos: 450_000, PrecioActualizadoEn: cuando}, pCent(450_000),
			dominio.TextosEtiqueta{Nombre: "Yerba", Precio: "$4.500", Fecha: "29/11/2026"}},
		{"pesable $12.000/kg (HU-02)", dominio.DatosEtiqueta{Nombre: "Jamón cocido", Pesable: true, PrecioCentavos: 1_200_000, PrecioActualizadoEn: cuando}, nil,
			dominio.TextosEtiqueta{Nombre: "Jamón cocido", Precio: "$12.000", PrecioKilo: "$12.000", Precio100g: "$1.200", Fecha: "29/11/2026"}},
		{"pesable 123.450,5 sube a 123.451", dominio.DatosEtiqueta{Nombre: "Queso", Pesable: true, PrecioCentavos: 1_234_505, PrecioActualizadoEn: cuando}, nil,
			dominio.TextosEtiqueta{Nombre: "Queso", Precio: "$12.345,05", PrecioKilo: "$12.345,05", Precio100g: "$1.234,51", Fecha: "29/11/2026"}},
		{"pesable 123.450,4 baja", dominio.DatosEtiqueta{Nombre: "Queso", Pesable: true, PrecioCentavos: 1_234_504, PrecioActualizadoEn: cuando}, nil,
			dominio.TextosEtiqueta{Nombre: "Queso", Precio: "$12.345,04", PrecioKilo: "$12.345,04", Precio100g: "$1.234,50", Fecha: "29/11/2026"}},
		{"pesable $0,05/kg: 0,5 → $0,01", dominio.DatosEtiqueta{Nombre: "Sal", Pesable: true, PrecioCentavos: 5, PrecioActualizadoEn: cuando}, nil,
			dominio.TextosEtiqueta{Nombre: "Sal", Precio: "$0,05", PrecioKilo: "$0,05", Precio100g: "$0,01", Fecha: "29/11/2026"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.TextosDeEtiqueta(c.d, c.antes); got != c.want {
				t.Errorf("textos = %+v\nquiero    %+v", got, c.want)
			}
		})
	}
}

var reVersion = regexp.MustCompile(`^[0-9a-f]{16}$`)

// RF-15 A3: la versión es sha256 (16 hex) y cambia con el precio, el producto, el tipo y el código.
func TestVersionEtiqueta(t *testing.T) {
	cuando := time.Date(2026, 11, 30, 15, 0, 0, 0, time.UTC)
	tx := func(precio dinero.Centavos) dominio.TextosEtiqueta {
		return dominio.TextosDeEtiqueta(dominio.DatosEtiqueta{Nombre: "Yerba", PrecioCentavos: precio, PrecioActualizadoEn: cuando}, nil)
	}
	base := dominio.VersionEtiqueta(7, dominio.TipoNormal, tx(450_000), "7790000000010")
	if !reVersion.MatchString(base) {
		t.Fatalf("versión = %q; quiero 16 hex", base)
	}
	if again := dominio.VersionEtiqueta(7, dominio.TipoNormal, tx(450_000), "7790000000010"); again != base {
		t.Errorf("la versión no es determinista: %s vs %s", base, again)
	}
	distintas := map[string]string{
		"otro precio":   dominio.VersionEtiqueta(7, dominio.TipoNormal, tx(450_001), "7790000000010"),
		"otro producto": dominio.VersionEtiqueta(8, dominio.TipoNormal, tx(450_000), "7790000000010"),
		"otro tipo":     dominio.VersionEtiqueta(7, dominio.TipoPesable, tx(450_000), "7790000000010"),
		"otro código":   dominio.VersionEtiqueta(7, dominio.TipoNormal, tx(450_000), "7790000000027"),
		"sin código":    dominio.VersionEtiqueta(7, dominio.TipoNormal, tx(450_000), ""),
	}
	for nombre, v := range distintas {
		if v == base {
			t.Errorf("%s: la versión no cambió (%s)", nombre, v)
		}
	}
}

// RF-15 RF-16 (P-Etiquetas): con contenido neto la clásica dice el precio por litro; no cambia la versión.
func TestTextosEtiqueta_PorMedida(t *testing.T) {
	d := dominio.DatosEtiqueta{Nombre: "Coca", PrecioCentavos: 395000, PorMedidaCentavos: 175556, Medida: "litro"}
	got := dominio.TextosDeEtiqueta(d, nil)
	if got.PorMedida != "$1.755,56 por litro" {
		t.Errorf("PorMedida = %q", got.PorMedida)
	}
	sin := dominio.TextosDeEtiqueta(dominio.DatosEtiqueta{Nombre: "Coca", PrecioCentavos: 395000}, nil)
	if sin.PorMedida != "" || dominio.VersionEtiqueta(1, dominio.TipoNormal, got, "") != dominio.VersionEtiqueta(1, dominio.TipoNormal, sin, "") {
		t.Errorf("sin contenido = %+v", sin)
	}
}
