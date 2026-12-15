// RF-14 RF-84 RN-18 RN-25 RN-21 CP-26 CP-58 CP-59 CP-61 @PC-5 HU-11 T-PC5-01 (tanda 2b): ofertas en caja por HTTP
// contra el servidor real (run), con adaptadores falsos y sin red. El reloj del proceso es el real: las vigencias se
// arman alrededor de time.Now() (ayer a +10 días).
//
// API de producción que dev-backend tiene que crear/cablear (cmd/server/main.go, pos/adaptadores/http):
//
//	svcPOS.ConOfertas(posofertas.Nuevo(svcOfertas)) (y las rutas del ABM ya montadas en la tanda 2a), más tres rutas de caja
//	(bajo sesion.Exigir + ProtegerOrigen + turno abierto, permitidas al Cajero en shared/permisos.Permitidas):
//	  GET  /api/caja/ofertas/aviso            → 200 {"aviso": null | {oferta_id, titulo, texto, descuento_centavos, ya_mostrado,
//	                                               complemento:{producto_id, nombre, tipo, plu|null, cantidad_milesimas}}}
//	  POST /api/caja/ofertas/aviso/mostrado   {oferta_id} → 200 {"aviso_id"} (idempotente); 404 sin_ticket «No hay un ticket abierto.»;
//	                                               409 aviso_no_corresponde «Ese aviso ya no corresponde.»
//	  POST /api/caja/ofertas/aviso/aceptado   {oferta_id} → 200 {"aviso_id"} (mismo aviso; crea el «mostrado» si faltaba)
//	  Supr de un AJUSTE de oferta → 400 datos_invalidos «El descuento de la oferta se quita solo: sacá el producto que lo da.»
//	TestPermisos_TodosLosPatronesClasificados (ya existe) queda verde cuando esas tres rutas estén registradas.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/pdf"
	"pos/backend/internal/shared/pdf/pdfprueba"
)

const formatoFecha = "2006-01-02T15:04:05.000Z"

type cajaOfertas struct {
	cajaOperador
	e ejecucion
}

func arrancarOfertas(t *testing.T) cajaOfertas {
	t.Helper()
	env, dir := envBase(t)
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := cajaOfertas{e: e, cajaOperador: cajaOperador{
		clienteAPI: clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 10 * time.Second}, cookie: sembrarSesion(t, dir)},
		origin:     map[string]string{"Origin": "http://" + e.addr},
		dir:        dir,
	}}
	if s, b := c.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		t.Fatalf("apertura de turno = %d %s", s, b)
	}
	return c
}

func (c cajaOfertas) get(ruta string) (int, []byte) {
	c.t.Helper()
	return c.pedir("GET", ruta, nil, nil)
}

func idDe(t *testing.T, b []byte, clave string) int64 {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s: %v", b, err)
	}
	var cuerpo struct {
		ID      int64 `json:"id"`
		AvisoID int64 `json:"aviso_id"`
	}
	if clave != "" {
		if err := json.Unmarshal(m[clave], &cuerpo); err != nil {
			t.Fatalf("%q en %s: %v", clave, b, err)
		}
	} else if err := json.Unmarshal(b, &cuerpo); err != nil {
		t.Fatal(err)
	}
	if cuerpo.ID <= 0 {
		cuerpo.ID = cuerpo.AvisoID
	}
	if cuerpo.ID <= 0 {
		t.Fatalf("sin id en %s", b)
	}
	return cuerpo.ID
}

