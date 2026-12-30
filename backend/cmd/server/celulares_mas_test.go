// T-AND1-02, tanda 5 (CP-105, RF-75, RF-81, RF-91; ajuste 15): cobros recibidos de lectura, avisos solo del Dueño y
// notas del turno desde el celular.
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestCelular_CobrosRecibidosSoloLectura(t *testing.T) {
	p := nuevoVenderPC(t, false)
	for _, tel := range []*telefono{p.anaTel, p.duenoTel} {
		if s, b := tel.pedir("GET", "/api/cobros-recibidos", nil); s != http.StatusOK {
			t.Errorf("ver cobros recibidos = %d %s", s, b)
		}
		if s, b := tel.pedir("POST", "/api/cobros-recibidos/actualizar", map[string]any{}); s == http.StatusForbidden || s >= 500 {
			t.Errorf("actualizar = %d %s", s, b)
		}
		// Ni el Cajero ni el celular del Dueño resuelven ni facturan.
		for _, ruta := range []string{"/1/facturar", "/1/no-es-venta", "/1/volver-a-revisar"} {
			s, b := tel.pedir("POST", "/api/cobros-recibidos"+ruta, map[string]any{"pin": pinBueno})
			quiereError(t, ruta, s, b, http.StatusForbidden, "no_desde_celular", "")
		}
		s, b := tel.pedir("GET", "/api/cobros-recibidos/cierre-z", nil)
		quiereError(t, "vista del cierre", s, b, http.StatusForbidden, "no_desde_celular", "")
	}
}

func TestCelular_AvisosSoloDelDueno(t *testing.T) {
	p := nuevoVenderPC(t, false)
	s, b := p.anaTel.pedir("GET", "/api/salud/avisos", nil)
	quiereError(t, "avisos del Cajero", s, b, http.StatusForbidden, "sin_permiso", "")
	s, b = p.duenoTel.pedir("GET", "/api/salud/avisos", nil)
	if s != http.StatusOK || !strings.Contains(string(b), `"avisos"`) {
		t.Errorf("avisos del Dueño = %d %s", s, b)
	}
}

type notasHTTP struct {
	Notas []struct {
		ID        int64  `json:"id"`
		Texto     string `json:"texto"`
		CreadaPor string `json:"creada_por"`
		Hecha     bool   `json:"hecha"`
	} `json:"notas"`
}

func (c *telefono) notas() notasHTTP {
	c.t.Helper()
	s, b := c.pedir("GET", "/api/notas-turno?estado=pendientes", nil)
	var r notasHTTP
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		c.t.Fatalf("notas = %d %s", s, b)
	}
	return r
}

func TestCelular_NotasDelTurno_RF91(t *testing.T) {
	p := nuevoVenderPC(t, false)
	primera := strings.Repeat("ñ", 200) // el tope es en letras, no en bytes
	for _, texto := range []string{primera, "Llamar al sodero."} {
		if s, b := p.anaTel.pedir("POST", "/api/notas-turno", map[string]any{"texto": texto}); s != http.StatusCreated {
			t.Fatalf("nota = %d %s", s, b)
		}
	}
	for _, mala := range []string{strings.Repeat("a", 201), "   "} {
		s, b := p.anaTel.pedir("POST", "/api/notas-turno", map[string]any{"texto": mala})
		if codigo, _ := errorDe(b); (s != http.StatusBadRequest && s != http.StatusConflict) || codigo == "" {
			t.Errorf("nota de %d letras = %d %s", len(mala), s, b)
		}
	}
	l := p.duenoTel.notas().Notas
	if len(l) != 2 || l[0].CreadaPor == "" {
		t.Fatalf("pendientes = %+v; quiero las dos", l)
	}
	if s, b := p.anaTel.pedir("POST", "/api/notas-turno/"+itoa(l[0].ID)+"/hecha", nil); s != http.StatusOK {
		t.Fatalf("hecha = %d %s", s, b)
	}
	if q := p.anaTel.notas().Notas; len(q) != 1 || q[0].ID != l[1].ID {
		t.Errorf("pendientes después de «Hecha» = %+v", q)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM nota_turno"); n != 2 {
		t.Errorf("notas guardadas = %d; quiero 2", n)
	}
}
