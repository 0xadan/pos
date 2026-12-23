// RF-17 CU-03 RN-17 RN-24 CP-17 CP-54 T-PC6-01 «IA de listas de corredores» de punta a punta
// (cmd/server): servidor real con POS_LLM=falso; nunca Gemini real.
//
//	Dado dos proveedores que cotizan los mismos productos con packs distintos
//	Cuando subo la lista de cada uno y confirmo lo que revisé
//	Entonces la comparación sale normalizada a costo por unidad
//	y nada cambió antes de confirmar ni producto.costo_centavos después (una cotización no es un costo real).
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var (
	pdfLista = append([]byte("%PDF-1.7\n"), bytes.Repeat([]byte{0x05}, 80)...)
	// El falso devuelve la variante A si el último byte es par y la B si es impar.
	listaProveedorA = append(append([]byte(nil), pdfLista...), 0x02)
	listaProveedorB = append(append([]byte(nil), pdfLista...), 0x03)
)

type cajaLista struct{ cajaBoleta }

func arrancarLista(t *testing.T) cajaLista { return cajaLista{arrancarBoleta(t, "")} }

func (c cajaLista) leerLista(archivo []byte, prov int64) (int, []byte) {
	c.t.Helper()
	s, _, b := c.pedirBinario("POST", "/api/compras/listas/leer?proveedor_id="+strconv.FormatInt(prov, 10), archivo)
	return s, b
}

type lineaListaAPI struct {
	Indice      int      `json:"indice"`
	Descripcion string   `json:"descripcion"`
	Dudosa      bool     `json:"dudosa"`
	Tildable    bool     `json:"tildable"`
	Motivos     []string `json:"motivos"`
	Producto    *struct {
		ID int64 `json:"id"`
	} `json:"producto"`
	Propuesta *struct {
		UnidadesPorPack int64 `json:"unidades_por_pack"`
		PrecioCosto     int64 `json:"precio_costo_centavos"`
		CostoUnitario   int64 `json:"costo_unitario_centavos"`
	} `json:"propuesta"`
	MejorOtra *struct {
		ProveedorID   int64 `json:"proveedor_id"`
		CostoUnitario int64 `json:"costo_unitario_centavos"`
	} `json:"mejor_otra_cotizacion"`
}

type lecturaListaAPI struct {
	Token     string          `json:"lista_token"`
	Formato   string          `json:"formato"`
	Lineas    []lineaListaAPI `json:"lineas"`
	YaCargada *struct {
		CargaID int64 `json:"carga_id"`
	} `json:"ya_cargada"`
	Restantes int `json:"lecturas_restantes_hoy"`
}

func (c cajaLista) leerListaOK(archivo []byte, prov int64) lecturaListaAPI {
	c.t.Helper()
	s, b := c.leerLista(archivo, prov)
	if s != http.StatusOK {
		c.t.Fatalf("leer lista = %d %s", s, b)
	}
	var l lecturaListaAPI
	if err := json.Unmarshal(b, &l); err != nil || l.Token == "" {
		c.t.Fatalf("lectura = %s (%v)", b, err)
	}
	return l
}

// lineasLista arma las líneas del POST confirmar con lo tildable y cruzado de la revisión.
func lineasLista(l lecturaListaAPI) []map[string]any {
	var out []map[string]any
	for _, ln := range l.Lineas {
		if ln.Producto == nil || ln.Propuesta == nil || !ln.Tildable {
			continue
		}
		out = append(out, map[string]any{"producto_id": ln.Producto.ID, "codigo_proveedor": "", "descripcion": ln.Descripcion,
			"unidades_por_pack": ln.Propuesta.UnidadesPorPack, "precio_costo_centavos": ln.Propuesta.PrecioCosto, "confianza_pb": 9000})
	}
	return out
}

func (c cajaLista) confirmarLista(clave, token string, prov int64, lineas any, extra map[string]any) (int, []byte) {
	c.t.Helper()
	cuerpo := map[string]any{"clave_solicitud": clave, "lista_token": token, "proveedor_id": prov, "vigencia_desde": "2026-01-15",
		"aceptar_lista_repetida": false, "lineas": lineas}
	for k, v := range extra {
		cuerpo[k] = v
	}
	return c.post("/api/compras/listas/confirmar", cuerpo)
}

