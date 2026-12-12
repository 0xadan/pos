// RF-03 RN-06 RN-20 @PC-4 HU-02 (T-PC4-01, revisión I4): PLU de borde 100 y 399
// existentes se agregan a $1.200 (etiquetas con verificador calculado aparte:
// 2000100012000 y 2000399012002).
package servicio_test

import "testing"

func TestEscanear_PLUDeBorde_100y399_I4(t *testing.T) {
	e, _ := entornoBalanza(t)
	cat := e.categoriaPorNombre("Fiambrería", "Fiambrería")
	e.sembrarPesable("Queso Borde 100", 100, 1_200_000, 800_000, cat)
	e.sembrarPesable("Queso Borde 399", 399, 1_200_000, 800_000, cat)
	for i, codigo := range []string{"2000100012000", "2000399012002"} {
		v, err := e.pos.EscanearCodigo(conCaja(t), lector(codigo))
		if err != nil {
			t.Fatalf("etiqueta %s: %v", codigo, err)
		}
		if len(v.Items) != i+1 || v.Items[i].ImporteCentavos != 120_000 || v.Items[i].CantidadMilesimas != 100 {
			t.Errorf("tras %s: %d ítems, última línea %+v; quiero 120000 c y 100 milésimas", codigo, len(v.Items), v.Items[len(v.Items)-1])
		}
	}
}
