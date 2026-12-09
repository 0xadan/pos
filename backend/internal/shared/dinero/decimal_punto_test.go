// RNF-12, RF-08: importes como "1234.50" para la API de órdenes, sin float.
package dinero_test

import (
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RNF-12 CP-05: ida y vuelta exacta.
func TestDecimalPunto_IdaYVuelta_RNF12(t *testing.T) {
	casos := []struct {
		centavos dinero.Centavos
		texto    string
	}{
		{0, "0.00"},
		{1, "0.01"},
		{10, "0.10"},
		{100, "1.00"},
		{123450, "1234.50"},
		{dinero.MaxImporteCentavos, "100000000.00"},
	}
	for _, c := range casos {
		if got := dinero.FormatearPunto(c.centavos); got != c.texto {
			t.Errorf("FormatearPunto(%d) = %q; quiero %q", c.centavos, got, c.texto)
		}
		got, err := dinero.ParsearPuntoExacto(c.texto)
		if err != nil || got != c.centavos {
			t.Errorf("ParsearPuntoExacto(%q) = %d, %v; quiero %d", c.texto, got, err, c.centavos)
		}
	}
}

// RNF-12: lo que no es exacto se rechaza, nunca se redondea.
func TestParsearPuntoExacto_RNF12(t *testing.T) {
	validos := map[string]dinero.Centavos{"1234": 123400, "1234.5": 123450}
	for texto, quiere := range validos {
		if got, err := dinero.ParsearPuntoExacto(texto); err != nil || got != quiere {
			t.Errorf("ParsearPuntoExacto(%q) = %d, %v; quiero %d", texto, got, err, quiere)
		}
	}
	invalidos := []string{
		"", "1.005", "1234.500", "1234,50", "1,234.50", "-1.00", "+1.00", " 1.00",
		".50", "1.", "1e3", "abc", "99999999999999999999.00",
	}
	for _, texto := range invalidos {
		if got, err := dinero.ParsearPuntoExacto(texto); err == nil {
			t.Errorf("ParsearPuntoExacto(%q) = %d; quiero error", texto, got)
		}
	}
}
