// T-AND1-04, tanda 2: ofertas en borrador desde el celular (RF-99, RF-14, RN-25, RN-30, RN-21, CP-124, CP-126).
// Yogur: precio $1.900, costo $1.100, margen mínimo del sistema 1500 pb.
package main

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
)

const (
	txtBajoPisoCel  = "Queda por debajo del mínimo. Probá con un precio más alto."
	txtClaveRep     = "Ese pedido ya se usó con otros datos. Probá de nuevo."
	txtYaNoBorrador = "El Dueño ya activó o terminó esa oferta."
	txtNoOferta     = "Esa oferta no existe."
	cuentaOfertas   = "SELECT count(*) FROM oferta"
	auditOferta     = "SELECT count(*) FROM log_auditoria WHERE accion = 'OFERTA_BORRADOR'"
)

func yogur(p catalogoPC) int64 {
	return p.producto("Yogur Tregar 900ml", "NORMAL", 190_000, 110_000)
}

func rutaOferta(id int64) string { return "/api/celular/ofertas/" + itoa(id) }

func (c *telefono) armar(cuerpo map[string]any) int64 {
	c.t.Helper()
	r, _ := c.pide("POST", "/api/celular/ofertas", cuerpo, http.StatusCreated)
	return int64(objeto(c.t, r, "oferta")["id"].(float64))
}

// CP-126 RF-99: el borrador queda a nombre del Encargado, auditado, sin ganancias ni precio mínimo en la respuesta.
func TestCelular_OfertaBorradorAlta_CP126(t *testing.T) {
	p, tel, marta := conEncargado(t)
	y := yogur(p)
	r, crudo := tel.pide("POST", "/api/celular/ofertas", conClave(ofertaCel("", "PRECIO", y, 170_000, nil), "o-1"), http.StatusCreated)
	o := objeto(t, r, "oferta")
	sinDatosProhibidos(t, "alta de oferta", crudo)
	clavesDe(t, "OfertaCelular", o, "id", "titulo", "tipo", "producto_id", "producto_nombre", "pesable", "precio_centavos",
		"cantidad_minima", "vigencia_desde", "vigencia_hasta", "dias_semana", "armada_por", "editable", "precio_normal_centavos",
		"costo_total_centavos", "costo_estimado", "bajo_minimo", "se_pisa_con", "updated_at")
	campos(t, "PRECIO", o, map[string]any{"titulo": "Yogur Tregar 900ml", "tipo": "PRECIO", "producto_id": y,
		"producto_nombre": "Yogur Tregar 900ml", "pesable": false, "precio_centavos": 170_000, "armada_por": "Marta",
		"editable": true, "precio_normal_centavos": 190_000, "costo_total_centavos": 110_000, "costo_estimado": false, "bajo_minimo": false})
	id := int64(o["id"].(float64))
	if n := consultar(t, p.dir, `SELECT count(*) FROM oferta WHERE id = ? AND estado = 'BORRADOR' AND armada_por_usuario_id = ?
		AND precio_centavos = 170000 AND margen_minimo_pb = 1500`, id, marta); n != 1 {
		t.Errorf("la oferta no quedó en borrador a nombre de Marta")
	}
	if n := consultar(t, p.dir, `SELECT count(*) FROM log_auditoria WHERE accion = 'OFERTA_BORRADOR' AND usuario_id = ? AND entidad_id = ?
		AND json_extract(detalle_json, '$.accion') = 'alta' AND json_extract(detalle_json, '$.precio_centavos') = 170000
		AND json_extract(detalle_json, '$.titulo') = 'Yogur Tregar 900ml'`, marta, id); n != 1 {
		t.Errorf("auditoría del alta = %d", n)
	}

	// Por cantidad: el precio normal y el costo son por el total de unidades.
	r, _ = tel.pide("POST", "/api/celular/ofertas",
		conClave(ofertaCel("2 Yogures", "CANTIDAD", y, 350_000, map[string]any{"cantidad_minima": 2}), "o-2"), http.StatusCreated)
	campos(t, "CANTIDAD", objeto(t, r, "oferta"), map[string]any{"titulo": "2 Yogures", "cantidad_minima": 2,
		"precio_normal_centavos": 380_000, "costo_total_centavos": 220_000, "bajo_minimo": false})

	// Las dos se ven en la lista, la más nueva primero; la PC dice quién la armó.
	r, crudo = tel.pide("GET", "/api/celular/ofertas", nil, http.StatusOK)
	sinDatosProhibidos(t, "lista de ofertas", crudo)
	l := lista(t, r, "ofertas")
	if len(l) != 2 || l[0]["titulo"] != "2 Yogures" || l[1]["id"] != float64(id) {
		t.Errorf("lista = %s", crudo)
	}
	r, crudo = tel.pide("GET", rutaOferta(id), nil, http.StatusOK)
	sinDatosProhibidos(t, "detalle de oferta", crudo)
	campos(t, "detalle", objeto(t, r, "oferta"), map[string]any{"precio_centavos": 170_000, "armada_por": "Marta"})
	if s, b := p.pedir("GET", "/api/ofertas/"+itoa(id), nil, nil); s != http.StatusOK || !contiene(b, `"armada_por":"Marta"`) {
		t.Errorf("PC = %d %s; quiero armada_por Marta", s, b)
	}
}

