package dominio_test

import (
	"encoding/json"
	"os"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-40 RF-42 RNF-12: la PC y la calculadora del celular dan el mismo precio (testdata/dinero/precio_desde_costo.json,
// frontend/src/lib/dinero.test.ts).
func TestPrecioDesdeCosto_VectoresCompartidos(t *testing.T) {
	crudo, err := os.ReadFile("../../../../testdata/dinero/precio_desde_costo.json")
	if err != nil {
		t.Fatal(err)
	}
	var vs []struct {
		Costo    int64 `json:"costo_centavos"`
		Margen   int64 `json:"margen_pb"`
		Multiplo int64 `json:"multiplo_centavos"`
		Precio   int64 `json:"precio_centavos"`
	}
	if err := json.Unmarshal(crudo, &vs); err != nil {
		t.Fatal(err)
	}
	if len(vs) == 0 {
		t.Fatal("sin vectores")
	}
	for _, v := range vs {
		p, err := dominio.PrecioDesdeCosto(dinero.Centavos(v.Costo), dinero.PuntosBasicos(v.Margen), dinero.Centavos(v.Multiplo))
		if err != nil || int64(p) != v.Precio {
			t.Errorf("PrecioDesdeCosto(%d, %d, %d) = %d, %v; quiero %d", v.Costo, v.Margen, v.Multiplo, p, err, v.Precio)
		}
	}
}
