// T-NUE-159 (tanda 2a): la oferta por categoría en la caja, la devolución y las lecturas. RF-14, RF-30, RF-63, RF-93,
// RN-06, RN-18, RN-31, CP-135, CP-146, CP-147, RNF-01.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// descuentoCategoria suma los AJUSTE de oferta por categoría del ticket.
func descuentoCategoria(v ventaEsc) int64 {
	var total int64
	for _, it := range v.Items {
		if it.Tipo == "AJUSTE" && it.OfertaTipo != nil && *it.OfertaTipo == "CATEGORIA" {
			total += it.Importe
		}
	}
	return total
}

func exigirCat(t *testing.T, donde string, v ventaEsc, total, descuento int64) {
	t.Helper()
	exigirTotal(t, donde, v, total)
	if d := descuentoCategoria(v); d != descuento {
		t.Errorf("%s: descuento por categoría %d; quiero %d (%+v)", donde, d, descuento, v.Items)
	}
}

// lineaDe devuelve la primera o la última línea de producto (no AJUSTE) con ese nombre.
func lineaDe(t *testing.T, v ventaEsc, nombre string, ultima bool) itemEsc {
	t.Helper()
	var res *itemEsc
	for i, it := range v.Items {
		if it.Tipo != "AJUSTE" && it.Cantidad > 0 && it.Descripcion == nombre && (res == nil || ultima) {
			res = &v.Items[i]
		}
	}
	if res == nil {
		t.Fatalf("sin línea de %q en %+v", nombre, v.Items)
	}
	return *res
}

func (c cajaOfertas) itemAccion(id int64, accion string) ventaEsc {
	c.t.Helper()
	return c.ventaPost(fmt.Sprintf("/api/caja/ticket/items/%d/%s", id, accion), nil)
}

// CP-135 RN-31: con el ticket abierto, la A cargada conserva su descuento y la nueva paga el normal; «+» y Supr igual.
func TestCP135_ElCostoSubeConElTicketAbierto(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	prov := c.proveedor()
	exigirCat(t, "antes", c.leer(catCodA, 1), 90_000, -10_000)
	c.comprar("cp135", prov, costoDe{l.a, 85_000})

	v := c.leer(catCodA, 1)
	exigirCat(t, "la segunda A", v, 190_000, -10_000)
	v = c.itemAccion(lineaDe(t, v, "Manteca A", true).ID, "sumar")
	exigirCat(t, "+ sobre la nueva", v, 290_000, -10_000)
	v = c.itemAccion(lineaDe(t, v, "Manteca A", true).ID, "supr")
	exigirCat(t, "supr de la nueva", v, 190_000, -10_000)
	v = c.itemAccion(lineaDe(t, v, "Manteca A", false).ID, "sumar")
	exigirCat(t, "+ sobre la que tenía descuento", v, 290_000, -10_000)
	c.cobrarEfectivo(290_000)
	if total := consultar(t, c.dir, "SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); total != 290_000 {
		t.Errorf("venta = %d; quiero 290000", total)
	}
	exigirCat(t, "ticket siguiente", c.leer(catCodA, 1), 100_000, 0)
}

// CP-135: lo mismo con el ticket en espera y retomado, y con «Sumarlo» después.
func TestCP135_ElCostoSubeConElTicketEnEspera(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	prov := c.proveedor()
	c.leer(catCodA, 1)
	s, b := c.post("/api/caja/ticket/espera", nil)
	if s != http.StatusOK {
		t.Fatalf("espera = %d %s", s, b)
	}
	pausada := idDe(t, b, "pausada")
	c.comprar("cp135", prov, costoDe{l.a, 85_000})
	v := c.ventaPost(fmt.Sprintf("/api/caja/espera/%d/retomar", pausada), nil)
	exigirCat(t, "retomado", v, 90_000, -10_000)
	exigirCat(t, "la segunda A", c.leer(catCodA, 1), 190_000, -10_000)

	c.comprar("baja", prov, costoDe{l.a, 70_000})
	if s, b := c.aceptar(l.ofertaID, l.a); s != http.StatusOK {
		t.Fatalf("sumarlo = %d %s", s, b)
	}
	// 3 A a $1.000: con «Sumarlo» la A vuelve a participar (cumple el piso con el costo de hoy), así que las tres
	// llevan $100, también la que se cargó mientras estaba afuera.
	exigirCat(t, "tras «Sumarlo»", c.leer(catCodA, 1), 270_000, -30_000)
}

