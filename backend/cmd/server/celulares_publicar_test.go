// T-AND3-02 (RF-57, RN-24, HU-11 @AND-3, CP-27): publicar ofertas desde el celular del Dueño, con POS_LLM=falso.
package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCelular_HU11_PublicarOferta(t *testing.T) {
	env, dir := envCelulares(t)
	env["POS_LLM"] = "falso"
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], map[string]any{"asistente_enabled": true})
	if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "comercio.json"),
		[]byte(`{"nombre_fantasia":"El Molino","direccion":"Luis Braille 763","telefono":"11 3443-8718"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	if s, b := p.pedir("PUT", "/api/ia/clave", map[string]string{"clave": claveCentinela, "pin": pinBueno}, p.origin); s != http.StatusNoContent {
		t.Fatalf("clave de la IA = %d %s", s, b)
	}
	oferta := p.ofertaDeYogures()
	cuerpo := map[string]any{"oferta_ids": []int64{oferta}}

	s, b := p.duenoTel.pedir("POST", "/api/ofertas/publicacion", cuerpo)
	var pieza struct {
		piezaHTTP
		Comercio  string `json:"comercio"`
		Direccion string `json:"direccion"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &pieza) != nil {
		t.Fatalf("pieza = %d %s", s, b)
	}
	if pieza.Comercio != "El Molino" || pieza.Direccion != "Luis Braille 763" {
		t.Errorf("local = %q, %q", pieza.Comercio, pieza.Direccion)
	}
	if len(pieza.Ofertas) != 1 || pieza.Ofertas[0].OfertaID != oferta || pieza.Ofertas[0].PrecioOferta != 350_000 || !strings.Contains(pieza.Texto, "$3.500") {
		t.Errorf("pieza = %s", b)
	}
	if strings.Contains(string(b), "costo") {
		t.Errorf("la pieza trae costos: %s", b)
	}

	s, b = p.duenoTel.pedir("POST", "/api/ofertas/publicacion/texto-ia", cuerpo)
	var ia struct {
		Texto string                      `json:"texto"`
		Cupo  struct{ Usados, Total int } `json:"cupo"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &ia) != nil || strings.TrimSpace(ia.Texto) == "" || ia.Cupo.Usados != 1 {
		t.Fatalf("texto con IA = %d %s", s, b)
	}
	// Ver la pieza y pedir el texto no la dan por publicada: eso lo dice el Dueño.
	const publicadas = "SELECT count(*) FROM oferta WHERE publicada_en IS NOT NULL"
	if n := consultar(t, p.dir, publicadas); n != 0 {
		t.Errorf("publicadas antes de confirmar = %d", n)
	}
	if s, b := p.duenoTel.pedir("POST", "/api/ofertas/"+itoa(oferta)+"/publicada", nil); s != http.StatusOK {
		t.Fatalf("publicada = %d %s", s, b)
	}
	if n := consultar(t, p.dir, publicadas); n != 1 {
		t.Errorf("publicadas = %d; quiero 1", n)
	}
}
