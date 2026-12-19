// Pruebas de aritmética de dinero: RNF-12 (centavos, milésimas, puntos básicos,
// mitad lejos de cero), RN-06 (pesables), RN-08 (porcentajes). T-PC1-02.
package dinero_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// Los errores sentinela tienen que existir y ser distintos; si no,
// errors.Is(nil, nil) haría pasar en falso las pruebas de error.
func TestErrores_SonDistintosYNoNulos(t *testing.T) {
	errs := map[string]error{
		"ErrDesborde":         dinero.ErrDesborde,
		"ErrDivisorInvalido":  dinero.ErrDivisorInvalido,
		"ErrPrecioInvalido":   dinero.ErrPrecioInvalido,
		"ErrPesosInvalidos":   dinero.ErrPesosInvalidos,
		"ErrMultiploInvalido": dinero.ErrMultiploInvalido,
		"ErrImporteNegativo":  dinero.ErrImporteNegativo,
	}
	vistos := map[error]string{}
	for nombre, e := range errs {
		if e == nil {
			t.Errorf("%s es nil", nombre)
			continue
		}
		if otro, ok := vistos[e]; ok {
			t.Errorf("%s y %s son el mismo error", nombre, otro)
		}
		vistos[e] = nombre
	}
}

// RNF-12: redondeo al centavo mitad lejos de cero, una sola división,
// producto intermedio a 128 bits.
func TestMultiplicarDividir_RNF12(t *testing.T) {
	casos := []struct {
		nombre  string
		a, b, d int64
		want    int64
		err     error
	}{
		{"2,5 → 3", 5, 1, 2, 3, nil},
		{"−2,5 → −3 (a negativo)", -5, 1, 2, -3, nil},
		{"−2,5 → −3 (b negativo)", 5, -1, 2, -3, nil},
		{"dos negativos 2,5 → 3", -5, -1, 2, 3, nil},
		{"2,4 → 2", 12, 1, 5, 2, nil},
		{"2,6 → 3", 13, 1, 5, 3, nil},
		{"−2,4 → −2", -12, 1, 5, -2, nil},
		{"−2,6 → −3", -13, 1, 5, -3, nil},
		{"0,5 → 1", 1, 1, 2, 1, nil},
		{"−0,5 → −1", -1, 1, 2, -1, nil},
		{"0,4 → 0", 2, 1, 5, 0, nil},
		{"−0,4 → 0", -2, 1, 5, 0, nil},
		{"exacto", 300, 7, 3, 700, nil},
		{"cero", 0, 123, 7, 0, nil},
		// El producto no entra en int64 pero el cociente sí.
		{"intermedio > int64, mitad", math.MaxInt64, 2, 4, 4611686018427387904, nil},
		{"intermedio > int64, exacto", math.MaxInt64, math.MaxInt64, math.MaxInt64, math.MaxInt64, nil},
		{"intermedio < int64 negativo", math.MinInt64, 2, 2, math.MinInt64, nil},
		{"MinInt64 × −1 / 2", math.MinInt64, -1, 2, 4611686018427387904, nil},
		{"MinInt64 × 1 / 1", math.MinInt64, 1, 1, math.MinInt64, nil},
		// 4294967295 × 4294967297 = 2^64 − 1; / 2 = (2^63 − 1) + 0,5.
		{"la mitad empuja a 2^63: desborde", 4294967295, 4294967297, 2, 0, dinero.ErrDesborde},
		{"la mitad negativa llega justo a MinInt64", -4294967295, 4294967297, 2, math.MinInt64, nil},
		// Resto casi del tamaño del divisor: 2·r no puede desbordar.
		{"2^62 / (2^63−1) apenas más de 0,5 → 1", 1, 1 << 62, math.MaxInt64, 1, nil},
		{"(2^62−1) / (2^63−1) apenas menos de 0,5 → 0", 1, 1<<62 - 1, math.MaxInt64, 0, nil},
		{"−2^62 / (2^63−1) → −1", -1, 1 << 62, math.MaxInt64, -1, nil},
		{"cociente > int64", math.MaxInt64, 2, 1, 0, dinero.ErrDesborde},
		{"cociente > int64 con divisor", math.MaxInt64, 3, 2, 0, dinero.ErrDesborde},
		{"cociente < int64", math.MinInt64, 2, 1, 0, dinero.ErrDesborde},
		{"MinInt64 × −1 / 1", math.MinInt64, -1, 1, 0, dinero.ErrDesborde},
		{"divisor 0", 5, 1, 0, 0, dinero.ErrDivisorInvalido},
		{"divisor negativo", 5, 1, -2, 0, dinero.ErrDivisorInvalido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.MultiplicarDividir(c.a, c.b, c.d)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("MultiplicarDividir(%d, %d, %d): err = %v, want %v", c.a, c.b, c.d, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("MultiplicarDividir(%d, %d, %d): err inesperado %v", c.a, c.b, c.d, err)
			}
			if got != c.want {
				t.Errorf("MultiplicarDividir(%d, %d, %d) = %d, want %d", c.a, c.b, c.d, got, c.want)
			}
		})
	}
}

