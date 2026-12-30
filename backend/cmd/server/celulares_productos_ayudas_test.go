// Ayudas de las pruebas de T-AND1-02, tanda 2 (productos y etiquetas desde el celular): servidor entero, adaptadores falsos.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

const pinAna = "4321"

// catalogoPC es la PC con dos celulares: el del Dueño y el de Ana (Cajero).
type catalogoPC struct {
	pcConCelulares
	duenoTel, anaTel *telefono
	anaID            int64
}

func nuevoCatalogoPC(t *testing.T) catalogoPC {
	t.Helper()
	return conCelulares(t, nuevaPCConCelulares(t))
}

func conCelulares(t *testing.T, p pcConCelulares) catalogoPC {
	t.Helper()
	c := catalogoPC{pcConCelulares: p, duenoTel: p.telefono(), anaTel: p.telefono()}
	c.anaID = p.ana()
	c.duenoTel.vincular(p.codigo(), "Celu del Dueño")
	c.duenoTel.entrar(p.dueno(), pinBueno)
	c.anaTel.vincular(p.codigo(), "Celu de Ana")
	c.anaTel.entrar(c.anaID, pinAna)
	return c
}

func (p pcConCelulares) categoria() int64 {
	p.t.Helper()
	s, b := p.pedir("GET", "/api/categorias", nil, nil)
	var cats []struct {
		ID int64 `json:"id"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &cats) != nil || len(cats) == 0 {
		p.t.Fatalf("categorías = %d %s", s, b)
	}
	return cats[0].ID
}

// fichaPC es lo que se manda desde la PC para dar de alta o modificar un producto.
func (p pcConCelulares) fichaPC(nombre, tipo string, precio, costo int64) map[string]any {
	p.t.Helper()
	m := map[string]any{"referencia": nil, "nombre": nombre, "marca": nil, "categoria_id": p.categoria(), "proveedor_id": nil,
		"tipo": tipo, "codigo_generico": nil, "plu": nil, "costo_centavos": costo, "precio_venta_centavos": nil,
		"precio_kg_centavos": nil, "margen_estimado_pb": nil}
	switch tipo {
	case "NORMAL":
		m["precio_venta_centavos"] = precio
	case "PESABLE":
		m["precio_kg_centavos"], m["plu"] = precio, 101
	case "PRECIO_LIBRE":
		m["codigo_generico"], m["margen_estimado_pb"] = "09", 3000
	}
	return m
}

func (p pcConCelulares) producto(nombre, tipo string, precio, costo int64) int64 {
	p.t.Helper()
	s, b := p.post("/api/productos", p.fichaPC(nombre, tipo, precio, costo))
	var r struct {
		ID int64 `json:"id"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil || r.ID == 0 {
		p.t.Fatalf("alta de %s = %d %s", nombre, s, b)
	}
	return r.ID
}

func (p pcConCelulares) cambiarPrecioPC(id int64, nombre string, precio, costo int64) {
	p.t.Helper()
	if s, b := p.pedir("PUT", fmt.Sprintf("/api/productos/%d", id), p.fichaPC(nombre, "NORMAL", precio, costo), p.origin); s != http.StatusOK {
		p.t.Fatalf("PUT producto = %d %s", s, b)
	}
}

type errorPrecio struct {
	Codigo               string `json:"codigo"`
	Mensaje              string `json:"mensaje"`
	PrecioActualCentavos int64  `json:"precio_actual_centavos"`
	Usuario              string `json:"usuario"`
	CambiadoEn           string `json:"cambiado_en"`
}

type respuestaPrecio struct {
	Producto struct {
		ID                  int64  `json:"id"`
		Nombre              string `json:"nombre"`
		PrecioVentaCentavos *int64 `json:"precio_venta_centavos"`
		PrecioKgCentavos    *int64 `json:"precio_kg_centavos"`
	} `json:"producto"`
	PrecioAntesCentavos int64       `json:"precio_antes_centavos"`
	ProductosCambiados  int         `json:"productos_cambiados"`
	EtiquetaID          *int64      `json:"etiqueta_id"`
	Error               errorPrecio `json:"error"`
	cuerpo              string
	estado              int
}

func pedidoPrecio(precio, visto int64, clave string) map[string]any {
	return map[string]any{"precio_centavos": precio, "precio_visto_centavos": visto, "clave_solicitud": clave}
}

func (c *telefono) precio(id int64, cuerpo map[string]any) respuestaPrecio {
	c.t.Helper()
	s, b := c.pedir("POST", fmt.Sprintf("/api/celular/productos/%d/precio", id), cuerpo)
	r := respuestaPrecio{estado: s, cuerpo: string(b)}
	_ = json.Unmarshal(b, &r)
	return r
}

// ok exige 200.
func (r respuestaPrecio) ok(t *testing.T) respuestaPrecio {
	t.Helper()
	if r.estado != http.StatusOK {
		t.Fatalf("cambio de precio = %d %s; quiero 200", r.estado, r.cuerpo)
	}
	return r
}

func (r respuestaPrecio) error(t *testing.T, estado int, codigo string) respuestaPrecio {
	t.Helper()
	if r.estado != estado || r.Error.Codigo != codigo {
		t.Fatalf("cambio de precio = %d %s; quiero %d %s", r.estado, r.cuerpo, estado, codigo)
	}
	return r
}

// foto es lo que un cambio de precio puede escribir: historial, etiquetas, claves y auditoría de precio.
func (p pcConCelulares) escrito() [4]int {
	p.t.Helper()
	var f [4]int
	for i, q := range []string{
		"SELECT count(*) FROM historial_precio",
		"SELECT count(*) FROM cola_etiqueta",
		"SELECT count(*) FROM solicitud_celular",
		"SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_CAMBIADO'",
	} {
		f[i] = consultar(p.t, p.dir, q)
	}
	return f
}

func (p pcConCelulares) precioDe(id int64) int {
	p.t.Helper()
	return consultar(p.t, p.dir, "SELECT coalesce(precio_venta_centavos, precio_kg_centavos) FROM producto WHERE id = ?", id)
}
