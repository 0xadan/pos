// Cableado del módulo pos en el servidor (plan T-PC1-10): rutas /api/caja/ticket*
// bajo ProtegerOrigen y sesion.Exigir (RNF-04, ADR 0010), exigencia de turno
// abierto (RF-20), acción ITEM_BORRADO en inicio.go (RN-21, RF-46), flujo
// CP-01 + CP-02 + packs RF-34 + flag agrupar_escaneos (10.5, RNF-10) y
// recuperación del ticket EnCurso tras apagar y reiniciar el servidor (RF-05,
// RNF-03). Pruebas de proceso con run real. T-PC1-10.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func escribirFlagAgrupar(t *testing.T, dirConfig string, agrupar bool) {
	t.Helper()
	ruta := filepath.Join(dirConfig, "features.json")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	if _, ok := m["agrupar_escaneos"]; !ok {
		t.Fatal("config/features.json sin agrupar_escaneos")
	}
	if agrupar {
		m["agrupar_escaneos"] = json.RawMessage("true")
	} else {
		m["agrupar_escaneos"] = json.RawMessage("false")
	}
	b, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func sembrarNormalPorAPI(t *testing.T, c clienteAPI, nombre string, precio int64, codigo string, unidadesPack int64, precioPack *int64) int64 {
	t.Helper()
	s, b := c.pedir("GET", "/api/categorias", nil, nil)
	if s != 200 {
		t.Fatalf("GET /api/categorias = %d %s", s, b)
	}
	var cats []struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	}
	if err := json.Unmarshal(b, &cats); err != nil {
		t.Fatal(err)
	}
	var catID int64
	for _, cat := range cats {
		if cat.Nombre == "General" {
			catID = cat.ID
			break
		}
	}
	if catID == 0 && len(cats) > 0 {
		catID = cats[0].ID
	}

	origin := map[string]string{"Origin": "http://" + c.addr}
	prodBody := map[string]any{
		"referencia":            nil,
		"nombre":                nombre,
		"marca":                 nil,
		"categoria_id":          catID,
		"proveedor_id":          nil,
		"tipo":                  "NORMAL",
		"codigo_generico":       nil,
		"plu":                   nil,
		"costo_centavos":        90_000,
		"precio_venta_centavos": precio,
		"precio_kg_centavos":    nil,
		"margen_estimado_pb":    nil,
	}
	s, b = c.pedir("POST", "/api/productos", prodBody, origin)
	if s != http.StatusCreated {
		t.Fatalf("POST /api/productos = %d %s", s, b)
	}
	var p struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &p); err != nil {
		t.Fatal(err)
	}
	codBody := map[string]any{
		"codigo":               codigo,
		"unidades_por_pack":    unidadesPack,
		"precio_pack_centavos": precioPack,
	}
	s, b = c.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", p.ID), codBody, origin)
	if s != http.StatusCreated {
		t.Fatalf("POST /api/productos/%d/codigos = %d %s", p.ID, s, b)
	}
	return catID
}

// RF-20, RNF-04, ADR 0010: las 4 rutas de ticket exigen sesión (401
// sin_sesion), Origin propio (403) y turno abierto (409 sin_turno); al abrir
// turno quedan habilitadas.
func TestRun_RutasTicketMontadasYExigeTurno(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	defer apagar(t, e)

	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	rutas := []struct {
		metodo, ruta string
		cuerpo       any
	}{
		{"GET", "/api/caja/ticket", nil},
		{"POST", "/api/caja/ticket/escanear", map[string]any{"codigo": "7790895000997", "origen": "lector"}},
		{"POST", "/api/caja/ticket/items/1/supr", map[string]any{}},
		{"POST", "/api/caja/ticket/producto-rapido", map[string]any{"codigo": "7799999000011", "nombre": "Alfajor", "precio_venta_centavos": 80_000, "categoria_id": 1}},
	}
	for _, r := range rutas {
		s, b := c.pedir(r.metodo, r.ruta, r.cuerpo, nil)
		if s != http.StatusUnauthorized || !mismoJSONProceso(b, cuerpoSinSesion) {
			t.Errorf("%s %s sin cookie = %d %s; quiero 401 sin_sesion", r.metodo, r.ruta, s, b)
		}
	}

	c.cookie = sembrarSesion(t, dir)
	for _, r := range rutas {
		s, _ := c.pedir(r.metodo, r.ruta, r.cuerpo, map[string]string{"Origin": "http://evil.example"})
		if s != http.StatusForbidden {
			t.Errorf("%s %s con Origin ajeno = %d; quiero 403", r.metodo, r.ruta, s)
		}
	}
	for _, r := range rutas {
		s, b := c.pedir(r.metodo, r.ruta, r.cuerpo, map[string]string{"Origin": "http://" + e.addr})
		if s != http.StatusConflict || !strings.Contains(string(b), `"sin_turno"`) {
			t.Errorf("%s %s sin turno = %d %s; quiero 409 sin_turno", r.metodo, r.ruta, s, b)
		}
	}

	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), map[string]string{"Origin": "http://" + e.addr}); s != http.StatusCreated {
		t.Fatalf("POST apertura = %d %s", s, b)
	}
	if s, b := c.pedir("GET", "/api/caja/ticket", nil, nil); s != http.StatusOK || !mismoJSONProceso(b, `{"venta":null}`) {
		t.Errorf("GET /api/caja/ticket tras abrir turno = %d %s; quiero 200 {\"venta\":null}", s, b)
	}
}