// RN-06 RNF-12 @PC-1 HU-02 "Fiambre desde el panel lateral por gramos"
func TestImporteLinea_RN06(t *testing.T) {
	casos := []struct {
		nombre   string
		precio   dinero.Centavos
		cantidad dinero.Milesimas
		want     dinero.Centavos
		err      error
	}{
		{"$12.000/kg × 250 g = $3.000 (HU-02)", 1_200_000, 250, 300_000, nil},
		{"$12.000/kg × 1 kg", 1_200_000, 1000, 1_200_000, nil},
		{"3 unidades de $1.500", 150_000, 3000, 450_000, nil},
		{"precio 0 es válido", 0, 250, 0, nil},
		{"cantidad 0", 1_200_000, 0, 0, nil},
		{"mitad: 1 ¢ × 0,500 → 1 ¢", 1, 500, 1, nil},
		{"mitad negativa: 1 ¢ × −0,500 → −1 ¢", 1, -500, -1, nil},
		{"mitad: 3 ¢ × 0,500 → 2 ¢", 3, 500, 2, nil},
		{"mitad negativa: 3 ¢ × −0,500 → −2 ¢", 3, -500, -2, nil},
		{"debajo de la mitad: 1 ¢ × 0,499 → 0", 1, 499, 0, nil},
		{"cantidad negativa (devolución)", 1_200_000, -250, -300_000, nil},
		{"precio negativo", -1, 250, 0, dinero.ErrPrecioInvalido},
		{"desborde", math.MaxInt64, 2000, 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.ImporteLinea(c.precio, c.cantidad)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("ImporteLinea(%d, %d): err = %v, want %v", c.precio, c.cantidad, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ImporteLinea(%d, %d): err inesperado %v", c.precio, c.cantidad, err)
			}
			if got != c.want {
				t.Errorf("ImporteLinea(%d, %d) = %d, want %d", c.precio, c.cantidad, got, c.want)
			}
		})
	}
}

// RN-06 CP-40 @PC-1 HU-02 "Fiambre por importe" y "Fiambre por importe que no da gramos exactos"
func TestGramosPorImporte_RN06_CP40(t *testing.T) {
	casos := []struct {
		nombre   string
		importe  dinero.Centavos
		precioKg dinero.Centavos
		want     dinero.Milesimas
		err      error
	}{
		{"$1.000 a $12.000/kg → 83 g (CP-40)", 100_000, 1_200_000, 83, nil},
		{"$3.000 a $12.000/kg → 250 g (HU-02)", 300_000, 1_200_000, 250, nil},
		{"83,5 g → 84 g", 100_200, 1_200_000, 84, nil},
		{"0,5 g → 1 g", 600, 1_200_000, 1, nil},
		{"menos de medio gramo → 0 g", 500, 1_200_000, 0, nil},
		{"importe 0 → 0 g", 0, 1_200_000, 0, nil},
		{"precio/kg 0", 100_000, 0, 0, dinero.ErrPrecioInvalido},
		{"precio/kg negativo", 100_000, -1, 0, dinero.ErrPrecioInvalido},
		{"importe negativo", -100_000, 1_200_000, 0, dinero.ErrImporteNegativo},
		{"desborde", math.MaxInt64, 1, 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.GramosPorImporte(c.importe, c.precioKg)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("GramosPorImporte(%d, %d): err = %v, want %v", c.importe, c.precioKg, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("GramosPorImporte(%d, %d): err inesperado %v", c.importe, c.precioKg, err)
			}
			if got != c.want {
				t.Errorf("GramosPorImporte(%d, %d) = %d, want %d", c.importe, c.precioKg, got, c.want)
			}
		})
	}
}