// RN-31: la oferta terminada no le saca lo puesto a lo cargado, tampoco al bajar la línea con Supr.
func TestCategoria_TerminadaConSupr(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	v := c.leer(catCodA, 2)
	exigirCat(t, "2 A", v, 180_000, -20_000)
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/finalizar", l.ofertaID), nil); s != http.StatusOK {
		t.Fatalf("finalizar = %d %s", s, b)
	}
	v = c.itemAccion(lineaDe(t, v, "Manteca A", false).ID, "supr")
	exigirCat(t, "supr", v, 90_000, -10_000)
	exigirCat(t, "una más", c.leer(catCodA, 1), 190_000, -10_000)
}

// RN-31: si el precio subió con la línea cargada, la línea queda como estaba y la unidad nueva lleva el 10 % del precio
// de hoy. Una línea cargada sin descuento a un precio menor que el de hoy no lo toma al sumarlo después.
func TestCategoria_PrecioQueSube(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	b := c.alta(l.cat, "Manteca B", "NORMAL", 100_000, 90_000, catCodB, 0)
	c.leer(catCodA, 1)
	c.leer(catCodB, 1)
	c.editarProducto(l.a, fichaCat(l.cat, "Manteca A", "NORMAL", 110_000, 70_000, 0))
	exigirCat(t, "A a $1.100", c.leer(catCodA, 1), 90_000+100_000+99_000, -21_000)

	c.editarProducto(b, fichaCat(l.cat, "Manteca B", "NORMAL", 110_000, 90_000, 0)) // $990: justo el 10 %
	if s, cuerpo := c.aceptar(l.ofertaID, b); s != http.StatusOK {
		t.Fatalf("sumarlo = %d %s", s, cuerpo)
	}
	exigirCat(t, "B nueva", c.leer(catCodB, 1), 90_000+100_000+99_000+99_000, -32_000)
}

// CP-146 RN-31: un pack de 6 a $5.000 en una categoría con 10 % se cobra $5.000.
func TestCP146_PackEnCategoria(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	const pack = "7795300000042"
	if s, b := c.post(fmt.Sprintf("/api/productos/%d/codigos", l.a),
		map[string]any{"codigo": pack, "unidades_por_pack": 6, "precio_pack_centavos": 500_000}); s != http.StatusCreated {
		t.Fatalf("pack = %d %s", s, b)
	}
	exigirCat(t, "pack", c.leer(pack, 1), 500_000, 0)
	exigirCat(t, "pack + 1", c.leer(catCodA, 1), 590_000, -10_000)
}

// CP-147 RN-18: el disparador de una venta cruzada no recibe el 10 %; sin el complemento, sí.
func TestCP147_CruzadaYCategoria(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	const codPan = "7795300000059"
	pan := c.alta(l.c.categoriaNueva("Panadería"), "Pan lactal", "NORMAL", 100_000, 50_000, codPan, 0)
	s, b := c.post("/api/ofertas", ofertaBody("Manteca + pan con $300 menos", "CRUZADA",
		[]itemOf{{l.a, 1000, "DISPARADOR"}, {pan, 1000, "COMPLEMENTO"}}, map[string]any{"descuento_centavos": 30_000}))
	if s != http.StatusCreated {
		t.Fatalf("cruzada = %d %s", s, b)
	}
	exigirCat(t, "disparador solo", c.leer(catCodA, 1), 90_000, -10_000)
	exigirCat(t, "con el complemento", c.leer(codPan, 1), 170_000, 0)
	exigirCat(t, "segunda manteca", c.leer(catCodA, 1), 260_000, -10_000)
	c.cobrarEfectivo(260_000)
}

