// RF-57 RF-73 @PC-5 HU-11 HU-22 T-PC5-02 (parte backend): publicación de una oferta por HTTP contra el servidor real,
// con adaptadores falsos y sin red. Reusa arrancarOfertas, ofertaBody, idDe y pedirBinario.
//
// API que main.go tiene que cablear: svcOfertas.ConPublicacion(ofertassqlite.NuevoRepositorio(base), ofertascatalogo.Nuevo(svcCatalogo))
// más GET /api/ofertas/{id}/publicacion y POST /api/ofertas/{id}/publicada (del Dueño; ver 02-plan.md).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strings"
	"testing"
	"time"
)

type publicacionHTTP struct {
	OfertaID          int64   `json:"oferta_id"`
	Titulo            string  `json:"titulo"`
	Tipo              string  `json:"tipo"`
	Estado            string  `json:"estado"`
	Vigente           bool    `json:"vigente"`
	PrecioCentavos    *int64  `json:"precio_centavos"`
	CantidadMinima    *int64  `json:"cantidad_minima"`
	DescuentoCentavos *int64  `json:"descuento_centavos"`
	DescuentoPB       *int64  `json:"descuento_pb"`
	PrecioNormal      int64   `json:"precio_normal_centavos"`
	PrecioOferta      int64   `json:"precio_oferta_centavos"`
	VigenciaDesde     string  `json:"vigencia_desde"`
	VigenciaHasta     string  `json:"vigencia_hasta"`
	VigenciaTexto     string  `json:"vigencia_texto"`
	PublicadaEn       *string `json:"publicada_en"`
	TextoPropuesto    string  `json:"texto_propuesto"`
	Items             []struct {
		ProductoID        int64   `json:"producto_id"`
		Nombre            string  `json:"nombre"`
		TipoProducto      string  `json:"tipo_producto"`
		CantidadMilesimas int64   `json:"cantidad_milesimas"`
		Rol               string  `json:"rol"`
		FotoURL           *string `json:"foto_url"`
	} `json:"items"`
}

func (c cajaOfertas) publicacion(id int64) (int, publicacionHTTP, []byte) {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d/publicacion", id))
	var p publicacionHTTP
	if s == http.StatusOK {
		if err := json.Unmarshal(b, &p); err != nil {
			c.t.Fatalf("publicación = %s (%v)", b, err)
		}
	}
	return s, p, b
}

