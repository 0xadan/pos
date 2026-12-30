// RF-56 (fotos de productos y quitar fondo con IA, ADR 0053): el servidor
// arranca con POS_LLM=falso, sube una
// foto, la lee, le quita el fondo con el LLM falso y la saca. Nunca llama a
// Gemini real.
package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func (c clienteAPI) pedirBinario(metodo, ruta string, cuerpo []byte) (int, http.Header, []byte) {
	c.t.Helper()
	var r *bytes.Reader
	if cuerpo != nil {
		r = bytes.NewReader(cuerpo)
	} else {
		r = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(c.t.Context(), metodo, "http://"+c.addr+ruta, r)
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Origin", "http://"+c.addr)
	c.ponerCookie(req)
	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	var b bytes.Buffer
	_, _ = b.ReadFrom(resp.Body)
	return resp.StatusCode, resp.Header, b.Bytes()
}

// RF-56: de punta a punta con el LLM falso.
func TestRun_FotosDeProductos(t *testing.T) {
	env, dir := envMigrada(t)
	env["POS_LLM"] = "falso"
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	defer apagar(t, e)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 10 * time.Second}}
	c.cookie = sembrarSesion(t, dir)

	if _, err := os.Stat(filepath.Join(dir, "fotos")); err == nil {
		t.Fatal("el arranque no crea fotos/ (10.1): se crea al guardar la primera")
	}

	h := map[string]string{"Origin": "http://" + e.addr}
	if s, b := c.pedir("PUT", "/api/ia/clave", map[string]string{"clave": claveCentinela, "pin": pinBueno}, h); s != http.StatusNoContent {
		t.Fatalf("PUT /api/ia/clave = %d %s", s, b)
	}
	s, b := c.pedir("GET", "/api/categorias", nil, nil)
	var cats []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &cats); s != http.StatusOK || err != nil || len(cats) == 0 {
		t.Fatalf("GET /api/categorias = %d %s", s, b)
	}
	s, b = c.pedir("POST", "/api/productos", map[string]any{
		"referencia": nil, "nombre": "Manzana", "marca": nil, "categoria_id": cats[0].ID,
		"proveedor_id": nil, "tipo": "NORMAL", "codigo_generico": nil, "plu": nil,
		"costo_centavos": 100, "precio_venta_centavos": 200, "precio_kg_centavos": nil,
		"margen_estimado_pb": nil,
	}, h)
	var p struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &p); s != http.StatusCreated || err != nil || p.ID == 0 {
		t.Fatalf("POST /api/productos = %d %s", s, b)
	}
	ruta := "/api/productos/" + itoa(p.ID) + "/foto"

	if s, _, _ := c.pedirBinario("GET", ruta, nil); s != http.StatusNotFound {
		t.Errorf("GET sin foto = %d; quiero 404", s)
	}
	im := image.NewNRGBA(image.Rect(0, 0, 32, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 32; x++ {
			im.SetNRGBA(x, y, color.NRGBA{200, 30, 30, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	s, _, cuerpo := c.pedirBinario("POST", ruta, buf.Bytes())
	if s != http.StatusOK || !strings.Contains(string(cuerpo), `"foto_url"`) {
		t.Fatalf("POST foto = %d %s", s, cuerpo)
	}
	s, cab, _ := c.pedirBinario("GET", ruta, nil)
	if s != http.StatusOK || cab.Get("Content-Type") != "image/png" || cab.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("GET foto = %d %v", s, cab)
	}
	s, _, cuerpo = c.pedirBinario("POST", ruta+"/quitar-fondo", nil)
	if s != http.StatusOK || !strings.Contains(string(cuerpo), `"formato":"png"`) {
		t.Fatalf("quitar-fondo = %d %s", s, cuerpo)
	}
	s, _, cuerpo = c.pedirBinario("POST", ruta+"/quitar-fondo", nil)
	if s != http.StatusConflict || !strings.Contains(string(cuerpo), "ya_sin_fondo") {
		t.Errorf("segundo quitar-fondo = %d %s; quiero 409 ya_sin_fondo", s, cuerpo)
	}
	if fi, err := os.Stat(filepath.Join(dir, "fotos")); err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
		t.Errorf("fotos/ después de subir: %v %v; quiero 0700", fi, err)
	}
	if s, _, _ := c.pedirBinario("DELETE", ruta, nil); s != http.StatusNoContent {
		t.Errorf("DELETE foto = %d; quiero 204", s)
	}
	if s, _, _ := c.pedirBinario("GET", ruta, nil); s != http.StatusNotFound {
		t.Errorf("GET después de quitar = %d; quiero 404", s)
	}
}
