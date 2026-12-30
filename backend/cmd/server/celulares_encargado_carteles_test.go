// T-AND1-04, tanda 2: el Encargado imprime carteles solo de ofertas activas y vigentes (RF-16, RN-30). Impresora falsa.
package main

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const txtSoloActivas = "Solo se imprimen carteles de ofertas activas."

func (p pcConCelulares) versionPC(oferta int64) string {
	p.t.Helper()
	s, b := p.pedir("GET", "/api/ofertas/"+itoa(oferta)+"/cartel", nil, nil)
	var r struct {
		Version string `json:"version"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Version == "" {
		p.t.Fatalf("partes del cartel en la PC = %d %s", s, b)
	}
	return r.Version
}

func (c *telefono) noImprime(que, query string) {
	c.t.Helper()
	s, b := c.subir("/api/carteles/imprimir?copias=1"+query, pngDeCartel(c.t))
	quiereError(c.t, que, s, b, http.StatusForbidden, "sin_permiso", txtSoloActivas)
}

// programar y vencer mueven la vigencia en la base.
func vigencia(t *testing.T, dir string, id int64, desde, hasta time.Duration) {
	t.Helper()
	ahora := time.Now().UTC()
	ejecutar(t, dir, "UPDATE oferta SET vigencia_desde = ?, vigencia_hasta = ? WHERE id = ?",
		ahora.Add(desde).Format(formatoFecha), ahora.Add(hasta).Format(formatoFecha), id)
}

func TestCelular_EncargadoImprimeCartelVigente_RF16(t *testing.T) {
	p, tel, _ := conEncargado(t)
	oferta := p.ofertaDeYogures()
	r, crudo := tel.pide("GET", "/api/ofertas/carteles?vigentes=1", nil, http.StatusOK)
	sinDatosProhibidos(t, "carteles vigentes", crudo)
	l := lista(t, r, "carteles")
	if len(l) != 1 || l[0]["oferta_id"] != float64(oferta) {
		t.Fatalf("vigentes = %s", crudo)
	}
	impresora := filepath.Join(p.dir, "impresora-falsa.bin")
	antes := len(leerImpresora(impresora))
	c := tel.imprimirCartel(oferta, l[0]["version"].(string), http.StatusCreated)
	if c.Estado != "IMPRESA" || len(leerImpresora(impresora)) == antes {
		t.Errorf("cartel = %+v", c)
	}
	s, cola := tel.pedir("GET", "/api/carteles", nil)
	if s != http.StatusOK {
		t.Fatalf("cola de carteles = %d %s", s, cola)
	}
	sinDatosProhibidos(t, "cola de carteles", string(cola))
}

// RN-30: borrador, programada, vencida, terminada, sin oferta, con modelo o por ids, nada.
func TestCelular_EncargadoCartelesRechazados(t *testing.T) {
	p, tel, _ := conEncargado(t)
	activa := p.ofertaDeYogures()
	version := p.versionPC(activa)
	y := yogur(p)
	s, b := p.post("/api/ofertas", ofertaBody("Borrador", "PRECIO", []itemOf{{y, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 170_000, "estado": "BORRADOR"}))
	if s != http.StatusCreated {
		t.Fatalf("borrador = %d %s", s, b)
	}
	borrador := idDe(t, b, "oferta")
	programada := p.ofertaActivaDe(p.producto("Pan", "NORMAL", 102_000, 80_000), 100_000)
	vencida := p.ofertaActivaDe(p.producto("Queso crema", "NORMAL", 200_000, 120_000), 180_000)
	terminada := p.ofertaActivaDe(p.producto("Fideos", "NORMAL", 90_000, 50_000), 80_000)
	vProgramada, vVencida, vTerminada := p.versionPC(programada), p.versionPC(vencida), p.versionPC(terminada)
	vigencia(t, p.dir, programada, 24*time.Hour, 48*time.Hour)
	vigencia(t, p.dir, vencida, -48*time.Hour, -24*time.Hour)
	if s, b := p.post("/api/ofertas/"+itoa(terminada)+"/finalizar", nil); s != http.StatusOK {
		t.Fatalf("finalizar = %d %s", s, b)
	}

	impresora := filepath.Join(p.dir, "impresora-falsa.bin")
	antes := len(leerImpresora(impresora))
	tel.noImprime("borrador", "&oferta_id="+itoa(borrador)+"&version="+p.versionPC(borrador))
	tel.noImprime("programada", "&oferta_id="+itoa(programada)+"&version="+vProgramada)
	tel.noImprime("vencida", "&oferta_id="+itoa(vencida)+"&version="+vVencida)
	tel.noImprime("terminada", "&oferta_id="+itoa(terminada)+"&version="+vTerminada)
	tel.noImprime("la lista, sin oferta", "&version="+version)
	tel.noImprime("con modelo", "&oferta_id="+itoa(activa)+"&modelo_id=1&version="+version)
	for _, ruta := range []string{
		"/api/ofertas/carteles?ids=" + itoa(activa), "/api/ofertas/carteles?ids=" + itoa(borrador), "/api/ofertas/carteles",
	} {
		tel.rechazo("GET", ruta, nil, http.StatusForbidden, "sin_permiso", txtSoloActivas)
	}
	_, crudo := tel.pide("GET", "/api/ofertas/carteles?vigentes=1", nil, http.StatusOK)
	for _, mal := range []string{`"titulo":"Borrador"`, `"Activa de la PC"`} {
		if strings.Contains(crudo, mal) {
			t.Errorf("vigentes trae %s: %s", mal, crudo)
		}
	}
	for _, ruta := range []string{"/api/ofertas/" + itoa(activa) + "/cartel", "/api/carteles/modelos", "/api/carteles/modelos-fijos"} {
		tel.rechazo("GET", ruta, nil, http.StatusForbidden, "sin_permiso", txtNoEncargado)
	}
	if len(leerImpresora(impresora)) != antes {
		t.Errorf("salió papel en un rechazo")
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM cola_cartel"); n != 0 {
		t.Errorf("quedaron %d carteles en la cola", n)
	}
}

// RN-30: reintentar pasa por el mismo control, sobre el cartel guardado.
func TestCelular_EncargadoReintentaCartel(t *testing.T) {
	env, dir := envCelulares(t)
	env["POS_IMPRESORA"] = filepath.Join(dir, "no-existe", "lp0")
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	tel, _ := otroEncargado(t, p, "Marta", pinMarta)
	oferta := p.ofertaDeYogures()
	c := p.duenoTel.imprimirCartel(oferta, p.versionPC(oferta), http.StatusCreated)
	if c.Estado != "PENDIENTE" {
		t.Fatalf("cartel = %+v", c)
	}
	reintentar := "/api/carteles/" + itoa(c.ID) + "/imprimir"
	tel.pide("POST", reintentar, nil, http.StatusOK)
	vigencia(t, p.dir, oferta, 24*time.Hour, 48*time.Hour)
	tel.rechazo("POST", reintentar, nil, http.StatusForbidden, "sin_permiso", txtSoloActivas)

	// El cartel de la lista (sin oferta) que dejó el Dueño tampoco.
	vigencia(t, p.dir, oferta, -24*time.Hour, 240*time.Hour)
	r, _ := p.duenoTel.pide("GET", "/api/ofertas/carteles?vigentes=1", nil, http.StatusOK)
	s, b := p.duenoTel.subir("/api/carteles/imprimir?copias=2&version="+r["version"].(string), pngDeAlto(t, 200))
	var deLista cartelHTTP
	if s != http.StatusCreated || json.Unmarshal(b, &deLista) != nil {
		t.Fatalf("cartel de la lista = %d %s", s, b)
	}
	tel.rechazo("POST", "/api/carteles/"+itoa(deLista.ID)+"/imprimir", nil, http.StatusForbidden, "sin_permiso", txtSoloActivas)
	// Ni lo saca de la cola; el de una oferta, sí.
	tel.rechazo("POST", "/api/carteles/"+itoa(deLista.ID)+"/descartar", nil, http.StatusForbidden, "sin_permiso", txtSoloActivas)
	if s, b := tel.pedir("POST", "/api/carteles/"+itoa(c.ID)+"/descartar", nil); s >= 300 {
		t.Errorf("descartar el de una oferta = %d %s", s, b)
	}
}