// RF-99: toda alta guarda su autor, también la de la PC.
func TestOferta_AltaEnLaPCGuardaAutor(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.ofertaDeYogures()
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE id = ? AND armada_por_usuario_id = ?", id, p.dueno()); n != 1 {
		t.Errorf("la oferta de la PC no guardó al Dueño como autor")
	}
}

// CP-126: la caja cobra el precio normal hasta que el Dueño activa el borrador.
func TestCelular_OfertaBorradorNoAplicaHastaActivar_CP126(t *testing.T) {
	p, tel, _ := conEncargado(t)
	c := cajaOfertas{cajaOperador: p.cajaOperador, e: p.e}
	venderPC{catalogoPC: p}.abrirTurno()
	y := c.producto("Yogur Tregar 900ml", "NORMAL", 190_000, 110_000, "7795200000011", 0)
	id := tel.armar(conClave(ofertaCel("", "PRECIO", y, 170_000, nil), "o-1"))
	if v := c.escanear("7795200000011", 1); v.TotalFinalCentavos != 190_000 {
		t.Fatalf("con el borrador cobra %d; quiero 190000", v.TotalFinalCentavos)
	}
	if s, b := p.post("/api/caja/ticket/cancelar", map[string]any{"motivo": "Error de carga"}); s != http.StatusOK {
		t.Fatalf("cancelar = %d %s", s, b)
	}
	// El celular no puede activar.
	tel.rechazo("POST", "/api/ofertas/"+itoa(id)+"/activar", nil, http.StatusForbidden, "no_desde_celular", txtNoDesde)
	if s, b := p.post("/api/ofertas/"+itoa(id)+"/activar", nil); s != http.StatusOK {
		t.Fatalf("activar en la PC = %d %s", s, b)
	}
	if v := c.escanear("7795200000011", 1); v.TotalFinalCentavos != 170_000 {
		t.Errorf("activada cobra %d; quiero 170000", v.TotalFinalCentavos)
	}
}

