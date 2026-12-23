// RF-26 RN-21: el Dueño levanta el bloqueo por PIN de un cajero sin esperar.
package main

import (
	"fmt"
	"net/http"
	"testing"
)

func TestDesbloquearCajero(t *testing.T) {
	c := arrancarOperador(t)
	ana := c.cajeroEnCaja()
	ruta := fmt.Sprintf("/api/usuarios/%d/desbloquear", ana)

	// Vuelve el Dueño y Ana queda bloqueada por equivocarse cinco veces.
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": 1, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("volver al Dueño = %d %s", s, b)
	}
	c.post("/api/operador/salir", map[string]any{})
	for range 5 {
		c.post("/api/operador", map[string]any{"usuario_id": ana, "pin": "9999"})
	}
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": ana, "pin": "4321"}); s != http.StatusTooManyRequests {
		t.Fatalf("con el PIN bueno, bloqueada = %d %s", s, b)
	}
	if _, b := c.pedir("GET", "/api/usuarios", nil, nil); !contiene(b, `"bloqueado_hasta":"`) {
		t.Fatalf("la lista no informa el bloqueo: %s", b)
	}

	if s, b := c.post(ruta, map[string]any{}); s != 409 || codigoDe(b) != "pin_requerido" {
		t.Fatalf("sin PIN = %d %s", s, b)
	}
	if s, b := c.post(ruta, map[string]any{"pin": "0000"}); s != 403 {
		t.Fatalf("PIN malo = %d %s", s, b)
	}
	if s, b := c.post(ruta, map[string]any{"pin": pinBueno}); s != 204 {
		t.Fatalf("desbloquear = %d %s", s, b)
	}
	if _, b := c.pedir("GET", "/api/usuarios", nil, nil); contiene(b, `"bloqueado_hasta":"`) {
		t.Fatalf("sigue bloqueada: %s", b)
	}
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": ana, "pin": "4321"}); s != 200 {
		t.Fatalf("entrar después = %d %s", s, b)
	}

	// Con Ana operando, probar PINs del Dueño para desbloquear cuenta contra ella y la termina bloqueando.
	for range 5 {
		c.post(ruta, map[string]any{"pin": "0000"})
	}
	if s, b := c.post(ruta, map[string]any{"pin": pinBueno}); s != http.StatusTooManyRequests {
		t.Fatalf("adivinar el PIN del Dueño = %d %s; quiero 429", s, b)
	}

	if s, b := c.post("/api/usuarios/1/desbloquear", map[string]any{"pin": pinBueno}); s == 204 {
		t.Errorf("desbloquear al Dueño = %d %s", s, b)
	}
	base := abrirBase(t, c.dir)
	if n := filasAuditoria(t, base, "USUARIO_DESBLOQUEADO"); n != 1 {
		t.Errorf("auditorías = %d; quiero 1", n)
	}
}