// CP-01, CP-02, RF-01, RF-05, RF-34, RF-46, RF-60, RF-68, RN-20, RN-21,
// RNF-01, RNF-03: flujo completo contra run real + reinicio del servidor con
// recuperación del ticket EnCurso + auditoría ITEM_BORRADO.
func TestRun_TicketCP01_CP02_AuditoriaSupr_Y_Reinicio(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	c.cookie = sembrarSesion(t, dir)
	origin := map[string]string{"Origin": "http://" + e.addr}

	catGeneral := sembrarNormalPorAPI(t, c, "Coca-Cola 2.25L", 150_000, "7790895000997", 1, nil)
	precioPack := int64(500_000)
	sembrarNormalPorAPI(t, c, "Cerveza lata", 100_000, "7790002000002", 6, &precioPack)

	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), origin); s != http.StatusCreated {
		t.Fatalf("apertura = %d %s", s, b)
	}

	// CP-01: 3* Coca-Cola + 02 ($1.500) + Coca-Cola
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7790895000997", "origen": "teclado", "multiplicador": 3,
	}, origin); s != 200 {
		t.Fatalf("3* Coca = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "02", "origen": "teclado", "multiplicador": 1, "importe_centavos": 150_000,
	}, origin); s != 200 {
		t.Fatalf("genérico 02 = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7790895000997", "origen": "lector", "multiplicador": 1,
	}, origin); s != 200 {
		t.Fatalf("segunda Coca = %d %s", s, b)
	}

	// RF-34: pack 6 u. por $5.000
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7790002000002", "origen": "lector", "multiplicador": 1,
	}, origin); s != 200 {
		t.Fatalf("pack = %d %s", s, b)
	}

	// CP-02: código inexistente -> 404 y ticket intacto; alta rápida con 2*
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7799999000011", "origen": "lector", "multiplicador": 2,
	}, origin); s != http.StatusNotFound || !strings.Contains(string(b), `"codigo_inexistente"`) {
		t.Fatalf("inexistente = %d %s; quiero 404 codigo_inexistente", s, b)
	}
	s, b := c.pedir("POST", "/api/caja/ticket/producto-rapido", map[string]any{
		"codigo": "7799999000011", "nombre": "Alfajor Jorgito", "precio_venta_centavos": 80_000,
		"categoria_id": catGeneral, "multiplicador": 2,
	}, origin)
	if s != http.StatusCreated {
		t.Fatalf("producto-rapido = %d %s; quiero 201", s, b)
	}

	var ticketResp struct {
		Venta struct {
			ID                 int64 `json:"id"`
			TotalFinalCentavos int64 `json:"total_final_centavos"`
			Unidades           int64 `json:"unidades"`
			Items              []struct {
				ID                int64  `json:"id"`
				Descripcion       string `json:"descripcion"`
				CantidadMilesimas int64  `json:"cantidad_milesimas"`
			} `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &ticketResp); err != nil {
		t.Fatal(err)
	}
	// Totales: Coca x4 ($6.000) + Pan ($1.500) + Pack ($5.000, 6u) + Alfajor x2 ($1.600) = $14.100, 13 u.
	if ticketResp.Venta.TotalFinalCentavos != 1_410_000 || ticketResp.Venta.Unidades != 13 {
		t.Fatalf("antes de Supr: total=%d unidades=%d", ticketResp.Venta.TotalFinalCentavos, ticketResp.Venta.Unidades)
	}

	var idCoca, idPan int64
	for _, it := range ticketResp.Venta.Items {
		if it.Descripcion == "Coca-Cola 2.25L" {
			idCoca = it.ID
		}
		if it.Descripcion == "Pan" {
			idPan = it.ID
		}
	}
	if s, body := c.pedir("POST", fmt.Sprintf("/api/caja/ticket/items/%d/supr", idCoca), nil, origin); s != 200 {
		t.Fatalf("supr Coca = %d %s", s, body)
	}
	if s, body := c.pedir("POST", fmt.Sprintf("/api/caja/ticket/items/%d/supr", idPan), nil, origin); s != 200 {
		t.Fatalf("supr Pan = %d %s", s, body)
	}

	// Apagar y reiniciar el servidor sobre la misma carpeta.
	apagar(t, e)
	e = arrancar(t, env)
	c.addr = e.addr

	s, b = c.pedir("GET", "/api/caja/ticket", nil, nil)
	if s != 200 {
		t.Fatalf("GET ticket tras reinicio = %d %s", s, b)
	}
	var recuperada struct {
		Venta *struct {
			ID                 int64 `json:"id"`
			TotalFinalCentavos int64 `json:"total_final_centavos"`
			Unidades           int64 `json:"unidades"`
			Items              []struct {
				ID                int64  `json:"id"`
				Descripcion       string `json:"descripcion"`
				CantidadMilesimas int64  `json:"cantidad_milesimas"`
			} `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &recuperada); err != nil || recuperada.Venta == nil {
		t.Fatalf("ticket tras reinicio = %s (%v)", b, err)
	}
	// Coca x3 ($4.500) + Pack ($5.000, 6u) + Alfajor x2 ($1.600) = $11.100, 11 u.
	if recuperada.Venta.ID != ticketResp.Venta.ID || recuperada.Venta.TotalFinalCentavos != 1_110_000 ||
		recuperada.Venta.Unidades != 11 || len(recuperada.Venta.Items) != 3 {
		t.Errorf("ticket recuperado = %+v", recuperada.Venta)
	}
	apagar(t, e)

	base := abrirBase(t, dir)
	if n := filasAuditoria(t, base, "ITEM_BORRADO"); n != 2 {
		t.Errorf("ITEM_BORRADO en log_auditoria = %d; quiero 2", n)
	}
	var cantPan, impPan int64
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT cantidad_milesimas, importe_centavos FROM item_venta WHERE id = ?", idPan).Scan(&cantPan, &impPan); err != nil {
		t.Fatal(err)
	}
	if cantPan != 0 || impPan != 0 {
		t.Errorf("Pan suprimido en BD: cantidad=%d importe=%d; quiero 0 y 0", cantPan, impPan)
	}
}