// producto crea un producto por la API con su código; devuelve su id. Pesable: plu y precio por kg.
func (c cajaOfertas) producto(nombre, tipo string, precio, costo int64, codigo string, plu int) int64 {
	c.t.Helper()
	s, b := c.get("/api/categorias")
	if s != http.StatusOK {
		c.t.Fatalf("GET /api/categorias = %d %s", s, b)
	}
	var cats []struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	}
	if err := json.Unmarshal(b, &cats); err != nil {
		c.t.Fatal(err)
	}
	var cat int64
	for _, k := range cats {
		if k.Nombre == "General" {
			cat = k.ID
		}
	}
	cuerpo := map[string]any{"referencia": nil, "nombre": nombre, "marca": nil, "categoria_id": cat, "proveedor_id": nil, "tipo": tipo,
		"codigo_generico": nil, "plu": nil, "costo_centavos": costo, "precio_venta_centavos": precio, "precio_kg_centavos": nil,
		"margen_estimado_pb": nil}
	if tipo == "PESABLE" {
		cuerpo["plu"], cuerpo["precio_venta_centavos"], cuerpo["precio_kg_centavos"] = plu, nil, precio
	}
	s, b = c.post("/api/productos", cuerpo)
	if s != http.StatusCreated {
		c.t.Fatalf("POST /api/productos %s = %d %s", nombre, s, b)
	}
	id := idDe(c.t, b, "")
	if codigo != "" {
		if s, b := c.post(fmt.Sprintf("/api/productos/%d/codigos", id), map[string]any{"codigo": codigo, "unidades_por_pack": 1, "precio_pack_centavos": nil}); s != http.StatusCreated {
			c.t.Fatalf("código de %s = %d %s", nombre, s, b)
		}
	}
	return id
}

type itemOf struct {
	Producto int64
	Cant     int64
	Rol      string
}

