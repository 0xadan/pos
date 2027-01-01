package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

// RN-31 RN-21 (T-NUE-159): la previa del descuento a mano avisa el renglón con % de categoría que queda bajo el margen.
// La respuesta nombra el producto del renglón, como con las otras ofertas.
func TestCategoria_DescuentoAManoAvisaBajoMargen_RN31(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	const codPan = "7795300000059"
	c.alta(c.categoriaNueva("Panadería"), "Pan lactal", "NORMAL", 100_000, 90_000, codPan, 0)
	c.leer(codPan, 1)
	v := c.leer(catCodA, 1)
	exigirCat(t, "manteca + pan", v, 190_000, -10_000)
	manteca, pan := lineaDe(t, v, "Manteca A", false).ID, lineaDe(t, v, "Pan lactal", false).ID

	// Manteca: $900 neto, costo $700 y margen 10 %: mínimo $770.
	casos := []struct {
		nombre string
		item   any
		valor  int64
		quiero []string
	}{
		{"al renglón, justo en el margen", manteca, 13_000, []string{}},
		{"al renglón, un centavo abajo", manteca, 13_001, []string{"Manteca A"}},
		{"al total, sin pasar el margen", nil, 27_000, []string{}},
		{"al total, bajo", nil, 28_000, []string{"Manteca A"}},
		{"al producto sin oferta", pan, 20_000, []string{}},
	}
	for _, caso := range casos {
		alcance := "ITEM"
		if caso.item == nil {
			alcance = "TOTAL"
		}
		s, b := c.post("/api/caja/ticket/ajustes/previa", map[string]any{"tipo": "DESCUENTO", "alcance": alcance,
			"modo": "IMPORTE", "valor": caso.valor, "item_id": caso.item})
		var p previaHTTP
		if s != http.StatusOK || json.Unmarshal(b, &p) != nil || p.BajoMargen == nil {
			t.Fatalf("%s: previa = %d %s", caso.nombre, s, b)
		}
		if !slices.Equal(p.BajoMargen, caso.quiero) || p.TotalActual != 190_000 || p.TotalNuevo != 190_000-caso.valor {
			t.Errorf("%s: previa = %s; quiero oferta_bajo_margen %q", caso.nombre, b, caso.quiero)
		}
	}
}