// RF-60, 10.5, RNF-10: con agrupar_escaneos = false en features.json, run
// real crea líneas separadas al escanear el mismo producto dos veces.
func TestRun_AgruparEscaneosFlag(t *testing.T) {
	env, dir := envMigrada(t)
	escribirFlagAgrupar(t, env["POS_DIR_CONFIG"], false)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	defer apagar(t, e)

	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	c.cookie = sembrarSesion(t, dir)
	origin := map[string]string{"Origin": "http://" + e.addr}
	sembrarNormalPorAPI(t, c, "Coca-Cola 2.25L", 150_000, "7790895000997", 1, nil)
	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), origin); s != http.StatusCreated {
		t.Fatalf("apertura = %d %s", s, b)
	}

	for range 2 {
		if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
			"codigo": "7790895000997", "origen": "lector", "multiplicador": 1,
		}, origin); s != 200 {
			t.Fatalf("escanear = %d %s", s, b)
		}
	}
	s, b := c.pedir("GET", "/api/caja/ticket", nil, nil)
	if s != 200 {
		t.Fatalf("GET ticket = %d %s", s, b)
	}
	var resp struct {
		Venta struct {
			Items []any `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Venta.Items) != 2 {
		t.Errorf("con agrupar_escaneos=false, items=%d; quiero 2 (%s)", len(resp.Venta.Items), b)
	}
}

// RF-05, RF-20, RF-28, RF-29, RF-59, RF-60, RF-63, RF-68, RN-06, RN-20, RN-21,
// RNF-03, RNF-04, RNF-12, HU-02, HU-18, CP-40: proceso real run con rutas del
// panel y pesables, HU-18 (unidades=4), CP-40 ($1.000 -> 83 g sin recalcular),
// persistencia tras reinicio y Supr completo sobre pesable > 1 kg auditado.
func TestRun_PanelYPesablesCP40YReinicio_RF63(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	origin := map[string]string{"Origin": "http://" + e.addr}

	// Las 4 rutas nuevas exigen sesión (401), Origin propio (403) y turno abierto (409).
	rutasNuevas := []struct {
		metodo, ruta string
		cuerpo       any
	}{
		{"GET", "/api/caja/panel", nil},
		{"GET", "/api/caja/ticket/codigo/101", nil},
		{"POST", "/api/caja/ticket/pesables", map[string]any{"producto_id": 1, "gramos_milesimas": 250}},
		{"POST", "/api/caja/ticket/productos", map[string]any{"producto_id": 1}},
	}
	for _, r := range rutasNuevas {
		s, b := c.pedir(r.metodo, r.ruta, r.cuerpo, nil)
		if s != http.StatusUnauthorized || !mismoJSONProceso(b, cuerpoSinSesion) {
			t.Errorf("%s %s sin cookie = %d %s; quiero 401 sin_sesion", r.metodo, r.ruta, s, b)
		}
	}
	c.cookie = sembrarSesion(t, dir)
	for _, r := range rutasNuevas {
		s, _ := c.pedir(r.metodo, r.ruta, r.cuerpo, map[string]string{"Origin": "http://evil.example"})
		if s != http.StatusForbidden {
			t.Errorf("%s %s Origin ajeno = %d; quiero 403", r.metodo, r.ruta, s)
		}
		s, b := c.pedir(r.metodo, r.ruta, r.cuerpo, origin)
		if r.ruta == "/api/caja/panel" { // T-NUE-14: el panel se lee sin turno
			if s != http.StatusOK || !strings.Contains(string(b), `"turno_id":null`) {
				t.Errorf("GET %s sin turno = %d %s; quiero 200 de solo lectura", r.ruta, s, b)
			}
			continue
		}
		if s != http.StatusConflict || !strings.Contains(string(b), `"sin_turno"`) {
			t.Errorf("%s %s sin turno = %d %s; quiero 409 sin_turno", r.metodo, r.ruta, s, b)
		}
	}

	// Sembrar catálogo por API: categorías General y Fiambrería, Coca-Cola, Jamón 101 y Hielo.
	s, b := c.pedir("GET", "/api/categorias", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/categorias = %d %s", s, b)
	}
	var cats []struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	}
	if err := json.Unmarshal(b, &cats); err != nil {
		t.Fatal(err)
	}
	var catGeneral, catFiam int64
	for _, cat := range cats {
		switch cat.Nombre {
		case "General":
			catGeneral = cat.ID
		case "Fiambrería":
			catFiam = cat.ID
		}
	}
	if catGeneral == 0 || catFiam == 0 {
		t.Fatalf("faltan categorías iniciales: %+v", cats)
	}

	sembrarNormalPorAPI(t, c, "Coca-Cola 2.25L", 150_000, "7790895000997", 1, nil)
	s, b = c.pedir("POST", "/api/productos", map[string]any{
		"referencia":            nil,
		"nombre":                "Jamón cocido",
		"marca":                 nil,
		"categoria_id":          catFiam,
		"proveedor_id":          nil,
		"tipo":                  "PESABLE",
		"codigo_generico":       nil,
		"plu":                   101,
		"costo_centavos":        750_000,
		"precio_venta_centavos": nil,
		"precio_kg_centavos":    1_200_000,
		"margen_estimado_pb":    nil,
	}, origin)
	if s != http.StatusCreated {
		t.Fatalf("POST /api/productos jamón = %d %s", s, b)
	}
	var jamonResp struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &jamonResp); err != nil {
		t.Fatal(err)
	}

	s, b = c.pedir("POST", "/api/productos", map[string]any{
		"referencia":            nil,
		"nombre":                "Hielo 2 kg",
		"marca":                 nil,
		"categoria_id":          catGeneral,
		"proveedor_id":          nil,
		"tipo":                  "NORMAL",
		"codigo_generico":       nil,
		"plu":                   nil,
		"costo_centavos":        40_000,
		"precio_venta_centavos": 100_000,
		"precio_kg_centavos":    nil,
		"margen_estimado_pb":    nil,
	}, origin)
	if s != http.StatusCreated {
		t.Fatalf("POST /api/productos hielo = %d %s", s, b)
	}
	var hieloResp struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &hieloResp); err != nil {
		t.Fatal(err)
	}

	// Abrir turno y consultar panel + códigos de caja.
	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), origin); s != http.StatusCreated {
		t.Fatalf("apertura = %d %s", s, b)
	}
	s, b = c.pedir("GET", "/api/caja/panel", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/caja/panel = %d %s", s, b)
	}
	var panel struct {
		Categorias []struct {
			CategoriaNombre string  `json:"categoria_nombre"`
			Atajo           *string `json:"atajo"`
			Productos       []struct {
				ProductoID       int64  `json:"producto_id"`
				PLU              *int64 `json:"plu"`
				PrecioKgCentavos *int64 `json:"precio_kg_centavos"`
			} `json:"productos"`
		} `json:"categorias"`
	}
	if err := json.Unmarshal(b, &panel); err != nil {
		t.Fatal(err)
	}
	if len(panel.Categorias) != 4 || panel.Categorias[0].CategoriaNombre != "Fiambrería" ||
		panel.Categorias[0].Atajo == nil || *panel.Categorias[0].Atajo != "Alt+2" ||
		len(panel.Categorias[0].Productos) != 2 || panel.Categorias[0].Productos[1].ProductoID != jamonResp.ID {
		t.Fatalf("panel inesperado: %s", b)
	}

	if s, b := c.pedir("GET", "/api/caja/ticket/codigo/101", nil, nil); s != http.StatusOK || !strings.Contains(string(b), `"precio_kg_centavos":1200000`) {
		t.Fatalf("GET codigo 101 = %d %s", s, b)
	}
	if s, b := c.pedir("GET", "/api/caja/ticket/codigo/199", nil, nil); s != http.StatusNotFound || !strings.Contains(string(b), `"plu_no_cargado"`) {
		t.Fatalf("GET codigo 199 = %d %s; quiero 404 plu_no_cargado", s, b)
	}

	// Coca x3 ($4.500) + Jamón 250 g ($3.000) -> HU-18 unidades=4, total=$7.500.
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7790895000997", "origen": "teclado", "multiplicador": 3,
	}, origin); s != http.StatusOK {
		t.Fatalf("Coca x3 = %d %s", s, b)
	}
	s, b = c.pedir("POST", "/api/caja/ticket/pesables", map[string]any{
		"producto_id": jamonResp.ID, "gramos_milesimas": 250,
	}, origin)
	if s != http.StatusOK || !strings.Contains(string(b), `"unidades":4`) || !strings.Contains(string(b), `"total_final_centavos":750000`) {
		t.Fatalf("HU-18 Coca x3 + Jamón 250g = %d %s", s, b)
	}

	// CP-40: Jamón por $1.000 -> 83 g por $1.000 exacto, sin agrupar ni recalcular a $996.
	if s, b := c.pedir("POST", "/api/caja/ticket/pesables", map[string]any{
		"producto_id": jamonResp.ID, "importe_centavos": 100_000,
	}, origin); s != http.StatusOK {
		t.Fatalf("CP-40 = %d %s", s, b)
	}
	// Genérico 02 ($1.500) + Hielo directo por ID ($1.000) + Jamón 1.500 g ($18.000).
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "02", "origen": "teclado", "multiplicador": 1, "importe_centavos": 150_000,
	}, origin); s != http.StatusOK {
		t.Fatalf("02 Pan = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/productos", map[string]any{
		"producto_id": hieloResp.ID, "multiplicador": 1,
	}, origin); s != http.StatusOK {
		t.Fatalf("Hielo por ID = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/pesables", map[string]any{
		"producto_id": jamonResp.ID, "gramos_milesimas": 1_500,
	}, origin); s != http.StatusOK {
		t.Fatalf("Jamón 1.500 g = %d %s", s, b)
	}

	// Reinicio del proceso sobre la misma base de datos.
	apagar(t, e)
	e = arrancar(t, env)
	c.addr = e.addr
	origin = map[string]string{"Origin": "http://" + e.addr}

	s, b = c.pedir("GET", "/api/caja/ticket", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET ticket tras reinicio = %d %s", s, b)
	}
	var ticket struct {
		Venta *struct {
			TotalFinalCentavos int64 `json:"total_final_centavos"`
			Unidades           int64 `json:"unidades"`
			Items              []struct {
				ID                int64  `json:"id"`
				Tipo              string `json:"tipo"`
				CantidadMilesimas int64  `json:"cantidad_milesimas"`
				ImporteCentavos   int64  `json:"importe_centavos"`
			} `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &ticket); err != nil || ticket.Venta == nil {
		t.Fatalf("ticket tras reinicio inválido: %s (%v)", b, err)
	}
	if ticket.Venta.TotalFinalCentavos != 2_900_000 || ticket.Venta.Unidades != 8 || len(ticket.Venta.Items) != 6 {
		t.Fatalf("ticket recuperado = %+v; quiero total=2900000, unidades=8, items=6", ticket.Venta)
	}
	// Verifica que CP-40 sobrevivió al reinicio sin recalcularse ($1.000 y 83 g).
	cp40 := ticket.Venta.Items[2]
	if cp40.CantidadMilesimas != 83 || cp40.ImporteCentavos != 100_000 {
		t.Errorf("ítem CP-40 tras reinicio = %+v; quiero 83 g y 100000 centavos", cp40)
	}

	// Supr sobre Jamón 1.500 g (> 1 kg) borra la línea completa y queda auditado.
	idJamon1500 := ticket.Venta.Items[5].ID
	s, b = c.pedir("POST", fmt.Sprintf("/api/caja/ticket/items/%d/supr", idJamon1500), nil, origin)
	if s != http.StatusOK {
		t.Fatalf("Supr Jamón 1.500 g = %d %s", s, b)
	}
	if !strings.Contains(string(b), `"total_final_centavos":1100000`) || !strings.Contains(string(b), `"unidades":7`) {
		t.Errorf("tras Supr 1.500 g = %s; quiero total 1100000 y unidades 7", b)
	}
	apagar(t, e)

	base := abrirBase(t, dir)
	if n := filasAuditoria(t, base, "ITEM_BORRADO"); n != 1 {
		t.Errorf("ITEM_BORRADO = %d; quiero 1", n)
	}
	var cant, imp int64
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT cantidad_milesimas, importe_centavos FROM item_venta WHERE id = ?", idJamon1500).Scan(&cant, &imp); err != nil {
		t.Fatal(err)
	}
	if cant != 0 || imp != 0 {
		t.Errorf("Jamón 1.500 g suprimido en BD: cant=%d imp=%d; quiero 0, 0", cant, imp)
	}
}