// oferta arma el cuerpo de POST /api/ofertas, vigente ahora.
func ofertaBody(titulo, tipo string, items []itemOf, extra map[string]any) map[string]any {
	its := make([]map[string]any, 0, len(items))
	for _, it := range items {
		its = append(its, map[string]any{"producto_id": it.Producto, "cantidad_milesimas": it.Cant, "rol": it.Rol})
	}
	m := map[string]any{"titulo": titulo, "tipo": tipo, "items": its,
		"vigencia_desde": time.Now().UTC().Add(-24 * time.Hour).Format(formatoFecha),
		"vigencia_hasta": time.Now().UTC().Add(10 * 24 * time.Hour).Format(formatoFecha)}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

type ventaHTTP struct {
	ID                 int64 `json:"id"`
	TotalFinalCentavos int64 `json:"total_final_centavos"`
	Items              []struct {
		ID              int64  `json:"id"`
		Tipo            string `json:"tipo"`
		Descripcion     string `json:"descripcion"`
		OfertaID        *int64 `json:"oferta_id"`
		ItemAjustadoID  *int64 `json:"item_ajustado_id"`
		ImporteCentavos int64  `json:"importe_centavos"`
		Cantidad        int64  `json:"cantidad_milesimas"`
	} `json:"items"`
}

func ventaDe(t *testing.T, b []byte) ventaHTTP {
	t.Helper()
	var r struct {
		Venta ventaHTTP `json:"venta"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.Venta.ID == 0 {
		t.Fatalf("respuesta de venta = %s (%v)", b, err)
	}
	return r.Venta
}

func (c cajaOfertas) escanear(codigo string, mult int) ventaHTTP {
	c.t.Helper()
	s, b := c.post("/api/caja/ticket/escanear", map[string]any{"codigo": codigo, "origen": "lector", "multiplicador": mult})
	if s != http.StatusOK {
		c.t.Fatalf("escanear %s = %d %s", codigo, s, b)
	}
	return ventaDe(c.t, b)
}

// CP-26 @PC-5 HU-11 («La oferta se aplica en caja»): 2 yogures con la oferta a $3.500 → el ticket marca $3.500 y la
// venta confirmada queda asociada a la oferta (item_venta.oferta_id).
func TestEscenarioOfertaSeAplicaEnCaja(t *testing.T) {
	c := arrancarOfertas(t)
	yogur := c.producto("Tregar Yogur Bebible 900ml", "NORMAL", 190_000, 110_000, "7795200000011", 0)
	s, b := c.post("/api/ofertas", ofertaBody("2 Yogures a $3.500", "CANTIDAD", []itemOf{{yogur, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 350_000, "cantidad_minima": 2}))
	if s != http.StatusCreated {
		t.Fatalf("POST /api/ofertas = %d %s", s, b)
	}
	ofertaID := idDe(t, b, "oferta")

	if v := c.escanear("7795200000011", 1); v.TotalFinalCentavos != 190_000 {
		t.Fatalf("1 yogur = %d; quiero 190000", v.TotalFinalCentavos)
	}
	v := c.escanear("7795200000011", 1)
	if v.TotalFinalCentavos != 350_000 {
		t.Fatalf("2 yogures = %d; quiero 350000 ($3.500, no $3.800)", v.TotalFinalCentavos)
	}
	var ajustes, lineasConOferta int
	for _, it := range v.Items {
		if it.OfertaID == nil || *it.OfertaID != ofertaID || it.Cantidad == 0 {
			continue
		}
		if it.Tipo == "AJUSTE" && it.ImporteCentavos == -30_000 && it.ItemAjustadoID != nil {
			ajustes++
		} else if it.Tipo != "AJUSTE" {
			lineasConOferta++
		}
	}
	if ajustes != 1 || lineasConOferta != 1 {
		t.Fatalf("items = %+v; quiero la línea con oferta_id y un AJUSTE de -$300 de la oferta", v.Items)
	}

	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 350_000, "efectivo_recibido_centavos": 350_000}}}); s != http.StatusOK {
		t.Fatalf("cobrar = %d %s", s, b)
	}
	apagar(t, c.e)
	base := abrirBase(t, c.dir)
	var estado string
	var total int64
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT estado, total_final_centavos FROM venta WHERE id = ?", v.ID).Scan(&estado, &total); err != nil {
		t.Fatal(err)
	}
	if estado != "Confirmada" || total != 350_000 {
		t.Errorf("venta = %s por %d; quiero Confirmada por 350000", estado, total)
	}
	var n int
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM item_venta WHERE venta_id = ? AND oferta_id = ?", v.ID, ofertaID).Scan(&n); err != nil || n != 2 {
		t.Errorf("ítems de la venta con oferta_id = %d (%v); quiero 2 (línea + ajuste)", n, err)
	}
}

type avisoHTTP struct {
	Aviso *struct {
		OfertaID          int64  `json:"oferta_id"`
		Titulo            string `json:"titulo"`
		DescuentoCentavos int64  `json:"descuento_centavos"`
		YaMostrado        bool   `json:"ya_mostrado"`
		Complemento       struct {
			ProductoID        int64  `json:"producto_id"`
			Tipo              string `json:"tipo"`
			PLU               *int64 `json:"plu"`
			CantidadMilesimas int64  `json:"cantidad_milesimas"`
		} `json:"complemento"`
	} `json:"aviso"`
}

func (c cajaOfertas) aviso() avisoHTTP {
	c.t.Helper()
	s, b := c.get("/api/caja/ofertas/aviso")
	if s != http.StatusOK {
		c.t.Fatalf("GET aviso = %d %s", s, b)
	}
	var a avisoHTTP
	if err := json.Unmarshal(b, &a); err != nil {
		c.t.Fatalf("aviso = %s (%v)", b, err)
	}
	return a
}

// RF-84 RN-25 RN-18 CP-59 @PC-5 HU-11 («Venta cruzada con piso de margen»): 4 hamburguesas y pan → aviso del cheddar
// (una sola vez, «mostrado» y «aceptado» registrados); 100 g de cheddar → ajuste de -$300 de la oferta, con el margen
// del conjunto sobre el 15 %. Quitar un disparador quita el descuento; el ajuste no se suprime a mano.
func TestEscenarioCruzadaConPiso(t *testing.T) {
	c := arrancarOfertas(t)
	hamb := c.producto("Hamburguesa", "NORMAL", 170_000, 120_000, "7795200000028", 0)
	pan := c.producto("Pan", "NORMAL", 102_000, 80_000, "7795200000035", 0)
	cheddar := c.producto("Cheddar", "PESABLE", 1_200_000, 800_000, "", 101) // $12.000/kg, costo $8.000/kg
	s, b := c.post("/api/ofertas", ofertaBody("Hamburguesa + pan: 100 g de cheddar con $300 menos", "CRUZADA",
		[]itemOf{{hamb, 4000, "DISPARADOR"}, {pan, 1000, "DISPARADOR"}, {cheddar, 100, "COMPLEMENTO"}},
		map[string]any{"descuento_centavos": 30_000}))
	if s != http.StatusCreated {
		t.Fatalf("POST /api/ofertas cruzada = %d %s", s, b)
	}
	ofertaID := idDe(t, b, "oferta")

	// Sin ticket y con el disparador incompleto no hay aviso; sin ticket, «mostrado» es 404.
	if a := c.aviso(); a.Aviso != nil {
		t.Fatalf("aviso sin ticket = %+v; quiero null", a.Aviso)
	}
	if s, b := c.post("/api/caja/ofertas/aviso/mostrado", map[string]any{"oferta_id": ofertaID}); s != http.StatusNotFound || codigoDe(b) != "sin_ticket" {
		t.Fatalf("mostrado sin ticket = %d %s; quiero 404 sin_ticket", s, b)
	}
	c.escanear("7795200000028", 3)
	if a := c.aviso(); a.Aviso != nil {
		t.Fatalf("aviso con 3 hamburguesas y sin pan = %+v; quiero null", a.Aviso)
	}
	c.escanear("7795200000028", 1)
	c.escanear("7795200000035", 1)

	a := c.aviso()
	if a.Aviso == nil || a.Aviso.OfertaID != ofertaID || a.Aviso.DescuentoCentavos != 30_000 || a.Aviso.YaMostrado ||
		a.Aviso.Complemento.ProductoID != cheddar || a.Aviso.Complemento.Tipo != "PESABLE" || a.Aviso.Complemento.CantidadMilesimas != 100 ||
		a.Aviso.Complemento.PLU == nil || *a.Aviso.Complemento.PLU != 101 {
		t.Fatalf("aviso = %+v; quiero la oferta, $300 de descuento y 100 g de cheddar (PLU 101) sin mostrar", a.Aviso)
	}
	s, b = c.post("/api/caja/ofertas/aviso/mostrado", map[string]any{"oferta_id": ofertaID})
	if s != http.StatusOK {
		t.Fatalf("mostrado = %d %s", s, b)
	}
	avisoID := idDe(t, b, "")
	if a := c.aviso(); a.Aviso == nil || !a.Aviso.YaMostrado {
		t.Fatalf("aviso tras mostrado = %+v; quiero ya_mostrado", a.Aviso)
	}
	for _, ruta := range []string{"mostrado", "aceptado"} { // idempotente, y «aceptado» es la misma fila
		s, b = c.post("/api/caja/ofertas/aviso/"+ruta, map[string]any{"oferta_id": ofertaID})
		if s != http.StatusOK || idDe(t, b, "") != avisoID {
			t.Fatalf("%s = %d %s; quiero 200 con aviso_id %d", ruta, s, b, avisoID)
		}
	}

	// «Agregar» → el cajero carga 100 g de cheddar.
	s, b = c.post("/api/caja/ticket/pesables", map[string]any{"producto_id": cheddar, "gramos_milesimas": 100})
	if s != http.StatusOK {
		t.Fatalf("pesables = %d %s", s, b)
	}
	v := ventaDe(t, b)
	const total = 4*170_000 + 102_000 + 120_000 - 30_000 // $8.720
	if v.TotalFinalCentavos != total {
		t.Fatalf("total = %d; quiero %d", v.TotalFinalCentavos, total)
	}
	var cheddarLinea, ajusteID int64
	for _, it := range v.Items {
		if it.Tipo == "PESABLE" {
			cheddarLinea = it.ID
		}
	}
	for _, it := range v.Items {
		if it.Tipo == "AJUSTE" && it.OfertaID != nil && *it.OfertaID == ofertaID && it.Cantidad > 0 {
			ajusteID = it.ID
			if it.ImporteCentavos != -30_000 || it.ItemAjustadoID == nil || *it.ItemAjustadoID != cheddarLinea {
				t.Fatalf("ajuste = %+v; quiero -$300 sobre la línea del cheddar", it)
			}
		}
	}
	if ajusteID == 0 {
		t.Fatalf("items = %+v; falta el ajuste de la oferta sobre el cheddar", v.Items)
	}
	// Margen del conjunto >= 15 % del costo: costo = 4 x $1.200 + $800 + 100 g x $8.000/kg.
	const costo = 4*120_000 + 80_000 + 80_000
	if margen := int64(total) - costo; margen*10_000 < costo*1_500 {
		t.Fatalf("margen $%d sobre costo $%d: bajo el piso del 15 %%", margen, costo)
	}

	// CP-59: el ajuste no se suprime a mano; quitar un disparador lo quita solo.
	s, b = c.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", ajusteID), nil)
	if s != http.StatusBadRequest || codigoDe(b) != "datos_invalidos" ||
		!strings.Contains(string(b), "El descuento de la oferta se quita solo: sacá el producto que lo da.") {
		t.Fatalf("supr del ajuste = %d %s; quiero 400 con el mensaje de la oferta", s, b)
	}
	var panLinea int64
	for _, it := range v.Items {
		if it.Descripcion == "Pan" {
			panLinea = it.ID
		}
	}
	s, b = c.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", panLinea), nil)
	if s != http.StatusOK {
		t.Fatalf("supr del pan = %d %s", s, b)
	}
	if v := ventaDe(t, b); v.TotalFinalCentavos != 4*170_000+120_000 {
		t.Fatalf("total sin el disparador = %d; quiero %d (sin descuento)", v.TotalFinalCentavos, 4*170_000+120_000)
	}

	apagar(t, c.e)
	base := abrirBase(t, c.dir)
	var n, aceptado int
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT count(*), COALESCE(MAX(aceptado), 0) FROM oferta_aviso WHERE oferta_id = ?", ofertaID).Scan(&n, &aceptado); err != nil || n != 1 || aceptado != 1 {
		t.Errorf("oferta_aviso = %d filas, aceptado %d (%v); quiero 1 fila aceptada", n, aceptado, err)
	}
}

// RN-21 T-PC4-02 @PC-5: el ABM de ofertas es del Dueño (Cajero: 403 sin_permiso) y el aviso de la caja es de los dos.
func TestPermisos_RutasOfertas(t *testing.T) {
	c := arrancarOfertas(t)
	c.cajeroEnCaja()
	for _, r := range []struct{ metodo, ruta string }{
		{"GET", "/api/ofertas"}, {"POST", "/api/ofertas"}, {"POST", "/api/ofertas/simular"}, {"GET", "/api/ofertas/alertas"},
		{"GET", "/api/ofertas/1"}, {"PUT", "/api/ofertas/1"}, {"POST", "/api/ofertas/1/activar"}, {"POST", "/api/ofertas/1/finalizar"},
	} {
		var cuerpo any
		if r.metodo != "GET" {
			cuerpo = map[string]any{}
		}
		if s, b := c.pedir(r.metodo, r.ruta, cuerpo, c.origin); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
			t.Errorf("Cajero %s %s = %d %s; quiero 403 sin_permiso", r.metodo, r.ruta, s, b)
		}
	}
	if s, b := c.get("/api/caja/ofertas/aviso"); s != http.StatusOK {
		t.Errorf("Cajero GET aviso = %d %s; quiero 200", s, b)
	}
	if s, b := c.post("/api/caja/ofertas/aviso/mostrado", map[string]any{"oferta_id": 1}); s == http.StatusForbidden {
		t.Errorf("Cajero POST aviso/mostrado = %d %s; no debe ser 403 (es una ruta de caja)", s, b)
	}
}

// ---- T-PC5-12 (tanda 4): combos sugeridos y resultado de ofertas por HTTP, de punta a punta ----
//
// API de producción que dev-backend tiene que crear/cablear (cmd/server/main.go, combos.go, ofertas/adaptadores/http, permisos):
//
//	GET  /api/ofertas/sugerencias            → 200 {"dias","desde","hasta","tickets_periodo","minimo_tickets","margen_minimo_pb","sugerencias":[S]}
//	POST /api/ofertas/sugerencias/aceptar    {"disparadores":[ids],"complemento_id"} → 201 {"oferta": …} (BORRADOR, SUGERIDA, CRUZADA)
//	GET  /api/ofertas/{id}/resultado         → 200 R (409 oferta_sin_resultado con un BORRADOR)
//	Las tres, vedadas al Cajero (403 sin_permiso). svcOfertas.ConVentas(ofventas.Nuevo(svcPOS), cfgCombos) después de crear svcPOS;
//	config/combos.json (cargarConfigCombos / decodificarConfigCombos, ver combos_test.go).

type sugerenciaHTTP struct {
	Titulo       string `json:"titulo"`
	Disparadores []struct {
		ProductoID int64 `json:"producto_id"`
	} `json:"disparadores"`
	Complemento struct {
		ProductoID int64 `json:"producto_id"`
	} `json:"complemento"`
	TicketsGrupo          int    `json:"tickets_grupo"`
	DescuentoMaximoSeguro int64  `json:"descuento_maximo_seguro_centavos"`
	DescuentoPropuesto    int64  `json:"descuento_propuesto_centavos"`
	Aceptable             bool   `json:"aceptable"`
	OfertaExistenteID     *int64 `json:"oferta_existente_id"`
	SolapaConOfertaID     *int64 `json:"solapa_con_oferta_id"`
}

func (c cajaOfertas) cobrarEfectivo(monto int64) {
	c.t.Helper()
	s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": monto, "efectivo_recibido_centavos": monto}}})
	if s != http.StatusOK {
		c.t.Fatalf("cobrar %d = %d %s", monto, s, b)
	}
}

// RF-85 a, RF-85 b, CP-61 @PC-5 HU-11 «Combo sugerido desde las ventas»: 5 ventas de hamburguesa + pan + cheddar por la caja →
// sugerencia → aceptar (BORRADOR sin efecto en la caja) → activar → vender con el descuento → resultado.
func TestCombos_PuntaAPunta(t *testing.T) {
	c := arrancarOfertas(t)
	hamb := c.producto("Hamburguesa", "NORMAL", 170_000, 120_000, "7795200000028", 0)
	pan := c.producto("Pan", "NORMAL", 102_000, 80_000, "7795200000035", 0)
	feta := c.producto("Cheddar feta", "NORMAL", 100_000, 60_000, "7795200000042", 0)
	for range 5 {
		for _, cod := range []string{"7795200000028", "7795200000035", "7795200000042"} {
			c.escanear(cod, 1)
		}
		c.cobrarEfectivo(372_000)
	}

	s, b := c.get("/api/ofertas/sugerencias")
	if s != http.StatusOK {
		t.Fatalf("GET sugerencias = %d %s", s, b)
	}
	var lista struct {
		Dias           int              `json:"dias"`
		TicketsPeriodo int              `json:"tickets_periodo"`
		MinimoTickets  int              `json:"minimo_tickets"`
		MargenMinimoPB int              `json:"margen_minimo_pb"`
		Sugerencias    []sugerenciaHTTP `json:"sugerencias"`
	}
	if err := json.Unmarshal(b, &lista); err != nil || lista.Dias != 90 || lista.TicketsPeriodo != 5 || lista.MinimoTickets != 5 || lista.MargenMinimoPB != 1500 {
		t.Fatalf("encabezado = %s (%v)", b, err)
	}
	var sug *sugerenciaHTTP
	for i, g := range lista.Sugerencias {
		if g.Titulo == "Hamburguesa + Pan → Cheddar feta" {
			sug = &lista.Sugerencias[i]
		}
	}
	if sug == nil || len(sug.Disparadores) != 2 || sug.Complemento.ProductoID != feta || sug.TicketsGrupo != 5 || !sug.Aceptable ||
		sug.DescuentoMaximoSeguro != 73_000 || sug.DescuentoPropuesto != 36_500 {
		t.Fatalf("sugerencia = %+v en %s", sug, b)
	}

	// Aceptar: un BORRADOR SUGERIDA/CRUZADA; el cliente no manda el descuento.
	cuerpo := map[string]any{"disparadores": []int64{hamb, pan}, "complemento_id": feta}
	s, b = c.post("/api/ofertas/sugerencias/aceptar", cuerpo)
	if s != http.StatusCreated {
		t.Fatalf("POST aceptar = %d %s", s, b)
	}
	var acept struct {
		Oferta struct {
			ID                int64  `json:"id"`
			Estado            string `json:"estado"`
			Origen            string `json:"origen"`
			Tipo              string `json:"tipo"`
			DescuentoCentavos int64  `json:"descuento_centavos"`
		} `json:"oferta"`
	}
	if err := json.Unmarshal(b, &acept); err != nil || acept.Oferta.Estado != "BORRADOR" || acept.Oferta.Origen != "SUGERIDA" ||
		acept.Oferta.Tipo != "CRUZADA" || acept.Oferta.DescuentoCentavos != 36_500 {
		t.Fatalf("oferta aceptada = %s (%v)", b, err)
	}
	id := acept.Oferta.ID
	if s, b = c.post("/api/ofertas/sugerencias/aceptar", cuerpo); s != http.StatusConflict || codigoDe(b) != "sugerencia_ya_aceptada" {
		t.Fatalf("segunda aceptación = %d %s; quiero 409 sugerencia_ya_aceptada", s, b)
	}
	if s, b = c.get(fmt.Sprintf("/api/ofertas/%d/resultado", id)); s != http.StatusConflict || codigoDe(b) != "oferta_sin_resultado" {
		t.Fatalf("resultado de un borrador = %d %s; quiero 409 oferta_sin_resultado", s, b)
	}

	// Un borrador no toca la caja: escanear H, P y C no genera ningún ajuste.
	c.escanear("7795200000028", 1)
	c.escanear("7795200000035", 1)
	v := c.escanear("7795200000042", 1)
	for _, it := range v.Items {
		if it.Tipo == "AJUSTE" {
			t.Fatalf("el borrador generó un ajuste: %+v", it)
		}
	}
	if v.TotalFinalCentavos != 372_000 {
		t.Fatalf("total con borrador = %d; quiero 372.000", v.TotalFinalCentavos)
	}
	if s, b = c.post("/api/caja/ticket/cancelar", map[string]any{"motivo": "Prueba de combo"}); s != http.StatusOK {
		t.Fatalf("cancelar = %d %s", s, b)
	}

	// Activar (cumple el piso: sin PIN) y vender con el descuento de $365.
	if s, b = c.post(fmt.Sprintf("/api/ofertas/%d/activar", id), nil); s != http.StatusOK {
		t.Fatalf("activar = %d %s", s, b)
	}
	c.escanear("7795200000028", 1)
	c.escanear("7795200000035", 1)
	v = c.escanear("7795200000042", 1)
	const total = 372_000 - 36_500
	if v.TotalFinalCentavos != total {
		t.Fatalf("total con la oferta = %d; quiero %d", v.TotalFinalCentavos, total)
	}
	c.cobrarEfectivo(total)

	s, b = c.get(fmt.Sprintf("/api/ofertas/%d/resultado", id))
	if s != http.StatusOK {
		t.Fatalf("GET resultado = %d %s", s, b)
	}
	var r struct {
		OfertaID        int64  `json:"oferta_id"`
		Estado          string `json:"estado"`
		Final           bool   `json:"final"`
		VentasAsociadas int    `json:"ventas_asociadas"`
		Oferta          struct {
			MontoCentavos    int64 `json:"monto_centavos"`
			GananciaCentavos int64 `json:"ganancia_centavos"`
		} `json:"oferta"`
		Conjunto struct {
			MontoCentavos           int64 `json:"monto_centavos"`
			CostoCentavos           int64 `json:"costo_centavos"`
			MargenRequeridoCentavos int64 `json:"margen_requerido_centavos"`
			CumplePiso              bool  `json:"cumple_piso"`
		} `json:"conjunto"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("resultado = %s (%v)", b, err)
	}
	// La oferta: el cheddar con $365 menos ($635, costo $600); el conjunto: los tres ($3.355, costo $2.600, requerido $390).
	if r.OfertaID != id || r.Estado != "ACTIVA" || r.Final || r.VentasAsociadas != 1 || r.Oferta.MontoCentavos != 63_500 || r.Oferta.GananciaCentavos != 3_500 ||
		r.Conjunto.MontoCentavos != total || r.Conjunto.CostoCentavos != 260_000 || r.Conjunto.MargenRequeridoCentavos != 39_000 || !r.Conjunto.CumplePiso {
		t.Fatalf("resultado = %s", b)
	}
}

// RN-21 @PC-5: combos sugeridos y resultado son del Dueño (Cajero: 403 sin_permiso).
func TestCombos_CajeroSinPermiso(t *testing.T) {
	c := arrancarOfertas(t)
	c.cajeroEnCaja()
	for _, r := range []struct{ metodo, ruta string }{
		{"GET", "/api/ofertas/sugerencias"}, {"POST", "/api/ofertas/sugerencias/aceptar"}, {"GET", "/api/ofertas/1/resultado"},
	} {
		var cuerpo any
		if r.metodo != "GET" {
			cuerpo = map[string]any{}
		}
		if s, b := c.pedir(r.metodo, r.ruta, cuerpo, c.origin); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
			t.Errorf("Cajero %s %s = %d %s; quiero 403 sin_permiso", r.metodo, r.ruta, s, b)
		}
	}
}

