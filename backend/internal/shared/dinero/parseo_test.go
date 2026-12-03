// RNF-12, RF-49, CP-12: parseo decimal exacto sin punto flotante, IVA al costo
// en un único paso entero y tope máximo de importes ($100.000.000). T-PC1-06.
package dinero_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RNF-12: parseo de decimales (. o , único) a Centavos sin float, mitad lejos de cero.
func TestParsearCentavos_RNF12(t *testing.T) {
	casos := []struct {
		nombre string
		texto  string
		want   dinero.Centavos
		err    error
	}{
		{"cero", "0", 0, nil},
		{"cero con decimales punto", "0.0", 0, nil},
		{"cero con decimales coma", "0,00", 0, nil},
		{"entero", "100", 10_000, nil},
		{"precio StarPOS con punto", "1400.0", 140_000, nil},
		{"precio con coma", "1400,50", 140_050, nil},
		{"con espacios", "  123.45  ", 12_345, nil},
		{"signo mas", "+12.34", 1234, nil},
		{"mitad positiva 2.505 → 251", "2.505", 251, nil},
		{"mitad negativa -2.505 → -251", "-2.505", -251, nil},
		{"bajo mitad negativa -2.504 → -250", "-2.504", -250, nil},
		{"bajo mitad positiva 2.504 → 250", "2.504", 250, nil},
		{"mitad 0.005 → 1", "0.005", 1, nil},
		{"mitad -0.005 → -1", "-0.005", -1, nil},
		{"bajo mitad 0.004 → 0", "0.004", 0, nil},
		{"bajo mitad -0.004 → 0", "-0.004", 0, nil},
		{"mitad sube entero 1.995 → 200", "1.995", 200, nil},
		{"mitad negativa sube entero -1.995 → -200", "-1.995", -200, nil},
		{"muchos decimales trunca", "96.694214876", 9669, nil},
		{"muchos decimales sube", "96.6950000001", 9670, nil},
		{"muchos decimales mitad negativa", "-96.6950000000", -9670, nil},
		{"largo exacto 64 caracteres", "0." + strings.Repeat("0", 62), 0, nil},
		{"tope MaxInt64", "92233720368547758.07", math.MaxInt64, nil},
		{"tope MinInt64", "-92233720368547758.08", math.MinInt64, nil},

		{"vacío", "", 0, dinero.ErrImporteInvalido},
		{"espacios solos", "   ", 0, dinero.ErrImporteInvalido},
		{"solo punto", ".", 0, dinero.ErrImporteInvalido},
		{"solo coma", ",", 0, dinero.ErrImporteInvalido},
		{"solo signo", "-", 0, dinero.ErrImporteInvalido},
		{"signo y punto", "-.", 0, dinero.ErrImporteInvalido},
		{"sin parte entera", ".50", 0, dinero.ErrImporteInvalido},
		{"sin parte decimal", "50.", 0, dinero.ErrImporteInvalido},
		{"separador de miles y decimal", "1.250,50", 0, dinero.ErrImporteInvalido},
		{"separador de miles inglés", "1,250.50", 0, dinero.ErrImporteInvalido},
		{"dos puntos", "1.2.3", 0, dinero.ErrImporteInvalido},
		{"dos comas", "1,2,3", 0, dinero.ErrImporteInvalido},
		{"exponente", "1e3", 0, dinero.ErrImporteInvalido},
		{"letras", "10a", 0, dinero.ErrImporteInvalido},
		{"signo peso", "$100", 0, dinero.ErrImporteInvalido},
		{"espacio interno", "1 00", 0, dinero.ErrImporteInvalido},
		{"más de 64 caracteres", "1" + strings.Repeat("0", 64), 0, dinero.ErrImporteInvalido},
		{"desborde positivo por 1 centavo", "92233720368547758.08", 0, dinero.ErrDesborde},
		{"desborde negativo por 1 centavo", "-92233720368547758.09", 0, dinero.ErrDesborde},
		{"desborde entero grande", "99999999999999999999", 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.ParsearCentavos(c.texto)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("ParsearCentavos(%q): err = %v, want %v", c.texto, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsearCentavos(%q): err inesperado %v", c.texto, err)
			}
			if got != c.want {
				t.Errorf("ParsearCentavos(%q) = %d, want %d", c.texto, got, c.want)
			}
		})
	}
}