// RN-06 CP-40 @PC-1 HU-02 "Fiambre por importe que no da gramos exactos":
// la línea queda en $1.000 aunque 83 g × $12.000/kg den $996. Prueba documental:
// quien arma la línea por importe usa el importe pedido, nunca ImporteLinea(gramos).
func TestPesablePorImporte_NoSeRecalcula_CP40(t *testing.T) {
	const precioKg, pedido dinero.Centavos = 1_200_000, 100_000
	gramos, err := dinero.GramosPorImporte(pedido, precioKg)
	if err != nil || gramos != 83 {
		t.Fatalf("GramosPorImporte = %d, %v; want 83 g", gramos, err)
	}
	recalculado, err := dinero.ImporteLinea(precioKg, gramos)
	if err != nil || recalculado != 99_600 {
		t.Fatalf("ImporteLinea(83 g) = %d, %v; want 99_600 ($996)", recalculado, err)
	}
	if recalculado == pedido {
		t.Fatal("el caso de CP-40 tiene que dar distinto al recalcular; si no, la prueba no demuestra nada")
	}
}

// RN-08 RNF-12: porcentaje (puntos básicos) → importe, mitad lejos de cero.
func TestAplicarPorcentaje_RN08(t *testing.T) {
	casos := []struct {
		nombre string
		base   dinero.Centavos
		pb     dinero.PuntosBasicos
		want   dinero.Centavos
		err    error
	}{
		{"10 % de $3.000 = $300", 300_000, 1000, 30_000, nil},
		{"100 % es la base", 300_000, 10_000, 300_000, nil},
		{"0 %", 300_000, 0, 0, nil},
		{"12,5 % de $1.000", 100_000, 1250, 12_500, nil},
		{"mitad: 10 % de 5 ¢ → 1 ¢", 5, 1000, 1, nil},
		{"mitad: 10 % de 15 ¢ → 2 ¢", 15, 1000, 2, nil},
		{"mitad: 10 % de 25 ¢ → 3 ¢", 25, 1000, 3, nil},
		{"base negativa: 10 % de −25 ¢ → −3 ¢", -25, 1000, -3, nil},
		{"pb negativo: −10 % de 25 ¢ → −3 ¢", 25, -1000, -3, nil},
		{"ambos negativos: → 3 ¢", -25, -1000, 3, nil},
		{"debajo de la mitad: 10 % de 4 ¢ → 0", 4, 1000, 0, nil},
		{"desborde", math.MaxInt64, 20_000, 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.AplicarPorcentaje(c.base, c.pb)
			if c.err != nil {
				if !errors.Is(err, c.err) {
					t.Fatalf("AplicarPorcentaje(%d, %d): err = %v, want %v", c.base, c.pb, err, c.err)
				}
				return
			}
			if err != nil {
				t.Fatalf("AplicarPorcentaje(%d, %d): err inesperado %v", c.base, c.pb, err)
			}
			if got != c.want {
				t.Errorf("AplicarPorcentaje(%d, %d) = %d, want %d", c.base, c.pb, got, c.want)
			}
		})
	}
}

type vectorPesables struct {
	ImporteLinea []struct {
		Nombre           string `json:"nombre"`
		PrecioKgCentavos int64  `json:"precio_kg_centavos"`
		GramosMilesimas  int64  `json:"gramos_milesimas"`
		EsperadoCentavos int64  `json:"esperado_centavos"`
	} `json:"importe_linea"`
	GramosPorImporte []struct {
		Nombre                   string `json:"nombre"`
		ImporteCentavos          int64  `json:"importe_centavos"`
		PrecioKgCentavos         int64  `json:"precio_kg_centavos"`
		EsperadoGramos           int64  `json:"esperado_gramos"`
		SubtotalEsperadoCentavos int64  `json:"subtotal_esperado_centavos"`
		NoRecalcula              bool   `json:"no_recalcula"`
	} `json:"gramos_por_importe"`
	PrecioCada100g []struct {
		Nombre           string `json:"nombre"`
		PrecioKgCentavos int64  `json:"precio_kg_centavos"`
		EsperadoCentavos int64  `json:"esperado_centavos"`
	} `json:"precio_cada_100g"`
}