type comparacionAPI struct {
	HayMas    *bool `json:"hay_mas"`
	Productos []struct {
		ProductoID          int64  `json:"producto_id"`
		MejorProveedorID    int64  `json:"mejor_proveedor_id"`
		MejorCostoUnitario  int64  `json:"mejor_costo_unitario_centavos"`
		DiferenciaMax       int64  `json:"diferencia_max_centavos"`
		DiferenciaMaxPB     *int64 `json:"diferencia_max_pb"`
		CantidadProveedores int    `json:"cantidad_proveedores"`
		Cotizaciones        []struct {
			ProveedorID   int64  `json:"proveedor_id"`
			CostoUnitario int64  `json:"costo_unitario_centavos"`
			VigenciaDesde string `json:"vigencia_desde"`
			Pack          int64  `json:"unidades_por_pack"`
			EsMejor       bool   `json:"es_mejor"`
		} `json:"cotizaciones"`
	} `json:"productos"`
}

func (c cajaLista) comparar(query string) comparacionAPI {
	c.t.Helper()
	s, b := c.get("/api/compras/listas/comparar" + query)
	if s != http.StatusOK {
		c.t.Fatalf("comparar%s = %d %s", query, s, b)
	}
	var r comparacionAPI
	if err := json.Unmarshal(b, &r); err != nil || r.Productos == nil {
		c.t.Fatalf("comparar = %s (%v)", b, err)
	}
	if r.HayMas == nil || *r.HayMas {
		c.t.Fatalf("comparar: hay_mas = %v; quiero false presente (%s)", r.HayMas, b)
	}
	return r
}