// RN-18: la categoría contra precio, por cantidad y escalera del mismo producto: gana lo que más le conviene al cliente.
func TestCategoria_CompiteConLasDemas_RN18(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	for _, cuerpo := range []map[string]any{
		ofertaBody("A $950", "PRECIO", []itemOf{{l.a, 1000, "ITEM"}}, map[string]any{"precio_centavos": 95_000}),
		// $800 y $750 por unidad sobre un costo de $700: piso del 5 %.
		ofertaBody("3 x $2.400", "CANTIDAD", []itemOf{{l.a, 1000, "ITEM"}},
			map[string]any{"precio_centavos": 240_000, "cantidad_minima": 3, "margen_minimo_pb": 500}),
		escalera("Escalera", l.a, escalones(6, 75_000), map[string]any{"margen_minimo_pb": 500}),
		ofertaBody("Yogur a $850", "PRECIO", []itemOf{{l.e, 1000, "ITEM"}}, map[string]any{"precio_centavos": 85_000}),
	} {
		if s, b := c.post("/api/ofertas", cuerpo); s != http.StatusCreated {
			t.Fatalf("oferta = %d %s", s, b)
		}
	}
	for i, caso := range []struct{ total, descuento int64 }{{90_000, -10_000}, {180_000, -20_000}} {
		exigirCat(t, fmt.Sprintf("%d unidades", i+1), c.leer(catCodA, 1), caso.total, caso.descuento)
	}
	exigirCat(t, "3: por cantidad", c.leer(catCodA, 1), 240_000, 0)
	exigirCat(t, "4: cantidad + categoría", c.leer(catCodA, 1), 330_000, -10_000)
	exigirTotal(t, "6: escalera", c.leer(catCodA, 2), 450_000)
	v := c.leer(catCodA, 1)
	exigirTotal(t, "7: escalera", v, 525_000)
	exigirTotal(t, "yogur a precio, sin sumar el 10 %", c.leer(catCodE, 1), 610_000)
	c.cobrarEfectivo(610_000)
}

// RN-06 RF-63: por gramos descuenta el 10 % de la línea; por importe tecleado cobra lo pedido y suben los gramos; la
// etiqueta con importe no lleva descuento.
func TestCategoria_Pesables(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	queso := c.alta(l.cat, "Queso", "PESABLE", 1_000_000, 500_000, "", 101)
	if s, b := c.aceptar(l.ofertaID, queso); s != http.StatusOK {
		t.Fatalf("sumar el queso = %d %s", s, b)
	}
	pesar := func(campo string, valor int64) ventaEsc {
		return c.ventaPost("/api/caja/ticket/pesables", map[string]any{"producto_id": queso, campo: valor})
	}
	exigirCat(t, "250 g", pesar("gramos_milesimas", 250), 225_000, -25_000)
	c.cobrarEfectivo(225_000)

	v := pesar("importe_centavos", 90_000)
	it := lineaDe(t, v, "Queso", false)
	if v.Total != 90_000 || it.Importe != 90_000 || it.Cantidad != 100 || it.OfertaID == nil || *it.OfertaID != l.ofertaID ||
		it.OfertaTipo == nil || *it.OfertaTipo != "CATEGORIA" {
		t.Errorf("$900 de queso = %+v, total %d; quiero 100 g a $900 con la oferta", it, v.Total)
	}
	c.cobrarEfectivo(90_000)

	v = c.leer(etiquetaJamon1200, 1) // PLU 101, $1.200 impreso
	exigirCat(t, "etiqueta con importe", v, 120_000, 0)
	// La línea de 120 g paga su importe entero y no queda atada a la oferta.
	if et := lineaDe(t, v, "Queso", false); et.Importe != 120_000 || et.Cantidad != 120 || et.OfertaID != nil {
		t.Errorf("etiqueta con importe = %+v; quiero 120 g a $1.200 sin oferta", et)
	}
	c.cobrarEfectivo(120_000)

	// «Cómo le fue»: unidades y gramos van separados.
	exigirCat(t, "3 mantecas", c.leer(catCodA, 3), 270_000, -30_000)
	c.cobrarEfectivo(270_000)
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d/resultado", l.ofertaID))
	var r struct {
		Vendidas *int64 `json:"vendidas_gramos"`
		Antes    *int64 `json:"antes_gramos"`
	}
	// 250 g + 100 g; los 120 g de la etiqueta con importe se vendieron sin la oferta.
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Vendidas == nil || *r.Vendidas != 350 || r.Antes == nil || *r.Antes != 0 {
		t.Errorf("resultado = %d %s; quiero vendidas_gramos 350 y antes_gramos 0", s, b)
	}
}