// RF-20, RNF-04, RNF-09: las 3 rutas de tickets en espera están montadas bajo
// ProtegerOrigen y sesion.Exigir, exigen turno abierto y devuelven lista vacía.
func TestRun_RutasEsperaMontadasYExigeSesionYTurno(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	defer apagar(t, e)

	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	rutas := []struct{ metodo, ruta string }{
		{"GET", "/api/caja/espera"},
		{"POST", "/api/caja/ticket/espera"},
		{"POST", "/api/caja/espera/1/retomar"},
	}
	for _, r := range rutas {
		s, b := c.pedir(r.metodo, r.ruta, nil, nil)
		if s != http.StatusUnauthorized || !mismoJSONProceso(b, cuerpoSinSesion) {
			t.Errorf("%s %s sin cookie = %d %s; quiero 401 sin_sesion", r.metodo, r.ruta, s, b)
		}
	}

	c.cookie = sembrarSesion(t, dir)
	for _, r := range rutas {
		s, _ := c.pedir(r.metodo, r.ruta, nil, map[string]string{"Origin": "http://evil.example"})
		if s != http.StatusForbidden {
			t.Errorf("%s %s con Origin ajeno = %d; quiero 403", r.metodo, r.ruta, s)
		}
	}
	for _, r := range rutas {
		s, b := c.pedir(r.metodo, r.ruta, nil, map[string]string{"Origin": "http://" + e.addr})
		if s != http.StatusConflict || !strings.Contains(string(b), `"sin_turno"`) {
			t.Errorf("%s %s sin turno = %d %s; quiero 409 sin_turno", r.metodo, r.ruta, s, b)
		}
	}

	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), map[string]string{"Origin": "http://" + e.addr}); s != http.StatusCreated {
		t.Fatalf("POST apertura = %d %s", s, b)
	}
	if s, b := c.pedir("GET", "/api/caja/espera", nil, nil); s != http.StatusOK || !mismoJSONProceso(b, `{"tickets":[],"cantidad":0}`) {
		t.Errorf("GET /api/caja/espera tras abrir turno = %d %s; quiero 200 {\"tickets\":[],\"cantidad\":0}", s, b)
	}
}