// RNF-12: parseo decimal de tasas porcentuales a PuntosBasicos (1% = 100 pb).
func TestParsearPorcentajePB_RNF12(t *testing.T) {
	casos := []struct {
		nombre string
		texto  string
		want   dinero.PuntosBasicos
		err    error
	}{
		{"cero", "0.0", 0, nil},
		{"21.0", "21.0", 2100, nil},
		{"21 entero", "21", 2100, nil},
		{"10,5 con coma", "10,5", 1050, nil},
		{"100%", "100", 10_000, nil},
		{"mitad positiva 2.505 → 251 pb", "2.505", 251, nil},
		{"mitad negativa -2.505 → -251 pb", "-2.505", -251, nil},
		{"bajo mitad negativa -2.504 → -250 pb", "-2.504", -250, nil},
		{"0.005 → 1 pb", "0.005", 1, nil},
		{"0.004 → 0 pb", "0.004", 0, nil},

		{"vacío", "", 0, dinero.ErrImporteInvalido},
		{"miles ambiguo", "1.000,5", 0, dinero.ErrImporteInvalido},
		{"dos separadores", "1.2.3", 0, dinero.ErrImporteInvalido},
		{"con símbolo %", "21%", 0, dinero.ErrImporteInvalido},
		{"letras", "abc", 0, dinero.ErrImporteInvalido},
		{"más de 64 caracteres", "1" + strings.Repeat("0", 64), 0, dinero.ErrImporteInvalido},
		{"desborde", "999999999999999999", 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.ParsearPorcentajePB(c.texto)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("ParsearPorcentajePB(%q): err = %v, want %v", c.texto, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsearPorcentajePB(%q): err inesperado %v", c.texto, err)
			}
			if got != c.want {
				t.Errorf("ParsearPorcentajePB(%q) = %d, want %d", c.texto, got, c.want)
			}
		})
	}
}

