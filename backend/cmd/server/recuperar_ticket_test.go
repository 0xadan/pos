package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// RF-02 (T-NUE-87): descartar un ticket en espera y deshacerlo por la API.
func TestRecuperarTicketDescartadoAPI_RF02(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Coca-Cola 2,25 L", "NORMAL", 395_000, 290_000, "7790895000997", 0)
	c.escanear("7790895000997", 2)
	s, b := c.post("/api/caja/ticket/espera", nil)
	var pausa struct {
		Pausada struct {
			ID int64 `json:"id"`
		} `json:"pausada"`
	}
	if err := json.Unmarshal(b, &pausa); err != nil || s != http.StatusOK {
		t.Fatalf("pausar = %d %s", s, b)
	}
	ruta := fmt.Sprintf("/api/ventas/%d/", pausa.Pausada.ID)
	if s, b = c.post(ruta+"recuperar", nil); s != http.StatusConflict {
		t.Fatalf("recuperar sin descartar = %d %s", s, b)
	}
	if s, b = c.post(ruta+"descartar", map[string]any{"motivo": "otro"}); s >= 300 {
		t.Fatalf("descartar = %d %s", s, b)
	}
	s, b = c.post(ruta+"recuperar", nil)
	if s != http.StatusOK || !strings.Contains(string(b), `"total_final_centavos":790000`) || !strings.Contains(string(b), `"en_espera":1`) {
		t.Fatalf("recuperar = %d %s", s, b)
	}
	if s, b = c.post("/api/ventas/99999/recuperar", nil); s != http.StatusNotFound {
		t.Fatalf("inexistente = %d %s", s, b)
	}
}
