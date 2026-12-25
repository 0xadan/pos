// RF-57 RF-83 RN-24 T-PC6-22: «Proponer con IA», producto_ids de la respuesta y «Armar oferta con estos», contra el
// servidor real con POS_LLM=falso.
package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func (c cajaAsistente) comoOfertas() cajaOfertas {
	c.t.Helper()
	o := cajaOfertas(c)
	if s, b := o.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		c.t.Fatalf("apertura = %d %s", s, b)
	}
	return o
}

func TestRun_TextoIAOfertas(t *testing.T) { // RF-57 RN-24
	c := arrancarAsistente(t, true, true)
	o := c.comoOfertas()
	_, oferta := o.ofertaPrecio("Yerba", "7795200000011", nil)
	const ruta = "/api/ofertas/publicacion/texto-ia"
	cuerpo := map[string]any{"oferta_ids": []int64{oferta}}

	if s, b := c.post(ruta, cuerpo); s != http.StatusForbidden || codigoDe(b) != "dueno_sin_verificar" {
		t.Fatalf("sin verificar = %d %s", s, b)
	}
	c.verificarDueno()
	s, b := c.post(ruta, cuerpo)
	var r struct {
		Texto string                      `json:"texto"`
		Cupo  struct{ Usados, Total int } `json:"cupo"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || strings.TrimSpace(r.Texto) == "" || r.Cupo.Usados != 1 || r.Cupo.Total != 30 {
		t.Fatalf("texto-ia = %d %s", s, b)
	}
	// Cuenta en el cupo diario del asistente.
	_, b = c.pedir("GET", "/api/asistente/estado", nil, nil)
	if !strings.Contains(string(b), `"usados_hoy":1`) {
		t.Errorf("estado = %s; quiero usados_hoy 1", b)
	}
	// No crea conversaciones ni publica nada.
	if _, b := c.pedir("GET", "/api/asistente/conversaciones", nil, nil); !strings.Contains(string(b), `"conversaciones":[]`) {
		t.Errorf("conversaciones = %s", b)
	}
	if _, p, b := o.publicacion(oferta); p.PublicadaEn != nil {
		t.Errorf("quedó publicada: %s", b)
	}
	// Lo que se mandó no lleva el costo ($1.000) ni nombres de campos de costo o margen.
	var enviado string
	base := abrirBase(t, c.dir)
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT datos_json FROM asistente_texto_pedido").Scan(&enviado); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(enviado, "Yerba") || !strings.Contains(enviado, "$1.800") || strings.Contains(enviado, "$1.000") ||
		strings.Contains(enviado, "costo") || strings.Contains(enviado, "margen") {
		t.Errorf("enviado = %s", enviado)
	}
	if s, b := c.post(ruta, map[string]any{"oferta_ids": []int64{9999}}); s != http.StatusNotFound {
		t.Errorf("oferta inexistente = %d %s", s, b)
	}
}

func TestRun_TextoIAOfertasLlavesApagadas(t *testing.T) { // RN-24
	c := arrancarAsistente(t, true, false)
	c.verificarDueno()
	s, b := c.post("/api/ofertas/publicacion/texto-ia", map[string]any{"oferta_ids": []int64{1}})
	if s != http.StatusConflict || codigoDe(b) != "asistente_desactivado" {
		t.Errorf("apagado = %d %s", s, b)
	}
}

func TestRun_ArmarOfertaConEstos(t *testing.T) { // RF-83
	c := arrancarAsistente(t, true, true)
	o := c.comoOfertas()
	yerba := o.producto("Yerba", "NORMAL", 200_000, 100_000, "7795200000011", 0)
	aceite := o.producto("Aceite", "NORMAL", 300_000, 200_000, "7795200000028", 0)
	queso := o.producto("Queso", "PESABLE", 1_200_000, 800_000, "", 101)
	c.verificarDueno()
	const ruta = "/api/asistente/borradores/oferta"
	s, b := c.post(ruta, map[string]any{"producto_ids": []int64{yerba, aceite}})
	var r struct {
		Oferta struct {
			ID             int64  `json:"id"`
			Titulo         string `json:"titulo"`
			Tipo           string `json:"tipo"`
			Estado         string `json:"estado"`
			Origen         string `json:"origen"`
			PrecioCentavos int64  `json:"precio_centavos"`
		} `json:"oferta"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil {
		t.Fatalf("armar = %d %s", s, b)
	}
	// Normal 5.000 y costo 3.000; margen mínimo del flag: la mitad del descuento seguro, redondeada al más cercano de $50.
	if r.Oferta.Tipo != "COMBO" || r.Oferta.Estado != "BORRADOR" || r.Oferta.Origen != "ASISTENTE" || r.Oferta.Titulo != "Yerba + Aceite" ||
		r.Oferta.PrecioCentavos >= 500_000 || r.Oferta.PrecioCentavos <= 300_000 || r.Oferta.PrecioCentavos%5000 != 0 {
		t.Errorf("oferta = %s", b)
	}
	if s, b := c.post(ruta, map[string]any{"producto_ids": []int64{yerba, aceite}}); s != http.StatusConflict || codigoDe(b) != "oferta_solapada" {
		t.Errorf("repetir = %d %s", s, b)
	}
	for _, malo := range [][]int64{{}, {queso, yerba}, {9999}, {yerba, yerba}, {1, 2, 3, 4, 5, 6}} {
		if s, b := c.post(ruta, map[string]any{"producto_ids": malo}); s != http.StatusBadRequest {
			t.Errorf("%v = %d %s; quiero 400", malo, s, b)
		}
	}
	// Propuesta 0130: un solo producto por peso arma una oferta por kilo.
	if s, b := c.post(ruta, map[string]any{"producto_ids": []int64{queso}}); s != http.StatusCreated || json.Unmarshal(b, &r) != nil || r.Oferta.Tipo != "PRECIO" {
		t.Errorf("por kilo = %d %s", s, b)
	}
}

func TestRun_AsistenteDevuelveProductoIDs(t *testing.T) { // RF-82
	c := arrancarAsistente(t, true, true)
	o := c.comoOfertas()
	yerba := o.producto("Yerba", "NORMAL", 200_000, 100_000, "7795200000011", 0)
	c.ventaEnEfectivo("7795200000011", 200_000)
	c.verificarDueno()
	s, b := c.preguntar("¿Qué fue lo más vendido de la semana?")
	var r struct {
		ConversacionID int64   `json:"conversacion_id"`
		ProductoIDs    []int64 `json:"producto_ids"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || !slices.Equal(r.ProductoIDs, []int64{yerba}) {
		t.Fatalf("respuesta = %d %s; quiero producto_ids [%d]", s, b, yerba)
	}
	_, b = c.pedir("GET", "/api/asistente/conversaciones/1", nil, nil)
	var conv struct {
		Mensajes []struct {
			Rol         string  `json:"rol"`
			ProductoIDs []int64 `json:"producto_ids"`
		} `json:"mensajes"`
	}
	if json.Unmarshal(b, &conv) != nil || len(conv.Mensajes) != 2 || len(conv.Mensajes[0].ProductoIDs) != 0 ||
		!slices.Equal(conv.Mensajes[1].ProductoIDs, []int64{yerba}) {
		t.Errorf("conversación = %s", b)
	}
}

func TestPermisos_AsistenteOfertas(t *testing.T) { // RN-21 RN-24
	c := arrancarOfertas(t)
	c.cajeroEnCaja()
	for _, ruta := range []string{"/api/ofertas/publicacion/texto-ia", "/api/asistente/borradores/oferta"} {
		if s, b := c.pedir("POST", ruta, map[string]any{}, c.origin); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
			t.Errorf("Cajero %s = %d %s; quiero 403 sin_permiso", ruta, s, b)
		}
	}
}
