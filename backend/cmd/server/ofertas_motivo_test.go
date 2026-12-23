package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

// RF-84 T-PC6-22: el aviso de venta cruzada dice por qué sale.
func TestRun_AvisoCruzadaMotivo(t *testing.T) { // RF-84
	c := arrancarOfertas(t)
	coca := c.producto("Coca-Cola 2,25 L", "NORMAL", 290_000, 200_000, "7795200000028", 0)
	queso := c.producto("Queso", "PESABLE", 1_200_000, 800_000, "", 101)
	papas := c.producto("Papas Lays 145 g", "NORMAL", 300_000, 150_000, "7795200000035", 0)
	s, b := c.post("/api/ofertas", ofertaBody("Papas con $500 menos", "CRUZADA",
		[]itemOf{{coca, 2000, "DISPARADOR"}, {queso, 200, "DISPARADOR"}, {papas, 1000, "COMPLEMENTO"}},
		map[string]any{"descuento_centavos": 50_000}))
	if s != http.StatusCreated {
		t.Fatalf("POST /api/ofertas = %d %s", s, b)
	}
	c.escanear("7795200000028", 2)
	if s, b := c.post("/api/caja/ticket/pesables", map[string]any{"producto_id": queso, "gramos_milesimas": 200}); s != http.StatusOK {
		t.Fatalf("pesable = %d %s", s, b)
	}
	_, b = c.get("/api/caja/ofertas/aviso")
	var r struct {
		Aviso *struct {
			Motivo string `json:"motivo"`
		} `json:"aviso"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.Aviso == nil {
		t.Fatalf("aviso = %s (%v)", b, err)
	}
	if want := "Oferta porque lleva 2 Coca-Cola 2,25 L y 200 g de Queso"; r.Aviso.Motivo != want {
		t.Errorf("motivo = %q; quiero %q", r.Aviso.Motivo, want)
	}
}
