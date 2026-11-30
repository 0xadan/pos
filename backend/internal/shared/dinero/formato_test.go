// Pruebas de formato de importes: RNF-12. Decisiones del Dueño (T-PC1-02):
// impresos siempre con ",00"; en pantalla se ocultan; negativos "-$30" con guion ASCII.
// Los vectores de testdata/dinero/formato.json los reutiliza el frontend (TS).
package dinero_test

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/dinero"
)

type vectorFormato struct {
	Centavos int64  `json:"centavos"`
	Impreso  string `json:"impreso"`
	Pantalla string `json:"pantalla"`
}

func leerVectoresFormato(t *testing.T) []vectorFormato {
	t.Helper()
	ruta := filepath.Join("..", "..", "..", "..", "testdata", "dinero", "formato.json")
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("leer vectores: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(datos))
	dec.DisallowUnknownFields()
	var vs []vectorFormato
	if err := dec.Decode(&vs); err != nil {
		t.Fatalf("decodificar %s: %v", ruta, err)
	}
	if len(vs) == 0 {
		t.Fatal("sin vectores de formato")
	}
	return vs
}

// RNF-12: vectores compartidos Go ↔ frontend.
func TestFormatear_Vectores_RNF12(t *testing.T) {
	vs := leerVectoresFormato(t)
	hayMin, hayMax := false, false
	for _, v := range vs {
		hayMin = hayMin || v.Centavos == math.MinInt64
		hayMax = hayMax || v.Centavos == math.MaxInt64
		c := dinero.Centavos(v.Centavos)
		if got := dinero.FormatearImpreso(c); got != v.Impreso {
			t.Errorf("FormatearImpreso(%d) = %q, want %q", v.Centavos, got, v.Impreso)
		}
		if got := dinero.FormatearPantalla(c); got != v.Pantalla {
			t.Errorf("FormatearPantalla(%d) = %q, want %q", v.Centavos, got, v.Pantalla)
		}
	}
	if !hayMin || !hayMax {
		t.Error("los vectores tienen que incluir math.MinInt64 y math.MaxInt64")
	}
}

// RNF-12: el formato solo usa ASCII (PC858 no tiene U+2212) y sin espacios.
func TestFormatear_SoloASCII_RNF12(t *testing.T) {
	for _, v := range leerVectoresFormato(t) {
		for _, s := range []string{v.Impreso, v.Pantalla} {
			for _, r := range s {
				if r > 0x7e || r < 0x21 {
					t.Errorf("vector %d: %q tiene el carácter %U", v.Centavos, s, r)
				}
			}
			if strings.HasPrefix(s, "-") != (v.Centavos < 0) {
				t.Errorf("vector %d: %q, el signo no coincide", v.Centavos, s)
			}
		}
	}
}