// RF-29, RF-63, RN-06, RNF-12, CP-40, HU-02 "Fiambre desde el panel lateral por gramos",
// "Fiambre por importe", "Fiambre por importe que no da gramos exactos":
// vectores compartidos Go ↔ frontend en testdata/dinero/pesables.json.
func TestPesablesVectorCompartido_RN06_CP40(t *testing.T) {
	ruta := filepath.Join("..", "..", "..", "..", "testdata", "dinero", "pesables.json")
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("leer %s: %v", ruta, err)
	}
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	var v vectorPesables
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("decodificar %s: %v", ruta, err)
	}
	if len(v.ImporteLinea) == 0 || len(v.GramosPorImporte) == 0 || len(v.PrecioCada100g) == 0 {
		t.Fatalf("vectores incompletos en %s", ruta)
	}

	for _, c := range v.ImporteLinea {
		t.Run("ImporteLinea/"+c.Nombre, func(t *testing.T) {
			got, err := dinero.ImporteLinea(dinero.Centavos(c.PrecioKgCentavos), dinero.Milesimas(c.GramosMilesimas))
			if err != nil {
				t.Fatalf("ImporteLinea(%d, %d): %v", c.PrecioKgCentavos, c.GramosMilesimas, err)
			}
			if got != dinero.Centavos(c.EsperadoCentavos) {
				t.Errorf("ImporteLinea(%d, %d) = %d; quiero %d", c.PrecioKgCentavos, c.GramosMilesimas, got, c.EsperadoCentavos)
			}
		})
	}

	var vioCP40 bool
	for _, c := range v.GramosPorImporte {
		t.Run("GramosPorImporte/"+c.Nombre, func(t *testing.T) {
			got, err := dinero.GramosPorImporte(dinero.Centavos(c.ImporteCentavos), dinero.Centavos(c.PrecioKgCentavos))
			if err != nil {
				t.Fatalf("GramosPorImporte(%d, %d): %v", c.ImporteCentavos, c.PrecioKgCentavos, err)
			}
			if got != dinero.Milesimas(c.EsperadoGramos) {
				t.Errorf("GramosPorImporte(%d, %d) = %d; quiero %d", c.ImporteCentavos, c.PrecioKgCentavos, got, c.EsperadoGramos)
			}
			if c.SubtotalEsperadoCentavos != c.ImporteCentavos {
				t.Fatalf("vector inválido: subtotal_esperado_centavos=%d debe igualar importe_centavos=%d",
					c.SubtotalEsperadoCentavos, c.ImporteCentavos)
			}
			if c.NoRecalcula {
				recalc, err := dinero.ImporteLinea(dinero.Centavos(c.PrecioKgCentavos), got)
				if err != nil {
					t.Fatalf("ImporteLinea control: %v", err)
				}
				if recalc == dinero.Centavos(c.SubtotalEsperadoCentavos) {
					t.Errorf("se esperaba recálculo (%d) distinto del importe pedido (%d)", recalc, c.SubtotalEsperadoCentavos)
				}
				if c.ImporteCentavos == 100_000 && c.PrecioKgCentavos == 1_200_000 && got == 83 && recalc == 99_600 {
					vioCP40 = true
				}
			}
		})
	}
	if !vioCP40 {
		t.Error("falta caso CP-40 ($1.000 / $12.000/kg → 83 g sin recalcular a $996) en pesables.json")
	}

	for _, c := range v.PrecioCada100g {
		t.Run("PrecioCada100g/"+c.Nombre, func(t *testing.T) {
			got, err := dinero.ImporteLinea(dinero.Centavos(c.PrecioKgCentavos), 100)
			if err != nil {
				t.Fatalf("ImporteLinea(%d, 100): %v", c.PrecioKgCentavos, err)
			}
			if got != dinero.Centavos(c.EsperadoCentavos) {
				t.Errorf("ImporteLinea(%d, 100) = %d; quiero %d", c.PrecioKgCentavos, got, c.EsperadoCentavos)
			}
		})
	}

	t.Run("errores y desbordes sin float", func(t *testing.T) {
		if _, err := dinero.ImporteLinea(-1, 250); !errors.Is(err, dinero.ErrPrecioInvalido) {
			t.Errorf("ImporteLinea precio negativo = %v; quiero ErrPrecioInvalido", err)
		}
		if _, err := dinero.ImporteLinea(math.MaxInt64, 2000); !errors.Is(err, dinero.ErrDesborde) {
			t.Errorf("ImporteLinea desborde = %v; quiero ErrDesborde", err)
		}
		if _, err := dinero.GramosPorImporte(100_000, 0); !errors.Is(err, dinero.ErrPrecioInvalido) {
			t.Errorf("GramosPorImporte precio 0 = %v; quiero ErrPrecioInvalido", err)
		}
		if _, err := dinero.GramosPorImporte(-1, 1_200_000); !errors.Is(err, dinero.ErrImporteNegativo) {
			t.Errorf("GramosPorImporte importe negativo = %v; quiero ErrImporteNegativo", err)
		}
		if _, err := dinero.GramosPorImporte(math.MaxInt64, 1); !errors.Is(err, dinero.ErrDesborde) {
			t.Errorf("GramosPorImporte desborde = %v; quiero ErrDesborde", err)
		}
	})
}

