// Plan de la comparación de listas (T-PC6-01, revisión F4 ronda 1, punto 2): la tabla de cotizaciones es
// de solo agregado y crece con cada carga; la consulta no puede recorrerla entera. RF-17, RNF-01.
package sqlite

import (
	"strings"
	"testing"

	"pos/backend/internal/catalogo/servicio"
)

func TestPlanComparacionListas_SinScanDeCotizaciones(t *testing.T) {
	b := abrirInterno(t)
	for nombre, f := range map[string]servicio.FiltroComparacion{
		"sin filtro": {},
		"por texto":  {Texto: "yerba"},
		"por lote":   {ProductoIDs: []int64{1, 2, 3}},
		"uno":        {ProductoID: 7},
	} {
		q, args := consultaUltimasCotizaciones(f, 501)
		plan := planDe(t, b, q, args...)
		t.Logf("%s: %s", nombre, plan)
		for _, parte := range strings.Split(plan, " | ") {
			if strings.Contains(parte, "SCAN") && (strings.Contains(parte, "lista_proveedor_item") || strings.Contains(parte, " x") || strings.Contains(parte, " i2") || strings.Contains(parte, " i ")) {
				t.Errorf("%s: SCAN sobre cotizaciones: %q", nombre, parte)
			}
		}
		if !strings.Contains(plan, "lista_proveedor_item_ultima") {
			t.Errorf("%s: no usa lista_proveedor_item_ultima: %s", nombre, plan)
		}
	}
}
