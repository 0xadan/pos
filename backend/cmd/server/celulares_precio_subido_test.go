// T-AND1-02, ronda 1 de revisión (M1; RF-40, RF-23, RN-21): los botones «+5 %» del celular los calcula el backend con el
// mismo redondeo que un aumento por porcentaje de la PC. No guarda nada.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func (p pcConCelulares) subir(tel *telefono, id, pb, desde int64) (int, []byte) {
	p.t.Helper()
	return tel.pedir("POST", fmt.Sprintf("/api/celular/productos/%d/precio-subido", id),
		map[string]any{"porcentaje_pb": pb, "precio_desde_centavos": desde})
}

func TestCelular_PrecioSubido_RF40(t *testing.T) {
	env, dir := envCelulares(t)
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"redondeo_precio_multiplo_centavos": 5000})
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	yerba := p.producto("Yerba 500g", "NORMAL", 485_000, 200_000)
	queso := p.producto("Queso", "PESABLE", 1_200_000, 800_000)
	// El costo quedó arriba del precio de venta: solo al Dueño se le respeta como piso.
	caro := p.producto("Aceite", "NORMAL", 100_000, 106_000)
	libre := p.producto("Varios", "PRECIO_LIBRE", 0, 0)
	antes := p.escrito()

	quiero := func(que string, tel *telefono, id, pb, desde, precio int64) {
		t.Helper()
		s, b := p.subir(tel, id, pb, desde)
		var r map[string]any
		if s != http.StatusOK || json.Unmarshal(b, &r) != nil || len(r) != 1 || r["precio_centavos"] != float64(precio) {
			t.Errorf("%s = %d %s; quiero solo precio_centavos %d", que, s, b, precio)
		}
	}
	for _, tel := range []*telefono{p.anaTel, p.duenoTel} {
		quiero("$4.850 + 5 %", tel, yerba, 500, 485_000, 510_000)
		quiero("el kilo + 10 %", tel, queso, 1000, 1_200_000, 1_320_000)
		// Se sube el precio que se ve, no el guardado.
		quiero("$6.000 + 15 %", tel, yerba, 1500, 600_000, 690_000)
		quiero("100 %", tel, yerba, 10_000, 485_000, 970_000)
	}
	// $1.000 + 6 % = $1.060, igual al costo, y redondea a $1.050: el piso lo lleva a $1.100.
	quiero("al Cajero no se le aplica el piso de costo", p.anaTel, caro, 600, 100_000, 105_000)
	quiero("al Dueño sí", p.duenoTel, caro, 600, 100_000, 110_000)

	for _, c := range []struct {
		que       string
		pb, desde int64
	}{{"0 pb", 0, 485_000}, {"negativo", -500, 485_000}, {"más de 10000 pb", 10_001, 485_000}, {"precio 0", 500, 0}} {
		s, b := p.subir(p.anaTel, yerba, c.pb, c.desde)
		quiereError(t, c.que, s, b, http.StatusBadRequest, "datos_invalidos", "")
	}
	s, b := p.subir(p.anaTel, libre, 500, 100_000)
	quiereError(t, "precio libre", s, b, http.StatusConflict, "sin_precio_fijo", "")
	if s, b := p.subir(p.anaTel, 9999, 500, 100_000); s != http.StatusNotFound {
		t.Errorf("producto que no está = %d %s", s, b)
	}
	if got := p.escrito(); got != antes || p.precioDe(yerba) != 485_000 {
		t.Errorf("guardó algo: %v → %v", antes, got)
	}
}
