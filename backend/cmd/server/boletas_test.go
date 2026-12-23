// HU-12 @PC-5 «Boleta leída por la IA», CP-60 (oferta bajo el piso tras subir el costo), RF-41,
// RN-24, RN-25, RF-72 de punta a punta (plan T-PC5-09, cmd/server): servidor real con POS_LLM=falso;
// nunca Gemini real.
//
//	Dado que subo la foto de una boleta y elijo el proveedor
//	Cuando la IA la lee (lectura fija del falso)
//	Entonces la revisión trae lo dudoso marcado y no cambia ningún costo
//	Cuando confirmo las líneas
//	Entonces se registra una compra BOLETA_IA con costos reales, alertas y margen bajo
//	y las ofertas que quedaron bajo el piso aparecen en GET /api/ofertas/alertas (CP-60).
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

var fotoBoleta = append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x07}, 80)...)

func otraFotoBoleta(n byte) []byte { return append(append([]byte(nil), fotoBoleta...), n) }

type cajaBoleta struct {
	cajaOfertas
	prov int64
}

// arrancarBoleta levanta el servidor con el LLM falso y la clave de la IA cargada; ia, si no es
// vacío, es el contenido de ia.json.
func arrancarBoleta(t *testing.T, iaJSON string) cajaBoleta {
	t.Helper()
	env, dir := envBase(t)
	env["POS_LLM"] = "falso"
	if iaJSON != "" {
		if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "ia.json"), []byte(iaJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := cajaBoleta{cajaOfertas: cajaOfertas{e: e, cajaOperador: cajaOperador{
		clienteAPI: clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 15 * time.Second}, cookie: sembrarSesion(t, dir)},
		origin:     map[string]string{"Origin": "http://" + e.addr},
		dir:        dir,
	}}}
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		t.Fatalf("apertura de turno = %d %s", s, b)
	}
	s, b := c.post("/api/proveedores", map[string]any{"nombre": "Distribuidora Sur", "cuit": nil, "telefono": nil,
		"contacto": nil, "dias_visita": nil, "notas": nil})
	if s != http.StatusCreated {
		t.Fatalf("POST /api/proveedores = %d %s", s, b)
	}
	c.prov = idDe(t, b, "")
	return c
}

func (c cajaBoleta) cargarClaveIA() {
	c.t.Helper()
	if s, b := c.pedir("PUT", "/api/ia/clave", map[string]string{"clave": claveCentinela, "pin": pinBueno}, c.origin); s != http.StatusNoContent {
		c.t.Fatalf("PUT /api/ia/clave = %d %s", s, b)
	}
}

func (c cajaBoleta) leer(foto []byte, prov string) (int, []byte) {
	c.t.Helper()
	s, _, b := c.pedirBinario("POST", "/api/compras/boleta/leer?proveedor_id="+prov, foto)
	return s, b
}

func (c cajaBoleta) provID() string { return strconv.FormatInt(c.prov, 10) }

type revisionAPI struct {
	ProductoID      int64  `json:"producto_id"`
	CostoAnterior   int64  `json:"costo_anterior_centavos"`
	CostoNuevo      int64  `json:"costo_nuevo_centavos"`
	SubaPB          *int64 `json:"suba_pb"`
	VariacionPB     *int64 `json:"variacion_pb"`
	VariacionGrande bool   `json:"variacion_grande"`
	AlertaCosto     bool   `json:"alerta_costo"`
	MargenBajo      bool   `json:"margen_bajo"`
	PrecioSugerido  *int64 `json:"precio_sugerido_centavos"`
}

type lineaAPI struct {
	Indice      int      `json:"indice"`
	Descripcion string   `json:"descripcion"`
	Dudosa      bool     `json:"dudosa"`
	Tildable    bool     `json:"tildable"`
	Motivos     []string `json:"motivos"`
	Producto    *struct {
		ID int64 `json:"id"`
	} `json:"producto"`
	Propuesta *struct {
		Modo            string `json:"modo"`
		Cantidad        int64  `json:"cantidad_milesimas"`
		CostoUnitario   int64  `json:"costo_unitario_centavos"`
		Packs           int64  `json:"packs"`
		UnidadesPorPack int64  `json:"unidades_por_pack"`
		CostoPack       int64  `json:"costo_pack_centavos"`
	} `json:"propuesta"`
	Revision *revisionAPI `json:"revision"`
}

