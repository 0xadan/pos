// RF-33, RN-21 (T-AND1-02): GET /api/caja/tickets-celular es solo de la PC, para el Cajero y el Dueño, y no escribe nada.
package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCelular_TicketsDeCelularSoloEnLaPC(t *testing.T) {
	const ruta = "/api/caja/tickets-celular"
	p := nuevaPCConCelulares(t)
	p.ticketEnCurso()
	tel := p.telefono()
	tel.vincular(p.codigo(), "Celu de Ana")
	venta := p.ventaDelCelular("Celu de Ana")

	leer := func(quien string) {
		t.Helper()
		antes := consultar(t, p.dir, "SELECT count(*) FROM log_auditoria")
		var r struct {
			Tickets []ticketTrabado `json:"tickets"`
		}
		if b := p.ver(ruta); json.Unmarshal([]byte(b), &r) != nil || len(r.Tickets) != 1 || r.Tickets[0].VentaID != venta {
			t.Fatalf("%s: %s = %s; quiero solo la venta del celular", quien, ruta, b)
		}
		if n := consultar(t, p.dir, "SELECT count(*) FROM log_auditoria"); n != antes {
			t.Errorf("%s: auditoría = %d; antes %d", quien, n, antes)
		}
	}
	leer("Dueño")
	if s, b := p.post("/api/operador/salir", map[string]any{}); s != http.StatusOK {
		t.Fatalf("salir = %d %s", s, b)
	}
	leer("Cajero")

	ana := p.ana()
	for _, con := range []string{"sin operador", "con operador"} {
		if con == "con operador" {
			tel.entrar(ana, "4321")
		}
		if s, b := tel.pedir("GET", ruta, nil); s != http.StatusForbidden {
			t.Errorf("desde el celular %s = %d %s; quiero 403", con, s, b)
		}
	}
}