// RF-14 RN-18: una parte de un renglón con % de categoría se devuelve por lo pagado; la NC no supera la factura.
func TestCategoria_DevolverUnaDeTres(t *testing.T) {
	c := arrancarOfertas(t)
	configurarFacturaC(t, c)
	cat := c.categoriaNueva("Lácteos")
	c.alta(cat, "Manteca A", "NORMAL", 100_000, 70_000, catCodA, 0)
	c.crearCat(catTit, cat, 1000, nil)
	v := c.leer(catCodA, 3)
	exigirCat(t, "3 A", v, 270_000, -30_000)
	if s, b := c.pedir("PUT", "/api/caja/ticket/factura", map[string]any{"facturar": true}, c.origin); s != http.StatusOK {
		t.Fatalf("facturar = %d %s", s, b)
	}
	c.cobrarEfectivo(270_000)
	cae := func(tipo, cuantos int) func() bool {
		return func() bool {
			return consultar(t, c.dir, `SELECT count(*) FROM comprobante_fiscal
				WHERE venta_id = ? AND tipo_cbte = ? AND estado = 'FacturadaCAE'`, v.ID, tipo) == cuantos
		}
	}
	esperarQue(t, "factura con CAE", cae(11, 1))
	linea := lineaDe(t, v, "Manteca A", false).ID
	for i := range 3 {
		s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), map[string]any{"motivo": "No la quiso", "total": false,
			"clave_solicitud": fmt.Sprintf("una-%d", i), "pin": pinBueno,
			"items": []map[string]any{{"item_id": linea, "cantidad_milesimas": 1000}}})
		if s != http.StatusCreated {
			t.Fatalf("devolver la %d = %d %s", i+1, s, b)
		}
		esperarQue(t, "nota de crédito con CAE", cae(13, i+1))
		devuelto := consultar(t, c.dir, "SELECT sum(monto_centavos) FROM devolucion WHERE venta_id = ?", v.ID)
		nc := consultar(t, c.dir, "SELECT sum(monto_centavos) FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = 13", v.ID)
		if devuelto != (i+1)*90_000 || nc != devuelto || nc > 270_000 {
			t.Errorf("tras %d: devuelto %d, NC %d; quiero %d", i+1, devuelto, nc, (i+1)*90_000)
		}
	}
}