type lecturaAPI struct {
	Token     string     `json:"boleta_token"`
	Lineas    []lineaAPI `json:"lineas"`
	YaCargada *struct {
		CompraID int64 `json:"compra_id"`
	} `json:"ya_cargada"`
	Restantes int `json:"lecturas_restantes_hoy"`
}

func (c cajaBoleta) leerOK(foto []byte) lecturaAPI {
	c.t.Helper()
	s, b := c.leer(foto, c.provID())
	if s != http.StatusOK {
		c.t.Fatalf("leer boleta = %d %s", s, b)
	}
	var l lecturaAPI
	if err := json.Unmarshal(b, &l); err != nil || l.Token == "" {
		c.t.Fatalf("lectura = %s (%v)", b, err)
	}
	return l
}

// lineasConfirmar arma las líneas de POST confirmar desde las propuestas de la revisión.
func lineasConfirmar(t *testing.T, l lecturaAPI) []map[string]any {
	t.Helper()
	var out []map[string]any
	for _, ln := range l.Lineas {
		if ln.Producto == nil || ln.Propuesta == nil || !ln.Tildable {
			continue
		}
		p := ln.Propuesta
		out = append(out, map[string]any{"producto_id": ln.Producto.ID, "modo": p.Modo, "cantidad_milesimas": p.Cantidad,
			"costo_unitario_centavos": p.CostoUnitario, "packs": p.Packs, "unidades_por_pack": p.UnidadesPorPack, "costo_pack_centavos": p.CostoPack})
	}
	return out
}

func (c cajaBoleta) confirmar(clave, token string, lineas any, extra map[string]any) (int, []byte) {
	c.t.Helper()
	cuerpo := map[string]any{"clave_solicitud": clave, "boleta_token": token, "proveedor_id": c.prov, "fecha": "2026-01-15",
		"numero_comprobante": nil, "aceptar_numero_repetido": false, "aceptar_boleta_repetida": false, "lineas": lineas}
	for k, v := range extra {
		cuerpo[k] = v
	}
	return c.post("/api/compras/boleta/confirmar", cuerpo)
}

func (c cajaBoleta) costoDe(id int64) (costo int64, real bool) {
	c.t.Helper()
	s, b := c.get("/api/productos/" + strconv.FormatInt(id, 10))
	if s != http.StatusOK {
		c.t.Fatalf("GET producto %d = %d %s", id, s, b)
	}
	var p struct {
		Costo int64 `json:"costo_centavos"`
		Real  bool  `json:"costo_real"`
	}
	if err := json.Unmarshal(b, &p); err != nil {
		c.t.Fatal(err)
	}
	return p.Costo, p.Real
}

