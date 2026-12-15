// T-PC5-09 dec. 15, RNF-12, RF-41 CP-17: parseo de números escritos a la argentina
// (miles con «.», decimal con «,»). Lo usa la lectura de boletas: el LLM da texto
// literal y la conversión a centavos y milésimas es de Go. Ambiguo = error.
//
// Firmas que fijan estas pruebas (shared/dinero/parseo_ar.go):
//
//	func ParsearImporteAR(texto string) (Centavos, error)   // «1.150» = 115000
//	func ParsearCantidadAR(texto string) (Milesimas, error) // «2,350» = 2350
//
// Regla: «.» seguido de exactamente 3 dígitos (y nada más con «.») = miles; «.» con 1 o 2
// dígitos finales = decimal; «,» siempre decimal; «.» con otro largo = error.
package dinero_test

import (
	"testing"

	"pos/backend/internal/shared/dinero"
)

func TestParsearImporteAR(t *testing.T) {
	ok := []struct {
		texto  string
		quiero dinero.Centavos
	}{
		{"980", 98000},
		{"$ 980", 98000},
		{"$980", 98000},
		{"  $ 1.150,50  ", 115050},
		{"1.150", 115000},
		{"1.150,50", 115050},
		{"1.234.567,89", 123456789},
		{"1.234.567", 123456700},
		{"12,5", 1250},
		{"0,99", 99},
		{"1,15", 115},
		{"1.15", 115},
		{"12.5", 1250},
		{"0", 0},
	}
	for _, c := range ok {
		got, err := dinero.ParsearImporteAR(c.texto)
		if err != nil || got != c.quiero {
			t.Errorf("ParsearImporteAR(%q) = %d, %v; quiero %d", c.texto, got, err, c.quiero)
		}
	}
	malos := []string{
		"", " ", "$", "abc", "12 pesos", "1 kg", "x12",
		"1.1500", "01.150", "0.150", "00.500.000", "1.2.3", "1.150.5", "1,2,3", "1.150,5,0", "1,150.50",
		"-5", "--5", "+5", "1e3", "1 150", "1..150", ".5", "5.", ",5", "5,",
		"99999999999999999999999999", "1.000.000.000.000.000.000.000",
	}
	for _, s := range malos {
		if got, err := dinero.ParsearImporteAR(s); err == nil {
			t.Errorf("ParsearImporteAR(%q) = %d; quiero error", s, got)
		}
	}
}

func TestParsearCantidadAR(t *testing.T) {
	ok := []struct {
		texto  string
		quiero dinero.Milesimas
	}{
		{"3", 3000},
		{"5", 5000},
		{"0,5", 500},
		{"2,350", 2350},
		{"12,5", 12500},
		{"1.500", 1_500_000},
		{"1.150,5", 1_150_500},
		{"0,001", 1},
		{"2.5", 2500},
	}
	for _, c := range ok {
		got, err := dinero.ParsearCantidadAR(c.texto)
		if err != nil || got != c.quiero {
			t.Errorf("ParsearCantidadAR(%q) = %d, %v; quiero %d", c.texto, got, err, c.quiero)
		}
	}
	malos := []string{
		"", " ", "abc", "5 kg", "2,3456", "1.1500", "01.150", "0.150", "00.500.000", "1.2.3", "-1", "--1", "1e3",
		"99999999999999999999999999",
	}
	for _, s := range malos {
		if got, err := dinero.ParsearCantidadAR(s); err == nil {
			t.Errorf("ParsearCantidadAR(%q) = %d; quiero error", s, got)
		}
	}
}