func TestHTTP_ListasProveedores_DosProveedores_Acepta(t *testing.T) {
	c := arrancarLista(t)
	c.cargarClaveIA()
	provA := c.prov
	s, b := c.post("/api/proveedores", map[string]any{"nombre": "Corredor Norte", "cuit": nil, "telefono": nil,
		"contacto": nil, "dias_visita": nil, "notas": nil})
	if s != http.StatusCreated {
		t.Fatalf("POST /api/proveedores = %d %s", s, b)
	}
	provB := idDe(t, b, "")
	yerba := c.producto("Yerba Playadito 1 kg", "NORMAL", 30_000, 26_000, "7790387000013", 0)
	fideos := c.producto("Fideos Matarazzo 500 g", "NORMAL", 200_000, 100_000, "", 0)

	// Cuando subo la lista del proveedor A (PDF).
	la := c.leerListaOK(listaProveedorA, provA)
	if la.Formato != "pdf" || len(la.Lineas) != 3 || la.Restantes != 29 || la.YaCargada != nil {
		t.Fatalf("lectura A = %+v; quiero pdf, 3 líneas, 29 restantes, sin ya_cargada", la)
	}
	// Nada cambió (RN-24): sin cotizaciones, costos iguales, el archivo queda pendiente.
	if r := c.comparar(""); len(r.Productos) != 0 {
		t.Errorf("comparar antes de confirmar = %+v; quiero vacío", r)
	}
	if costo, real := c.costoDe(yerba); costo != 26_000 || !real {
		t.Errorf("yerba tras leer = costo %d real %v", costo, real)
	}
	if _, err := os.Stat(filepath.Join(c.dir, "listas", "pendientes", la.Token+".pdf")); err != nil {
		t.Errorf("falta el archivo pendiente: %v", err)
	}
	// La yerba viene por pack x12 ($3.200 el pack → 26667 por unidad); la dudosa (confianza 40) no se tilda sola.
	y, f, d := la.Lineas[0], la.Lineas[1], la.Lineas[2]
	if y.Producto == nil || y.Producto.ID != yerba || y.Propuesta == nil || y.Propuesta.UnidadesPorPack != 12 ||
		y.Propuesta.PrecioCosto != 320_000 || y.Propuesta.CostoUnitario != 26_667 || y.Dudosa {
		t.Errorf("yerba A = %+v", y)
	}
	if f.Producto == nil || f.Producto.ID != fideos || f.Propuesta == nil || f.Propuesta.CostoUnitario != 115_050 {
		t.Errorf("fideos A = %+v", f)
	}
	if !d.Dudosa || d.Producto != nil || len(d.Motivos) == 0 {
		t.Errorf("línea dudosa = %+v", d)
	}

	// Cuando confirmo: 201 y la misma clave devuelve 200 con la misma carga.
	s, b = c.confirmarLista("lista-a-1", la.Token, provA, lineasLista(la), nil)
	if s != http.StatusCreated {
		t.Fatalf("confirmar A = %d %s", s, b)
	}
	var carga struct {
		ID           int64   `json:"id"`
		Items        []any   `json:"items"`
		AvisoArchivo *string `json:"aviso_archivo"`
	}
	if err := json.Unmarshal(b, &carga); err != nil || len(carga.Items) != 2 || carga.AvisoArchivo != nil {
		t.Fatalf("carga A = %s (%v)", b, err)
	}
	if _, err := os.Stat(filepath.Join(c.dir, "listas", la.Token+".pdf")); err != nil {
		t.Errorf("el archivo no se archivó: %v", err)
	}
	s, b = c.confirmarLista("lista-a-1", la.Token, provA, lineasLista(la), nil)
	var rep struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &rep); err != nil || s != http.StatusOK || rep.ID != carga.ID {
		t.Errorf("repetición = %d %s; quiero 200 con la misma carga", s, b)
	}
	if s, b := c.confirmarLista("lista-a-1", la.Token, provA, []map[string]any{}, nil); s == http.StatusOK || s == http.StatusCreated {
		t.Errorf("misma clave con otros datos = %d %s; quiero error", s, b)
	}

	// Proveedor B: pack x10, la yerba más cara por unidad y los fideos más baratos.
	lb := c.leerListaOK(listaProveedorB, provB)
	if yb := lb.Lineas[0]; yb.Propuesta == nil || yb.Propuesta.UnidadesPorPack != 10 || yb.Propuesta.CostoUnitario != 31_200 ||
		yb.MejorOtra == nil || yb.MejorOtra.ProveedorID != provA || yb.MejorOtra.CostoUnitario != 26_667 {
		t.Errorf("yerba B = %+v; quiero pack 10, 31200 por unidad y la mejor otra cotización de A", yb)
	}
	// Una lista leída para otro proveedor no se confirma con otro.
	if s, b := c.confirmarLista("lista-b-x", lb.Token, provA, lineasLista(lb), nil); s != http.StatusBadRequest || codigoDe(b) != "datos_invalidos" ||
		!strings.Contains(string(b), "Esa lista se leyó para otro proveedor.") {
		t.Errorf("otro proveedor = %d %s; quiero 400 datos_invalidos", s, b)
	}
	if s, b := c.confirmarLista("lista-b-1", lb.Token, provB, lineasLista(lb), nil); s != http.StatusCreated {
		t.Fatalf("confirmar B = %d %s", s, b)
	}

	// Comparación normalizada por unidad (CP-17).
	r := c.comparar("")
	if len(r.Productos) != 2 {
		t.Fatalf("comparar = %+v; quiero 2 productos", r)
	}
	for _, p := range r.Productos {
		if p.CantidadProveedores != 2 || len(p.Cotizaciones) != 2 || !p.Cotizaciones[0].EsMejor || p.Cotizaciones[1].EsMejor ||
			p.DiferenciaMaxPB == nil || p.Cotizaciones[0].VigenciaDesde != "2026-01-15" {
			t.Errorf("producto %d = %+v", p.ProductoID, p)
		}
		switch p.ProductoID {
		case yerba:
			if p.MejorProveedorID != provA || p.MejorCostoUnitario != 26_667 || p.DiferenciaMax != 4_533 || *p.DiferenciaMaxPB != 1699 ||
				p.Cotizaciones[0].Pack != 12 || p.Cotizaciones[1].Pack != 10 {
				t.Errorf("yerba = %+v", p)
			}
		case fideos:
			if p.MejorProveedorID != provB || p.MejorCostoUnitario != 108_000 || p.DiferenciaMax != 7_050 || *p.DiferenciaMaxPB != 652 {
				t.Errorf("fideos = %+v", p)
			}
		}
	}
	if r := c.comparar("?producto_id=" + strconv.FormatInt(fideos, 10)); len(r.Productos) != 1 || r.Productos[0].ProductoID != fideos {
		t.Errorf("filtro por producto = %+v", r)
	}
	if r := c.comparar("?q=yerba"); len(r.Productos) != 1 || r.Productos[0].ProductoID != yerba {
		t.Errorf("filtro por texto = %+v", r)
	}
	if s, b := c.get("/api/compras/listas/comparar?producto_id=abc"); s != http.StatusBadRequest || codigoDe(b) != "datos_invalidos" {
		t.Errorf("producto_id inválido = %d %s", s, b)
	}

	// RN-17: una cotización no es un costo real; el costo y las compras quedan como estaban.
	if costo, real := c.costoDe(yerba); costo != 26_000 || !real {
		t.Errorf("yerba = costo %d real %v; la lista no cambia el costo", costo, real)
	}
	if costo, _ := c.costoDe(fideos); costo != 100_000 {
		t.Errorf("fideos = costo %d; la lista no cambia el costo", costo)
	}
	if _, b := c.get("/api/compras"); strings.TrimSpace(string(b)) != "[]" {
		t.Errorf("compras = %s; una lista no es una compra", b)
	}

	// El mismo archivo otra vez: ya_cargada y, sin aceptar, lista_repetida.
	l2 := c.leerListaOK(listaProveedorA, provA)
	if l2.YaCargada == nil || l2.YaCargada.CargaID != carga.ID {
		t.Fatalf("ya_cargada = %+v; quiero la carga %d", l2.YaCargada, carga.ID)
	}
	if s, b := c.confirmarLista("lista-a-2", l2.Token, provA, lineasLista(l2), nil); s != http.StatusConflict || codigoDe(b) != "lista_repetida" {
		t.Errorf("mismo archivo sin aceptar = %d %s; quiero 409 lista_repetida", s, b)
	}
	if s, b := c.confirmarLista("lista-a-2", l2.Token, provA, lineasLista(l2), map[string]any{"aceptar_lista_repetida": true}); s != http.StatusCreated {
		t.Errorf("mismo archivo aceptando = %d %s; quiero 201", s, b)
	}
	// Una vigencia futura y una lista inexistente.
	l3 := c.leerListaOK(append(append([]byte(nil), pdfLista...), 0x04), provA)
	if s, b := c.confirmarLista("lista-a-3", l3.Token, provA, lineasLista(l3), map[string]any{"vigencia_desde": "2999-01-01"}); s != http.StatusBadRequest || codigoDe(b) != "datos_invalidos" {
		t.Errorf("vigencia futura = %d %s", s, b)
	}
	if s, b := c.confirmarLista("lista-a-4", "no-existe", provA, lineasLista(l3), nil); s != http.StatusNotFound || codigoDe(b) != "lista_no_existe" {
		t.Errorf("lista inexistente = %d %s", s, b)
	}
	// Entradas inválidas de la lectura.
	if s, b := c.leerLista([]byte("no soy un pdf"), provA); s != http.StatusBadRequest || codigoDe(b) != "lista_invalida" {
		t.Errorf("archivo inválido = %d %s", s, b)
	}
	if s, b := c.leerLista(pdfLista, 0); s != http.StatusBadRequest || codigoDe(b) != "datos_invalidos" {
		t.Errorf("sin proveedor = %d %s", s, b)
	}
}