// HU-12 CP-17 CP-60 RF-41 RN-24: leer, revisar, confirmar y ver las ofertas bajo el piso.
func TestAPIBoleta(t *testing.T) {
	c := arrancarBoleta(t, "")
	c.cargarClaveIA()
	yerba := c.producto("Yerba Playadito 1 kg", "NORMAL", 30_000, 26_000, "7790387000013", 0)
	fideos := c.producto("Fideos Matarazzo 500 g", "NORMAL", 200_000, 100_000, "", 0)
	jamon := c.producto("Jamón cocido", "PESABLE", 1_200_000, 800_000, "", 101)

	// CP-60: una oferta vigente que hoy cumple el piso (2 fideos a $2.400: $1.200 c/u contra costo $1.000).
	s, b := c.post("/api/ofertas", ofertaBody("2 Fideos a $2.400", "CANTIDAD", []itemOf{{fideos, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 240_000, "cantidad_minima": 2}))
	if s != http.StatusCreated {
		t.Fatalf("POST /api/ofertas = %d %s", s, b)
	}
	ofertaID := idDe(t, b, "oferta")
	if _, b := c.get("/api/ofertas/alertas"); strings.Contains(string(b), `"oferta_id"`) {
		t.Fatalf("antes de la boleta no hay alertas: %s", b)
	}

	// Cuando la IA lee la boleta.
	l := c.leerOK(fotoBoleta)
	if len(l.Lineas) != 3 || l.Restantes != 29 || l.YaCargada != nil {
		t.Fatalf("lectura = %+v; quiero 3 líneas, 29 restantes, sin ya_cargada", l)
	}
	// Nada cambió (RN-24): costos iguales, ninguna compra, la foto queda pendiente.
	if costo, real := c.costoDe(yerba); costo != 26_000 || !real {
		t.Errorf("yerba tras leer = costo %d real %v; la lectura no cambia nada", costo, real)
	}
	if _, b := c.get("/api/compras"); strings.TrimSpace(string(b)) != "[]" {
		t.Errorf("compras tras leer = %s; quiero []", b)
	}
	if _, err := os.Stat(filepath.Join(c.dir, "boletas", "pendientes", l.Token+".jpg")); err != nil {
		t.Errorf("falta la foto pendiente: %v", err)
	}
	// La yerba viene por pack x12; los fideos suben 15 %; el jamón tiene confianza baja (CP-17).
	y, f, j := l.Lineas[0], l.Lineas[1], l.Lineas[2]
	if y.Producto == nil || y.Producto.ID != yerba || y.Propuesta == nil || y.Propuesta.Modo != "PACK" || y.Propuesta.UnidadesPorPack != 12 || y.Propuesta.Packs != 24 {
		t.Errorf("yerba = %+v", y)
	}
	if f.Producto == nil || f.Producto.ID != fideos || f.Revision == nil || !f.Revision.AlertaCosto || !f.Dudosa {
		t.Errorf("fideos = %+v; quiero alerta y dudosa por variación grande", f)
	}
	if f.Revision == nil || f.Revision.VariacionPB == nil || *f.Revision.VariacionPB != 1505 {
		t.Errorf("fideos revision = %+v; quiero variacion_pb 1505 (RF-72)", f.Revision)
	}
	if j.Producto == nil || j.Producto.ID != jamon || !j.Dudosa {
		t.Errorf("jamón = %+v; quiero dudosa por confianza baja", j)
	}

	// Cuando confirmo las líneas.
	s, b = c.confirmar("clave-boleta-1", l.Token, lineasConfirmar(t, l), nil)
	if s != http.StatusCreated {
		t.Fatalf("confirmar = %d %s", s, b)
	}
	var comp struct {
		ID          int64         `json:"id"`
		Origen      string        `json:"origen"`
		ArchivoPath *string       `json:"archivo_path"`
		Alertas     []revisionAPI `json:"alertas_costo"`
		AvisoFoto   *string       `json:"aviso_foto"`
	}
	if err := json.Unmarshal(b, &comp); err != nil {
		t.Fatal(err)
	}
	if comp.Origen != "BOLETA_IA" || comp.ArchivoPath == nil || *comp.ArchivoPath != "boletas/"+l.Token+".jpg" || comp.AvisoFoto != nil {
		t.Errorf("compra = %s", b)
	}
	// HU-12: costo real mayor que cero; el precio de venta no se toca.
	if costo, real := c.costoDe(yerba); costo != 26_667 || !real {
		t.Errorf("yerba = costo %d real %v; quiero 26667 real (redondeo del costo del pack)", costo, real)
	}
	if costo, _ := c.costoDe(fideos); costo != 115_050 {
		t.Errorf("fideos = costo %d; quiero 115050", costo)
	}
	var alertaFideos, margenYerba bool
	for _, a := range comp.Alertas {
		switch a.ProductoID {
		case fideos:
			alertaFideos = a.AlertaCosto && a.SubaPB != nil && *a.SubaPB == 1505 && a.VariacionPB != nil && *a.VariacionPB == 1505 && a.PrecioSugerido != nil
		case yerba:
			margenYerba = a.MargenBajo && !a.AlertaCosto
		}
	}
	if !alertaFideos || !margenYerba {
		t.Errorf("alertas = %+v; quiero la suba de los fideos y el margen bajo de la yerba (HU-12)", comp.Alertas)
	}
	if _, err := os.Stat(filepath.Join(c.dir, "boletas", l.Token+".jpg")); err != nil {
		t.Errorf("la foto no se archivó: %v", err)
	}

	// CP-60: la oferta quedó bajo el piso con el costo nuevo.
	if s, b := c.get("/api/ofertas/alertas"); s != http.StatusOK || !strings.Contains(string(b), `"oferta_id":`+strconv.FormatInt(ofertaID, 10)) {
		t.Errorf("GET /api/ofertas/alertas = %d %s; quiero la oferta %d bajo el piso", s, b, ofertaID)
	}

	// La misma clave devuelve 200 con la misma compra y sin alertas.
	s, b = c.confirmar("clave-boleta-1", l.Token, lineasConfirmar(t, l), nil)
	var rep struct {
		ID      int64         `json:"id"`
		Alertas []revisionAPI `json:"alertas_costo"`
	}
	if err := json.Unmarshal(b, &rep); err != nil || s != http.StatusOK || rep.ID != comp.ID || len(rep.Alertas) != 0 {
		t.Errorf("repetición = %d %s", s, b)
	}
	// Otra clave con el mismo token: 409.
	if s, b := c.confirmar("clave-boleta-2", l.Token, lineasConfirmar(t, l), nil); s != http.StatusConflict || codigoDe(b) != "boleta_ya_cargada" {
		t.Errorf("mismo token otra clave = %d %s; quiero 409 boleta_ya_cargada", s, b)
	}

	// La misma foto otra vez: ya_cargada y, sin aceptar, boleta_repetida.
	l2 := c.leerOK(fotoBoleta)
	if l2.YaCargada == nil || l2.YaCargada.CompraID != comp.ID {
		t.Fatalf("ya_cargada = %+v; quiero la compra %d", l2.YaCargada, comp.ID)
	}
	if s, b := c.confirmar("clave-boleta-3", l2.Token, lineasConfirmar(t, l2), nil); s != http.StatusConflict || codigoDe(b) != "boleta_repetida" {
		t.Errorf("misma foto sin aceptar = %d %s; quiero 409 boleta_repetida", s, b)
	}
	if s, b := c.confirmar("clave-boleta-3", l2.Token, lineasConfirmar(t, l2), map[string]any{"aceptar_boleta_repetida": true}); s != http.StatusCreated {
		t.Errorf("misma foto aceptando = %d %s; quiero 201", s, b)
	}

	// revisar-costos (vista previa): solo lectura.
	s, b = c.post("/api/compras/revisar-costos", map[string]any{"lineas": []map[string]any{{"producto_id": fideos, "costo_unitario_centavos": 200_000}}})
	if s != http.StatusOK || !strings.Contains(string(b), `"variacion_grande":true`) {
		t.Errorf("revisar-costos = %d %s", s, b)
	}
	if costo, _ := c.costoDe(fideos); costo != 115_050 {
		t.Errorf("revisar-costos cambió el costo: %d", costo)
	}
}

// Errores del contrato (códigos y mensajes) de leer y confirmar.
func TestAPIBoleta_Errores(t *testing.T) {
	c := arrancarBoleta(t, "")
	yerba := c.producto("Yerba Playadito 1 kg", "NORMAL", 450_000, 100_000, "7790387000013", 0)

	esperar := func(nombre string, s int, b []byte, estado int, codigo, mensaje string) {
		t.Helper()
		var e struct {
			Error struct{ Codigo, Mensaje string } `json:"error"`
		}
		_ = json.Unmarshal(b, &e)
		if s != estado || e.Error.Codigo != codigo || (mensaje != "" && e.Error.Mensaje != mensaje) {
			t.Errorf("%s = %d %s; quiero %d %s %q", nombre, s, b, estado, codigo, mensaje)
		}
	}

	// Sin clave de la IA.
	s, b := c.leer(fotoBoleta, c.provID())
	esperar("sin clave", s, b, http.StatusConflict, "ia_sin_clave", "Falta cargar la clave de la IA.")
	c.cargarClaveIA()

	s, b = c.leer(fotoBoleta, "")
	esperar("sin proveedor", s, b, http.StatusBadRequest, "datos_invalidos", "Elegí el proveedor.")
	s, b = c.leer(fotoBoleta, "9999")
	esperar("proveedor inexistente", s, b, http.StatusBadRequest, "datos_invalidos", "Ese proveedor no existe.")
	s, b = c.leer([]byte("%PDF-1.4 no es una foto"), c.provID())
	esperar("pdf", s, b, http.StatusBadRequest, "boleta_invalida", "Esa imagen no se puede leer. Subí una foto JPG o PNG.")
	s, b = c.leer(append(append([]byte(nil), fotoBoleta...), make([]byte, 10<<20)...), c.provID())
	esperar("foto grande", s, b, http.StatusRequestEntityTooLarge, "boleta_muy_grande", "La foto es muy pesada (hasta 10 MB).")

	// Proveedor de baja.
	s, b = c.post("/api/proveedores", map[string]any{"nombre": "Cerrada SA", "cuit": nil, "telefono": nil, "contacto": nil, "dias_visita": nil, "notas": nil})
	if s != http.StatusCreated {
		t.Fatalf("alta de proveedor = %d %s", s, b)
	}
	baja := idDe(t, b, "")
	if s, b := c.post("/api/proveedores/"+strconv.FormatInt(baja, 10)+"/baja", map[string]any{}); s != http.StatusOK && s != http.StatusNoContent {
		t.Fatalf("baja de proveedor = %d %s", s, b)
	}
	s, b = c.leer(fotoBoleta, strconv.FormatInt(baja, 10))
	esperar("proveedor de baja", s, b, http.StatusConflict, "padre_inactivo", "El proveedor está dado de baja.")

	// Confirmar.
	l := c.leerOK(fotoBoleta)
	linea := map[string]any{"producto_id": yerba, "modo": "UNIDAD", "cantidad_milesimas": 1000, "costo_unitario_centavos": 100_000,
		"packs": 0, "unidades_por_pack": 0, "costo_pack_centavos": 0}
	s, b = c.confirmar("k", "00000000-0000-4000-8000-000000000000", []any{linea}, nil)
	esperar("token inexistente", s, b, http.StatusNotFound, "boleta_no_existe", "Esa boleta no existe. Leela de nuevo.")
	s, b = c.confirmar("k", l.Token, []any{linea, linea}, nil)
	esperar("producto dos veces", s, b, http.StatusBadRequest, "datos_invalidos", "Ese producto está dos veces. Sumá las cantidades en una línea.")

	// 24 horas: otra lectura purga la foto vieja y confirmar da 410.
	viejo := time.Now().Add(-25 * time.Hour)
	if err := os.Chtimes(filepath.Join(c.dir, "boletas", "pendientes", l.Token+".jpg"), viejo, viejo); err != nil {
		t.Fatal(err)
	}
	c.leerOK(otraFotoBoleta(1))
	s, b = c.confirmar("k", l.Token, []any{linea}, nil)
	esperar("foto vencida", s, b, http.StatusGone, "boleta_vencida", "Pasaron más de 24 horas desde que leíste la boleta. Leela de nuevo.")
	if _, err := os.Stat(filepath.Join(c.dir, "boletas", "pendientes", l.Token+".jpg")); err == nil {
		t.Error("la foto vieja tenía que purgarse")
	}
}

// RN-24 dec. 18: el tope diario sale como 429 y sin llamar a la IA.
func TestAPIBoleta_TopeDeLecturas(t *testing.T) {
	c := arrancarBoleta(t, `{"modelo":"gemini-3.5-flash-lite","endpoint":"https://generativelanguage.googleapis.com/v1beta/interactions","api_revision":"2026-05-20","lote":50,"timeout_segundos":60,"max_output_tokens":8192,"boleta_lecturas_por_dia":1}`)
	c.cargarClaveIA()
	if l := c.leerOK(fotoBoleta); l.Restantes != 0 {
		t.Errorf("restantes = %d; quiero 0", l.Restantes)
	}
	s, b := c.leer(otraFotoBoleta(2), c.provID())
	if s != http.StatusTooManyRequests || codigoDe(b) != "tope_lecturas" || !strings.Contains(string(b), "Llegaste al tope de lecturas de hoy. Cargá la compra a mano.") {
		t.Errorf("segunda lectura = %d %s; quiero 429 tope_lecturas", s, b)
	}
}

// RN-24 RF-26: leer, confirmar y revisar costos son del Dueño; el Cajero recibe 403 sin_permiso.
func TestAPIBoleta_Cajero403(t *testing.T) {
	c := arrancarBoleta(t, "")
	c.cargarClaveIA()
	c.cajeroEnCaja()
	s, _, b := c.pedirBinario("POST", "/api/compras/boleta/leer?proveedor_id="+c.provID(), fotoBoleta)
	if s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Cajero leer = %d %s; quiero 403 sin_permiso", s, b)
	}
	for _, ruta := range []string{"/api/compras/boleta/confirmar", "/api/compras/revisar-costos"} {
		if s, b := c.post(ruta, map[string]any{}); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
			t.Errorf("Cajero %s = %d %s; quiero 403 sin_permiso", ruta, s, b)
		}
	}
}