// RF-30 RF-63: búsqueda, panel, consulta de precio, consultor y ficha muestran el precio rebajado; nunca $0.
func TestCategoria_Lecturas(t *testing.T) {
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Lácteos")
	a := c.alta(cat, "Manteca A", "NORMAL", 100_000, 70_000, catCodA, 0)
	b := c.alta(cat, "Manteca B", "NORMAL", 100_000, 90_000, catCodB, 0)
	// Termina a las 23:59:59,999 de Argentina (UTC−3) de un día dentro de nueve.
	hasta := time.Now().UTC().Truncate(24 * time.Hour).Add(10*24*time.Hour + 3*time.Hour - time.Millisecond)
	ultimoDia := hasta.Add(-3 * time.Hour).Format("02/01")
	id := c.crearCat(catTit, cat, 1000, map[string]any{"vigencia_hasta": hasta.Format(formatoFecha)})

	delProducto := func(donde string, lista []map[string]json.RawMessage, producto int64) map[string]json.RawMessage {
		t.Helper()
		for _, m := range lista {
			if string(m["producto_id"]) == strconv.FormatInt(producto, 10) {
				return m
			}
		}
		t.Fatalf("%s sin el producto %d: %s", donde, producto, lista)
		return nil
	}
	exigir := func(donde string, m map[string]json.RawMessage, participa bool) {
		t.Helper()
		precio, oferta := "null", "null"
		if participa {
			precio, oferta = "90000", strconv.FormatInt(id, 10)
		}
		if string(m["precio_oferta_centavos"]) != precio || string(m["oferta_id"]) != oferta {
			t.Errorf("%s: precio_oferta %s, oferta %s; quiero %s y %s", donde, m["precio_oferta_centavos"], m["oferta_id"], precio, oferta)
		}
	}
	s, cuerpo := c.get("/api/caja/busqueda?tipo=nombre&texto=manteca")
	var bus struct {
		Resultados []map[string]json.RawMessage `json:"resultados"`
	}
	if s != http.StatusOK || json.Unmarshal(cuerpo, &bus) != nil {
		t.Fatalf("búsqueda = %d %s", s, cuerpo)
	}
	exigir("búsqueda A", delProducto("búsqueda", bus.Resultados, a), true)
	exigir("búsqueda B", delProducto("búsqueda", bus.Resultados, b), false)

	ejecutar(t, c.dir, `INSERT INTO caja_turno_mas_usado (turno_id, posicion, producto_id, created_at)
		SELECT id, 1 + COALESCE((SELECT MAX(posicion) FROM caja_turno_mas_usado WHERE turno_id = caja_turno.id), 0),
			?, '2026-01-01T00:00:00.000Z' FROM caja_turno WHERE estado = 'ABIERTO'`, a)
	s, cuerpo = c.get("/api/caja/panel")
	var panel struct {
		MasUsados []map[string]json.RawMessage `json:"mas_usados"`
	}
	if s != http.StatusOK || json.Unmarshal(cuerpo, &panel) != nil {
		t.Fatalf("panel = %d %s", s, cuerpo)
	}
	exigir("panel", delProducto("panel", panel.MasUsados, a), true)

	s, cuerpo = c.get("/api/caja/consultor/" + catCodA + "?origen=lector")
	var con struct {
		Producto map[string]json.RawMessage `json:"producto"`
	}
	if s != http.StatusOK || json.Unmarshal(cuerpo, &con) != nil || con.Producto == nil {
		t.Fatalf("consultor = %d %s", s, cuerpo)
	}
	exigir("consultor", con.Producto, true)
	for codigo, quiero := range map[string]string{catCodA: "10 % menos: $900 hasta el " + ultimoDia, catCodB: ""} {
		s, cuerpo = c.get("/api/caja/consultor/" + codigo + "/extra?origen=lector")
		var extra struct {
			Oferta *string `json:"oferta"`
		}
		if s != http.StatusOK || json.Unmarshal(cuerpo, &extra) != nil {
			t.Fatalf("extra = %d %s", s, cuerpo)
		}
		if (quiero == "" && extra.Oferta != nil) || (quiero != "" && (extra.Oferta == nil || *extra.Oferta != quiero)) {
			t.Errorf("consultor extra de %s = %s; quiero %q", codigo, cuerpo, quiero)
		}
	}

	s, cuerpo = c.get("/api/productos/" + strconv.FormatInt(a, 10) + "/ventas-resumen")
	var ficha struct {
		Oferta map[string]json.RawMessage `json:"oferta_vigente"`
	}
	if s != http.StatusOK || json.Unmarshal(cuerpo, &ficha) != nil || ficha.Oferta == nil ||
		string(ficha.Oferta["precio_centavos"]) != "90000" {
		t.Errorf("ficha = %d %s; quiero la oferta a $900", s, cuerpo)
	}
}

// RNF-01: con 500 productos en la categoría se fijan todos y la caja sigue cobrando con el descuento.
func TestCategoria_QuinientosProductos(t *testing.T) {
	c := arrancarOfertas(t)
	var csv bytes.Buffer
	csv.WriteString("referencia;nombre;barra;precio;costo;iva;tipo;activo")
	codigo := func(i int) string { return fmt.Sprintf("779531%07d", i) }
	for i := 1; i <= 500; i++ {
		// El importador suma el IVA: $600 queda en $726 y a $900 sobra margen.
		fmt.Fprintf(&csv, "\n%d;Artículo %03d;%s;1000.0;600.0;21.0;NORMAL;S", 7000+i, i, codigo(i))
	}
	if s, b := c.pedirMultipart("/api/catalogo/importar/starpos", "a.csv", csv.Bytes(), "", c.origin); s != http.StatusOK {
		t.Fatalf("importar = %d %s", s, b)
	}
	cat := int64(consultar(t, c.dir, "SELECT id FROM categoria WHERE nombre = 'General'"))
	id := c.crearCat("General 10 % menos", cat, 1000, nil)
	p := c.participantesDe(id)
	if p.Participan != 500 || len(p.MenosDejan) != 5 {
		t.Fatalf("participan %d, menos_dejan %d; quiero 500 y 5", p.Participan, len(p.MenosDejan))
	}
	exigirCat(t, "el primero", c.leer(codigo(1), 1), 90_000, -10_000)
	exigirCat(t, "el último", c.leer(codigo(500), 1), 180_000, -20_000)
}
