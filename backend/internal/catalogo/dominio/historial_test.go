// HISTORIAL_PRECIO (RF-37, 7.2): campos PRECIO | PRECIO_KG | COSTO, los
// cinco orígenes de 7.2 y CambiosDePrecio: una entrada por campo que cambió,
// NULL = no aplicaba (cambio de tipo), nada si no cambió. HU-06. T-PC1-05 (a).
package dominio_test

import (
	"fmt"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestCamposYOrigenes_ValoresDe72(t *testing.T) {
	campos := map[dominio.CampoPrecio]string{
		dominio.CampoPrecioVenta: "PRECIO",
		dominio.CampoPrecioKg:    "PRECIO_KG",
		dominio.CampoCosto:       "COSTO",
	}
	for c, q := range campos {
		if string(c) != q {
			t.Errorf("campo %q; quiero %q", c, q)
		}
	}
	origenes := map[dominio.OrigenPrecio]string{
		dominio.OrigenManual:        "MANUAL",
		dominio.OrigenAumentoMasivo: "AUMENTO_MASIVO",
		dominio.OrigenCompra:        "COMPRA",
		dominio.OrigenImportacion:   "IMPORTACION",
		dominio.OrigenBoletaIA:      "BOLETA_IA",
	}
	for o, q := range origenes {
		if string(o) != q {
			t.Errorf("origen %q; quiero %q", o, q)
		}
		if !o.Valido() {
			t.Errorf("%q.Valido() = false", o)
		}
	}
	for _, malo := range []dominio.OrigenPrecio{"", "OTRO", "manual", "PRECIO_PACK"} {
		if malo.Valido() {
			t.Errorf("%q.Valido() = true; quiero false", malo)
		}
	}
}

func fmtC(c *dinero.Centavos) string {
	if c == nil {
		return "NULL"
	}
	return fmt.Sprint(int64(*c))
}

func fmtCambios(cs []dominio.CambioPrecio) []string {
	var s []string
	for _, c := range cs {
		s = append(s, fmt.Sprintf("%s %s→%s", c.Campo, fmtC(c.Anterior), fmtC(c.Nuevo)))
	}
	return s
}

// RF-37: CambiosDePrecio en el orden PRECIO, PRECIO_KG, COSTO.
func TestCambiosDePrecio_RF37(t *testing.T) {
	yerba := dominio.Precios{CostoCentavos: 0, PrecioVentaCentavos: centavos(450000)}
	jamon := dominio.Precios{CostoCentavos: 0, PrecioKgCentavos: centavos(1_200_000)}
	casos := []struct {
		nombre         string
		antes, despues dominio.Precios
		quiero         []string
	}{
		{"sin cambios", yerba, yerba, nil},
		{"punteros distintos, mismo valor", yerba, dominio.Precios{PrecioVentaCentavos: centavos(450000)}, nil},
		{"ambos NULL", dominio.Precios{}, dominio.Precios{}, nil},
		{"precio", yerba, dominio.Precios{PrecioVentaCentavos: centavos(480000)}, []string{"PRECIO 450000→480000"}},
		{"precio a $0", yerba, dominio.Precios{PrecioVentaCentavos: centavos(0)}, []string{"PRECIO 450000→0"}},
		// HU-02: Jamón cocido de $12.000/kg a $13.000/kg.
		{"precio/kg", jamon, dominio.Precios{PrecioKgCentavos: centavos(1_300_000)}, []string{"PRECIO_KG 1200000→1300000"}},
		{"costo estimado a real", jamon, dominio.Precios{CostoCentavos: 800000, PrecioKgCentavos: centavos(1_200_000)}, []string{"COSTO 0→800000"}},
		{"precio y costo", yerba, dominio.Precios{CostoCentavos: 300000, PrecioVentaCentavos: centavos(480000)},
			[]string{"PRECIO 450000→480000", "COSTO 0→300000"}},
		// Criterio 18: NORMAL → PESABLE deja el precio en NULL con historial.
		{"cambio de tipo", yerba, dominio.Precios{PrecioKgCentavos: centavos(900000)},
			[]string{"PRECIO 450000→NULL", "PRECIO_KG NULL→900000"}},
		{"los tres", dominio.Precios{CostoCentavos: 1, PrecioVentaCentavos: centavos(2), PrecioKgCentavos: centavos(3)},
			dominio.Precios{CostoCentavos: 10, PrecioVentaCentavos: centavos(20), PrecioKgCentavos: centavos(30)},
			[]string{"PRECIO 2→20", "PRECIO_KG 3→30", "COSTO 1→10"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := fmtCambios(dominio.CambiosDePrecio(c.antes, c.despues))
			if fmt.Sprint(got) != fmt.Sprint(c.quiero) {
				t.Errorf("CambiosDePrecio = %v; quiero %v", got, c.quiero)
			}
		})
	}
}

// Revisión (a) hallazgo 2, ADR 0007: lo no enviado (nil) en PreciosACambiar
// queda como estaba.
func TestPreciosCon_NoEnviadoNoCambia(t *testing.T) {
	base := dominio.Precios{CostoCentavos: 300000, PrecioVentaCentavos: centavos(450000)}
	casos := []struct {
		nombre string
		pedido dominio.PreciosACambiar
		quiero []string
	}{
		{"nada", dominio.PreciosACambiar{}, nil},
		{"solo precio", dominio.PreciosACambiar{PrecioVentaCentavos: centavos(480000)}, []string{"PRECIO 450000→480000"}},
		{"solo costo", dominio.PreciosACambiar{CostoCentavos: centavos(0)}, []string{"COSTO 300000→0"}},
		{"precio/kg", dominio.PreciosACambiar{PrecioKgCentavos: centavos(1)}, []string{"PRECIO_KG NULL→1"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := fmtCambios(dominio.CambiosDePrecio(base, base.Con(c.pedido)))
			if fmt.Sprint(got) != fmt.Sprint(c.quiero) {
				t.Errorf("cambios = %v; quiero %v", got, c.quiero)
			}
		})
	}
}
