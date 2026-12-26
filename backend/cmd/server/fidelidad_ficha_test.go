package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// RF-36 RF-45 RN-24 (T-NUE-79 y T-NUE-80): marcas para el filtro, y ficha del producto con el historial del
// precio de venta, lo vendido y la oferta vigente, sin costos.
func TestProductosMarcasYFicha_RF45(t *testing.T) {
	c := arrancarOfertas(t)
	id := c.producto("Coca-Cola 2,25 L", "NORMAL", 395_000, 290_000, "7790895000997", 0)
	s, b := c.get(fmt.Sprintf("/api/productos/%d", id))
	if s != http.StatusOK {
		t.Fatalf("producto = %d %s", s, b)
	}
	var p map[string]any
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	cuerpo := map[string]any{"referencia": nil, "nombre": "Coca-Cola 2,25 L", "marca": "Coca-Cola", "categoria_id": p["categoria_id"],
		"proveedor_id": nil, "tipo": "NORMAL", "codigo_generico": nil, "plu": nil, "costo_centavos": 290_000,
		"precio_venta_centavos": 420_000, "precio_kg_centavos": nil, "margen_estimado_pb": nil}
	if s, b := c.pedir("PUT", fmt.Sprintf("/api/productos/%d", id), cuerpo, c.origin); s != http.StatusOK {
		t.Fatalf("modificar = %d %s", s, b)
	}

	if s, b = c.get("/api/productos/marcas"); s != http.StatusOK || strings.TrimSpace(string(b)) != `{"marcas":["Coca-Cola"]}` {
		t.Fatalf("marcas = %d %s", s, b)
	}

	s, b = c.get(fmt.Sprintf("/api/productos/%d/historial-precios", id))
	if s != http.StatusOK || strings.Contains(string(b), "costo") || strings.Contains(string(b), "290000") {
		t.Fatalf("historial = %d %s", s, b)
	}
	var hs []struct {
		Precio   int64  `json:"precio_centavos"`
		Anterior *int64 `json:"precio_anterior_centavos"`
		Usuario  string `json:"usuario"`
	}
	if err := json.Unmarshal(b, &hs); err != nil || len(hs) == 0 || hs[0].Precio != 420_000 || hs[0].Anterior == nil ||
		*hs[0].Anterior != 395_000 || hs[0].Usuario == "" {
		t.Fatalf("historial = %s (%v)", b, err)
	}

	s, b = c.get(fmt.Sprintf("/api/productos/%d/ventas-resumen", id))
	if s != http.StatusOK || !strings.Contains(string(b), `"oferta_vigente":null`) {
		t.Fatalf("resumen sin oferta = %d %s", s, b)
	}
	s, b = c.post("/api/ofertas", ofertaBody("Coca a $3.500", "PRECIO", []itemOf{{id, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 350_000}))
	if s != http.StatusCreated {
		t.Fatalf("oferta = %d %s", s, b)
	}
	c.escanear("7790895000997", 1)
	c.cobrarEfectivo(350_000)
	s, b = c.get(fmt.Sprintf("/api/productos/%d/ventas-resumen", id))
	var res struct {
		Vendido int64 `json:"vendido_mes_milesimas"`
		Oferta  *struct {
			Titulo string `json:"titulo"`
			Precio int64  `json:"precio_centavos"`
			Hasta  string `json:"hasta"`
		} `json:"oferta_vigente"`
	}
	if err := json.Unmarshal(b, &res); err != nil || s != http.StatusOK || res.Vendido != 1000 || res.Oferta == nil ||
		res.Oferta.Precio != 350_000 || res.Oferta.Titulo != "Coca a $3.500" || res.Oferta.Hasta == "" {
		t.Fatalf("resumen = %d %s (%v)", s, b, err)
	}
	if s, b = c.get("/api/productos/99999/ventas-resumen"); s != http.StatusNotFound {
		t.Fatalf("inexistente = %d %s", s, b)
	}
}