// RN-02 RF-11 (T-PC3-09, tanda 1): techo exacto y proporción truncada, sin float.
//
// Firma a implementar en dinero.go (reusa multiplicarDividir, sin overflow):
//
//	func MultiplicarDividirHaciaArriba(a, b, d int64) (int64, error)
//
// Techo matemático (hacia +∞) de a×b/d; d <= 0 → ErrDivisorInvalido; ErrDesborde si no entra.
func TestMultiplicarDividirHaciaArriba(t *testing.T) {
	casos := []struct {
		nombre  string
		a, b, d int64
		quiere  int64
		err     error
	}{
		{"exacto no sube", 40, 225, 60, 150, nil},
		{"HU-21: 9000/1800 = 5", 9_000, 1, 1_800, 5, nil},
		{"9040/1800 sube a 6", 9_040, 1, 1_800, 6, nil},
		{"un cuarto sube a 1", 1, 1, 4, 1, nil},
		{"mitad sube (no mitad lejos de cero)", 1, 1, 2, 1, nil},
		{"cero", 0, 5, 3, 0, nil},
		{"negativo: techo hacia +inf (-7/2 = -3)", -7, 1, 2, -3, nil},
		{"producto de 128 bits sin overflow", math.MaxInt64, 4, 8, 1 << 62, nil},
		{"divisor cero", 1, 1, 0, 0, dinero.ErrDivisorInvalido},
		{"divisor negativo", 1, 1, -1, 0, dinero.ErrDivisorInvalido},
		{"no entra en int64", math.MaxInt64, 2, 1, 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.MultiplicarDividirHaciaArriba(c.a, c.b, c.d)
			if !errors.Is(err, c.err) {
				t.Fatalf("error = %v, quiere %v", err, c.err)
			}
			if err == nil && got != c.quiere {
				t.Fatalf("= %d, quiere %d", got, c.quiere)
			}
		})
	}
}

// RN-02 RF-11 CP-09: porcentaje en puntos básicos truncado (80% exacto, 79,99% no llega a 80%).
//
// Firma a implementar en dinero.go:
//
//	func ProporcionPB(parte, total Centavos) (PuntosBasicos, error)
//
// parte×10000/total truncado hacia cero; total <= 0 → ErrDivisorInvalido; ErrDesborde si no entra.
func TestProporcionPB(t *testing.T) {
	casos := []struct {
		nombre       string
		parte, total dinero.Centavos
		quiere       dinero.PuntosBasicos
		err          error
	}{
		{"80% exacto", 80_000_00, 100_000_00, 8_000, nil},
		{"79,99% truncado", 7_999, 10_000, 7_999, nil},
		{"un tercio trunca", 1, 3, 3_333, nil},
		{"dos tercios trunca, no redondea", 2, 3, 6_666, nil},
		{"100%", 5, 5, 10_000, nil},
		{"supera el 100%", 15, 10, 15_000, nil},
		{"parte cero", 0, 7, 0, nil},
		{"parte negativa trunca hacia cero", -1, 3, -3_333, nil},
		{"importes grandes sin overflow", 1 << 61, 1 << 62, 5_000, nil},
		{"total cero", 1, 0, 0, dinero.ErrDivisorInvalido},
		{"total negativo", 1, -1, 0, dinero.ErrDivisorInvalido},
		{"no entra en int64", math.MaxInt64, 1, 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.ProporcionPB(c.parte, c.total)
			if !errors.Is(err, c.err) {
				t.Fatalf("error = %v, quiere %v", err, c.err)
			}
			if err == nil && got != c.quiere {
				t.Fatalf("= %d, quiere %d", got, c.quiere)
			}
		})
	}
}