// RN-24 RF-26: leer, confirmar y comparar son del Dueño; el Cajero recibe 403 sin_permiso.
func TestHTTP_ListasProveedores_Permisos403Cajero(t *testing.T) {
	c := arrancarLista(t)
	c.cargarClaveIA()
	c.cajeroEnCaja()
	s, _, b := c.pedirBinario("POST", "/api/compras/listas/leer?proveedor_id="+c.provID(), pdfLista)
	if s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Cajero leer = %d %s; quiero 403 sin_permiso", s, b)
	}
	if s, b := c.post("/api/compras/listas/confirmar", map[string]any{}); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Cajero confirmar = %d %s; quiero 403 sin_permiso", s, b)
	}
	if s, b := c.get("/api/compras/listas/comparar"); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
		t.Errorf("Cajero comparar = %d %s; quiero 403 sin_permiso", s, b)
	}
}

// RF-17 RN-24: la comparación es solo lectura de lo guardado: anda sin IA, sin clave y sin internet.
func TestHTTP_ListasProveedores_OfflineSinIA(t *testing.T) {
	c := arrancarLista(t) // sin cargar la clave de la IA
	if r := c.comparar(""); len(r.Productos) != 0 {
		t.Errorf("comparar sin cotizaciones = %+v", r)
	}
	// Leer sin clave avisa sin frenar nada.
	if s, b := c.leerLista(pdfLista, c.prov); s != http.StatusConflict || codigoDe(b) != "ia_sin_clave" {
		t.Errorf("leer sin clave = %d %s; quiero 409 ia_sin_clave", s, b)
	}
}

// M16 RF-17: confirmar una lista larga no choca con el tope de 64 KiB de la API: el pedido se lee entero y
// llega a buscar la lista.
func TestHTTP_ListasProveedores_ConfirmarListaLarga(t *testing.T) {
	c := arrancarLista(t)
	lineas := make([]map[string]any, 500)
	for i := range lineas {
		lineas[i] = map[string]any{"producto_id": i + 1, "codigo_proveedor": "COD-0001", "descripcion": strings.Repeat("Ñ", 200),
			"unidades_por_pack": 1, "precio_costo_centavos": 100000, "confianza_pb": 9000}
	}
	s, b := c.confirmarLista("clave-larga", "no-existe", 1, lineas, nil)
	if s != http.StatusNotFound || codigoDe(b) != "lista_no_existe" {
		t.Errorf("confirmar 500 líneas = %d %s; quiero 404 lista_no_existe", s, b)
	}
}
