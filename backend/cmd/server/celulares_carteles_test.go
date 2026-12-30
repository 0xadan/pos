// T-AND1-02, tanda 3 (RF-16, HU-09): carteles de oferta desde el celular, solo el Dueño. Impresora falsa.
package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"path/filepath"
	"testing"
)

func pngDeCartel(t *testing.T) []byte { return pngDeAlto(t, 120) }

func pngDeAlto(t *testing.T, alto int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, 576, alto))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// subir manda un PNG crudo desde el celular.
func (c *telefono) subir(ruta string, datos []byte) (int, []byte) {
	c.t.Helper()
	req, err := http.NewRequestWithContext(c.t.Context(), "POST", "http://"+c.addr+ruta, bytes.NewReader(datos))
	if err != nil {
		c.t.Fatal(err)
	}
	req.Host = hostCel
	req.Header.Set("Origin", origenCel)
	req.Header.Set("Content-Type", "image/png")
	req.Header.Set("Cookie", cookieCel+"="+c.cookie)
	if c.llave != "" {
		req.Header.Set("X-Pos-Llave", c.llave)
	}
	resp, err := clienteSinSeguir.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	var b bytes.Buffer
	_, _ = b.ReadFrom(resp.Body)
	return resp.StatusCode, b.Bytes()
}

// ofertaDeYogures: «2 Yogures Tregar 900ml a $3.500», creada en la PC; devuelve su id.
func (p pcConCelulares) ofertaDeYogures() int64 {
	p.t.Helper()
	yogur := p.producto("Yogur Tregar 900ml", "NORMAL", 190_000, 110_000)
	s, b := p.post("/api/ofertas", ofertaBody("2 Yogures Tregar 900ml a $3.500", "CANTIDAD", []itemOf{{yogur, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 350_000, "cantidad_minima": 2}))
	if s != http.StatusCreated {
		p.t.Fatalf("oferta = %d %s", s, b)
	}
	return idDe(p.t, b, "oferta")
}

// versionDelCartel pide desde el celular las partes del cartel, como la pantalla.
func (c *telefono) versionDelCartel(oferta int64) string {
	c.t.Helper()
	s, b := c.pedir("GET", "/api/ofertas/"+itoa(oferta)+"/cartel", nil)
	var r struct {
		Version string `json:"version"`
		Titulo  string `json:"titulo"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Version == "" || r.Titulo != "2 Yogures Tregar 900ml a $3.500" {
		c.t.Fatalf("partes del cartel = %d %s", s, b)
	}
	return r.Version
}

type cartelHTTP struct {
	ID      int64  `json:"id"`
	Estado  string `json:"estado"`
	Mensaje string `json:"mensaje"`
}

func (c *telefono) imprimirCartel(oferta int64, version string, estado int) cartelHTTP {
	c.t.Helper()
	s, b := c.subir("/api/carteles/imprimir?copias=1&oferta_id="+itoa(oferta)+"&version="+version, pngDeCartel(c.t))
	var r cartelHTTP
	if s != estado || json.Unmarshal(b, &r) != nil || r.ID == 0 {
		c.t.Fatalf("imprimir cartel = %d %s; quiero %d", s, b, estado)
	}
	return r
}

func TestCelular_HU09_CartelDeOferta(t *testing.T) {
	p := nuevoCatalogoPC(t)
	oferta := p.ofertaDeYogures()
	s, b := p.duenoTel.pedir("GET", "/api/ofertas/carteles?vigentes=1", nil)
	if s != http.StatusOK || !bytes.Contains(b, []byte("2 Yogures Tregar 900ml a $3.500")) {
		t.Fatalf("carteles vigentes = %d %s", s, b)
	}
	for _, ruta := range []string{"/api/carteles/modelos", "/api/carteles/modelos-fijos", "/api/carteles"} {
		if s, b := p.duenoTel.pedir("GET", ruta, nil); s != http.StatusOK {
			t.Errorf("GET %s = %d %s", ruta, s, b)
		}
	}
	version := p.duenoTel.versionDelCartel(oferta)
	impresora := filepath.Join(p.dir, "impresora-falsa.bin")
	antes := len(leerImpresora(impresora))
	uno := p.duenoTel.imprimirCartel(oferta, version, http.StatusCreated)
	salio := leerImpresora(impresora)[antes:]
	if uno.Estado != "IMPRESA" || bytes.Count(salio, corteESCPOS) != 1 {
		t.Fatalf("cartel = %+v, cortes = %d", uno, bytes.Count(salio, corteESCPOS))
	}
	total := len(leerImpresora(impresora))
	if dos := p.duenoTel.imprimirCartel(oferta, version, http.StatusOK); dos.ID != uno.ID || len(leerImpresora(impresora)) != total {
		t.Errorf("repetir imprimió otro: %+v", dos)
	}
}

// Con la impresora caída queda pendiente; desde el celular se reintenta y se descarta.
func TestCelular_CartelImpresoraCaida(t *testing.T) {
	env, dir := envCelulares(t)
	env["POS_IMPRESORA"] = filepath.Join(dir, "no-existe", "lp0")
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	oferta := p.ofertaDeYogures()
	c := p.duenoTel.imprimirCartel(oferta, p.duenoTel.versionDelCartel(oferta), http.StatusCreated)
	if c.Estado != "PENDIENTE" || c.Mensaje == "" {
		t.Fatalf("cartel = %+v", c)
	}
	if s, b := p.duenoTel.pedir("POST", "/api/carteles/"+itoa(c.ID)+"/imprimir", nil); s != http.StatusOK {
		t.Errorf("reintentar = %d %s", s, b)
	}
	if s, b := p.duenoTel.pedir("POST", "/api/carteles/"+itoa(c.ID)+"/descartar", nil); s >= 300 {
		t.Errorf("descartar = %d %s", s, b)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM cola_cartel WHERE estado = 'PENDIENTE'"); n != 0 {
		t.Errorf("pendientes = %d", n)
	}
}

// En la PC el Cajero no entra a carteles; en el celular tampoco. Editar modelos y publicar no se abren a nadie.
func TestCelular_CartelesSoloDueno(t *testing.T) {
	p := nuevoCatalogoPC(t)
	for _, r := range [][2]string{
		{"GET", "/api/ofertas/carteles?vigentes=1"}, {"GET", "/api/ofertas/1/cartel"}, {"GET", "/api/carteles"},
		{"GET", "/api/carteles/modelos"}, {"GET", "/api/carteles/modelos/1"}, {"GET", "/api/carteles/modelos-fijos"},
		{"POST", "/api/carteles/imprimir"}, {"POST", "/api/carteles/1/imprimir"}, {"POST", "/api/carteles/1/descartar"},
	} {
		s, b := p.anaTel.pedir(r[0], r[1], nil)
		quiereError(t, r[0]+" "+r[1], s, b, http.StatusForbidden, "sin_permiso", "")
	}
	for _, r := range [][2]string{
		{"POST", "/api/carteles/modelos"}, {"POST", "/api/carteles/pdf"}, {"POST", "/api/carteles/modelo-predeterminado"},
		{"POST", "/api/ofertas"}, {"GET", "/api/ofertas/1/publicacion"}, {"GET", "/api/ofertas/carteles/colgados"},
	} {
		s, b := p.duenoTel.pedir(r[0], r[1], nil)
		quiereError(t, r[0]+" "+r[1], s, b, http.StatusForbidden, "no_desde_celular", "")
	}
}
