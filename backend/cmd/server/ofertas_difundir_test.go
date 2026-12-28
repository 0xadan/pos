// RF-84 RF-57 RF-73 T-PC6-22: motivo de la venta cruzada, pieza de WhatsApp con varias ofertas, fotos extra del
// catálogo y diseños guardados, contra el servidor real con adaptadores falsos.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type fotoExtraHTTP struct {
	ProductoID int64   `json:"producto_id"`
	Nombre     string  `json:"nombre"`
	FotoURL    *string `json:"foto_url"`
}

type piezaHTTP struct {
	Titulo  string            `json:"titulo"`
	Texto   string            `json:"texto"`
	Ofertas []publicacionHTTP `json:"ofertas"`
	Fotos   []fotoExtraHTTP   `json:"fotos"`
}

// ofertaPrecio da de alta un producto y su oferta de precio vigente; devuelve ambos ids.
func (c cajaOfertas) ofertaPrecio(nombre, codigo string, extra map[string]any) (producto, oferta int64) {
	c.t.Helper()
	producto = c.producto(nombre, "NORMAL", 200_000, 100_000, codigo, 0)
	m := map[string]any{"precio_centavos": 180_000}
	for k, v := range extra {
		m[k] = v
	}
	s, b := c.post("/api/ofertas", ofertaBody("Oferta "+nombre, "PRECIO", []itemOf{{producto, 1000, "ITEM"}}, m))
	if s != http.StatusCreated {
		c.t.Fatalf("POST /api/ofertas = %d %s", s, b)
	}
	return producto, idDe(c.t, b, "oferta")
}

