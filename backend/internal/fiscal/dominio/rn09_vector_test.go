// RN-09 CP-08 @PC-3 (corrección H3 de PC-3): la regla canónica contra el vector compartido con el frontend
// (testdata/fiscal/rn09_tope.json, que también lee frontend/src/lib/cobro.test.ts).
package dominio_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/dinero"
)

func TestExigeIdentificacion_VectorRN09(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "fiscal", "rn09_tope.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v struct {
		Casos []struct {
			Nombre string `json:"nombre"`
			Monto  int64  `json:"monto"`
			Tope   int64  `json:"tope"`
			Exige  bool   `json:"exige"`
		} `json:"casos"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Casos) < 9 {
		t.Fatalf("vector con %d casos; quiero al menos 9", len(v.Casos))
	}
	for _, c := range v.Casos {
		if got := dominio.ExigeIdentificacion(dinero.Centavos(c.Monto), dinero.Centavos(c.Tope)); got != c.Exige {
			t.Errorf("%s: ExigeIdentificacion(%d, %d) = %v; quiero %v", c.Nombre, c.Monto, c.Tope, got, c.Exige)
		}
	}
}