// RN-25: bajo el piso se rechaza sin decir cuál es el mínimo, y el celular no puede forzar ni fijar el margen.
func TestCelular_OfertaBajoElPiso_RN25(t *testing.T) {
	p, tel, _ := conEncargado(t)
	y := yogur(p)
	s, b := tel.pedir("POST", "/api/celular/ofertas", conClave(ofertaCel("", "PRECIO", y, 115_000, nil), "o-1"))
	quiereError(t, "bajo piso", s, b, http.StatusConflict, "bajo_piso", txtBajoPisoCel)
	for _, mal := range []string{"%", "$", "margen", "centavos"} {
		if contiene(b, mal) {
			t.Errorf("el rechazo deja sacar el mínimo (%q): %s", mal, b)
		}
	}
	for campo, valor := range map[string]any{"estado": "ACTIVA", "margen_minimo_pb": 0, "forzar_bajo_piso": true, "pin": pinBueno,
		"grupo_precio_id": 1, "items": []any{}, "descuento_centavos": 100} {
		tel.rechazo("POST", "/api/celular/ofertas", conClave(ofertaCel("", "PRECIO", y, 170_000, map[string]any{campo: valor}), "x-"+campo),
			http.StatusBadRequest, "datos_invalidos", "Los datos enviados no son válidos.")
	}
	for _, tipo := range []string{"COMBO", "CRUZADA"} {
		tel.rechazo("POST", "/api/celular/ofertas", conClave(ofertaCel("", tipo, y, 170_000, nil), "t-"+tipo),
			http.StatusBadRequest, "datos_invalidos", "")
	}
	tel.rechazo("POST", "/api/celular/ofertas", ofertaCel("", "PRECIO", y, 170_000, nil), http.StatusBadRequest, "datos_invalidos", "")
	if n := consultar(t, p.dir, cuentaOfertas); n != 0 {
		t.Errorf("quedaron %d ofertas", n)
	}
	if n := consultar(t, p.dir, auditOferta); n != 0 {
		t.Errorf("auditó %d rechazos como borrador", n)
	}

	id := tel.armar(conClave(ofertaCel("", "PRECIO", y, 170_000, nil), "o-2"))
	tel.rechazo("PUT", rutaOferta(id), ofertaCel("", "PRECIO", y, 115_000, nil), http.StatusConflict, "bajo_piso", txtBajoPisoCel)
	tel.rechazo("PUT", rutaOferta(id), ofertaCel("", "PRECIO", y, 170_000, map[string]any{"margen_minimo_pb": 0}),
		http.StatusBadRequest, "datos_invalidos", "")
	tel.rechazo("PUT", rutaOferta(id), conClave(ofertaCel("", "PRECIO", y, 170_000, nil), "o-3"), http.StatusBadRequest, "datos_invalidos", "")
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE id = ? AND precio_centavos = 170000 AND estado = 'BORRADOR'", id); n != 1 {
		t.Errorf("el borrador cambió con un rechazo")
	}
}

// RN-25: editar usa el mayor entre el margen guardado en la oferta y el del sistema.
func TestCelular_OfertaEditarNoBajaElMargen_RN25(t *testing.T) {
	p := nuevoCatalogoPC(t)
	y := yogur(p)
	borradorPC := func(titulo string, margen, precio int64) int64 {
		t.Helper()
		s, b := p.post("/api/ofertas", ofertaBody(titulo, "PRECIO", []itemOf{{y, 1000, "ITEM"}},
			map[string]any{"precio_centavos": precio, "estado": "BORRADOR", "margen_minimo_pb": margen}))
		if s != http.StatusCreated {
			t.Fatalf("borrador en la PC = %d %s", s, b)
		}
		return idDe(t, b, "oferta")
	}
	exigente := borradorPC("Exigente", 4000, 200_000)
	p.duenoTel.rechazo("PUT", rutaOferta(exigente), ofertaCel("Exigente", "PRECIO", y, 150_000, nil), http.StatusConflict, "bajo_piso", txtBajoPisoCel)
	p.duenoTel.pide("PUT", rutaOferta(exigente), ofertaCel("Exigente", "PRECIO", y, 195_000, nil), http.StatusOK)
	if n := consultar(t, p.dir, "SELECT margen_minimo_pb FROM oferta WHERE id = ?", exigente); n != 4000 {
		t.Errorf("margen guardado = %d; quiero 4000", n)
	}
	floja := borradorPC("Floja", 0, 190_000)
	p.duenoTel.rechazo("PUT", rutaOferta(floja), ofertaCel("Floja", "PRECIO", y, 115_000, nil), http.StatusConflict, "bajo_piso", txtBajoPisoCel)
	// El Dueño no se audita como borrador del Encargado.
	if n := consultar(t, p.dir, auditOferta); n != 0 {
		t.Errorf("auditoría del Dueño = %d; quiero 0", n)
	}
}

