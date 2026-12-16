// RF-56 RN-24 T-PC6-13: «Quitar fondo» es solo del Dueño y tiene tope diario. Con POS_LLM=falso.
package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strings"
	"testing"
)

const iaTopeFondo1 = `{"modelo":"gemini-3.5-flash-lite","endpoint":"https://generativelanguage.googleapis.com/v1beta/interactions",
"api_revision":"2026-05-20","lote":50,"timeout_segundos":60,"max_output_tokens":8192,"foto_quitar_fondo_por_dia":1}`

func (c cajaBoleta) productoConFoto(nombre string, catID int64) string {
	c.t.Helper()
	s, b := c.post("/api/productos", map[string]any{
		"referencia": nil, "nombre": nombre, "marca": nil, "categoria_id": catID,
		"proveedor_id": nil, "tipo": "NORMAL", "codigo_generico": nil, "plu": nil,
		"costo_centavos": 100, "precio_venta_centavos": 200, "precio_kg_centavos": nil, "margen_estimado_pb": nil,
	})
	var p struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &p); s != http.StatusCreated || err != nil {
		c.t.Fatalf("POST /api/productos = %d %s", s, b)
	}
	im := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			im.SetNRGBA(x, y, color.NRGBA{200, 30, 30, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		c.t.Fatal(err)
	}
	ruta := "/api/productos/" + itoa(p.ID) + "/foto"
	if s, _, b := c.pedirBinario("POST", ruta, buf.Bytes()); s != http.StatusOK {
		c.t.Fatalf("POST foto = %d %s", s, b)
	}
	return ruta + "/quitar-fondo"
}

func (c cajaBoleta) categoriaID() int64 {
	c.t.Helper()
	s, b := c.pedir("GET", "/api/categorias", nil, nil)
	var cats []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &cats); s != http.StatusOK || err != nil || len(cats) == 0 {
		c.t.Fatalf("GET /api/categorias = %d %s", s, b)
	}
	return cats[0].ID
}

func TestFondo_TopeDiarioDelDueno429(t *testing.T) {
	c := arrancarBoleta(t, iaTopeFondo1)
	c.cargarClaveIA()
	cat := c.categoriaID()
	a := c.productoConFoto("Manzana", cat)
	b := c.productoConFoto("Pera", cat)
	if s, _, cuerpo := c.pedirBinario("POST", a, nil); s != http.StatusOK {
		t.Fatalf("primero = %d %s", s, cuerpo)
	}
	s, _, cuerpo := c.pedirBinario("POST", b, nil)
	if s != http.StatusTooManyRequests || codigoDe(cuerpo) != "tope_quitar_fondo" ||
		!strings.Contains(string(cuerpo), "Llegaste al tope de fondos quitados de hoy. Probá mañana.") {
		t.Errorf("segundo = %d %s; quiero 429 tope_quitar_fondo", s, cuerpo)
	}
}

func TestFondo_Cajero403(t *testing.T) {
	c := arrancarBoleta(t, "")
	c.cargarClaveIA()
	ruta := c.productoConFoto("Manzana", c.categoriaID())
	c.cajeroEnCaja()
	if s, _, b := c.pedirBinario("POST", ruta, nil); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Cajero quitar-fondo = %d %s; quiero 403 sin_permiso", s, b)
	}
}