func TestRun_PublicacionConVarias(t *testing.T) { // RF-57 RF-73
	c := arrancarOfertas(t)
	_, o1 := c.ofertaPrecio("Yerba", "7795200000011", nil)
	_, o2 := c.ofertaPrecio("Aceite", "7795200000028", nil)
	_, borrador := c.ofertaPrecio("Fideos", "7795200000035", map[string]any{"estado": "BORRADOR"})
	extra := c.producto("Galletitas", "NORMAL", 90_000, 50_000, "7795200000042", 0)
	if s, _, b := c.pedirBinario("POST", fmt.Sprintf("/api/productos/%d/foto", extra), pngChico(t)); s != http.StatusOK {
		t.Fatalf("foto = %d %s", s, b)
	}

	s, b := c.post("/api/ofertas/publicacion", map[string]any{"oferta_ids": []int64{o2, o1}, "producto_ids": []int64{extra}})
	var p piezaHTTP
	if s != http.StatusOK || json.Unmarshal(b, &p) != nil {
		t.Fatalf("pieza = %d %s", s, b)
	}
	_, uno, _ := c.publicacion(o1)
	_, dos, _ := c.publicacion(o2)
	if p.Titulo != "2 ofertas" || !strings.Contains(p.Texto, "¡Ofertas de la semana") || strings.Count(p.Texto, "\n• ") != 2 || len(p.Ofertas) != 2 ||
		p.Ofertas[0].OfertaID != o2 || p.Ofertas[0].TextoPropuesto != dos.TextoPropuesto || p.Ofertas[1].PrecioOferta != uno.PrecioOferta || p.Ofertas[1].TextoPropuesto != uno.TextoPropuesto {
		t.Errorf("pieza = %s", b)
	}
	if len(p.Fotos) != 1 || p.Fotos[0].ProductoID != extra || p.Fotos[0].Nombre != "Galletitas" || p.Fotos[0].FotoURL == nil {
		t.Errorf("fotos = %s", b)
	}

	// Una sola: las fotos extra entran por la query.
	s, b = c.get(fmt.Sprintf("/api/ofertas/%d/publicacion?producto_ids=%d", o1, extra))
	var solo struct {
		Fotos []fotoExtraHTTP `json:"fotos"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &solo) != nil || len(solo.Fotos) != 1 || solo.Fotos[0].ProductoID != extra {
		t.Errorf("una sola con foto extra = %d %s", s, b)
	}

	for _, caso := range []struct {
		cuerpo map[string]any
		estado int
		codigo string
	}{
		{map[string]any{"oferta_ids": []int64{}}, 400, "datos_invalidos"},
		{map[string]any{"oferta_ids": []int64{o1, o1}}, 400, "datos_invalidos"},
		{map[string]any{"oferta_ids": []int64{1, 2, 3, 4, 5, 6, 7}}, 400, "datos_invalidos"},
		{map[string]any{"oferta_ids": []int64{o1, 9999}}, 404, "no_existe"},
		{map[string]any{"oferta_ids": []int64{o1, borrador}}, 409, "oferta_no_publicable"},
		{map[string]any{"oferta_ids": []int64{o1}, "producto_ids": []int64{extra, extra}}, 400, "datos_invalidos"},
		{map[string]any{"oferta_ids": []int64{o1}, "producto_ids": []int64{9999}}, 400, "datos_invalidos"},
		{map[string]any{"oferta_ids": []int64{o1}, "producto_ids": []int64{1, 2, 3, 4, 5, 6, 7}}, 400, "datos_invalidos"},
	} {
		if s, b := c.post("/api/ofertas/publicacion", caso.cuerpo); s != caso.estado || codigoDe(b) != caso.codigo {
			t.Errorf("%v = %d %s; quiero %d %s", caso.cuerpo, s, b, caso.estado, caso.codigo)
		}
	}
}

type disenoHTTP struct {
	ID          int64   `json:"id"`
	Nombre      string  `json:"nombre"`
	Plantilla   string  `json:"plantilla"`
	Colores     string  `json:"colores"`
	Formato     string  `json:"formato"`
	Texto       string  `json:"texto"`
	ProductoIDs []int64 `json:"producto_ids"`
}

func TestRun_DisenosPublicacion(t *testing.T) { // RF-57
	c := arrancarOfertas(t)
	prod := c.producto("Galletitas", "NORMAL", 90_000, 50_000, "7795200000042", 0)
	const ruta = "/api/ofertas/publicacion/disenos"
	listar := func() []disenoHTTP {
		t.Helper()
		s, b := c.get(ruta)
		var r struct {
			Disenos []disenoHTTP `json:"disenos"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Disenos == nil {
			t.Fatalf("GET disenos = %d %s", s, b)
		}
		return r.Disenos
	}
	if d := listar(); len(d) != 0 {
		t.Fatalf("disenos al principio = %+v", d)
	}
	cuerpo := map[string]any{"nombre": "  Finde ", "plantilla": "grilla", "colores": "rojo", "formato": "posteo",
		"texto": "Pasá por el local", "producto_ids": []int64{prod}}
	s, b := c.post(ruta, cuerpo)
	var d disenoHTTP
	if s != http.StatusCreated || json.Unmarshal(b, &d) != nil || d.ID <= 0 || d.Nombre != "Finde" {
		t.Fatalf("POST diseno = %d %s", s, b)
	}
	got := listar()
	if len(got) != 1 || got[0].Plantilla != "grilla" || got[0].Colores != "rojo" || got[0].Formato != "posteo" ||
		got[0].Texto != "Pasá por el local" || !slices.Equal(got[0].ProductoIDs, []int64{prod}) {
		t.Errorf("disenos = %+v", got)
	}
	if s, b := c.post(ruta, map[string]any{"nombre": "FINDE", "plantilla": "unica"}); s != http.StatusConflict || codigoDe(b) != "nombre_repetido" {
		t.Errorf("repetido = %d %s", s, b)
	}
	for _, malo := range []map[string]any{
		{"nombre": " ", "plantilla": "grilla"},
		{"nombre": "x", "plantilla": ""},
		{"nombre": strings.Repeat("a", 41), "plantilla": "grilla"},
		{"nombre": "x", "plantilla": "grilla", "texto": strings.Repeat("a", 1001)},
		{"nombre": "x", "plantilla": "grilla", "producto_ids": []int64{9999}},
		{"nombre": "x", "plantilla": "grilla", "producto_ids": []int64{prod, prod}},
	} {
		if s, b := c.post(ruta, malo); s != http.StatusBadRequest || codigoDe(b) != "datos_invalidos" {
			t.Errorf("%v = %d %s; quiero 400", malo, s, b)
		}
	}
	baja := fmt.Sprintf("%s/%d/baja", ruta, d.ID)
	for range 2 {
		if s, b := c.post(baja, nil); s != http.StatusNoContent {
			t.Errorf("baja = %d %s; quiero 204", s, b)
		}
	}
	if s, b := c.post(ruta+"/9999/baja", nil); s != http.StatusNotFound {
		t.Errorf("baja inexistente = %d %s", s, b)
	}
	if len(listar()) != 0 {
		t.Errorf("el diseño de baja sigue en la lista")
	}
	if s, b := c.post(ruta, cuerpo); s != http.StatusCreated {
		t.Errorf("reusar el nombre tras la baja = %d %s", s, b)
	}

	c.cajeroEnCaja()
	for _, r := range [][2]string{{"GET", ruta}, {"POST", ruta}, {"POST", baja}, {"POST", "/api/ofertas/publicacion"}} {
		var cuerpo any
		if r[0] != "GET" {
			cuerpo = map[string]any{}
		}
		if s, b := c.pedir(r[0], r[1], cuerpo, c.origin); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
			t.Errorf("Cajero %v = %d %s; quiero 403 sin_permiso", r, s, b)
		}
	}
}