// RNF-12 RN-25 (T-PC5-01, tanda 1): a×b/d truncado hacia cero, exportado.
//
// Firma a implementar en dinero.go (hoy es la privada multiplicarDividirTruncado;
// se exporta y se conserva el comportamiento, sin overflow a 128 bits):
//
//	func MultiplicarDividirHaciaCero(a, b, d int64) (int64, error)
//
// d <= 0 → ErrDivisorInvalido; ErrDesborde si el resultado no entra en int64.
func TestMultiplicarDividirHaciaCero(t *testing.T) {
	casos := []struct {
		nombre  string
		a, b, d int64
		quiere  int64
		err     error
	}{
		{"exacto", 40, 225, 60, 150, nil},
		{"2,5 trunca a 2 (no 3)", 5, 1, 2, 2, nil},
		{"0,99 trunca a 0", 99, 1, 100, 0, nil},
		{"negativo -2,5 trunca a -2 (no -3)", -5, 1, 2, -2, nil},
		{"negativo por b", 5, -1, 2, -2, nil},
		{"dos negativos dan positivo", -5, -1, 2, 2, nil},
		{"cero", 0, 5, 3, 0, nil},
		{"producto de 128 bits sin overflow", math.MaxInt64, 4, 8, (1 << 62) - 1, nil},
		{"el mínimo int64 entra", math.MinInt64, 1, 1, math.MinInt64, nil},
		{"divisor cero", 1, 1, 0, 0, dinero.ErrDivisorInvalido},
		{"divisor negativo", 1, 1, -1, 0, dinero.ErrDivisorInvalido},
		{"no entra en int64", math.MaxInt64, 2, 1, 0, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.MultiplicarDividirHaciaCero(c.a, c.b, c.d)
			if !errors.Is(err, c.err) {
				t.Fatalf("error = %v, quiere %v", err, c.err)
			}
			if err == nil && got != c.quiere {
				t.Fatalf("= %d, quiere %d", got, c.quiere)
			}
		})
	}
}

// RN-17, RF-40, RN-25, PC-5 H4: costo estimado y margen requerido, ambos hacia
// arriba; vector compartido con ofertas y pos en testdata/dinero/piso_costo.json.
func TestCostoEstimadoVectorCompartido_PC5H4(t *testing.T) {
	var v struct {
		Costo []struct {
			Nombre   string `json:"nombre"`
			Precio   int64  `json:"precio_centavos"`
			Margen   int64  `json:"margen_pb"`
			Esperado int64  `json:"costo_esperado_centavos"`
		} `json:"costo_estimado"`
		Req []struct {
			Nombre   string `json:"nombre"`
			Costo    int64  `json:"costo_centavos"`
			PB       int64  `json:"margen_minimo_pb"`
			Esperado int64  `json:"esperado_centavos"`
		} `json:"margen_requerido"`
	}
	datos, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "dinero", "piso_costo.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(datos, &v); err != nil || len(v.Costo) == 0 || len(v.Req) == 0 {
		t.Fatalf("vector inválido: %v", err)
	}
	for _, c := range v.Costo {
		got, err := dinero.CostoEstimado(dinero.Centavos(c.Precio), dinero.PuntosBasicos(c.Margen))
		if err != nil || int64(got) != c.Esperado {
			t.Errorf("%s: got %d, %v; quiero %d", c.Nombre, got, err, c.Esperado)
		}
	}
	for _, c := range v.Req {
		got, err := dinero.MargenRequerido(dinero.Centavos(c.Costo), dinero.PuntosBasicos(c.PB))
		if err != nil || int64(got) != c.Esperado {
			t.Errorf("%s: got %d, %v; quiero %d", c.Nombre, got, err, c.Esperado)
		}
	}
}

