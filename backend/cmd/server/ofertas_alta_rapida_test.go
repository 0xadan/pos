package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

// RF-14 RF-93 RF-01 (auditoría 2026-12-26, B-011): el Dueño da de alta desde la caja un código nuevo dentro de un grupo
// de precio que tiene una oferta. La línea entra con la oferta, como en los demás caminos que agregan productos. Antes
// la primera unidad entraba a precio normal ($1.000) y la segunda con la oferta ($800): $1.800 en vez de $1.600.
func TestAltaRapidaEnGrupoConOferta_B011(t *testing.T) {
	c := arrancarOfertas(t)
	cola := c.producto("Gaseosa Cola 1,5 L", "NORMAL", 100_000, 60_000, "7790001000011", 0)
	s, b := c.post("/api/grupos-precio", map[string]any{"nombre": "Gaseosas 1,5 L", "producto_id": cola})
	if s != http.StatusCreated {
		t.Fatalf("grupo = %d %s", s, b)
	}
	grupo := idDe(t, b, "")
	s, b = c.post("/api/ofertas", ofertaBody("Gaseosas a $800", "PRECIO", nil, map[string]any{"precio_centavos": 80_000, "grupo_precio_id": grupo}))
	if s != http.StatusCreated {
		t.Fatalf("oferta del grupo = %d %s", s, b)
	}
	ofertaID := idDe(t, b, "oferta")

	s, b = c.get("/api/productos/" + itoa(cola))
	var p struct {
		Categoria int64 `json:"categoria_id"`
	}
	if err := json.Unmarshal(b, &p); err != nil || s != http.StatusOK || p.Categoria == 0 {
		t.Fatalf("producto = %d %s (%v)", s, b, err)
	}
	s, b = c.post("/api/caja/ticket/producto-rapido", map[string]any{
		"codigo": "7790001000028", "nombre": "Gaseosa Lima 1,5 L", "precio_venta_centavos": 100_000,
		"categoria_id": p.Categoria, "grupo_precio_id": grupo, "multiplicador": 1,
	})
	if s != http.StatusCreated {
		t.Fatalf("alta rápida = %d %s", s, b)
	}
	v := ventaDe(t, b)
	if v.TotalFinalCentavos != 80_000 {
		t.Fatalf("alta rápida en el grupo con oferta = %d; quiero 80000 ($800)", v.TotalFinalCentavos)
	}
	conOferta := 0
	for _, it := range v.Items {
		if it.OfertaID != nil && *it.OfertaID == ofertaID && it.Cantidad > 0 {
			conOferta++
		}
	}
	if conOferta == 0 {
		t.Errorf("ninguna línea quedó asociada a la oferta: %+v", v.Items)
	}
	if v = c.escanear("7790001000028", 1); v.TotalFinalCentavos != 160_000 {
		t.Errorf("dos unidades = %d; quiero 160000 ($1.600)", v.TotalFinalCentavos)
	}
}