func pngChico(t *testing.T) []byte {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			im.SetNRGBA(x, y, color.NRGBA{200, 30, 30, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, im); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func errorHTTP(t *testing.T, b []byte, codigo, mensaje string) {
	t.Helper()
	var e struct {
		Error struct{ Codigo, Mensaje string } `json:"error"`
	}
	if err := json.Unmarshal(b, &e); err != nil || e.Error.Codigo != codigo || e.Error.Mensaje != mensaje {
		t.Errorf("error = %s; quiero %s / %q", b, codigo, mensaje)
	}
}

// RF-57 RF-73 @PC-5 HU-11 HU-22: la oferta de los 2 yogures a $3.500 con foto, texto propuesto y vigencia en hora
// argentina; marcar publicada dos veces; finalizada → 409 y los datos se siguen leyendo; 404 y 400 con sus mensajes.
func TestRun_PublicacionOferta(t *testing.T) {
	c := arrancarOfertas(t)
	yogur := c.producto("Tregar Yogur Bebible 900ml", "NORMAL", 190_000, 110_000, "7795200000011", 0)
	s, _, cuerpo := c.pedirBinario("POST", fmt.Sprintf("/api/productos/%d/foto", yogur), pngChico(t))
	if s != http.StatusOK {
		t.Fatalf("POST foto = %d %s", s, cuerpo)
	}

	// Vigencia fija: 18/12 00:00 BA a 20/12 23:59:59.999 BA (en el futuro: BORRADOR para no depender del reloj real).
	body := ofertaBody("2 Yogures Tregar 900ml a $3.500", "CANTIDAD", []itemOf{{yogur, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 350_000, "cantidad_minima": 2, "estado": "BORRADOR",
			"vigencia_desde": "2030-12-18T03:00:00.000Z", "vigencia_hasta": "2030-12-21T02:59:59.999Z"})
	s, b := c.post("/api/ofertas", body)
	if s != http.StatusCreated {
		t.Fatalf("POST /api/ofertas = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")

	s, p, b := c.publicacion(id)
	if s != http.StatusOK {
		t.Fatalf("GET publicacion = %d %s", s, b)
	}
	if p.OfertaID != id || p.Tipo != "CANTIDAD" || p.Estado != "BORRADOR" || p.Vigente ||
		p.PrecioCentavos == nil || *p.PrecioCentavos != 350_000 || p.CantidadMinima == nil || *p.CantidadMinima != 2 ||
		p.DescuentoCentavos != nil || p.DescuentoPB != nil || p.PrecioNormal != 380_000 || p.PrecioOferta != 350_000 {
		t.Errorf("publicación = %s", b)
	}
	if p.VigenciaDesde != "2030-12-18T03:00:00.000Z" || p.VigenciaHasta != "2030-12-21T02:59:59.999Z" ||
		p.VigenciaTexto != "Válido del 18/12 al 20/12." || p.PublicadaEn != nil {
		t.Errorf("vigencia/publicada_en = %s", b)
	}
	if p.TextoPropuesto != "¡Oferta! 2 Yogures Tregar 900ml a $3.500\n2 Tregar Yogur Bebible 900ml por $3.500.\nVálido del 18/12 al 20/12." {
		t.Errorf("texto_propuesto = %q", p.TextoPropuesto)
	}
	if len(p.Items) != 1 || p.Items[0].ProductoID != yogur || p.Items[0].CantidadMilesimas != 1000 || p.Items[0].Rol != "ITEM" ||
		p.Items[0].TipoProducto != "NORMAL" || p.Items[0].FotoURL == nil ||
		!strings.HasPrefix(*p.Items[0].FotoURL, fmt.Sprintf("/api/productos/%d/foto?v=", yogur)) {
		t.Errorf("items = %+v", p.Items)
	}
	// La foto_url se puede pedir tal cual con la ruta existente.
	if s, cab, _ := c.pedirBinario("GET", *p.Items[0].FotoURL, nil); s != http.StatusOK || cab.Get("Content-Type") != "image/png" {
		t.Errorf("GET foto_url = %d %v", s, cab)
	}

	// POST publicada, dos veces (BORRADOR se puede marcar; sigue BORRADOR).
	ruta := fmt.Sprintf("/api/ofertas/%d/publicada", id)
	var ultima string
	for i := 1; i <= 2; i++ {
		s, b := c.post(ruta, nil)
		var r struct {
			OfertaID    int64  `json:"oferta_id"`
			PublicadaEn string `json:"publicada_en"`
		}
		if err := json.Unmarshal(b, &r); s != http.StatusOK || err != nil || r.OfertaID != id {
			t.Fatalf("POST publicada #%d = %d %s", i, s, b)
		}
		if _, err := time.Parse("2006-01-02T15:04:05.000Z", r.PublicadaEn); err != nil {
			t.Fatalf("publicada_en = %q: %v", r.PublicadaEn, err)
		}
		ultima = r.PublicadaEn
	}
	if _, p, b := c.publicacion(id); p.PublicadaEn == nil || *p.PublicadaEn != ultima || p.Estado != "BORRADOR" {
		t.Errorf("después de publicar: %s; quiero publicada_en %s y BORRADOR", b, ultima)
	}

	// FINALIZADA: POST 409 y el GET sigue andando con la fecha de antes.
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/finalizar", id), nil); s != http.StatusOK {
		t.Fatalf("finalizar = %d %s", s, b)
	}
	s, b = c.post(ruta, nil)
	if s != http.StatusConflict {
		t.Fatalf("POST publicada finalizada = %d %s; quiero 409", s, b)
	}
	errorHTTP(t, b, "oferta_finalizada", "Esa oferta ya terminó: no se puede marcar como publicada.")
	if s, p, b := c.publicacion(id); s != http.StatusOK || p.Estado != "FINALIZADA" || p.PublicadaEn == nil || *p.PublicadaEn != ultima {
		t.Errorf("GET finalizada = %d %s", s, b)
	}

	// 404 y 400.
	s, b = c.get("/api/ofertas/9999/publicacion")
	if s != http.StatusNotFound {
		t.Errorf("GET inexistente = %d %s", s, b)
	}
	errorHTTP(t, b, "no_existe", "Esa oferta no existe.")
	s, b = c.post("/api/ofertas/9999/publicada", nil)
	if s != http.StatusNotFound {
		t.Errorf("POST inexistente = %d %s", s, b)
	}
	errorHTTP(t, b, "no_existe", "Esa oferta no existe.")
	s, b = c.get("/api/ofertas/abc/publicacion")
	if s != http.StatusBadRequest {
		t.Errorf("GET id inválido = %d %s", s, b)
	}
	errorHTTP(t, b, "datos_invalidos", "El identificador de la oferta no es válido.")
	s, b = c.post("/api/ofertas/abc/publicada", nil)
	if s != http.StatusBadRequest {
		t.Errorf("POST id inválido = %d %s", s, b)
	}
	errorHTTP(t, b, "datos_invalidos", "El identificador de la oferta no es válido.")
}