func TestCostoEstimado_DivisorInvalido_PC5H4(t *testing.T) {
	if _, err := dinero.CostoEstimado(100, -10_000); !errors.Is(err, dinero.ErrDivisorInvalido) {
		t.Fatalf("err = %v", err)
	}
	// devolución: importe negativo exacto
	if got, err := dinero.CostoEstimado(-1_300_000, 3000); err != nil || got != -1_000_000 {
		t.Fatalf("got %d, %v", got, err)
	}
}

// RN-17, PC-5 H4 (revisión F4 de T-PC6-13): la devolución de una línea con
// costo estimado da exactamente el costo de la venta con el signo cambiado,
// sin dejar ganancia residual (venta 100 con 2941 pb → 78; devolución → −78).
func TestCostoEstimado_DevolucionSimetrica_RN17(t *testing.T) {
	casos := []struct {
		importe dinero.Centavos
		margen  dinero.PuntosBasicos
		costo   dinero.Centavos
	}{
		{100, 2941, 78},
		{1000, 3333, 751},
		{1, 5000, 1},
	}
	for _, c := range casos {
		v, err := dinero.CostoEstimado(c.importe, c.margen)
		if err != nil || v != c.costo {
			t.Fatalf("venta %d/%d: %d, %v; quiero %d", c.importe, c.margen, v, err, c.costo)
		}
		d, err := dinero.CostoEstimado(-c.importe, c.margen)
		if err != nil || d != -c.costo {
			t.Fatalf("devolución %d/%d: %d, %v; quiero %d", -c.importe, c.margen, d, err, -c.costo)
		}
	}
}

// RF-93 RF-40 (T-DIS-23, tanda 1): margen implícito del grupo de precio, (precio - costo) × 10000 / costo,
// mitad lejos de cero (también en negativo). Sin costo (0) o con desborde no hay margen: ok = false.
//
// Firma a implementar en dinero.go:
//
//	func MargenSobreCosto(costo, precio Centavos) (PuntosBasicos, bool)
func TestMargenSobreCosto(t *testing.T) {
	casos := []struct {
		nombre        string
		costo, precio dinero.Centavos
		quiere        dinero.PuntosBasicos
		ok            bool
	}{
		{"costo 1.000 y precio 1.500 = 50%", 100_000, 150_000, 5_000, true},
		{"Coca-Cola: $1.800 a $2.500", 180_000, 250_000, 3_889, true}, // 3888,88 sube
		{"precio igual al costo", 250_000, 250_000, 0, true},
		{"tercio exacto trunca bajo la mitad", 3, 4, 3_333, true},
		{"dos tercios sube desde la fracción", 3, 5, 6_667, true},
		{"mitad exacta positiva sube", 20_000, 20_001, 1, true},  // 0,5 pb -> 1
		{"mitad exacta negativa baja", 20_000, 19_999, -1, true}, // -0,5 pb -> -1
		{"precio menor al costo es negativo", 200_000, 150_000, -2_500, true},
		{"negativo con fracción: -3333,33", 3, 2, -3_333, true},
		{"negativo con fracción: -6666,67", 3, 1, -6_667, true},
		{"precio 0 = -100%", 100, 0, -10_000, true},
		{"costo 0 no tiene margen", 0, 150_000, 0, false},
		{"costo negativo no tiene margen", -1, 150_000, 0, false},
		{"precio negativo no tiene margen (T-DIS-23 P9)", 100_000, -1, 0, false},
		{"precio y costo negativos", -100, -1, 0, false},
		{"desborde: no entra en int64", 1, dinero.Centavos(math.MaxInt64), 0, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, ok := dinero.MargenSobreCosto(c.costo, c.precio)
			if ok != c.ok || (ok && got != c.quiere) {
				t.Fatalf("MargenSobreCosto(%d, %d) = %d, %v; quiero %d, %v", c.costo, c.precio, got, ok, c.quiere, c.ok)
			}
		})
	}
}
