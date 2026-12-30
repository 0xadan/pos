// T-AND1-02, tanda 2: alta rápida desde el celular (RF-23, RF-34, CP-74, riesgo R6).
package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

type respuestaAlta struct {
	Producto struct {
		ID                  int64  `json:"id"`
		Nombre              string `json:"nombre"`
		Tipo                string `json:"tipo"`
		PrecioVentaCentavos int64  `json:"precio_venta_centavos"`
	} `json:"producto"`
	EtiquetaID *int64 `json:"etiqueta_id"`
}

func (c *telefono) alta(cuerpo map[string]any, estado int) (respuestaAlta, string) {
	c.t.Helper()
	s, b := c.pedir("POST", "/api/celular/productos", cuerpo)
	if s != estado {
		c.t.Fatalf("alta = %d %s; quiero %d", s, b, estado)
	}
	var r respuestaAlta
	if err := json.Unmarshal(b, &r); err != nil {
		c.t.Fatalf("alta = %s: %v", b, err)
	}
	return r, string(b)
}

// R6: la misma clave no crea dos productos, aunque no haya código de barras.
func TestCelular_AltaClaveYSinCodigo_CP74(t *testing.T) {
	p := nuevoCatalogoPC(t)
	cuerpo := map[string]any{"nombre": "Pan casero", "precio_centavos": 235_000, "categoria_id": p.categoria(), "clave_solicitud": "a-1"}
	uno, crudo := p.anaTel.alta(cuerpo, http.StatusCreated)
	if uno.Producto.ID == 0 || uno.Producto.Nombre != "Pan casero" || uno.Producto.Tipo != "NORMAL" ||
		uno.Producto.PrecioVentaCentavos != 235_000 || uno.EtiquetaID == nil {
		t.Fatalf("respuesta = %s", crudo)
	}
	if strings.Contains(crudo, "costo") || strings.Contains(crudo, "margen") {
		t.Errorf("el Cajero ve costos: %s", crudo)
	}
	dos, crudo := p.anaTel.alta(cuerpo, http.StatusOK)
	if dos.Producto.ID != uno.Producto.ID || dos.EtiquetaID == nil || *dos.EtiquetaID != *uno.EtiquetaID {
		t.Errorf("repetida = %s", crudo)
	}
	cuerpo["precio_centavos"] = 240_000
	s, b := p.anaTel.pedir("POST", "/api/celular/productos", cuerpo)
	quiereError(t, "clave con otros datos", s, b, http.StatusConflict, "clave_repetida", "Ese pedido ya se usó con otros datos. Probá de nuevo.")
	if n := consultar(t, p.dir, "SELECT count(*) FROM producto WHERE nombre = 'Pan casero'"); n != 1 {
		t.Errorf("productos = %d", n)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM cola_etiqueta WHERE producto_id = ? AND estado = 'PENDIENTE'", uno.Producto.ID); n != 1 {
		t.Errorf("etiquetas pendientes = %d", n)
	}
}

// RF-34 CP-74: con código de barras queda cargado; repetido se rechaza sin crear nada.
func TestCelular_AltaCodigoRepetido_CP74(t *testing.T) {
	p := nuevoCatalogoPC(t)
	cat := p.categoria()
	uno, _ := p.duenoTel.alta(map[string]any{"codigo": "7790040133402", "nombre": "Galletitas Oreo 118 g", "precio_centavos": 235_000,
		"categoria_id": cat, "clave_solicitud": "r-1"}, http.StatusCreated)
	if n := consultar(t, p.dir, "SELECT count(*) FROM codigo_barra WHERE codigo = '7790040133402' AND producto_id = ?", uno.Producto.ID); n != 1 {
		t.Fatalf("código cargado = %d", n)
	}
	productos := consultar(t, p.dir, "SELECT count(*) FROM producto")
	s, b := p.anaTel.pedir("POST", "/api/celular/productos", map[string]any{"codigo": "7790040133402", "nombre": "Otra", "precio_centavos": 100,
		"categoria_id": cat, "clave_solicitud": "r-2"})
	quiereError(t, "código repetido", s, b, http.StatusConflict, "codigo_barra_repetido", "")
	if n := consultar(t, p.dir, "SELECT count(*) FROM producto"); n != productos {
		t.Errorf("productos %d → %d", productos, n)
	}
}