// RF-16 RN-21 @PC-5 HU-02 T-PC5-03 (tanda 4) "Cartel A4": GET /api/ofertas/{id}/cartel.pdf contra el servidor real.
// Dueño: 200 application/pdf con Content-Disposition inline y Cache-Control no-store; errores en JSON; Cajero 403.
func TestCartel_HTTP(t *testing.T) {
	c := arrancarOfertas(t)
	yogur := c.producto("Tregar Yogur Bebible 900ml", "NORMAL", 190_000, 110_000, "7795200000011", 0)
	// BORRADOR (no activa): el cartel sale igual, en cualquier estado.
	s, b := c.post("/api/ofertas", ofertaBody("2 Yogures a $3.500", "CANTIDAD", []itemOf{{yogur, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 350_000, "cantidad_minima": 2, "estado": "BORRADOR"}))
	if s != http.StatusCreated {
		t.Fatalf("POST /api/ofertas = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")

	s, h, pdfBytes := c.pedirBinario("GET", fmt.Sprintf("/api/ofertas/%d/cartel.pdf", id), nil)
	if s != http.StatusOK {
		t.Fatalf("cartel = %d %s", s, pdfBytes)
	}
	if got := h.Get("Content-Type"); got != "application/pdf" {
		t.Errorf("Content-Type = %q", got)
	}
	if got, quiero := h.Get("Content-Disposition"), fmt.Sprintf(`inline; filename="cartel-oferta-%d.pdf"`, id); got != quiero {
		t.Errorf("Content-Disposition = %q; quiero %q", got, quiero)
	}
	if got := h.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}
	if err := pdfprueba.Validar(pdfBytes); err != nil {
		t.Fatalf("PDF inválido: %v", err)
	}
	ts, err := pdfprueba.Textos(pdfBytes)
	if err != nil {
		t.Fatal(err)
	}
	var todo strings.Builder
	for _, x := range ts {
		todo.WriteString(pdf.Decodificar(x.Cadena) + "\n")
	}
	for _, quiero := range []string{"2 Yogures a $3.500", "Tregar Yogur Bebible 900ml", "2 x $3.500", "Del "} {
		if !strings.Contains(todo.String(), quiero) {
			t.Errorf("el cartel no tiene %q; textos: %q", quiero, todo.String())
		}
	}

	if s, b := c.get("/api/ofertas/99999/cartel.pdf"); s != http.StatusNotFound || codigoDe(b) != "no_existe" {
		t.Errorf("inexistente = %d %s; quiero 404 no_existe", s, b)
	}
	if s, b := c.get("/api/ofertas/abc/cartel.pdf"); s != http.StatusBadRequest || codigoDe(b) != "datos_invalidos" {
		t.Errorf("id inválido = %d %s; quiero 400 datos_invalidos", s, b)
	}

	c.cajeroEnCaja()
	if s, b := c.pedir("GET", fmt.Sprintf("/api/ofertas/%d/cartel.pdf", id), nil, c.origin); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Cajero = %d %s; quiero 403 sin_permiso", s, b)
	}
}
