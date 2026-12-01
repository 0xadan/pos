// Cableado del catálogo en el servidor (plan T-PC1-05 a, cmd/server): rutas
// /api del catálogo bajo ProtegerOrigen (ADR 0003, RNF-04), acciones de
// auditoría registradas (RN-21: PRECIO_CAMBIADO con el Dueño y «Caja PC»,
// criterio 21) e historial (RF-37). Prueba de proceso con run real.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type clienteAPI struct {
	t      *testing.T
	addr   string
	client *http.Client
}

func (c clienteAPI) pedir(metodo, ruta string, cuerpo any, cabeceras map[string]string) (int, []byte) {
	c.t.Helper()
	var r io.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			c.t.Fatal(err)
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(c.t.Context(), metodo, "http://"+c.addr+ruta, r)
	if err != nil {
		c.t.Fatal(err)
	}
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range cabeceras {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", metodo, ruta, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func TestRun_CatalogoPorAPI(t *testing.T) {
	env, dir := envBase(t)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}

	// Host u Origin ajenos: 403 también en /api.
	if s, _ := c.pedir("GET", "/api/rubros", nil, map[string]string{"Host": "localhost"}); s != http.StatusForbidden {
		t.Errorf("GET /api/rubros con Host ajeno = %d; quiero 403", s)
	}

	s, b := c.pedir("GET", "/api/rubros", nil, nil)
	if s != 200 {
		t.Fatalf("GET /api/rubros = %d %s", s, b)
	}
	var rubros []struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	}
	if err := json.Unmarshal(b, &rubros); err != nil || len(rubros) != 4 {
		t.Fatalf("rubros = %s (%v); quiero 4", b, err)
	}
	var fiambreria int64
	for _, r := range rubros {
		if r.Nombre == "Fiambrería" {
			fiambreria = r.ID
		}
	}
	s, b = c.pedir("GET", fmt.Sprintf("/api/categorias?rubro_id=%d", fiambreria), nil, nil)
	var cats []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &cats); s != 200 || err != nil || len(cats) != 1 {
		t.Fatalf("categorías de Fiambrería = %d %s", s, b)
	}

	// HU-02: PLU 101 Jamón cocido $12.000/kg. proveedor_id es de la parte b
	// (PUT completo, resolución 7).
	jamon := map[string]any{
		"referencia": nil, "nombre": "Jamón cocido", "marca": nil, "categoria_id": cats[0].ID,
		"proveedor_id": nil, "tipo": "PESABLE", "codigo_generico": nil, "plu": 101, "costo_centavos": 0,
		"precio_venta_centavos": nil, "precio_kg_centavos": 1_200_000, "margen_estimado_pb": nil,
	}
	if s, _ := c.pedir("POST", "/api/productos", jamon, map[string]string{"Origin": "http://evil.example"}); s != http.StatusForbidden {
		t.Errorf("POST con Origin ajeno = %d; quiero 403", s)
	}
	s, b = c.pedir("POST", "/api/productos", jamon, map[string]string{"Origin": "http://" + e.addr})
	if s != http.StatusCreated {
		t.Fatalf("POST /api/productos = %d %s", s, b)
	}
	var p struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &p); err != nil || p.ID == 0 {
		t.Fatalf("alta = %s", b)
	}
	jamon["precio_kg_centavos"] = 1_300_000

	// Resolución 1 (revisión a, hallazgo 1): el primer arranque real deja al
	// Dueño sin PIN; el cambio de precio se rechaza hasta correr dueno-pin.
	s, b = c.pedir("PUT", fmt.Sprintf("/api/productos/%d", p.ID), jamon, nil)
	if s != http.StatusConflict || !strings.Contains(string(b), `"falta_dueno"`) {
		t.Fatalf("PUT con el Dueño sin PIN = %d %s; quiero 409 falta_dueno", s, b)
	}
	apagar(t, e)
	fijarPINPrevio(t, env)
	e = arrancar(t, env)
	c.addr = e.addr

	if s, b := c.pedir("PUT", fmt.Sprintf("/api/productos/%d", p.ID), jamon, nil); s != 200 {
		t.Fatalf("PUT = %d %s (¿faltan las acciones del catálogo en la auditoría?)", s, b)
	}
	s, b = c.pedir("GET", fmt.Sprintf("/api/productos/%d/historial", p.ID), nil, nil)
	var h []map[string]any
	if err := json.Unmarshal(b, &h); s != 200 || err != nil || len(h) != 1 {
		t.Errorf("historial = %d %s; quiero 1 fila", s, b)
	}
	apagar(t, e)

	// Solo quedó un producto nuevo (el POST con Origin ajeno no entró) y la
	// auditoría es del Dueño en «Caja PC», sin autorizante.
	base := abrirBase(t, dir)
	var n int
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM producto WHERE plu = 101").Scan(&n); err != nil || n != 1 {
		t.Errorf("productos con PLU 101 = %d (%v); quiero 1", n, err)
	}
	if err := base.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM log_auditoria a
		JOIN usuario u ON u.id = a.usuario_id JOIN dispositivo d ON d.id = a.dispositivo_id
		WHERE a.accion = 'PRECIO_CAMBIADO' AND a.entidad = 'producto' AND a.entidad_id = ?
		  AND u.rol = 'DUENO' AND d.nombre = 'Caja PC' AND a.autorizado_por IS NULL`, p.ID).Scan(&n); err != nil || n != 1 {
		t.Errorf("auditorías PRECIO_CAMBIADO del Dueño en Caja PC = %d (%v); quiero 1", n, err)
	}
}
