// RF-92 CP-75 RNF-12 @PC-6 (T-PC6-20, tanda 1): costo con impuestos. Un solo
// redondeo (mitad lejos de cero) sobre neto × (1 + iva + otros); el desglose
// siempre suma el final.
package dinero_test

import (
	"errors"
	"math"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RF-92 CP-75 @PC-6 "Costo $1.200 + IVA 21 % + otros 3 % = $1.488"
func TestCostoConImpuestos_RF92(t *testing.T) {
	casos := []struct {
		nombre               string
		neto                 dinero.Centavos
		iva, otros           dinero.PuntosBasicos
		wIVA, wOtros, wFinal dinero.Centavos
	}{
		{"$1.200 + 21 % + 3 % → $1.488 (CP-75)", 120000, 2100, 300, 25200, 3600, 148800},
		{"$1.200 + 10,5 % + 3 % → $1.362 (CP-75)", 120000, 1050, 300, 12600, 3600, 136200},
		{"$1.200 sin IVA + 3 %", 120000, 0, 300, 0, 3600, 123600},
		{"$1.200 precio final: sin impuestos", 120000, 0, 0, 0, 0, 120000},
		{"neto 0", 0, 2100, 300, 0, 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d, err := dinero.CostoConImpuestos(c.neto, c.iva, c.otros)
			if err != nil {
				t.Fatal(err)
			}
			quiero := dinero.DesgloseCosto{Neto: c.neto, IVA: c.wIVA, Otros: c.wOtros, Final: c.wFinal}
			if d != quiero {
				t.Errorf("desglose = %+v; quiero %+v", d, quiero)
			}
		})
	}
}

// RF-92 RNF-12: mitad lejos de cero sobre el final.
func TestCostoConImpuestos_RedondeoMitadLejosDeCero(t *testing.T) {
	casos := []struct {
		nombre       string
		neto         dinero.Centavos
		iva, otros   dinero.PuntosBasicos
		wFinal, wIVA dinero.Centavos
	}{
		{"50 ¢ + 21 % = 60,5 → 61", 50, 2100, 0, 61, 11},
		{"100 ¢ + 10,5 % = 110,5 → 111", 100, 1050, 0, 111, 11},
		{"1 ¢ + 21 % = 1,21 → 1", 1, 2100, 0, 1, 0},
		{"2 ¢ + 21 % + 3 % = 2,48 → 2", 2, 2100, 300, 2, 0},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d, err := dinero.CostoConImpuestos(c.neto, c.iva, c.otros)
			if err != nil {
				t.Fatal(err)
			}
			if d.Final != c.wFinal || d.IVA != c.wIVA {
				t.Errorf("final = %d IVA = %d; quiero %d y %d", d.Final, d.IVA, c.wFinal, c.wIVA)
			}
		})
	}
}

// RF-92: (50, 10,5 %, 0,5 %) = 55,5 → 56 (IVA 5, otros 1). Redondear IVA y
// otros por separado daría 55: falla si se encadenan redondeos.
func TestCostoConImpuestos_UnSoloRedondeo(t *testing.T) {
	d, err := dinero.CostoConImpuestos(50, 1050, 50)
	if err != nil {
		t.Fatal(err)
	}
	if d.Final != 56 || d.IVA != 5 || d.Otros != 1 {
		t.Errorf("desglose = %+v; quiero final 56, IVA 5, otros 1", d)
	}
}

// RF-92: el desglose siempre suma el final y los otros nunca son negativos.
func TestCostoConImpuestos_DesgloseSuma(t *testing.T) {
	for _, iva := range []dinero.PuntosBasicos{0, 1050, 2100} {
		for _, otros := range []dinero.PuntosBasicos{0, 50, 300, 10000} {
			for neto := dinero.Centavos(0); neto <= 10000; neto++ {
				d, err := dinero.CostoConImpuestos(neto, iva, otros)
				if err != nil {
					t.Fatalf("(%d, %d, %d): %v", neto, iva, otros, err)
				}
				if d.Neto != neto || d.Neto+d.IVA+d.Otros != d.Final {
					t.Fatalf("(%d, %d, %d) = %+v: Neto+IVA+Otros != Final", neto, iva, otros, d)
				}
				if d.Otros < 0 || (otros == 0 && d.Otros != 0) {
					t.Fatalf("(%d, %d, %d) = %+v: otros inválidos", neto, iva, otros, d)
				}
			}
		}
	}
}

// RF-92 vs RF-49: con otros 0 da lo mismo que el importador (costo + IVA).
func TestCostoConImpuestos_IgualQueImportador(t *testing.T) {
	casos := []struct {
		texto string
		iva   string
		pb    dinero.PuntosBasicos
	}{
		{"1200", "21", 2100}, {"0,50", "21", 2100}, {"1,00", "10,5", 1050},
		{"0,01", "21", 2100}, {"0,02", "21", 2100}, {"999,99", "10,5", 1050},
		{"1200", "0", 0}, {"0,50", "10.5", 1050},
	}
	for _, c := range casos {
		esperado, err := dinero.ParsearCostoConIVA(c.texto, c.iva)
		if err != nil {
			t.Fatalf("ParsearCostoConIVA(%q, %q): %v", c.texto, c.iva, err)
		}
		neto, err := dinero.ParsearCentavos(c.texto)
		if err != nil {
			t.Fatalf("ParsearCentavos(%q): %v", c.texto, err)
		}
		d, err := dinero.CostoConImpuestos(neto, c.pb, 0)
		if err != nil {
			t.Fatal(err)
		}
		if d.Final != esperado {
			t.Errorf("%s + %s %%: final = %d; el importador da %d", c.texto, c.iva, d.Final, esperado)
		}
	}
}

// RNF-12: negativo, porcentaje fuera de rango y desborde.
func TestCostoConImpuestos_Errores(t *testing.T) {
	casos := []struct {
		nombre     string
		neto       dinero.Centavos
		iva, otros dinero.PuntosBasicos
		quiero     error
	}{
		{"neto negativo", -1, 2100, 0, dinero.ErrImporteNegativo},
		{"IVA negativo", 100, -1, 0, dinero.ErrImporteInvalido},
		{"otros negativos", 100, 0, -1, dinero.ErrImporteInvalido},
		{"IVA mayor a 100 %", 100, 10001, 0, dinero.ErrImporteInvalido},
		{"otros 10001", 100, 2100, 10001, dinero.ErrImporteInvalido},
		{"desborde int64", math.MaxInt64, 2100, 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := dinero.CostoConImpuestos(c.neto, c.iva, c.otros)
			if !errors.Is(err, c.quiero) {
				t.Errorf("error = %v; quiero %v", err, c.quiero)
			}
		})
	}
}