// CP-30, @PC-1 HU-03, RF-02, RF-05, RF-68, RN-21, RNF-03, RNF-12, RNF-14,
// RNF-15, 7.4: pausar ticket de 4 ítems + 2do ticket, apagar y reiniciar
// servidor sobre la misma carpeta temporal (CP-30), recuperar ambos en
// GET /api/caja/espera, retomar los 4 ítems intactos, auto-pausar y limpiar
// EnCurso vaciado por Supr sin DELETE ni entradas extra en log_auditoria.
func TestRun_Espera_HU03_Y_ReinicioCP30(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)

	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}
	c.cookie = sembrarSesion(t, dir)
	origin := map[string]string{"Origin": "http://" + e.addr}

	// Sembrar productos: Coca-Cola, Cerveza pack x6 ($5.000) y Jamón PLU 101 ($12.000/kg).
	sembrarNormalPorAPI(t, c, "Coca-Cola 2.25L", 150_000, "7790895000997", 1, nil)
	precioPack := int64(500_000)
	sembrarNormalPorAPI(t, c, "Cerveza lata", 100_000, "7790002000002", 6, &precioPack)

	s, b := c.pedir("GET", "/api/categorias", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/categorias = %d %s", s, b)
	}
	var cats []struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	}
	if err := json.Unmarshal(b, &cats); err != nil {
		t.Fatal(err)
	}
	var catFiam int64
	for _, cat := range cats {
		if cat.Nombre == "Fiambrería" {
			catFiam = cat.ID
			break
		}
	}
	if catFiam == 0 {
		t.Fatalf("falta categoría Fiambrería: %+v", cats)
	}
	s, b = c.pedir("POST", "/api/productos", map[string]any{
		"referencia":            nil,
		"nombre":                "Jamón cocido",
		"marca":                 nil,
		"categoria_id":          catFiam,
		"proveedor_id":          nil,
		"tipo":                  "PESABLE",
		"codigo_generico":       nil,
		"plu":                   101,
		"costo_centavos":        750_000,
		"precio_venta_centavos": nil,
		"precio_kg_centavos":    1_200_000,
		"margen_estimado_pb":    nil,
	}, origin)
	if s != http.StatusCreated {
		t.Fatalf("POST jamón = %d %s", s, b)
	}
	var jamonResp struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &jamonResp); err != nil {
		t.Fatal(err)
	}

	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), origin); s != http.StatusCreated {
		t.Fatalf("apertura = %d %s", s, b)
	}

	// Ticket 1 con 4 ítems (HU-03): Coca x2 ($3.000) + Pack x6 ($5.000) + Pan 02 ($1.500) + Jamón 250 g ($3.000) = $12.500, 10 u.
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7790895000997", "origen": "teclado", "multiplicador": 2,
	}, origin); s != http.StatusOK {
		t.Fatalf("Coca x2 = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7790002000002", "origen": "lector", "multiplicador": 1,
	}, origin); s != http.StatusOK {
		t.Fatalf("Pack = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "02", "origen": "teclado", "multiplicador": 1, "importe_centavos": 150_000,
	}, origin); s != http.StatusOK {
		t.Fatalf("Pan 02 = %d %s", s, b)
	}
	if s, b := c.pedir("POST", "/api/caja/ticket/pesables", map[string]any{
		"producto_id": jamonResp.ID, "gramos_milesimas": 250,
	}, origin); s != http.StatusOK {
		t.Fatalf("Jamón 250g = %d %s", s, b)
	}

	s, b = c.pedir("POST", "/api/caja/ticket/espera", nil, origin)
	if s != http.StatusOK {
		t.Fatalf("pausar ticket 1 = %d %s", s, b)
	}
	var pausa1 struct {
		Pausada struct {
			ID int64 `json:"id"`
		} `json:"pausada"`
		EnEspera int `json:"en_espera"`
	}
	if err := json.Unmarshal(b, &pausa1); err != nil || pausa1.EnEspera != 1 {
		t.Fatalf("pausa 1 = %s (%v)", b, err)
	}

	// Ticket 2 ($1.500, 1 u) y pausar para tener 2 tickets en espera antes del reinicio (CP-30).
	if s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{
		"codigo": "7790895000997", "origen": "lector", "multiplicador": 1,
	}, origin); s != http.StatusOK {
		t.Fatalf("ticket 2 Coca = %d %s", s, b)
	}
	s, b = c.pedir("POST", "/api/caja/ticket/espera", nil, origin)
	if s != http.StatusOK {
		t.Fatalf("pausar ticket 2 = %d %s", s, b)
	}
	var pausa2 struct {
		Pausada struct {
			ID int64 `json:"id"`
		} `json:"pausada"`
		EnEspera int `json:"en_espera"`
	}
	if err := json.Unmarshal(b, &pausa2); err != nil || pausa2.EnEspera != 2 {
		t.Fatalf("pausa 2 = %s (%v)", b, err)
	}

	// Reinicio real del servidor sobre la misma carpeta temporal (CP-30).
	apagar(t, e)
	e = arrancar(t, env)
	c.addr = e.addr
	origin = map[string]string{"Origin": "http://" + e.addr}

	s, b = c.pedir("GET", "/api/caja/espera", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/caja/espera tras reinicio = %d %s", s, b)
	}
	var lista struct {
		Tickets []struct {
			ID                 int64 `json:"id"`
			TotalFinalCentavos int64 `json:"total_final_centavos"`
			Unidades           int64 `json:"unidades"`
			Items              []struct {
				ID int64 `json:"id"`
			} `json:"items"`
		} `json:"tickets"`
		Cantidad int `json:"cantidad"`
	}
	if err := json.Unmarshal(b, &lista); err != nil {
		t.Fatalf("lista tras reinicio = %s (%v)", b, err)
	}
	if lista.Cantidad != 2 || len(lista.Tickets) != 2 ||
		lista.Tickets[0].ID != pausa2.Pausada.ID || lista.Tickets[1].ID != pausa1.Pausada.ID ||
		len(lista.Tickets[1].Items) != 4 || lista.Tickets[1].TotalFinalCentavos != 1_250_000 || lista.Tickets[1].Unidades != 10 {
		t.Fatalf("lista recuperada tras reinicio = %+v", lista)
	}

	// Retomar Ticket 1 (4 ítems intactos, HU-03).
	s, b = c.pedir("POST", fmt.Sprintf("/api/caja/espera/%d/retomar", pausa1.Pausada.ID), nil, origin)
	if s != http.StatusOK {
		t.Fatalf("retomar ticket 1 = %d %s", s, b)
	}
	if !strings.Contains(string(b), `"total_final_centavos":1250000`) || !strings.Contains(string(b), `"unidades":10`) || !strings.Contains(string(b), `"en_espera":1`) {
		t.Errorf("retomar ticket 1 = %s", b)
	}

	// Con Ticket 1 EnCurso activo, retomar Ticket 2 auto-pausa Ticket 1.
	s, b = c.pedir("POST", fmt.Sprintf("/api/caja/espera/%d/retomar", pausa2.Pausada.ID), nil, origin)
	if s != http.StatusOK {
		t.Fatalf("retomar ticket 2 con auto-pausa = %d %s", s, b)
	}
	var ret2 struct {
		Venta struct {
			ID    int64 `json:"id"`
			Items []struct {
				ID int64 `json:"id"`
			} `json:"items"`
		} `json:"venta"`
		AutoPausada *struct {
			ID     int64  `json:"id"`
			Estado string `json:"estado"`
		} `json:"auto_pausada"`
		EnEspera int `json:"en_espera"`
	}
	if err := json.Unmarshal(b, &ret2); err != nil {
		t.Fatal(err)
	}
	if ret2.Venta.ID != pausa2.Pausada.ID || ret2.AutoPausada == nil || ret2.AutoPausada.ID != pausa1.Pausada.ID ||
		ret2.AutoPausada.Estado != "Pausada" || ret2.EnEspera != 1 {
		t.Fatalf("auto-pausa inesperada = %+v (%s)", ret2, b)
	}

	// Vaciar Ticket 2 con Supr y retomar Ticket 1 → Ticket 2 pasa a Cancelada sin DELETE.
	if s, b := c.pedir("POST", fmt.Sprintf("/api/caja/ticket/items/%d/supr", ret2.Venta.Items[0].ID), nil, origin); s != http.StatusOK {
		t.Fatalf("supr ticket 2 = %d %s", s, b)
	}
	s, b = c.pedir("POST", fmt.Sprintf("/api/caja/espera/%d/retomar", pausa1.Pausada.ID), nil, origin)
	if s != http.StatusOK {
		t.Fatalf("retomar ticket 1 tras Supr = %d %s", s, b)
	}
	if !strings.Contains(string(b), `"auto_pausada":null`) || !strings.Contains(string(b), `"en_espera":0`) {
		t.Errorf("tras Supr vacío = %s; quiero auto_pausada:null y en_espera:0", b)
	}
	apagar(t, e)

	base := abrirBase(t, dir)
	var totalVentas int
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM venta").Scan(&totalVentas); err != nil {
		t.Fatal(err)
	}
	if totalVentas != 2 {
		t.Errorf("filas en venta = %d; quiero 2 (sin DELETE físico)", totalVentas)
	}
	var est2 string
	var mot2 *string
	if err := base.Lector().QueryRowContext(t.Context(),
		"SELECT estado, motivo_cancelacion FROM venta WHERE id = ?", pausa2.Pausada.ID).Scan(&est2, &mot2); err != nil {
		t.Fatal(err)
	}
	if est2 != "Cancelada" || mot2 != nil {
		t.Errorf("ticket 2 en BD = estado:%q motivo:%v; quiero Cancelada y nil", est2, mot2)
	}
	if n := filasAuditoria(t, base, "ITEM_BORRADO"); n != 1 {
		t.Errorf("ITEM_BORRADO = %d; quiero 1", n)
	}
	var totalAud int
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM log_auditoria").Scan(&totalAud); err != nil {
		t.Fatal(err)
	}
	// Solo PIN_DUENO_CONFIGURADO + PRECIO_PACK_CAMBIADO + TURNO_ABIERTO + ITEM_BORRADO (ninguna entrada de espera, RN-21).
	if totalAud != 4 {
		t.Errorf("log_auditoria = %d filas; quiero 4 (sin auditoría de espera)", totalAud)
	}
}
