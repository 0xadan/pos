// T-NUE-160: la previa de una parcial con dos medios responde sin pedir los tramos. RN-08, RN-18, CP-144.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestMonto_PreviaParcialConDosMedios(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	v := mtCobrarMixto(t, e)
	s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones/previa", v.ID),
		map[string]any{"total": false, "items": mtItems(v.lineas("Aceite")[0].ID, 3000)})
	var p struct {
		mtPreviaDev
		Medios []struct {
			Medio string `json:"medio"`
			Monto int64  `json:"monto_centavos"`
		} `json:"medios"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &p) != nil {
		t.Fatalf("previa = %d %s", s, b)
	}
	var suma int64
	for _, m := range p.Medios {
		suma += m.Monto
	}
	if p.Monto != 1_125_000 || p.Perdido != 75_000 || len(p.Medios) == 0 || suma != p.Monto || p.Medios[0].Medio != "EFECTIVO" {
		t.Errorf("previa = %s", b)
	}

	s, b = c.get(fmt.Sprintf("/api/ventas/%d", v.ID))
	var det struct {
		Venta struct {
			DescuentoMonto *struct {
				Importe int64 `json:"importe_centavos"`
			} `json:"descuento_monto"`
		} `json:"venta"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &det) != nil || det.Venta.DescuentoMonto == nil || det.Venta.DescuentoMonto.Importe >= 0 {
		t.Errorf("detalle = %d %s", s, b)
	}
}