// pedidoEnviado arma y envía un pedido al proveedor con un renglón de 12 unidades; devuelve su id.
func (c cajaBoleta) pedidoEnviado(prov, producto int64, enviar bool) int64 {
	c.t.Helper()
	s, b := c.post("/api/pedidos", map[string]any{"proveedor_id": prov, "incluye_costos": false, "items": []map[string]any{
		{"producto_id": producto, "cantidad_milesimas": 12000, "unidades_por_pack": 1, "cantidad_sugerida_milesimas": nil}}})
	if s != http.StatusCreated {
		c.t.Fatalf("POST /api/pedidos = %d %s", s, b)
	}
	pid := idDe(c.t, b, "")
	if enviar {
		if s, b := c.post("/api/pedidos/"+strconv.FormatInt(pid, 10)+"/enviar", map[string]any{}); s != http.StatusOK {
			c.t.Fatalf("enviar pedido = %d %s", s, b)
		}
	}
	return pid
}

// HU-14 @PC-6 «Faltantes al recibir la compra», RF-90, RF-41 (T-PC6-03): la compra de boleta se vincula
// a un pedido ENVIADO del proveedor; la clave se busca antes de validar el pedido.
func TestBoletaConfirmada_ConPedido_RF90(t *testing.T) {
	c := arrancarBoleta(t, "")
	c.cargarClaveIA()
	yerba := c.producto("Yerba Playadito 1 kg", "NORMAL", 30_000, 26_000, "7790387000013", 0)
	c.producto("Fideos Matarazzo 500 g", "NORMAL", 200_000, 100_000, "", 0)
	c.producto("Jamón cocido", "PESABLE", 1_200_000, 800_000, "", 101)
	pid := strconv.FormatInt

	s, b := c.post("/api/proveedores", map[string]any{"nombre": "Norte SA", "cuit": nil, "telefono": nil, "contacto": nil, "dias_visita": nil, "notas": nil})
	if s != http.StatusCreated {
		t.Fatalf("alta de proveedor = %d %s", s, b)
	}
	norte := idDe(t, b, "")
	pEnv := c.pedidoEnviado(c.prov, yerba, true)
	pOtro := c.pedidoEnviado(c.prov, yerba, true)
	pBorr := c.pedidoEnviado(c.prov, yerba, false)
	pNorte := c.pedidoEnviado(norte, yerba, true)
	pAnul := c.pedidoEnviado(c.prov, yerba, true)
	if s, b := c.post("/api/pedidos/"+pid(pAnul, 10)+"/anular", map[string]any{}); s != http.StatusOK {
		t.Fatalf("anular pedido = %d %s", s, b)
	}

	l := c.leerOK(fotoBoleta)
	lineas := lineasConfirmar(t, l)
	for _, e := range []struct {
		pedido int64
		estado int
		codigo string
	}{
		{9999, http.StatusBadRequest, "datos_invalidos"},
		{pBorr, http.StatusConflict, "pedido_no_enviado"},
		{pNorte, http.StatusConflict, "pedido_otro_proveedor"},
		{pAnul, http.StatusConflict, "pedido_cerrado"},
	} {
		if s, b := c.confirmar("e-"+pid(e.pedido, 10), l.Token, lineas, map[string]any{"pedido_id": e.pedido}); s != e.estado || codigoDe(b) != e.codigo {
			t.Errorf("confirmar con pedido %d = %d %s; quiero %d %s", e.pedido, s, b, e.estado, e.codigo)
		}
	}
	if _, b := c.get("/api/compras"); strings.TrimSpace(string(b)) != "[]" {
		t.Fatalf("los rechazos dejaron compras: %s", b)
	}

	// Con un pedido ENVIADO del proveedor: 201 y el vínculo en la compra.
	s, b = c.confirmar("clave-pedido", l.Token, lineas, map[string]any{"pedido_id": pEnv})
	if s != http.StatusCreated {
		t.Fatalf("confirmar con pedido = %d %s", s, b)
	}
	var comp struct {
		ID       int64  `json:"id"`
		Origen   string `json:"origen"`
		PedidoID *int64 `json:"pedido_id"`
	}
	if err := json.Unmarshal(b, &comp); err != nil || comp.Origen != "BOLETA_IA" || comp.PedidoID == nil || *comp.PedidoID != pEnv {
		t.Fatalf("compra = %s; quiero BOLETA_IA con pedido_id %d (%v)", b, pEnv, err)
	}
	if _, b := c.get("/api/pedidos/" + pid(pEnv, 10) + "/comparacion"); !strings.Contains(string(b), `"origen":"BOLETA_IA"`) ||
		!strings.Contains(string(b), `"id":`+pid(comp.ID, 10)) {
		t.Errorf("la comparación no trae la compra de boleta: %s", b)
	}

	// Idempotencia: con el pedido ya cerrado, la misma clave y el mismo pedido devuelven 200 con la primera.
	if s, b := c.post("/api/pedidos/"+pid(pEnv, 10)+"/recibido", map[string]any{}); s != http.StatusOK {
		t.Fatalf("recibido = %d %s", s, b)
	}
	s, b = c.confirmar("clave-pedido", l.Token, lineas, map[string]any{"pedido_id": pEnv})
	var rep struct {
		ID       int64  `json:"id"`
		PedidoID *int64 `json:"pedido_id"`
	}
	if err := json.Unmarshal(b, &rep); err != nil || s != http.StatusOK || rep.ID != comp.ID || rep.PedidoID == nil || *rep.PedidoID != pEnv {
		t.Errorf("repetición con el pedido cerrado = %d %s; quiero 200 con la compra %d", s, b, comp.ID)
	}
	// La misma clave con otro pedido (o sin pedido): 409 solicitud_repetida.
	for _, otro := range []any{pOtro, nil} {
		if s, b := c.confirmar("clave-pedido", l.Token, lineas, map[string]any{"pedido_id": otro}); s != http.StatusConflict || codigoDe(b) != "solicitud_repetida" {
			t.Errorf("misma clave con pedido %v = %d %s; quiero 409 solicitud_repetida", otro, s, b)
		}
	}
}