// RNF-12, RF-49, CP-12: cálculo exacto en un único paso entero con math/big.Int
// de costo neto + IVA (evita error de 1¢ en filas reales de ARTICULOS1.csv).
func TestParsearCostoConIVA_RNF12(t *testing.T) {
	casos := []struct {
		nombre string
		costo  string
		iva    string
		want   dinero.Centavos
		err    error
	}{
		{"18.1818 + 21% → $22,00", "18.1818", "21.0", 2200, nil},
		{"82.6446 + 21% → $100,00", "82.6446", "21.0", 10_000, nil},
		{"140.4959 + 21% → $170,00", "140.4959", "21.0", 17_000, nil},
		{"96.694214876 + 21% → $117,00", "96.694214876", "21.0", 11_700, nil},
		{"196.694214876 + 21% → $238,00", "196.694214876", "21.0", 23_800, nil},
		{"1.6529 + 21% → $2,00", "1.6529", "21.0", 200, nil},
		{"coma en ambos 100,50 + 10,5%", "100,50", "10,5", 11_105, nil},
		{"cero con IVA", "0.0", "21.0", 0, nil},
		{"IVA vacío es 0%", "100.0", "", 10_000, nil},
		{"IVA cero", "100.0", "0.0", 10_000, nil},
		{"mitad exacta 0.01 + 50% → 2¢", "0.01", "50", 2, nil},
		{"bajo mitad 0.01 + 49% → 1¢", "0.01", "49", 1, nil},

		{"costo negativo", "-10.0", "21.0", 0, dinero.ErrImporteNegativo},
		{"IVA negativo", "10.0", "-21.0", 0, dinero.ErrImporteInvalido},
		{"costo inválido", "1.250,50", "21.0", 0, dinero.ErrImporteInvalido},
		{"IVA inválido", "10.0", "abc", 0, dinero.ErrImporteInvalido},
		{"costo vacío", "", "21.0", 0, dinero.ErrImporteInvalido},
		{"costo > 64 chars", "1" + strings.Repeat("0", 64), "21.0", 0, dinero.ErrImporteInvalido},
		{"IVA > 64 chars", "10.0", "1" + strings.Repeat("0", 64), 0, dinero.ErrImporteInvalido},
		{"IVA > maxLargoDecimal*4 espacios", "10.0", strings.Repeat(" ", 64*4+1), 0, dinero.ErrImporteInvalido},
		{"IVA exactamente maxLargoDecimal*4 espacios", "10.0", strings.Repeat(" ", 64*4), 1000, nil},
		{"desborde con IVA", "92233720368547758.00", "21.0", 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.ParsearCostoConIVA(c.costo, c.iva)
			if c.err != nil {
				if err == nil {
					t.Fatalf("ParsearCostoConIVA(%q, %q): err = nil, want %v", c.costo, c.iva, c.err)
				}
				// Para negativos, acepta ErrImporteNegativo o ErrImporteInvalido.
				if errors.Is(c.err, dinero.ErrImporteNegativo) {
					if !errors.Is(err, dinero.ErrImporteNegativo) && !errors.Is(err, dinero.ErrImporteInvalido) {
						t.Fatalf("ParsearCostoConIVA(%q, %q): err = %v, want ErrImporteNegativo/ErrImporteInvalido", c.costo, c.iva, err)
					}
					return
				}
				if !errors.Is(err, c.err) {
					t.Fatalf("ParsearCostoConIVA(%q, %q): err = %v, want %v", c.costo, c.iva, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParsearCostoConIVA(%q, %q): err inesperado %v", c.costo, c.iva, err)
			}
			if got != c.want {
				t.Errorf("ParsearCostoConIVA(%q, %q) = %d, want %d", c.costo, c.iva, got, c.want)
			}
		})
	}
}

// RNF-12, RF-49: tope máximo de importes ($100.000.000) y ErrImporteInvalido.
func TestMaxImporteCentavos_RNF12(t *testing.T) {
	if dinero.MaxImporteCentavos != 10_000_000_000 {
		t.Errorf("MaxImporteCentavos = %d, want 10_000_000_000", dinero.MaxImporteCentavos)
	}
	if dinero.ErrImporteInvalido == nil {
		t.Fatal("ErrImporteInvalido es nil")
	}
	otros := []error{
		dinero.ErrDesborde,
		dinero.ErrDivisorInvalido,
		dinero.ErrPrecioInvalido,
		dinero.ErrPesosInvalidos,
		dinero.ErrMultiploInvalido,
		dinero.ErrImporteNegativo,
	}
	for _, o := range otros {
		if errors.Is(o, dinero.ErrImporteInvalido) {
			t.Errorf("ErrImporteInvalido coincide con %v", o)
		}
	}
}

// vectorParseo es una fila de testdata/dinero/parseo.json: texto → centavos o
// inválido. Lo leen esta prueba y frontend/src/lib/dinero.test.ts (T-PC1-09).
type vectorParseo struct {
	Texto    string `json:"texto"`
	Centavos *int64 `json:"centavos"`
	Invalido bool   `json:"invalido"`
}

// RNF-12, RF-20 (fondo fijo en el modal de apertura), T-PC1-09: vectores
// compartidos Go ↔ frontend de texto a centavos. Solo casos en los que el
// parseo de Go y el del frontend coinciden y con hasta 2 decimales; los
// rechazos propios del frontend (3 decimales, signos) se prueban en Vitest.
// "1,15", "4,35" y "0,29" detectan un parseFloat × 100.
func TestParsearCentavos_VectoresCompartidos(t *testing.T) {
	ruta := filepath.Join("..", "..", "..", "..", "testdata", "dinero", "parseo.json")
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("leer vectores: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	var vs []vectorParseo
	if err := dec.Decode(&vs); err != nil {
		t.Fatalf("decodificar %s: %v", ruta, err)
	}
	if len(vs) < 20 {
		t.Fatalf("hay %d vectores; quiero al menos 20", len(vs))
	}
	for _, v := range vs {
		t.Run(fmt.Sprintf("%q", v.Texto), func(t *testing.T) {
			if (v.Centavos == nil) == !v.Invalido {
				t.Fatalf("vector %q: tiene que traer centavos o invalido, uno solo", v.Texto)
			}
			got, err := dinero.ParsearCentavos(v.Texto)
			if v.Invalido {
				if err == nil {
					t.Errorf("ParsearCentavos(%q) = %d; quiero error", v.Texto, got)
				}
				return
			}
			if err != nil || int64(got) != *v.Centavos {
				t.Errorf("ParsearCentavos(%q) = %d, %v; quiero %d", v.Texto, got, err, *v.Centavos)
			}
		})
	}
}
