// Pruebas de prorrateo de ajustes: RN-08 (partes truncadas hacia cero, resto
// al ítem de mayor importe, la suma siempre es exacta). T-PC1-02.
package dinero_test

import (
	"encoding/binary"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"pos/backend/internal/shared/dinero"
)

// RN-08
func TestProrratear_RN08(t *testing.T) {
	casos := []struct {
		nombre string
		ajuste dinero.Centavos
		pesos  []dinero.Centavos
		want   []dinero.Centavos
	}{
		{"−$100 entre $333, $333 y $334", -10_000, []dinero.Centavos{33_300, 33_300, 33_400}, []dinero.Centavos{-3_330, -3_330, -3_340}},
		{"división no exacta, empate: el resto va al primero", 100, []dinero.Centavos{1, 1, 1}, []dinero.Centavos{34, 33, 33}},
		{"ajuste negativo, empate: el resto va al primero", -100, []dinero.Centavos{1, 1, 1}, []dinero.Centavos{-34, -33, -33}},
		{"las partes se truncan y el resto va al de mayor importe", 10, []dinero.Centavos{1, 1, 2}, []dinero.Centavos{2, 2, 6}},
		{"resto al de mayor importe aunque no sea el primero", 100, []dinero.Centavos{1, 3, 1, 1}, []dinero.Centavos{16, 52, 16, 16}},
		{"un solo ítem recibe todo", 777, []dinero.Centavos{50_000}, []dinero.Centavos{777}},
		{"ítems en 0 no reciben nada", 100, []dinero.Centavos{0, 300, 0}, []dinero.Centavos{0, 100, 0}},
		{"ítems en 0 no reciben el resto", 101, []dinero.Centavos{0, 1, 1}, []dinero.Centavos{0, 51, 50}},
		{"ajuste negativo chico entre muchos ítems: ninguna parte cambia de signo", -3, []dinero.Centavos{1, 1, 1, 1, 1, 1}, []dinero.Centavos{-3, 0, 0, 0, 0, 0}},
		{"ajuste positivo chico entre muchos ítems: ninguna parte cambia de signo", 3, []dinero.Centavos{1, 1, 1, 1, 1, 1}, []dinero.Centavos{3, 0, 0, 0, 0, 0}},
		{"ajuste chico, el resto al mayor aunque no sea el primero", -5, []dinero.Centavos{1, 1, 2, 1, 1, 1, 1}, []dinero.Centavos{0, 0, -5, 0, 0, 0, 0}},
		{"ajuste 0", 0, []dinero.Centavos{100, 200}, []dinero.Centavos{0, 0}},
		{"ajuste extremo, empate: el resto va al primero", math.MaxInt64, []dinero.Centavos{1, 1}, []dinero.Centavos{4611686018427387904, 4611686018427387903}},
		{"ajuste extremo negativo", math.MinInt64, []dinero.Centavos{1, 1}, []dinero.Centavos{-4611686018427387904, -4611686018427387904}},
		{"ajuste extremo negativo, división no exacta", math.MinInt64, []dinero.Centavos{1, 1, 1}, []dinero.Centavos{-3074457345618258604, -3074457345618258602, -3074457345618258602}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			copia := slices.Clone(c.pesos)
			got, err := dinero.Prorratear(c.ajuste, c.pesos)
			if err != nil {
				t.Fatalf("Prorratear(%d, %v): err inesperado %v", c.ajuste, c.pesos, err)
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("Prorratear(%d, %v) = %v, want %v", c.ajuste, c.pesos, got, c.want)
			}
			if !slices.Equal(c.pesos, copia) {
				t.Errorf("Prorratear modificó los pesos: %v, antes %v", c.pesos, copia)
			}
		})
	}
}

// RN-08: errores de entrada.
func TestProrratear_Errores_RN08(t *testing.T) {
	casos := []struct {
		nombre string
		pesos  []dinero.Centavos
		err    error
	}{
		{"lista nil", nil, dinero.ErrPesosInvalidos},
		{"lista vacía", []dinero.Centavos{}, dinero.ErrPesosInvalidos},
		{"peso negativo", []dinero.Centavos{100, -1, 50}, dinero.ErrPesosInvalidos},
		{"suma 0", []dinero.Centavos{0, 0}, dinero.ErrPesosInvalidos},
		{"suma que desborda", []dinero.Centavos{math.MaxInt64, 1}, dinero.ErrDesborde},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := dinero.Prorratear(100, c.pesos)
			if !errors.Is(err, c.err) {
				t.Fatalf("Prorratear(100, %v): err = %v (partes %v), want %v", c.pesos, err, got, c.err)
			}
		})
	}
}

