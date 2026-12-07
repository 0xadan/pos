package dominio_test

import (
	"encoding/json"
	"os"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-65 RNF-12: unitario de pack con los mismos vectores que lee Vitest
// (testdata/dinero/pack.json, frontend/src/lib/dinero.test.ts).
func TestUnitarioDePack_VectoresCompartidos(t *testing.T) {
	crudo, err := os.ReadFile("../../../../testdata/dinero/pack.json")
	if err != nil {
		t.Fatal(err)
	}
	var vs []struct {
		CostoPack int64 `json:"costo_pack_centavos"`
		Unidades  int64 `json:"unidades"`
		Unitario  int64 `json:"unitario_centavos"`
	}
	if err := json.Unmarshal(crudo, &vs); err != nil {
		t.Fatal(err)
	}
	if len(vs) == 0 {
		t.Fatal("sin vectores")
	}
	for _, v := range vs {
		it, err := dominio.NormalizarLinea(dominio.LineaCompra{ProductoID: 1, Modo: dominio.ModoPack,
			Packs: 1, UnidadesPorPack: v.Unidades, CostoPack: dinero.Centavos(v.CostoPack)}, dominio.TipoNormal)
		if err != nil {
			t.Fatalf("%+v: %v", v, err)
		}
		if int64(it.CostoUnitario) != v.Unitario {
			t.Errorf("%+v: unitario = %d", v, it.CostoUnitario)
		}
	}
}
