package dominio_test

import (
	"testing"

	"pos/backend/internal/fiscal/dominio"
)

// RF-10 @PC-3: el receptor lleva la condición IVA configurada (arca_condicion_iva_receptor_default); 0 vale 5.
func TestPolitica_CondicionIVAReceptorConfigurada(t *testing.T) {
	for _, c := range []struct{ cfg, quiero int }{{0, 5}, {5, 5}} {
		p, err := dominio.NuevaPoliticaConReceptor("digitales", c.cfg)
		if err != nil {
			t.Fatal(err)
		}
		cs := p.Decidir(dominio.VentaAFacturar{VentaID: 1, FacturarManual: true, CuitFactura: "20123456786",
			Pagos: []dominio.PagoAFacturar{{ID: 1, Medio: "EFECTIVO", MontoCentavos: 1000}}})
		if len(cs) != 1 || cs[0].Receptor.CondicionIVA != c.quiero {
			t.Errorf("cfg %d: %+v; quiero condición %d", c.cfg, cs, c.quiero)
		}
	}
}

// RF-10 @PC-3: un valor distinto de 5 corta el arranque con un error claro.
func TestPolitica_CondicionIVAReceptorDistintaDe5Falla(t *testing.T) {
	for _, cfg := range []int{1, 6, -1} {
		if _, err := dominio.NuevaPoliticaConReceptor("digitales", cfg); err == nil {
			t.Errorf("cfg %d: quiero error", cfg)
		}
	}
}
