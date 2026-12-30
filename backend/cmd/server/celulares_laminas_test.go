// T-AND1-01 tanda 2: el PIN malo en el celular dice cuántos intentos quedan (RF-26).
package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCelular_IntentosRestantes(t *testing.T) {
	p := nuevaPCConCelulares(t)
	ana := p.ana()
	tel := p.telefono()
	tel.vincular(p.codigo(), "Celu")
	for _, quiero := range []int{4, 3} {
		s, b := tel.pedir("POST", "/api/celular/operador", map[string]any{"usuario_id": ana, "pin": "9999"})
		quiereError(t, "PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
		quiereQuedan(t, b, quiero)
	}
}

func quiereQuedan(t *testing.T, b []byte, quiero int) {
	t.Helper()
	var e struct {
		Error struct {
			Quedan *int `json:"intentos_restantes"`
		} `json:"error"`
	}
	if json.Unmarshal(b, &e) != nil || e.Error.Quedan == nil || *e.Error.Quedan != quiero {
		t.Errorf("intentos_restantes en %s; quiero %d", b, quiero)
	}
}
