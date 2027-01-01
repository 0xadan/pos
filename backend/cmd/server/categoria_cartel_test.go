// T-NUE-159 (tanda 2b): cartel, publicación y copia del celular de la oferta por categoría. RF-16, RF-57, RF-95.
//
// La forma de «categoria» en el cartel y la publicación no está fijada: solo se exige que traiga su nombre.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type partesCat struct {
	OfertaID    int64               `json:"oferta_id"`
	Version     string              `json:"version"`
	Tipo        string              `json:"tipo"`
	Categoria   json.RawMessage     `json:"categoria"`
	DescuentoPB *int64              `json:"descuento_pb"`
	Precio      *int64              `json:"precio_centavos"`
	Antes       *int64              `json:"antes_centavos"`
	Modelos     map[string][]string `json:"modelos"`
}

func (c cajaOfertas) cartelCat(id int64) partesCat {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d/cartel", id))
	var p partesCat
	if s != http.StatusOK || json.Unmarshal(b, &p) != nil {
		c.t.Fatalf("cartel = %d %s", s, b)
	}
	return p
}

// RF-16 RF-57: cartel propio de 80 mm y A4 sin precios; no acepta modelos subidos y su versión no depende de quién
// participa.
func TestCategoria_Cartel(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	p := c.cartelCat(l.ofertaID)
	modelos := map[string][]string{"vertical": {"categoria"}, "horizontal": {}, "tira": {}, "a4": {"categoria"}}
	if p.Tipo != "CATEGORIA" || !strings.Contains(string(p.Categoria), "Lácteos") || p.DescuentoPB == nil || *p.DescuentoPB != 1000 ||
		p.Precio != nil || p.Antes != nil || !reflect.DeepEqual(p.Modelos, modelos) || len(p.Version) != 16 {
		t.Errorf("partes = %+v %s", p, p.Categoria)
	}
	s, b := c.get("/api/ofertas/carteles?vigentes=1")
	var lote struct {
		Carteles []partesCat `json:"carteles"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &lote) != nil || len(lote.Carteles) != 1 || lote.Carteles[0].OfertaID != l.ofertaID {
		t.Errorf("vigentes = %d %s", s, b)
	}

	s, b = c.post("/api/carteles/modelos", map[string]any{"nombre": "Cartel grande", "svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200">` +
		`<text x="10" y="120" font-family="Liberation Sans" font-size="80" fill="black">{{precio}}</text>` +
		`<text x="10" y="180" font-size="20" fill="black">{{nombre}}</text></svg>`})
	var m struct {
		Modelo struct {
			ID int64 `json:"id"`
		} `json:"modelo"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &m) != nil || m.Modelo.ID == 0 {
		t.Fatalf("modelo = %d %s", s, b)
	}
	imprimir := fmt.Sprintf("/api/carteles/imprimir?copias=1&oferta_id=%d&version=%s", l.ofertaID, p.Version)
	s, _, b = c.pedirBinario("POST", fmt.Sprintf("%s&modelo_id=%d", imprimir, m.Modelo.ID), pngDeAlto(t, 200))
	if s != http.StatusBadRequest {
		t.Fatalf("con modelo subido = %d %s", s, b)
	}
	errorHTTP(t, b, "datos_invalidos", "Esta oferta usa su propio cartel.")
	if s, _, b := c.pedirBinario("POST", imprimir, pngDeCartel(t)); s != http.StatusCreated {
		t.Errorf("imprimir = %d %s", s, b)
	}

	// Sale un producto: el papel sigue valiendo.
	c.comprar("sube", c.proveedor(), costoDe{l.a, 85_000})
	c.exigirSalio(l.ofertaID, l.a, "NO_LLEGA_AL_MARGEN", 1)
	if q := c.cartelCat(l.ofertaID); q.Version != p.Version {
		t.Errorf("la versión cambió al salir un producto: %s → %s", p.Version, q.Version)
	}
}

// RF-16: la versión del cartel cambia con el porcentaje.
func TestCategoria_CartelVersionConElPorcentaje(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	antes := c.cartelCat(l.ofertaID).Version
	if s, b := c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", l.ofertaID), cuerpoCat(catTit, l.cat, 500, nil), c.origin); s != http.StatusOK {
		t.Fatalf("editar = %d %s", s, b)
	}
	if v := c.cartelCat(l.ofertaID).Version; v == antes {
		t.Errorf("la versión no cambió con el porcentaje: %s", v)
	}
}

// RF-16: el texto para mandar dice «en productos participantes», sin precios.
func TestCategoria_Publicacion(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	s, pub, b := c.publicacion(l.ofertaID)
	var extra struct {
		Categoria json.RawMessage `json:"categoria"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &extra) != nil || pub.Tipo != "CATEGORIA" || pub.PrecioCentavos != nil ||
		pub.PrecioOferta != 0 || pub.DescuentoPB == nil || *pub.DescuentoPB != 1000 || !strings.Contains(string(extra.Categoria), "Lácteos") {
		t.Fatalf("publicación = %d %s", s, b)
	}
	const linea = "• 10 % menos en Lácteos, en productos participantes"
	texto := strings.ReplaceAll(pub.TextoPropuesto, "*", "")
	if !slices.Contains(strings.Split(texto, "\n"), linea) || strings.Contains(texto, "$") {
		t.Errorf("texto_propuesto = %q; quiero el renglón %q sin precios", pub.TextoPropuesto, linea)
	}
}

// RF-95: la copia del celular no la manda como oferta; la nombra en «no_aplican».
func TestCategoria_PublicacionYCopiaDelCelular(t *testing.T) {
	p, marta, _ := conEncargado(t)
	yogures := p.ofertaDeYogures()
	p.producto("Leche", "NORMAL", 100_000, 70_000)
	s, b := p.post("/api/ofertas", cuerpoCat(catTit, p.categoria(), 1000, nil))
	if s != http.StatusCreated {
		t.Fatalf("oferta = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")
	for quien, tel := range map[string]*telefono{"Cajero": p.anaTel, "Encargado": marta} {
		r, crudo := tel.pide("GET", "/api/celular/copia/ofertas", nil, http.StatusOK)
		l := porID(lista(t, r, "ofertas"))
		if len(l) != 1 || l[yogures] == nil {
			t.Fatalf("%s: ofertas = %s", quien, crudo)
		}
		fuera := lista(t, r, "no_aplican")
		if len(fuera) != 1 {
			t.Fatalf("%s: no_aplican = %s", quien, crudo)
		}
		clavesDe(t, "no_aplican", fuera[0], "id", "titulo", "vigencia_desde", "vigencia_hasta", "dias_semana")
		campos(t, "no_aplican", fuera[0], map[string]any{"id": id, "titulo": catTit})
	}
}