// RF-72: forma exacta de la lectura; la copia el fixture de Vitest de la tanda 1.
func TestAPIBoleta_FormaDeClaves_RF72(t *testing.T) {
	c := arrancarBoleta(t, "")
	c.cargarClaveIA()
	c.producto("Fideos Matarazzo 500 g", "NORMAL", 200_000, 100_000, "", 0)
	s, b := c.leer(fotoBoleta, c.provID())
	if s != http.StatusOK {
		t.Fatalf("leer = %d %s", s, b)
	}
	var l struct {
		Lineas []map[string]json.RawMessage `json:"lineas"`
	}
	if err := json.Unmarshal(b, &l); err != nil {
		t.Fatal(err)
	}
	claves := func(m map[string]json.RawMessage) string {
		var ks []string
		for k := range m {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		return strings.Join(ks, ",")
	}
	const quieroLinea = "candidatos,cantidad_milesimas,cantidad_texto,codigo,confianza,descripcion,dudosa,indice,motivos,pack_texto,precio_costo_centavos,precio_texto,producto,propuesta,revision,tildable,unidad_pack"
	const quieroRevision = "alerta_costo,costo_anterior_centavos,costo_nuevo_centavos,factor_sospechoso,margen_actual_pb,margen_bajo,margen_objetivo_pb,precio_sugerido_centavos,precio_vigente_centavos,producto_id,suba_pb,variacion_grande,variacion_pb"
	var rev map[string]json.RawMessage
	for _, ln := range l.Lineas {
		if got := claves(ln); got != quieroLinea {
			t.Errorf("claves de la línea = %s; quiero %s", got, quieroLinea)
		}
		if r := ln["revision"]; string(r) != "null" && rev == nil {
			_ = json.Unmarshal(r, &rev)
		}
	}
	if rev == nil {
		t.Fatal("ninguna línea trae revision")
	}
	if got := claves(rev); got != quieroRevision {
		t.Errorf("claves de la revision = %s; quiero %s", got, quieroRevision)
	}
}

// RF-43 RF-65 RF-41: la compra de una boleta también recuerda su pago; «Queda a pagar» anota el pago
// pendiente en la agenda una sola vez, aunque se repita la confirmación con la misma clave.
func TestBoletaConfirmada_ConPago_RF43(t *testing.T) {
	c := arrancarBoleta(t, "")
	c.cargarClaveIA()
	c.producto("Yerba Playadito 1 kg", "NORMAL", 30_000, 26_000, "7790387000013", 0)
	c.producto("Fideos Matarazzo 500 g", "NORMAL", 200_000, 100_000, "", 0)
	c.producto("Jamón cocido", "PESABLE", 1_200_000, 800_000, "", 101)
	l := c.leerOK(fotoBoleta)
	lineas := lineasConfirmar(t, l)

	vence := time.Now().AddDate(0, 0, 15).Format(time.DateOnly)
	if s, b := c.confirmar("pg-0", l.Token, lineas, map[string]any{"pago": map[string]any{"estado": "PENDIENTE"}}); s != http.StatusBadRequest || codigoDe(b) != "datos_invalidos" {
		t.Fatalf("PENDIENTE sin vence = %d %s; quiero 400 datos_invalidos", s, b)
	}
	if _, b := c.get("/api/compras"); strings.TrimSpace(string(b)) != "[]" {
		t.Fatalf("el rechazo dejó compras: %s", b)
	}
	s, b := c.confirmar("pg-1", l.Token, lineas, map[string]any{"pago": map[string]any{"estado": "PENDIENTE", "vence": vence}})
	if s != http.StatusCreated {
		t.Fatalf("confirmar con pago = %d %s", s, b)
	}
	var comp struct {
		ID   int64 `json:"id"`
		Pago *struct {
			Estado string  `json:"estado"`
			Vence  *string `json:"vence"`
		} `json:"pago"`
	}
	if err := json.Unmarshal(b, &comp); err != nil || comp.Pago == nil || comp.Pago.Estado != "PENDIENTE" || comp.Pago.Vence == nil || *comp.Pago.Vence != vence {
		t.Fatalf("compra confirmada = %s (%v)", b, err)
	}
	if s, b2 := c.confirmar("pg-1", l.Token, lineas, map[string]any{"pago": map[string]any{"estado": "PENDIENTE", "vence": vence}}); s != http.StatusOK {
		t.Fatalf("repetir la confirmación = %d %s; quiero 200", s, b2)
	}
	_, lista := c.get("/api/pagos-pendientes")
	var pagos []struct {
		Concepto string `json:"concepto"`
		Vence    string `json:"vence"`
	}
	if err := json.Unmarshal(lista, &pagos); err != nil || len(pagos) != 1 || pagos[0].Vence != vence || !strings.HasPrefix(pagos[0].Concepto, "Compra del 15/01") {
		t.Errorf("agenda = %s; quiero un solo pago «Compra del 15/01…» que vence el %s", lista, vence)
	}
	_, det := c.get("/api/compras/" + strconv.FormatInt(comp.ID, 10))
	if !strings.Contains(string(det), `"pago":{"estado":"PENDIENTE","vence":"`+vence+`"}`) {
		t.Errorf("detalle de la compra = %s", det)
	}
}