// verificarProrrateo comprueba las invariantes de RN-08 sobre un resultado sin error.
func verificarProrrateo(t *testing.T, ajuste dinero.Centavos, pesos, partes []dinero.Centavos) {
	t.Helper()
	if len(partes) != len(pesos) {
		t.Fatalf("Prorratear(%d, %v): %d partes, want %d", ajuste, pesos, len(partes), len(pesos))
	}
	var suma dinero.Centavos
	for i, p := range partes {
		suma += p
		if pesos[i] == 0 && p != 0 {
			t.Errorf("Prorratear(%d, %v): el ítem %d pesa 0 y recibió %d", ajuste, pesos, i, p)
		}
		if p != 0 && (p < 0) != (ajuste < 0) {
			t.Errorf("Prorratear(%d, %v) = %v: la parte %d (%d) no tiene el signo del ajuste", ajuste, pesos, partes, i, p)
		}
		if absU(int64(p)) > absU(int64(ajuste)) {
			t.Errorf("Prorratear(%d, %v) = %v: |parte %d| = |%d| supera |ajuste|", ajuste, pesos, partes, i, p)
		}
	}
	if suma != ajuste {
		t.Errorf("Prorratear(%d, %v) = %v: suma %d, want %d", ajuste, pesos, partes, suma, ajuste)
	}
}

// absU devuelve |x| como uint64 (MinInt64 incluido).
func absU(x int64) uint64 {
	if x < 0 {
		return -uint64(x)
	}
	return uint64(x)
}

// RN-08: propiedades (Σ partes == ajuste; cada parte es 0 o tiene el signo del
// ajuste y |parte| <= |ajuste|), con datos pseudoaleatorios de semilla fija.
func TestProrratear_SumaExacta_Propiedad_RN08(t *testing.T) {
	r := rand.New(rand.NewPCG(2026, 1129))
	for range 5000 {
		n := 1 + r.IntN(12)
		pesos := make([]dinero.Centavos, n)
		var total int64
		for i := range pesos {
			if r.IntN(4) == 0 {
				continue // ítems en 0
			}
			pesos[i] = dinero.Centavos(r.Int64N(5_000_000))
			total += int64(pesos[i])
		}
		if total == 0 {
			pesos[r.IntN(n)] = 1
		}
		ajuste := dinero.Centavos(r.Int64N(2_000_001) - 1_000_000)
		partes, err := dinero.Prorratear(ajuste, pesos)
		if err != nil {
			t.Fatalf("Prorratear(%d, %v): err inesperado %v", ajuste, pesos, err)
		}
		verificarProrrateo(t, ajuste, pesos, partes)
	}
	// Muchos ítems chicos y ajuste chico: el caso en que el redondeo por parte
	// invertía el signo del resto.
	for range 5000 {
		n := 2 + r.IntN(40)
		pesos := make([]dinero.Centavos, n)
		for i := range pesos {
			pesos[i] = dinero.Centavos(1 + r.Int64N(3))
		}
		ajuste := dinero.Centavos(r.Int64N(2*int64(n)+1) - int64(n))
		partes, err := dinero.Prorratear(ajuste, pesos)
		if err != nil {
			t.Fatalf("Prorratear(%d, %v): err inesperado %v", ajuste, pesos, err)
		}
		verificarProrrateo(t, ajuste, pesos, partes)
	}
}

// RN-08: fuzz de la suma exacta. Los bytes se leen como pesos de 4 bytes.
func FuzzProrratear_RN08(f *testing.F) {
	f.Add(int64(-10_000), []byte{0x14, 0x82, 0, 0, 0x14, 0x82, 0, 0, 0x78, 0x82, 0, 0})
	f.Add(int64(100), []byte{1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0})
	f.Add(int64(101), []byte{0, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0})
	f.Add(int64(math.MaxInt64), []byte{1, 0, 0, 0, 1, 0, 0, 0})
	f.Add(int64(math.MinInt64), []byte{0xff, 0xff, 0xff, 0x7f, 3, 0, 0, 0})
	f.Add(int64(0), []byte{5, 0, 0, 0})
	unos := func(n int) []byte { return slices.Repeat([]byte{1, 0, 0, 0}, n) }
	f.Add(int64(-3), unos(6))
	f.Add(int64(3), unos(6))
	f.Add(int64(-1), unos(64))
	f.Add(int64(-63), unos(64))
	f.Add(int64(-5), append(unos(2), append([]byte{2, 0, 0, 0}, unos(4)...)...))
	f.Fuzz(func(t *testing.T, ajuste int64, datos []byte) {
		var pesos []dinero.Centavos
		var total int64
		for len(datos) >= 4 && len(pesos) < 64 {
			p := int64(binary.LittleEndian.Uint32(datos)) // 0 .. 2^32−1: la suma nunca desborda
			pesos = append(pesos, dinero.Centavos(p))
			total += p
			datos = datos[4:]
		}
		partes, err := dinero.Prorratear(dinero.Centavos(ajuste), pesos)
		if len(pesos) == 0 || total == 0 {
			if !errors.Is(err, dinero.ErrPesosInvalidos) {
				t.Fatalf("Prorratear(%d, %v): err = %v, want ErrPesosInvalidos", ajuste, pesos, err)
			}
			return
		}
		if err != nil {
			t.Fatalf("Prorratear(%d, %v): err inesperado %v", ajuste, pesos, err)
		}
		verificarProrrateo(t, dinero.Centavos(ajuste), pesos, partes)
	})
}
