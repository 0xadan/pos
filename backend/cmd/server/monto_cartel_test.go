// T-NUE-160 (tanda 2b): cartel, publicación y copia del celular de la oferta por monto. RF-16, RF-57, RF-95.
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

type partesMonto struct {
	partesCat
	Monto *int64 `json:"monto_minimo_centavos"`
}

func (c cajaOfertas) cartelMonto(id int64) partesMonto {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d/cartel", id))
	var p partesMonto
	if s != http.StatusOK || json.Unmarshal(b, &p) != nil {
		c.t.Fatalf("cartel = %d %s", s, b)
	}
	return p
}

// RF-16 RF-57: cartel propio de 80 mm y A4 sin precios; su versión cambia con el importe y el porcentaje, no con
// quién participa.
func TestMonto_Cartel(t *testing.T) {
	c := arrancarOfertas(t)
	a := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	c.producto("Aceite", "NORMAL", 450_000, 200_000, mtCodAceite, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	p := c.cartelMonto(id)
	modelos := map[string][]string{"vertical": {"monto"}, "horizontal": {}, "tira": {}, "a4": {"monto"}}
	if p.Tipo != "MONTO" || p.Monto == nil || *p.Monto != 3_000_000 || p.DescuentoPB == nil || *p.DescuentoPB != 500 ||
		p.Precio != nil || p.Antes != nil || !reflect.DeepEqual(p.Modelos, modelos) || len(p.Version) != 16 {
		t.Errorf("partes = %+v", p)
	}
	s, b := c.get("/api/ofertas/carteles?vigentes=1")
	var lote struct {
		Carteles []partesMonto `json:"carteles"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &lote) != nil || len(lote.Carteles) != 1 || lote.Carteles[0].OfertaID != id {
		t.Errorf("vigentes = %d %s", s, b)
	}
	if s, _, b := c.pedirBinario("POST", fmt.Sprintf("/api/carteles/imprimir?copias=1&oferta_id=%d&version=%s", id, p.Version),
		pngDeCartel(t)); s != http.StatusCreated {
		t.Errorf("imprimir = %d %s", s, b)
	}
	c.comprar("sube", c.proveedor(), costoDe{a, 700_000})
	if q := c.cartelMonto(id); q.Version != p.Version {
		t.Errorf("la versión cambió al salir un producto: %s → %s", p.Version, q.Version)
	}
	for nombre, v := range map[string][2]int64{"importe": {2_000_000, 500}, "porcentaje": {3_000_000, 600}} {
		// Sin ventas se puede editar.
		if s, b := c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", id), cuerpoMonto(mtTit, v[0], v[1], nil), c.origin); s != http.StatusOK {
			t.Fatalf("editar %s = %d %s", nombre, s, b)
		}
		if q := c.cartelMonto(id); q.Version == p.Version {
			t.Errorf("la versión no cambió con el %s", nombre)
		}
	}
}

// RF-57: sin ningún participante el cartel colgado se pide sacar.
func TestMonto_SacaElCartelSinParticipantes(t *testing.T) {
	c := arrancarOfertas(t)
	a := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	p := c.cartelMonto(id)
	if s, _, b := c.pedirBinario("POST", fmt.Sprintf("/api/carteles/imprimir?copias=1&oferta_id=%d&version=%s", id, p.Version),
		pngDeCartel(t)); s != http.StatusCreated {
		t.Fatalf("imprimir = %d %s", s, b)
	}
	c.comprar("sube", c.proveedor(), costoDe{a, 900_000})
	if as := c.colgados(); len(as) != 1 || as[0].OfertaID != id || as[0].Tipo != "SIN_PRODUCTOS" {
		t.Fatalf("avisos = %+v; quiero SIN_PRODUCTOS", as)
	}
}

// RF-16: el texto para mandar dice el importe y «en productos participantes», sin precios por producto.
func TestMonto_Publicacion(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	s, pub, b := c.publicacion(id)
	var extra struct {
		Monto *int64 `json:"monto_minimo_centavos"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &extra) != nil || pub.Tipo != "MONTO" || pub.PrecioCentavos != nil ||
		pub.PrecioOferta != 0 || pub.DescuentoPB == nil || *pub.DescuentoPB != 500 || extra.Monto == nil || *extra.Monto != 3_000_000 {
		t.Fatalf("publicación = %d %s", s, b)
	}
	const linea = "• 5 % menos llevando $30.000 o más, en productos participantes"
	texto := strings.ReplaceAll(pub.TextoPropuesto, "*", "")
	if !slices.Contains(strings.Split(texto, "\n"), linea) {
		t.Errorf("texto_propuesto = %q; quiero el renglón %q", pub.TextoPropuesto, linea)
	}
}

// RF-95: el celular sin sistema no la aplica: la nombra en «no_aplican».
func TestMonto_PublicacionYCopiaDelCelular(t *testing.T) {
	p, marta, _ := conEncargado(t)
	yogures := p.ofertaDeYogures()
	p.producto("Leche", "NORMAL", 100_000, 70_000)
	s, b := p.post("/api/ofertas", cuerpoMonto(mtTit, 3_000_000, 500, nil))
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
		campos(t, "no_aplican", fuera[0], map[string]any{"id": id, "titulo": mtTit})
	}
}