// RF-99 RN-25: simular avisa sin guardar y sin mandar el mínimo.
func TestCelular_OfertaSimular(t *testing.T) {
	p, tel, _ := conEncargado(t)
	y := yogur(p)
	for precio, bajo := range map[int64]bool{115_000: true, 170_000: false} {
		r, crudo := tel.pide("POST", "/api/celular/ofertas/simular", ofertaCel("", "PRECIO", y, precio, nil), http.StatusOK)
		sinDatosProhibidos(t, "simular", crudo)
		clavesDe(t, "simular", r, "precio_normal_centavos", "precio_oferta_centavos", "costo_total_centavos", "costo_estimado",
			"bajo_minimo", "se_pisa_con")
		campos(t, fmt.Sprint("simular ", precio), r, map[string]any{"precio_normal_centavos": 190_000, "precio_oferta_centavos": precio,
			"costo_total_centavos": 110_000, "costo_estimado": false, "bajo_minimo": bajo})
	}
	activa := p.ofertaActivaDe(y, 180_000)
	r, crudo := tel.pide("POST", "/api/celular/ofertas/simular", ofertaCel("", "PRECIO", y, 170_000, nil), http.StatusOK)
	sinDatosProhibidos(t, "simular pisada", crudo)
	if l := lista(t, r, "se_pisa_con"); len(l) != 1 || l[0]["oferta_id"] != float64(activa) {
		t.Errorf("se_pisa_con = %s", crudo)
	}
	if n := consultar(t, p.dir, cuentaOfertas); n != 1 {
		t.Errorf("simular guardó: %d ofertas", n)
	}
}

// ofertaActivaDe crea en la PC una oferta de precio activa del producto.
func (p pcConCelulares) ofertaActivaDe(producto, precio int64) int64 {
	p.t.Helper()
	s, b := p.post("/api/ofertas", ofertaBody("Activa de la PC", "PRECIO", []itemOf{{producto, 1000, "ITEM"}},
		map[string]any{"precio_centavos": precio}))
	if s != http.StatusCreated {
		p.t.Fatalf("oferta activa = %d %s", s, b)
	}
	return idDe(p.t, b, "oferta")
}

// RN-30: la clave repetida no duplica; con otros datos u otra persona se rechaza.
func TestCelular_OfertaClaveRepetida(t *testing.T) {
	p, tel, _ := conEncargado(t)
	y := yogur(p)
	cuerpo := conClave(ofertaCel("", "PRECIO", y, 170_000, nil), "o-1")
	id := tel.armar(cuerpo)
	r, _ := tel.pide("POST", "/api/celular/ofertas", cuerpo, http.StatusOK)
	campos(t, "repetida", objeto(t, r, "oferta"), map[string]any{"id": id})
	distinto := map[string]any{}
	for k, v := range cuerpo {
		distinto[k] = v
	}
	distinto["precio_centavos"] = 171_000
	tel.rechazo("POST", "/api/celular/ofertas", distinto, http.StatusConflict, "clave_repetida", txtClaveRep)
	pedro, _ := otroEncargado(t, p, "Pedro", "6789")
	pedro.rechazo("POST", "/api/celular/ofertas", cuerpo, http.StatusConflict, "clave_repetida", txtClaveRep)
	if n, a := consultar(t, p.dir, cuentaOfertas), consultar(t, p.dir, auditOferta); n != 1 || a != 1 {
		t.Errorf("ofertas = %d, auditorías = %d; quiero 1 y 1", n, a)
	}

	// Dos a la vez con la misma clave: una crea y la otra recibe la misma.
	doble := conClave(ofertaCel("Doble", "PRECIO", y, 172_000, nil), "o-doble")
	var (
		wg      sync.WaitGroup
		estados [2]int
		cuerpos [2]string
	)
	for i := range estados {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s, b := tel.pedir("POST", "/api/celular/ofertas", doble)
			estados[i], cuerpos[i] = s, string(b)
		}()
	}
	wg.Wait()
	if estados[0]+estados[1] != http.StatusCreated+http.StatusOK {
		t.Errorf("a la vez = %v %v; quiero un 201 y un 200", estados, cuerpos)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE titulo = 'Doble'"); n != 1 {
		t.Errorf("ofertas dobles = %d", n)
	}
}

