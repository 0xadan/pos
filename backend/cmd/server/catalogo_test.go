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
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

type clienteAPI struct {
	t      *testing.T
	addr   string
	client *http.Client
	cookie registro.Secreto // pos_sesion; vacío = sin sesión
}

// ponerCookie agrega la cookie de sesión (si hay) salvo que el pedido ya traiga una.
func (c clienteAPI) ponerCookie(req *http.Request) {
	if c.cookie != "" && req.Header.Get("Cookie") == "" {
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: string(c.cookie)})
	}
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
	c.ponerCookie(req)
	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", metodo, ruta, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func TestRun_CatalogoPorAPI(t *testing.T) {
	env, dir := envMigrada(t)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	c.cookie = sembrarSesion(t, dir)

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

func (c clienteAPI) pedirMultipart(ruta, nombreArchivo string, archivo []byte, opcionesJSON string, cabeceras map[string]string) (int, []byte) {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("archivo", nombreArchivo)
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := fw.Write(archivo); err != nil {
		c.t.Fatal(err)
	}
	if opcionesJSON != "" {
		if err := mw.WriteField("opciones", opcionesJSON); err != nil {
			c.t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		c.t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(c.t.Context(), http.MethodPost, "http://"+c.addr+ruta, &buf)
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	for k, v := range cabeceras {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	c.ponerCookie(req)
	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatalf("POST %s: %v", ruta, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

// RF-49, CP-12, RNF-04: fallback a defaults si falta importador_starpos.json,
// carga estricta desde DirConfig, protección Host/Origin (403) y flujo completo
// HTTP de previsualización, importación y actualización IMPORTACION 100% offline.
func TestRun_ImportadorStarPOS_ProtegerOrigenYConfig(t *testing.T) {
	// 1. Sin importador_starpos.json en DirConfig → arranca con defaults y protege Host/Origin.
	env, dir := envMigrada(t)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	c.cookie = sembrarSesion(t, dir)

	if s, _ := c.pedir("GET", "/api/catalogo/importar/starpos/config", nil, map[string]string{"Host": "localhost"}); s != http.StatusForbidden {
		t.Errorf("GET config con Host ajeno = %d; quiero 403", s)
	}
	if s, _ := c.pedirMultipart("/api/catalogo/importar/starpos/previsualizar", "a.csv", []byte("nombre;precio\nA;10\n"), "",
		map[string]string{"Origin": "http://evil.example"}); s != http.StatusForbidden {
		t.Errorf("POST previsualizar con Origin ajeno = %d; quiero 403", s)
	}
	if s, _ := c.pedirMultipart("/api/catalogo/importar/starpos", "a.csv", []byte("nombre;precio\nA;10\n"), "",
		map[string]string{"Origin": "http://evil.example"}); s != http.StatusForbidden {
		t.Errorf("POST importar con Origin ajeno = %d; quiero 403", s)
	}

	s, b := c.pedir("GET", "/api/catalogo/importar/starpos/config", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET config sin archivo en DirConfig = %d %s", s, b)
	}
	var cfgResp struct {
		ReferenciaInicial int64 `json:"referencia_inicial"`
	}
	if err := json.Unmarshal(b, &cfgResp); err != nil || cfgResp.ReferenciaInicial != 50000 {
		t.Errorf("config fallback = %s (%v); quiero referencia_inicial 50000", b, err)
	}
	apagar(t, e)

	// 2. Archivo importador_starpos.json inválido en DirConfig → no arranca.
	rutaCfg := filepath.Join(env["POS_DIR_CONFIG"], "importador_starpos.json")
	if err := os.WriteFile(rutaCfg, []byte(`{"referencia_inicial": 100}`), 0o600); err != nil {
		t.Fatal(err)
	}
	esperarError(t, env)

	// 3. Archivo válido en DirConfig con referencia_inicial 5000 → lo usa en todo el flujo.
	cfgJSON := `{
		"equivalencias": {
			"prefijos": {"Ver": "04", "HU": "05"},
			"exactos": {"01": "01", "02": "02", "000000002": "02"}
		},
		"sumar_iva_al_costo": true,
		"incluir_inactivos": false,
		"actualizar_existentes": false,
		"referencia_inicial": 5000,
		"max_archivo_bytes": 10485760
	}`
	if err := os.WriteFile(rutaCfg, []byte(cfgJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	e = arrancar(t, env)
	c.addr = e.addr
	s, b = c.pedir("GET", "/api/catalogo/importar/starpos/config", nil, nil)
	if s != http.StatusOK || json.Unmarshal(b, &cfgResp) != nil || cfgResp.ReferenciaInicial != 5000 {
		t.Fatalf("config desde DirConfig = %d %s; quiero referencia_inicial 5000", s, b)
	}

	csvIni := bytes.Join([][]byte{
		[]byte("referencia;nombre;barra;precio;costo;iva;tipo;activo"),
		[]byte("6001;Az\xfacar Org\xe1nica 500g;7790006000011;100.0;0.0;21.0;NORMAL;S"),
		[]byte("105;Arcor Fideo 500g;105;80.0;0.0;21.0;NORMAL;S"),
		[]byte("1523;Verduleria;Ver1356;0.0;0.0;21.0;PRECIO-LIBRE;S"),
	}, []byte("\n"))

	// Previsualización sin persistir.
	s, b = c.pedirMultipart("/api/catalogo/importar/starpos/previsualizar", "ini.csv", csvIni, "",
		map[string]string{"Origin": "http://" + e.addr})
	var resIni struct {
		Totales struct {
			Importados           int `json:"importados"`
			DescartadosGenericos int `json:"descartados_genericos"`
			Renumerados          int `json:"renumerados"`
		} `json:"totales"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &resIni) != nil ||
		resIni.Totales.Importados != 2 || resIni.Totales.DescartadosGenericos != 1 || resIni.Totales.Renumerados != 1 {
		t.Fatalf("previsualizar = %d %s", s, b)
	}

	// Importación real (crea 6001 y renumera 105 → 5000; descarta Ver1356).
	s, b = c.pedirMultipart("/api/catalogo/importar/starpos", "ini.csv", csvIni, "",
		map[string]string{"Origin": "http://" + e.addr})
	if s != http.StatusOK || json.Unmarshal(b, &resIni) != nil ||
		resIni.Totales.Importados != 2 || resIni.Totales.Renumerados != 1 {
		t.Fatalf("importar = %d %s", s, b)
	}

	// Actualización con el Dueño sin PIN → 409 falta_dueno.
	csvAct := bytes.Join([][]byte{
		[]byte("referencia;nombre;barra;precio;costo;iva;tipo;activo"),
		[]byte("6001;Az\xfacar Org\xe1nica 500g;7790006000011;120.0;0.0;21.0;NORMAL;S"),
		[]byte("105;Arcor Fideo 500g;105;95.0;0.0;21.0;NORMAL;S"),
	}, []byte("\n"))
	s, b = c.pedirMultipart("/api/catalogo/importar/starpos", "act.csv", csvAct, `{"actualizar_existentes":true}`, nil)
	if s != http.StatusConflict || !strings.Contains(string(b), `"falta_dueno"`) {
		t.Fatalf("actualizar sin PIN = %d %s; quiero 409 falta_dueno", s, b)
	}
	apagar(t, e)

	fijarPINPrevio(t, env)
	e = arrancar(t, env)
	c.addr = e.addr
	s, b = c.pedirMultipart("/api/catalogo/importar/starpos", "act.csv", csvAct, `{"actualizar_existentes":true}`, nil)
	if s != http.StatusOK {
		t.Fatalf("actualizar con PIN = %d %s", s, b)
	}
	var resAct struct {
		Totales struct {
			Actualizados int `json:"actualizados"`
		} `json:"totales"`
	}
	if err := json.Unmarshal(b, &resAct); err != nil || resAct.Totales.Actualizados != 2 {
		t.Fatalf("actualizados = %s (%v); quiero 2", b, err)
	}
	apagar(t, e)

	base := abrirBase(t, dir)
	var n int
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM producto WHERE referencia = '5000' AND nombre = 'Arcor Fideo 500g' AND precio_venta_centavos = 9500").Scan(&n); err != nil || n != 1 {
		t.Errorf("producto renumerado 5000 actualizado = %d (%v); quiero 1", n, err)
	}
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM producto WHERE referencia = '6001' AND nombre = 'Azúcar Orgánica 500g' AND precio_venta_centavos = 12000").Scan(&n); err != nil || n != 1 {
		t.Errorf("Azúcar actualizado = %d (%v); quiero 1", n, err)
	}
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM historial_precio WHERE origen = 'IMPORTACION'").Scan(&n); err != nil || n != 2 {
		t.Errorf("historial IMPORTACION = %d (%v); quiero 2", n, err)
	}
	if err := base.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM log_auditoria a
		JOIN usuario u ON u.id = a.usuario_id JOIN dispositivo d ON d.id = a.dispositivo_id
		WHERE a.accion = 'PRECIO_CAMBIADO' AND u.rol = 'DUENO' AND d.nombre = 'Caja PC'`).Scan(&n); err != nil || n != 2 {
		t.Errorf("auditoría PRECIO_CAMBIADO = %d (%v); quiero 2", n, err)
	}
}
