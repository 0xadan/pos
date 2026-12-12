// RF-03 RN-20 CP-64 @PC-4 HU-02 (T-PC4-01, revisión I4): códigos de balanza
// escritos a mano (verificador calculado aparte), sin reimplementar el
// algoritmo en la prueba.
package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
)

func TestLeerEtiquetaBalanza_Literales_I4(t *testing.T) {
	for _, c := range []struct {
		codigo   string
		f        dominio.FormatoBalanza
		plu      int64
		centavos int64
		milesim  int64
	}{
		{"2000100012000", formatoImporte(), 100, 120_000, 0}, // PLU de borde 100
		{"2000399012002", formatoImporte(), 399, 120_000, 0}, // PLU de borde 399
		{"2000101012009", formatoImporte(), 101, 120_000, 0},
		{"2000101012504", formatoPeso(), 101, 0, 1250},
		{"2100010101204", dominio.FormatoBalanza{Prefijos: []string{"210", "20"}, PLUDigitos: 5, Valor: "importe", ValorDigitos: 4, Decimales: 0}, 101, 12_000, 0},
		{"2000010101207", dominio.FormatoBalanza{Prefijos: []string{"210", "20"}, PLUDigitos: 5, Valor: "importe", ValorDigitos: 4, Decimales: 0}, 101, 12_000, 0},
	} {
		e, es, err := dominio.LeerEtiquetaBalanza(c.codigo, c.f)
		if err != nil || !es || e.PLU != c.plu {
			t.Errorf("%s: (%+v, %v, %v); quiero PLU %d", c.codigo, e, es, err, c.plu)
			continue
		}
		if c.centavos != 0 && (e.ImporteCentavos == nil || int64(*e.ImporteCentavos) != c.centavos) {
			t.Errorf("%s: importe = %v; quiero %d c", c.codigo, e.ImporteCentavos, c.centavos)
		}
		if c.milesim != 0 && (e.GramosMilesimas == nil || int64(*e.GramosMilesimas) != c.milesim) {
			t.Errorf("%s: peso = %v; quiero %d milésimas", c.codigo, e.GramosMilesimas, c.milesim)
		}
	}
}