// RN-30: el Encargado ve y toca solo lo suyo; lo ajeno no existe.
func TestCelular_OfertaAjena404(t *testing.T) {
	p, tel, _ := conEncargado(t)
	y := yogur(p)
	id := tel.armar(conClave(ofertaCel("De Marta", "PRECIO", y, 170_000, nil), "o-1"))
	s, b := p.post("/api/ofertas", ofertaBody("Del Dueño", "PRECIO", []itemOf{{y, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 180_000, "estado": "BORRADOR"}))
	if s != http.StatusCreated {
		t.Fatalf("borrador = %d %s", s, b)
	}
	delDueno := idDe(t, b, "oferta")
	pedro, _ := otroEncargado(t, p, "Pedro", "6789")
	for _, c := range []struct {
		tel *telefono
		id  int64
	}{{pedro, id}, {tel, delDueno}, {tel, 9999}} {
		c.tel.rechazo("GET", rutaOferta(c.id), nil, http.StatusNotFound, "no_existe", txtNoOferta)
		c.tel.rechazo("PUT", rutaOferta(c.id), ofertaCel("Robada", "PRECIO", y, 175_000, nil), http.StatusNotFound, "no_existe", txtNoOferta)
		c.tel.rechazo("POST", rutaOferta(c.id)+"/descartar", nil, http.StatusNotFound, "no_existe", txtNoOferta)
	}
	for _, c := range []struct {
		tel  *telefono
		cant int
	}{{tel, 1}, {pedro, 0}, {p.duenoTel, 2}} {
		r, crudo := c.tel.pide("GET", "/api/celular/ofertas", nil, http.StatusOK)
		if l := lista(t, r, "ofertas"); len(l) != c.cant {
			t.Errorf("lista = %s; quiero %d", crudo, c.cant)
		}
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE estado = 'BORRADOR' AND titulo IN ('De Marta', 'Del Dueño')"); n != 2 {
		t.Errorf("algo ajeno cambió")
	}
}

// RF-99 RN-21: editar y descartar se auditan; descartar dos veces no audita de nuevo.
func TestCelular_OfertaEditarYDescartar_RN21(t *testing.T) {
	p, tel, marta := conEncargado(t)
	y := yogur(p)
	id := tel.armar(conClave(ofertaCel("", "PRECIO", y, 170_000, nil), "o-1"))
	r, crudo := tel.pide("PUT", rutaOferta(id), ofertaCel("Finde", "PRECIO", y, 165_000, nil), http.StatusOK)
	sinDatosProhibidos(t, "editar", crudo)
	campos(t, "editada", objeto(t, r, "oferta"), map[string]any{"id": id, "titulo": "Finde", "precio_centavos": 165_000, "armada_por": "Marta"})
	porAccion := `SELECT count(*) FROM log_auditoria WHERE accion = 'OFERTA_BORRADOR' AND usuario_id = ? AND entidad_id = ?
		AND json_extract(detalle_json, '$.accion') = ?`
	if n := consultar(t, p.dir, porAccion, marta, id, "edicion"); n != 1 {
		t.Errorf("auditoría de la edición = %d", n)
	}
	for range 2 {
		tel.pide("POST", rutaOferta(id)+"/descartar", nil, http.StatusNoContent)
	}
	if n := consultar(t, p.dir, porAccion, marta, id, "descarte"); n != 1 {
		t.Errorf("auditoría del descarte = %d", n)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE id = ? AND estado = 'FINALIZADA'", id); n != 1 {
		t.Errorf("no quedó FINALIZADA")
	}
	r, _ = tel.pide("GET", "/api/celular/ofertas", nil, http.StatusOK)
	if l := lista(t, r, "ofertas"); len(l) != 0 {
		t.Errorf("la descartada sigue en la lista: %v", l)
	}
	tel.rechazo("PUT", rutaOferta(id), ofertaCel("", "PRECIO", y, 170_000, nil), http.StatusConflict, "ya_no_es_borrador", txtYaNoBorrador)
}

// RN-30: lo que el Dueño ya activó no se toca desde el celular.
func TestCelular_OfertaYaActivada409(t *testing.T) {
	p, tel, _ := conEncargado(t)
	y := yogur(p)
	id := tel.armar(conClave(ofertaCel("", "PRECIO", y, 170_000, nil), "o-1"))
	if s, b := p.post("/api/ofertas/"+itoa(id)+"/activar", nil); s != http.StatusOK {
		t.Fatalf("activar = %d %s", s, b)
	}
	tel.rechazo("PUT", rutaOferta(id), ofertaCel("", "PRECIO", y, 165_000, nil), http.StatusConflict, "ya_no_es_borrador", txtYaNoBorrador)
	tel.rechazo("POST", rutaOferta(id)+"/descartar", nil, http.StatusConflict, "ya_no_es_borrador", txtYaNoBorrador)
	r, _ := tel.pide("GET", "/api/celular/ofertas", nil, http.StatusOK)
	if l := lista(t, r, "ofertas"); len(l) != 0 {
		t.Errorf("la activada sigue en la lista: %v", l)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE id = ? AND estado = 'ACTIVA' AND precio_centavos = 170000", id); n != 1 {
		t.Errorf("la oferta activa cambió")
	}
}

// RF-99: si el Dueño la convirtió en algo de varios productos, en el celular no se edita.
func TestCelular_OfertaSoloEnPC(t *testing.T) {
	p, tel, _ := conEncargado(t)
	y := yogur(p)
	pan := p.producto("Pan", "NORMAL", 102_000, 80_000)
	id := tel.armar(conClave(ofertaCel("", "PRECIO", y, 170_000, nil), "o-1"))
	cuerpo := ofertaBody("Combo", "COMBO", []itemOf{{y, 1000, "ITEM"}, {pan, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 280_000})
	if s, b := p.put("/api/ofertas/"+itoa(id), cuerpo); s != http.StatusOK {
		t.Fatalf("PUT en la PC = %d %s", s, b)
	}
	r, crudo := tel.pide("GET", "/api/celular/ofertas", nil, http.StatusOK)
	sinDatosProhibidos(t, "lista con combo", crudo)
	if l := lista(t, r, "ofertas"); len(l) != 1 || l[0]["editable"] != false || l[0]["producto_id"] != nil {
		t.Errorf("lista = %s; quiero editable false y producto_id null", crudo)
	}
	tel.rechazo("PUT", rutaOferta(id), ofertaCel("", "PRECIO", y, 165_000, nil), http.StatusConflict, "solo_en_pc", "Esta oferta se edita en la PC.")
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE id = ? AND tipo = 'COMBO' AND precio_centavos = 280000", id); n != 1 {
		t.Errorf("el combo cambió")
	}
}

// CP-124: el Cajero no entra a nada de ofertas, pedidos ni costos.
func TestCelular_BorradoresVedadosAlCajero_CP124(t *testing.T) {
	p := nuevoCatalogoPC(t)
	for _, r := range [][2]string{
		{"GET", "/api/celular/ofertas"}, {"GET", "/api/celular/ofertas/1"}, {"POST", "/api/celular/ofertas/simular"},
		{"POST", "/api/celular/ofertas"}, {"PUT", "/api/celular/ofertas/1"}, {"POST", "/api/celular/ofertas/1/descartar"},
		{"GET", "/api/celular/proveedores"}, {"GET", "/api/celular/pedidos"}, {"GET", "/api/celular/pedidos/1"},
		{"POST", "/api/celular/pedidos"}, {"PUT", "/api/celular/pedidos/1"}, {"POST", "/api/celular/pedidos/1/descartar"},
		{"GET", "/api/celular/productos/1/costos"},
	} {
		p.anaTel.rechazo(r[0], r[1], nil, http.StatusForbidden, "sin_permiso", "")
	}
}
