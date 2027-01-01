// T-NUE-158 (tanda 2): la oferta por escalera por la API, con el cableado real de main. RF-14, RN-18, RN-25, RN-30,
// RN-31, CP-133, CP-143. Base temporal, impresora y ARCA falsos, sin red.
//
// Más allá del contrato de 02-plan.md, se asume: «escalon» y «campo» van dentro de {"error":{…}} junto a código y
// mensaje; el margen mínimo de la oferta se manda en «margen_minimo_pb», como hoy; el detalle de OFERTA_BAJO_PISO trae
// «escalones» con cantidad_desde, precio_centavos, margen_centavos y cumple_piso; tickets_por_escalon trae la fila de
// 1 unidad y una por escalón, también las que quedan en 0.
package main

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/certprueba"
)

const (
	escCodigo = "7790742000017"
	escNombre = "Leche La Serenísima 1 L"
)

type escalonHTTP struct {
	CantidadDesde  int64 `json:"cantidad_desde"`
	PrecioCentavos int64 `json:"precio_centavos"`
}

type escalonEvaluadoHTTP struct {
	CantidadDesde        int64  `json:"cantidad_desde"`
	PrecioCentavos       int64  `json:"precio_centavos"`
	MargenCentavos       int64  `json:"margen_centavos"`
	MargenPB             *int64 `json:"margen_pb"`
	CumplePiso           bool   `json:"cumple_piso"`
	PrecioMinimoCentavos int64  `json:"precio_minimo_centavos"`
	VecesDecimas         *int64 `json:"veces_decimas"`
}

type ofertaEscaleraHTTP struct {
	ID             int64         `json:"id"`
	Tipo           string        `json:"tipo"`
	Estado         string        `json:"estado"`
	PrecioCentavos *int64        `json:"precio_centavos"`
	CantidadMinima *int64        `json:"cantidad_minima"`
	Escalones      []escalonHTTP `json:"escalones"`
	Apagada        *apagadaHTTP  `json:"apagada"`
	Evaluacion     struct {
		CumplePiso bool                  `json:"cumple_piso"`
		Escalones  []escalonEvaluadoHTTP `json:"escalones"`
	} `json:"evaluacion"`
}

// escalones arma «escalones» con pares (desde, precio).
func escalones(pares ...int64) []map[string]any {
	es := []map[string]any{}
	for i := 0; i < len(pares); i += 2 {
		es = append(es, map[string]any{"cantidad_desde": pares[i], "precio_centavos": pares[i+1]})
	}
	return es
}

func escalera(titulo string, producto int64, es []map[string]any, extra map[string]any) map[string]any {
	m := map[string]any{"escalones": es}
	for k, v := range extra {
		m[k] = v
	}
	return ofertaBody(titulo, "ESCALERA", []itemOf{{producto, 1000, "ITEM"}}, m)
}

func pesosEsc(p ...int64) []escalonHTTP {
	es := []escalonHTTP{}
	for i := 0; i < len(p); i += 2 {
		es = append(es, escalonHTTP{p[i], p[i+1]})
	}
	return es
}

// leche: precio $1.850, costo $1.200 (piso del 15 %: $1.380).
func (c cajaOfertas) leche() int64 {
	c.t.Helper()
	return c.producto(escNombre, "NORMAL", 185_000, 120_000, escCodigo, 0)
}

// crearEscalera: las láminas, 2 a $1.750, 3 a $1.650 y 6 a $1.490.
func (c cajaOfertas) crearEscalera(producto int64, extra map[string]any) int64 {
	c.t.Helper()
	s, b := c.post("/api/ofertas", escalera("Leche por escalera", producto, escalones(2, 175_000, 3, 165_000, 6, 149_000), extra))
	if s != http.StatusCreated {
		c.t.Fatalf("POST escalera = %d %s", s, b)
	}
	return idDe(c.t, b, "oferta")
}

func (c cajaOfertas) leerEscalera(id int64) ofertaEscaleraHTTP {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d", id))
	var o ofertaEscaleraHTTP
	if s != http.StatusOK || json.Unmarshal(b, &o) != nil || o.ID != id {
		c.t.Fatalf("GET oferta = %d %s", s, b)
	}
	return o
}

func (c cajaOfertas) cantidadOfertas() int {
	c.t.Helper()
	s, b := c.get("/api/ofertas")
	var l struct {
		Ofertas []json.RawMessage `json:"ofertas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &l) != nil {
		c.t.Fatalf("lista = %d %s", s, b)
	}
	return len(l.Ofertas)
}

type itemEsc struct {
	ID          int64   `json:"id"`
	Tipo        string  `json:"tipo"`
	Descripcion string  `json:"descripcion"`
	OfertaID    *int64  `json:"oferta_id"`
	OfertaTipo  *string `json:"oferta_tipo"`
	ProductoID  *int64  `json:"producto_id"`
	Importe     int64   `json:"importe_centavos"`
	Cantidad    int64   `json:"cantidad_milesimas"`
}

type ventaEsc struct {
	ID    int64     `json:"id"`
	Total int64     `json:"total_final_centavos"`
	Items []itemEsc `json:"items"`
}

// linea es la primera línea de producto (no AJUSTE) con cantidad y ese nombre.
func (v ventaEsc) linea(t *testing.T, nombre string) itemEsc {
	t.Helper()
	for _, it := range v.Items {
		if it.Tipo != "AJUSTE" && it.Cantidad > 0 && it.Descripcion == nombre {
			return it
		}
	}
	t.Fatalf("sin línea de %q en %+v", nombre, v.Items)
	return itemEsc{}
}

func (c cajaOfertas) ventaPost(ruta string, cuerpo any) ventaEsc {
	c.t.Helper()
	s, b := c.post(ruta, cuerpo)
	var r struct {
		Venta ventaEsc `json:"venta"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Venta.ID == 0 {
		c.t.Fatalf("POST %s = %d %s", ruta, s, b)
	}
	return r.Venta
}

func (c cajaOfertas) leer(codigo string, mult int) ventaEsc {
	c.t.Helper()
	return c.ventaPost("/api/caja/ticket/escanear", map[string]any{"codigo": codigo, "origen": "lector", "multiplicador": mult})
}

// exigirTotal comprueba el total y que las líneas y ajustes sumen lo mismo al centavo.
func exigirTotal(t *testing.T, donde string, v ventaEsc, quiero int64) {
	t.Helper()
	var suma int64
	for _, it := range v.Items {
		if it.Cantidad > 0 {
			suma += it.Importe
		}
	}
	if v.Total != quiero || suma != quiero {
		t.Errorf("%s: total %d, suma de líneas %d; quiero %d (%+v)", donde, v.Total, suma, quiero, v.Items)
	}
}

// CP-133 RN-31 RF-14: costo $700, mínimo 10 %, normal $1.000, 2 a $900 y 3 o más a $760: pide PIN y el segundo
// escalón pide al menos $770. Forzada, la caja cobra al centavo.
func TestCP133_EscaleraBajoElPiso_DePuntaAPunta(t *testing.T) {
	c := arrancarOfertas(t)
	prod := c.producto("Fideos 500 g", "NORMAL", 100_000, 70_000, "7795200000011", 0)
	cuerpo := escalera("Fideos por escalera", prod, escalones(2, 90_000, 3, 76_000), map[string]any{"margen_minimo_pb": 1000})
	con := func(extra map[string]any) map[string]any {
		m := map[string]any{}
		for k, v := range cuerpo {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}
	pb := func(v int64) *int64 { return &v }
	quiero := []escalonEvaluadoHTTP{
		{2, 90_000, 20_000, pb(2857), true, 77_000, pb(15)},
		{3, 76_000, 6_000, pb(857), false, 77_000, pb(50)},
	}

	s, b := c.post("/api/ofertas/simular", cuerpo)
	var sim struct {
		Evaluacion struct {
			CumplePiso bool                  `json:"cumple_piso"`
			Escalones  []escalonEvaluadoHTTP `json:"escalones"`
		} `json:"evaluacion"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &sim) != nil || sim.Evaluacion.CumplePiso || !reflect.DeepEqual(sim.Evaluacion.Escalones, quiero) {
		t.Fatalf("simular = %d %s", s, b)
	}

	s, b = c.post("/api/ofertas", cuerpo)
	if s != http.StatusConflict {
		t.Fatalf("sin forzar = %d %s", s, b)
	}
	errorHTTP(t, b, "bajo_piso", "El escalón de 3 o más pide al menos $770.")
	s, b = c.post("/api/ofertas", con(map[string]any{"forzar_bajo_piso": true}))
	quiereCodigo(t, s, b, http.StatusConflict, "pin_requerido")
	if n := c.cantidadOfertas(); n != 0 {
		t.Fatalf("quedaron %d ofertas sin PIN", n)
	}
	s, b = c.post("/api/ofertas", con(map[string]any{"forzar_bajo_piso": true, "pin": pinBueno}))
	if s != http.StatusCreated {
		t.Fatalf("con PIN = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")

	o := c.leerEscalera(id)
	if o.Tipo != "ESCALERA" || o.Estado != "ACTIVA" || o.PrecioCentavos != nil || o.CantidadMinima != nil || o.Apagada != nil ||
		!slices.Equal(o.Escalones, pesosEsc(2, 90_000, 3, 76_000)) || o.Evaluacion.CumplePiso || !reflect.DeepEqual(o.Evaluacion.Escalones, quiero) {
		t.Errorf("GET = %+v", o)
	}
	s, b = c.get("/api/ofertas")
	var lista struct {
		Ofertas []ofertaEscaleraHTTP `json:"ofertas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &lista) != nil || len(lista.Ofertas) != 1 ||
		!slices.Equal(lista.Ofertas[0].Escalones, pesosEsc(2, 90_000, 3, 76_000)) {
		t.Errorf("lista = %d %s", s, b)
	}

	// 1 unidad paga el normal; 2, las dos a $900; 3 y 6, todas a $760.
	exigirTotal(t, "1", c.leer("7795200000011", 1), 100_000)
	exigirTotal(t, "2", c.leer("7795200000011", 1), 180_000)
	v := c.leer("7795200000011", 1)
	exigirTotal(t, "3", v, 228_000)
	var ajustes int64
	for _, it := range v.Items {
		if it.Cantidad > 0 && (it.OfertaID == nil || *it.OfertaID != id || it.OfertaTipo == nil || *it.OfertaTipo != "ESCALERA") {
			t.Errorf("sin oferta_tipo ESCALERA: %+v", it)
		}
		if it.Cantidad > 0 && it.Tipo == "AJUSTE" {
			ajustes += it.Importe
		}
	}
	if ajustes != -72_000 || v.linea(t, "Fideos 500 g").Importe != 300_000 {
		t.Errorf("la línea va a precio normal y el descuento en AJUSTE: ajustes %d, %+v", ajustes, v.Items)
	}
	v = c.leer("7795200000011", 3)
	exigirTotal(t, "6", v, 456_000)

	// «+» suma una; Supr baja de a una y baja de escalón.
	item := func(v ventaEsc, accion string) ventaEsc {
		return c.ventaPost(fmt.Sprintf("/api/caja/ticket/items/%d/%s", v.linea(t, "Fideos 500 g").ID, accion), nil)
	}
	v = item(v, "sumar")
	exigirTotal(t, "+ (7)", v, 532_000)
	for unidades, total := range []int64{456_000, 380_000, 304_000, 228_000, 180_000, 100_000} {
		v = item(v, "supr")
		exigirTotal(t, fmt.Sprintf("supr a %d", 6-unidades), v, total)
	}
	exigirTotal(t, "de vuelta a 3", c.leer("7795200000011", 2), 228_000)

	// En espera y retomado.
	s, b = c.post("/api/caja/ticket/espera", nil)
	if s != http.StatusOK {
		t.Fatalf("espera = %d %s", s, b)
	}
	v = c.ventaPost(fmt.Sprintf("/api/caja/espera/%d/retomar", idDe(t, b, "pausada")), nil)
	exigirTotal(t, "retomado", v, 228_000)
	c.cobrarEfectivo(228_000)
	if total := consultar(t, c.dir, "SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); total != 228_000 {
		t.Errorf("venta guardada = %d; quiero 228000", total)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM item_venta WHERE venta_id = ? AND oferta_id = ?", v.ID, id); n < 2 {
		t.Errorf("líneas guardadas con la oferta = %d; quiero la línea y su AJUSTE", n)
	}

	// RN-31: la auditoría lleva los escalones.
	if n := consultar(t, c.dir, `SELECT count(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO' AND entidad_id = ?
		AND autorizado_por IS NOT NULL AND json_array_length(detalle_json, '$.escalones') = 2
		AND json_extract(detalle_json, '$.escalones[1].cantidad_desde') = 3
		AND json_extract(detalle_json, '$.escalones[1].precio_centavos') = 76000
		AND json_extract(detalle_json, '$.escalones[1].margen_centavos') = 6000
		AND json_extract(detalle_json, '$.escalones[1].cumple_piso') = 0
		AND json_extract(detalle_json, '$.escalones[0].cumple_piso') = 1`, id); n != 1 {
		t.Errorf("auditoría OFERTA_BAJO_PISO con escalones = %d; quiero 1", n)
	}
}

// RF-14: cada 400 del contrato, con su mensaje, su «escalon» (desde 0) y su «campo».
func TestEscalera_DatosInvalidos(t *testing.T) {
	c := arrancarOfertas(t)
	leche := c.leche()
	otra := c.producto("Yogur", "NORMAL", 185_000, 100_000, "7795200000028", 0)
	queso := c.producto("Queso", "PESABLE", 1_200_000, 800_000, "", 101)
	s, b := c.get("/api/caja/ticket/codigo/02")
	var generico struct {
		Producto struct {
			ID   int64  `json:"producto_id"`
			Tipo string `json:"tipo"`
		} `json:"producto"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &generico) != nil || generico.Producto.Tipo != "PRECIO_LIBRE" {
		t.Fatalf("genérico 02 = %d %s", s, b)
	}
	const menor = "El precio de cada escalón tiene que ser menor al normal ($1.850)."
	base := func(es []map[string]any) map[string]any { return escalera("Mal", leche, es, nil) }
	dos := base(escalones(2, 175_000))
	dos["items"] = []map[string]any{{"producto_id": leche, "cantidad_milesimas": 1000, "rol": "ITEM"},
		{"producto_id": otra, "cantidad_milesimas": 1000, "rol": "ITEM"}}

	for _, caso := range []struct {
		nombre  string
		cuerpo  map[string]any
		mensaje string // vacío: solo se mira el código
		escalon int    // -1: no es de un escalón
		campo   string
	}{
		{"sin escalones", base(escalones()), "Agregá al menos un escalón.", -1, ""},
		{"cuatro", base(escalones(2, 175_000, 3, 165_000, 6, 149_000, 12, 140_000)), "Hasta 3 escalones.", -1, ""},
		{"desde 1", base(escalones(1, 175_000)), "Cada escalón va desde 2 unidades.", 0, "cantidad_desde"},
		{"misma cantidad", base(escalones(3, 175_000, 3, 165_000)), "Cada escalón tiene que pedir más unidades que el anterior.", 1, "cantidad_desde"},
		{"no más barato", base(escalones(2, 175_000, 3, 175_000)), "Cada escalón tiene que ser más barato que el anterior.", 1, "precio_centavos"},
		{"igual al normal", base(escalones(2, 185_000)), menor, 0, "precio_centavos"},
		{"sobre el normal", base(escalones(2, 190_000, 3, 165_000)), menor, 0, "precio_centavos"},
		{"dos productos", dos, "Una escalera lleva un solo producto o un grupo.", -1, ""},
		{"por peso", escalera("Mal", queso, escalones(2, 900_000), nil), "Los productos por peso no van en una escalera.", -1, ""},
		{"precio libre", escalera("Mal", generico.Producto.ID, escalones(2, 900), nil), "", -1, ""},
		{"con precio", escalera("Mal", leche, escalones(2, 175_000), map[string]any{"precio_centavos": 175_000}), "", -1, ""},
		{"con cantidad", escalera("Mal", leche, escalones(2, 175_000), map[string]any{"cantidad_minima": 2}), "", -1, ""},
		{"con descuento", escalera("Mal", leche, escalones(2, 175_000), map[string]any{"descuento_pb": 100}), "", -1, ""},
		{"escalones en una de precio", ofertaBody("Mal", "PRECIO", []itemOf{{leche, 1000, "ITEM"}},
			map[string]any{"precio_centavos": 175_000, "escalones": escalones(2, 165_000)}), "", -1, ""},
	} {
		for _, ruta := range []string{"/api/ofertas", "/api/ofertas/simular"} {
			s, b := c.post(ruta, caso.cuerpo)
			var r struct {
				Error struct {
					Codigo, Mensaje string
					Escalon         *int   `json:"escalon"`
					Campo           string `json:"campo"`
				} `json:"error"`
			}
			if s != http.StatusBadRequest || json.Unmarshal(b, &r) != nil || r.Error.Codigo != "datos_invalidos" {
				t.Errorf("%s %s = %d %s; quiero 400 datos_invalidos", caso.nombre, ruta, s, b)
				continue
			}
			if caso.mensaje == "" {
				continue
			}
			escalon := -1
			if r.Error.Escalon != nil {
				escalon = *r.Error.Escalon
			}
			if r.Error.Mensaje != caso.mensaje || escalon != caso.escalon || r.Error.Campo != caso.campo {
				t.Errorf("%s %s = %s; quiero %q, escalón %d, campo %q", caso.nombre, ruta, b, caso.mensaje, caso.escalon, caso.campo)
			}
		}
	}
	if n := c.cantidadOfertas(); n != 0 {
		t.Errorf("quedaron %d ofertas", n)
	}
}

// RF-14 RN-31: editar (sin y con ventas) y activar piden lo mismo que el alta.
func TestEscalera_EditarYActivar(t *testing.T) {
	c := arrancarOfertas(t)
	leche := c.leche()
	// La vigencia se fija una vez: con ventas, mandar otra es un cambio (409).
	desde := time.Now().UTC().Add(-24 * time.Hour).Format(formatoFecha)
	hasta := time.Now().UTC().Add(10 * 24 * time.Hour).Format(formatoFecha)
	id := c.crearEscalera(leche, map[string]any{"estado": "BORRADOR", "vigencia_desde": desde, "vigencia_hasta": hasta})
	put := func(es []map[string]any, extra map[string]any) (int, []byte) {
		extra = maps.Clone(extra)
		if extra == nil {
			extra = map[string]any{}
		}
		extra["vigencia_desde"], extra["vigencia_hasta"] = desde, hasta
		return c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", id), escalera("Leche por escalera", leche, es, extra), c.origin)
	}
	activar := func(cuerpo any) (int, []byte) { return c.post(fmt.Sprintf("/api/ofertas/%d/activar", id), cuerpo) }

	// El precio normal bajó desde que se armó: no se activa.
	precio := func(p int64) {
		ejecutar(t, c.dir, "UPDATE producto SET precio_venta_centavos = ? WHERE id = ?", p, leche)
	}
	precio(170_000)
	s, b := activar(nil)
	if s != http.StatusBadRequest {
		t.Fatalf("activar sobre el normal = %d %s", s, b)
	}
	quiereCodigo(t, s, b, http.StatusBadRequest, "datos_invalidos")
	precio(185_000)

	// Editar sin ventas reemplaza los escalones (de 3 a 1 y a 2); bajo el piso de $1.380 pide PIN.
	if s, b := put(escalones(4, 160_000), nil); s != http.StatusOK {
		t.Fatalf("editar = %d %s", s, b)
	}
	if o := c.leerEscalera(id); !slices.Equal(o.Escalones, pesosEsc(4, 160_000)) {
		t.Errorf("tras editar = %+v", o.Escalones)
	}
	s, b = put(escalones(2, 175_000, 6, 130_000), nil)
	if s != http.StatusConflict {
		t.Fatalf("editar bajo el piso = %d %s", s, b)
	}
	errorHTTP(t, b, "bajo_piso", "El escalón de 6 o más pide al menos $1.380.")
	if s, b := put(escalones(2, 175_000, 6, 130_000), map[string]any{"forzar_bajo_piso": true, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("editar forzada = %d %s", s, b)
	}
	s, b = activar(nil)
	if s != http.StatusConflict {
		t.Fatalf("activar bajo el piso = %d %s", s, b)
	}
	errorHTTP(t, b, "bajo_piso", "El escalón de 6 o más pide al menos $1.380.")
	if s, b := activar(map[string]any{"forzar_bajo_piso": true, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("activar con PIN = %d %s", s, b)
	}

	// Con ventas no cambian los escalones; guardar sin tocarlos, sí.
	exigirTotal(t, "2 unidades", c.leer(escCodigo, 2), 350_000)
	c.cobrarEfectivo(350_000)
	s, b = put(escalones(2, 170_000, 6, 130_000), map[string]any{"forzar_bajo_piso": true, "pin": pinBueno})
	quiereCodigo(t, s, b, http.StatusConflict, "oferta_con_ventas")
	s, b = put(escalones(2, 175_000), map[string]any{"forzar_bajo_piso": true, "pin": pinBueno})
	quiereCodigo(t, s, b, http.StatusConflict, "oferta_con_ventas")
	if s, b := put(escalones(2, 175_000, 6, 130_000), map[string]any{"forzar_bajo_piso": true, "pin": pinBueno}); s != http.StatusOK {
		t.Errorf("guardar igual = %d %s", s, b)
	}
}

// RN-25: el costo pasa el escalón más barato y se apaga toda la escalera; igual al costo no. La forzada, igual: el PIN
// aprobó el costo de ese día.
func TestEscalera_SeApagaBajoCosto_RN25(t *testing.T) {
	c := arrancarOfertas(t)
	leche := c.leche()
	id := c.crearEscalera(leche, nil)
	yogur := c.producto("Yogur", "NORMAL", 185_000, 100_000, "7795200000028", 0)
	s, b := c.post("/api/ofertas", escalera("Yogur forzada", yogur, escalones(2, 110_000),
		map[string]any{"forzar_bajo_piso": true, "pin": pinBueno}))
	if s != http.StatusCreated {
		t.Fatalf("forzada = %d %s", s, b)
	}
	forzada := idDe(t, b, "oferta")
	prov := c.proveedor()

	c.comprar("igual", prov, costoDe{leche, 149_000}, costoDe{yogur, 110_000})
	if o := c.leerEscalera(id); o.Apagada != nil {
		t.Fatalf("costo igual al escalón apagó: %+v", o.Apagada)
	}
	if o := c.leerEscalera(forzada); o.Apagada != nil {
		t.Fatalf("la forzada se apagó: %+v", o.Apagada)
	}
	c.comprar("pasa", prov, costoDe{leche, 149_001})
	o := c.leerEscalera(id)
	if o.Apagada == nil || o.Apagada.CostoCentavos != 149_001 || o.Apagada.PrecioCentavos != 149_000 {
		t.Fatalf("apagada = %+v", o.Apagada)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM oferta_apagada WHERE oferta_id = ?", id); n != 1 {
		t.Errorf("filas en oferta_apagada = %d", n)
	}
	as := c.colgados()
	if len(as) != 1 || as[0].OfertaID != id || as[0].Tipo != "APAGADA" || as[0].Apagada == nil {
		t.Errorf("avisos = %+v; quiero «Sacá el cartel» de la escalera", as)
	}
	// Ni el escalón de 2, que sigue sobre el costo.
	exigirTotal(t, "2 apagada", c.leer(escCodigo, 2), 370_000)
	exigirTotal(t, "forzada", c.leer("7795200000028", 2), 370_000+220_000)
	c.comprar("pasa-la-forzada", prov, costoDe{yogur, 110_001})
	if o := c.leerEscalera(forzada); o.Apagada == nil || o.Apagada.CostoCentavos != 110_001 {
		t.Errorf("forzada con un costo nuevo sobre el escalón: %+v; quiero apagada", o.Apagada)
	}
}

// RF-14 RN-31: la escalera de un grupo suma las unidades de sus productos, con el mayor costo y el menor precio.
func TestEscalera_Grupo(t *testing.T) {
	c := arrancarOfertas(t)
	cola := c.producto("Gaseosa Cola 1,5 L", "NORMAL", 200_000, 100_000, "7790001000011", 0)
	lima := c.producto("Gaseosa Lima 1,5 L", "NORMAL", 200_000, 100_000, "7790001000028", 0)
	s, b := c.post("/api/grupos-precio", map[string]any{"nombre": "Gaseosas 1,5 L", "producto_id": cola})
	if s != http.StatusCreated {
		t.Fatalf("grupo = %d %s", s, b)
	}
	grupo := idDe(t, b, "")
	if s, b := c.post(fmt.Sprintf("/api/grupos-precio/%d/productos", grupo), map[string]any{"producto_id": lima}); s >= 300 {
		t.Fatalf("sumar al grupo = %d %s", s, b)
	}
	ejecutar(t, c.dir, "UPDATE producto SET precio_venta_centavos = 180000, costo_centavos = 140000 WHERE id = ?", lima)
	deGrupo := func(es []map[string]any) (int, []byte) {
		return c.post("/api/ofertas", ofertaBody("Gaseosas por escalera", "ESCALERA", nil,
			map[string]any{"escalones": es, "grupo_precio_id": grupo}))
	}

	s, b = deGrupo(escalones(2, 190_000))
	if s != http.StatusBadRequest {
		t.Fatalf("sobre el menor precio = %d %s", s, b)
	}
	quiereCodigo(t, s, b, s, "datos_invalidos")
	if !strings.Contains(string(b), "El precio de cada escalón tiene que ser menor al normal ($1.800).") {
		t.Errorf("mensaje = %s", b)
	}
	s, b = deGrupo(escalones(2, 160_000))
	if s != http.StatusConflict {
		t.Fatalf("bajo el piso del mayor costo = %d %s", s, b)
	}
	errorHTTP(t, b, "bajo_piso", "El escalón de 2 o más pide al menos $1.610.")
	if s, b = deGrupo(escalones(2, 170_000, 3, 165_000)); s != http.StatusCreated {
		t.Fatalf("grupo = %d %s", s, b)
	}
	exigirTotal(t, "1 cola", c.leer("7790001000011", 1), 200_000)
	exigirTotal(t, "cola + lima", c.leer("7790001000028", 1), 340_000)
	v := c.leer("7790001000011", 1)
	exigirTotal(t, "2 cola + 1 lima", v, 495_000)
	v = c.ventaPost(fmt.Sprintf("/api/caja/ticket/items/%d/supr", v.linea(t, "Gaseosa Lima 1,5 L").ID), nil)
	exigirTotal(t, "sin la lima", v, 340_000)
}

// RN-18: escalera contra precio y por cantidad del mismo producto: siempre lo más conveniente para el cliente.
func TestEscalera_CompiteConPrecioYCantidad_RN18(t *testing.T) {
	c := arrancarOfertas(t)
	prod := c.producto("Galletitas", "NORMAL", 100_000, 50_000, "7795200000011", 0)
	for _, cuerpo := range []map[string]any{
		ofertaBody("A $850", "PRECIO", []itemOf{{prod, 1000, "ITEM"}}, map[string]any{"precio_centavos": 85_000}),
		ofertaBody("3 x $2.400", "CANTIDAD", []itemOf{{prod, 1000, "ITEM"}}, map[string]any{"precio_centavos": 240_000, "cantidad_minima": 3}),
		escalera("Escalera", prod, escalones(2, 90_000, 6, 75_000), nil),
	} {
		if s, b := c.post("/api/ofertas", cuerpo); s != http.StatusCreated {
			t.Fatalf("oferta = %d %s", s, b)
		}
	}
	// 1 y 2: precio; 3: cantidad; 6 y 7: escalera (7 × $750 contra 2 juegos + $850 = $5.650).
	for i, total := range []int64{85_000, 170_000, 240_000} {
		exigirTotal(t, fmt.Sprintf("%d unidades", i+1), c.leer("7795200000011", 1), total)
	}
	v := c.leer("7795200000011", 3)
	exigirTotal(t, "6 unidades", v, 450_000)
	v = c.leer("7795200000011", 1)
	exigirTotal(t, "7 unidades", v, 525_000)
	c.cobrarEfectivo(525_000)
}

// CP-143 RN-18: 6 a $1.490 y quiere devolver 5: las 6 juntas o ninguna. La NC no supera la factura.
func TestCP143_DevolucionDeEscalera(t *testing.T) {
	c := arrancarOfertas(t)
	configurarFacturaC(t, c)
	c.leche()
	c.producto("Pan", "NORMAL", 100_000, 90_000, "7795200000035", 0)
	prod := int64(consultar(t, c.dir, "SELECT id FROM producto WHERE nombre = ?", escNombre))
	c.crearEscalera(prod, nil)

	vender := func(leches int) (ventaEsc, int64) {
		c.leer("7795200000035", 1)
		v := c.leer(escCodigo, leches)
		if s, b := c.pedir("PUT", "/api/caja/ticket/factura", map[string]any{"facturar": true}, c.origin); s != http.StatusOK {
			t.Fatalf("facturar = %d %s", s, b)
		}
		c.cobrarEfectivo(v.Total)
		esperarQue(t, "factura con CAE", func() bool {
			return consultar(t, c.dir, `SELECT count(*) FROM comprobante_fiscal
				WHERE venta_id = ? AND tipo_cbte = 11 AND estado = 'FacturadaCAE'`, v.ID) == 1
		})
		return v, v.linea(t, escNombre).ID
	}
	devolver := func(v ventaEsc, clave string, item, milesimas int64) (int, []byte) {
		return c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), map[string]any{"motivo": "No la quiso", "total": false,
			"clave_solicitud": clave, "pin": pinBueno, "items": []map[string]any{{"item_id": item, "cantidad_milesimas": milesimas}}})
	}
	nc := func(v ventaEsc, monto int64) {
		t.Helper()
		esperarQue(t, "nota de crédito con CAE", func() bool {
			return consultar(t, c.dir, `SELECT count(*) FROM comprobante_fiscal
				WHERE venta_id = ? AND tipo_cbte = 13 AND estado = 'FacturadaCAE'`, v.ID) == 1
		})
		emitido := int64(consultar(t, c.dir, "SELECT sum(monto_centavos) FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = 13", v.ID))
		factura := int64(consultar(t, c.dir, "SELECT sum(monto_centavos) FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = 11", v.ID))
		if emitido != monto || factura != v.Total || emitido > factura {
			t.Errorf("NC %d sobre factura %d; quiero %d sobre %d", emitido, factura, monto, v.Total)
		}
	}

	v, linea := vender(6)
	exigirTotal(t, "6 + pan", v, 994_000)
	s, b := devolver(v, "cinco", linea, 5000)
	quiereCodigo(t, s, b, s, "oferta_incompleta")
	if s < 400 || consultar(t, c.dir, "SELECT count(*) FROM devolucion WHERE venta_id = ?", v.ID) != 0 ||
		consultar(t, c.dir, "SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13") != 0 {
		t.Fatalf("devolver 5 = %d %s; no tiene que quedar nada", s, b)
	}
	if s, b := devolver(v, "seis", linea, 6000); s != http.StatusCreated {
		t.Fatalf("devolver 6 = %d %s", s, b)
	}
	if m := consultar(t, c.dir, "SELECT monto_centavos FROM devolucion WHERE venta_id = ?", v.ID); m != 894_000 {
		t.Errorf("devuelto = %d; quiero 894000", m)
	}
	nc(v, 894_000)

	// Una sola unidad no tiene AJUSTE: se devuelve sola por lo que se pagó.
	v, linea = vender(1)
	exigirTotal(t, "1 + pan", v, 285_000)
	if s, b := devolver(v, "una", linea, 1000); s != http.StatusCreated {
		t.Fatalf("devolver 1 = %d %s", s, b)
	}
	nc(v, 185_000)
}

// configurarFacturaC deja un CUIT monotributista con punto de venta y certificado de prueba (ARCA falso).
func configurarFacturaC(t *testing.T, c cajaOfertas) {
	t.Helper()
	const cuit = "20123456786"
	if s, b := c.pedir("POST", "/api/cuits", map[string]any{"cuit": cuit, "razon_social": "Almacén", "pin": pinBueno}, c.origin); s != http.StatusCreated {
		t.Fatalf("CUIT = %d %s", s, b)
	}
	if s, b := c.pedir("PUT", "/api/fiscal/cuits/"+cuit, map[string]any{"domicilio": "Calle Falsa 123",
		"inicio_actividades": "2020-01-01", "iibb": "901-000001-0", "punto_venta": 1, "categoria": "C", "pin": pinBueno}, c.origin); s != http.StatusOK {
		t.Fatalf("datos fiscales = %d %s", s, b)
	}
	par, err := certprueba.Generar(cuit, time.Now().AddDate(0, 0, 200))
	if err != nil {
		t.Fatal(err)
	}
	if s, b := c.pedir("POST", "/api/fiscal/cuits/"+cuit+"/certificado", map[string]any{"cert_pem": string(par.CertPEM),
		"clave_pem": string(par.ClavePEM), "pin": pinBueno}, c.origin); s != http.StatusOK {
		t.Fatalf("certificado = %d %s", s, b)
	}
}

type previaHTTP struct {
	TotalActual int64    `json:"total_actual_centavos"`
	Ajuste      int64    `json:"ajuste_centavos"`
	TotalNuevo  int64    `json:"total_nuevo_centavos"`
	BajoMargen  []string `json:"oferta_bajo_margen"`
}

// RN-31 RN-21: la previa avisa el renglón con oferta que el descuento a mano deja bajo el margen; no frena ni cambia
// el ajuste y no dice costos.
func TestEscalera_PreviaAvisaBajoMargen_RN31(t *testing.T) {
	c := arrancarOfertas(t)
	c.leche()
	c.producto("Pan", "NORMAL", 100_000, 90_000, "7795200000035", 0)
	s, b := c.post("/api/ofertas", ofertaBody("Leche a $1.500", "PRECIO",
		[]itemOf{{int64(consultar(t, c.dir, "SELECT id FROM producto WHERE nombre = ?", escNombre)), 1000, "ITEM"}},
		map[string]any{"precio_centavos": 150_000}))
	if s != http.StatusCreated {
		t.Fatalf("oferta = %d %s", s, b)
	}
	c.leer("7795200000035", 1)
	v := c.leer(escCodigo, 1)
	exigirTotal(t, "leche + pan", v, 250_000)
	linea := v.linea(t, escNombre).ID

	previa := func(tipo, alcance, modo string, valor int64, item any) previaHTTP {
		t.Helper()
		cuerpo := map[string]any{"tipo": tipo, "alcance": alcance, "modo": modo, "valor": valor, "item_id": item}
		s, b := c.post("/api/caja/ticket/ajustes/previa", cuerpo)
		var claves map[string]json.RawMessage
		var p previaHTTP
		if s != http.StatusOK || json.Unmarshal(b, &claves) != nil || json.Unmarshal(b, &p) != nil {
			t.Fatalf("previa = %d %s", s, b)
		}
		if len(claves) != 4 || p.BajoMargen == nil {
			t.Errorf("previa = %s; quiero los tres importes y oferta_bajo_margen como lista", b)
		}
		return p
	}
	// Piso de la leche: $1.380. Con $400 de $2.500 le quedan $1.260; con $100, $1.440.
	if p := previa("DESCUENTO", "TOTAL", "IMPORTE", 40_000, nil); !slices.Equal(p.BajoMargen, []string{escNombre}) ||
		p.TotalActual != 250_000 || p.TotalNuevo != 210_000 {
		t.Errorf("$400 al total = %+v", p)
	}
	if p := previa("DESCUENTO", "TOTAL", "IMPORTE", 10_000, nil); len(p.BajoMargen) != 0 {
		t.Errorf("$100 al total = %+v; quiero sin aviso", p)
	}
	if p := previa("DESCUENTO", "ITEM", "IMPORTE", 20_000, linea); !slices.Equal(p.BajoMargen, []string{escNombre}) {
		t.Errorf("$200 a la leche = %+v", p)
	}
	if p := previa("RECARGO", "TOTAL", "IMPORTE", 40_000, nil); len(p.BajoMargen) != 0 {
		t.Errorf("recargo = %+v; quiero sin aviso", p)
	}
	// No frena: el ajuste se aplica igual.
	v = c.ventaPost("/api/caja/ticket/ajustes", map[string]any{"tipo": "DESCUENTO", "alcance": "TOTAL", "modo": "IMPORTE",
		"valor": 40_000, "descripcion": "Desc", "pin": pinBueno})
	if v.Total != 210_000 {
		t.Errorf("con el descuento = %d; quiero 210000", v.Total)
	}
}

type porEscaleraHTTP struct {
	OfertaID       int64 `json:"oferta_id"`
	CantidadDesde  int64 `json:"cantidad_desde"`
	PrecioCentavos int64 `json:"precio_centavos"`
}

// exigirPorEscalera: el campo está siempre; quiero nil = null.
func exigirPorEscalera(t *testing.T, donde string, m map[string]json.RawMessage, quiero *porEscaleraHTTP) {
	t.Helper()
	crudo, esta := m["oferta_escalera"]
	var p *porEscaleraHTTP
	if !esta || json.Unmarshal(crudo, &p) != nil || !reflect.DeepEqual(p, quiero) {
		t.Errorf("%s: oferta_escalera = %s (presente %v); quiero %+v", donde, crudo, esta, quiero)
	}
}

// RF-30 RF-63: búsqueda, panel, consultor y ficha muestran la escalera; la ficha nunca a $0.
func TestEscalera_Lecturas(t *testing.T) {
	c := arrancarOfertas(t)
	leche := c.leche()
	pan := c.producto("Pan", "NORMAL", 100_000, 90_000, "7795200000035", 0)
	id := c.crearEscalera(leche, map[string]any{"vigencia_hasta": "2030-01-06T02:59:59.999Z"})
	primero := &porEscaleraHTTP{id, 2, 175_000}

	// delProducto elige por producto_id: hay otros con el mismo nombre (el genérico «Pan») o en el panel.
	delProducto := func(donde string, lista []map[string]json.RawMessage, producto int64) map[string]json.RawMessage {
		for _, m := range lista {
			if string(m["producto_id"]) == strconv.FormatInt(producto, 10) {
				return m
			}
		}
		t.Fatalf("%s sin el producto %d: %s", donde, producto, lista)
		return nil
	}
	buscar := func(texto string, producto int64) map[string]json.RawMessage {
		s, b := c.get("/api/caja/busqueda?tipo=nombre&texto=" + texto)
		var r struct {
			Resultados []map[string]json.RawMessage `json:"resultados"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
			t.Fatalf("búsqueda %s = %d %s", texto, s, b)
		}
		return delProducto("búsqueda "+texto, r.Resultados, producto)
	}
	exigirPorEscalera(t, "búsqueda", buscar("leche", leche), primero)
	exigirPorEscalera(t, "búsqueda sin oferta", buscar("pan", pan), nil)

	// En la primera posición libre del turno.
	ejecutar(t, c.dir, `INSERT INTO caja_turno_mas_usado (turno_id, posicion, producto_id, created_at)
		SELECT id, 1 + COALESCE((SELECT MAX(posicion) FROM caja_turno_mas_usado WHERE turno_id = caja_turno.id), 0),
			?, '2026-01-01T00:00:00.000Z' FROM caja_turno WHERE estado = 'ABIERTO'`, leche)
	s, b := c.get("/api/caja/panel")
	var panel struct {
		MasUsados []map[string]json.RawMessage `json:"mas_usados"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &panel) != nil {
		t.Fatalf("panel = %d %s", s, b)
	}
	exigirPorEscalera(t, "panel", delProducto("panel", panel.MasUsados, leche), primero)

	consulta := func(ruta string) map[string]json.RawMessage {
		s, b := c.get(ruta)
		var r struct {
			Producto map[string]json.RawMessage `json:"producto"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Producto == nil {
			t.Fatalf("GET %s = %d %s", ruta, s, b)
		}
		return r.Producto
	}
	exigirPorEscalera(t, "consultor", consulta("/api/caja/consultor/"+escCodigo+"?origen=lector"), primero)

	// Por código de teclado solo entran genéricos y PLU, que no admiten escalera: el campo va igual, en null.
	c.producto("Queso", "PESABLE", 1_200_000, 800_000, "", 101)
	exigirPorEscalera(t, "genérico por código", consulta("/api/caja/ticket/codigo/02"), nil)
	exigirPorEscalera(t, "PLU por código", consulta("/api/caja/ticket/codigo/101"), nil)

	s, b = c.get("/api/caja/consultor/" + escCodigo + "/extra?origen=lector")
	var extra struct {
		Oferta *string `json:"oferta"`
	}
	const texto = "2 o más: $1.750 c/u · 3 o más: $1.650 c/u · 6 o más: $1.490 c/u hasta el 05/01"
	if s != http.StatusOK || json.Unmarshal(b, &extra) != nil || extra.Oferta == nil || *extra.Oferta != texto {
		t.Errorf("consultor extra = %d %s; quiero %q", s, b, texto)
	}

	ficha := func(id int64) map[string]json.RawMessage {
		s, b := c.get("/api/productos/" + strconv.FormatInt(id, 10) + "/ventas-resumen")
		var r struct {
			Oferta map[string]json.RawMessage `json:"oferta_vigente"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
			t.Fatalf("ficha = %d %s", s, b)
		}
		return r.Oferta
	}
	o := ficha(leche)
	var es []escalonHTTP
	if o == nil || string(o["precio_centavos"]) != "null" || json.Unmarshal(o["escalones"], &es) != nil ||
		!slices.Equal(es, pesosEsc(2, 175_000, 3, 165_000, 6, 149_000)) {
		t.Errorf("ficha oferta_vigente = %v", o)
	}
	if o := ficha(pan); o != nil {
		t.Errorf("ficha del pan = %v; quiero sin oferta", o)
	}

	// Con una oferta de precio a $1.700, el primer escalón que mejora es el de 3.
	if s, b := c.post("/api/ofertas", ofertaBody("Leche a $1.700", "PRECIO", []itemOf{{leche, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 170_000})); s != http.StatusCreated {
		t.Fatalf("oferta de precio = %d %s", s, b)
	}
	exigirPorEscalera(t, "búsqueda con precio", buscar("leche", leche), &porEscaleraHTTP{id, 3, 165_000})
}

// RF-93: «Cómo le fue» cuenta los tickets por escalón alcanzado.
func TestEscalera_TicketsPorEscalon(t *testing.T) {
	c := arrancarOfertas(t)
	id := c.crearEscalera(c.leche(), nil)
	for _, n := range []int{1, 1, 2, 4, 6} {
		c.cobrarEfectivo(c.leer(escCodigo, n).Total)
	}
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d/resultado", id))
	type fila struct {
		CantidadDesde int64 `json:"cantidad_desde"`
		Tickets       int64 `json:"tickets"`
	}
	var r struct {
		Ventas int64  `json:"ventas_asociadas"`
		Filas  []fila `json:"tickets_por_escalon"`
	}
	quiero := []fila{{1, 2}, {2, 1}, {3, 1}, {6, 1}}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Ventas != 5 || !slices.Equal(r.Filas, quiero) {
		t.Errorf("resultado = %d %s; quiero 5 ventas y %+v", s, b, quiero)
	}
}

// RF-93 RF-09: los tickets se cuentan con lo que quedó después de devolver; un pack no suma y una venta anulada o con
// todas las unidades devueltas no cuenta.
func TestEscalera_TicketsPorEscalon_ConDevoluciones(t *testing.T) {
	c := arrancarOfertas(t)
	leche := c.leche()
	c.producto("Pan", "NORMAL", 100_000, 90_000, "7795200000035", 0)
	const pack = "7790742000024"
	if s, b := c.post(fmt.Sprintf("/api/productos/%d/codigos", leche),
		map[string]any{"codigo": pack, "unidades_por_pack": 6, "precio_pack_centavos": 1_000_000}); s != http.StatusCreated {
		t.Fatalf("código del pack = %d %s", s, b)
	}
	id := c.crearEscalera(leche, nil)

	// vender cobra un ticket con esas leches, más lo que se lea antes.
	vender := func(leches int, otros ...string) ventaEsc {
		for _, codigo := range otros {
			c.leer(codigo, 1)
		}
		v := c.leer(escCodigo, leches)
		c.cobrarEfectivo(v.Total)
		return v
	}
	devolver := func(v ventaEsc, clave, nombre string, milesimas int64) {
		t.Helper()
		cuerpo := map[string]any{"motivo": "No la quiso", "total": false, "clave_solicitud": clave, "pin": pinBueno,
			"items": []map[string]any{{"item_id": v.linea(t, nombre).ID, "cantidad_milesimas": milesimas}}}
		if s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), cuerpo); s != http.StatusCreated {
			t.Fatalf("devolución %s = %d %s", clave, s, b)
		}
	}

	vender(1)                                                // 1 unidad
	vender(1, pack)                                          // 1 suelta: las 6 del pack no suman
	devolver(vender(2, "7795200000035"), "pan", "Pan", 1000) // DevueltaParcial con sus 2 leches
	vender(3)
	vender(6)
	devolver(vender(6, "7795200000035"), "seis", escNombre, 6000) // sin leches: no cuenta
	anulada := vender(4)
	if s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", anulada.ID), map[string]any{"motivo": "Se arrepintió",
		"total": true, "items": []any{}, "clave_solicitud": "todo", "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("devolución total = %d %s", s, b)
	}
	// Con la leche a $1.600 ningún escalón alcanzado mejora el precio: la línea queda sin AJUSTE y se devuelve de a una.
	ejecutar(t, c.dir, "UPDATE producto SET precio_venta_centavos = 160000 WHERE id = ?", leche)
	sinAjuste := vender(3)
	exigirTotal(t, "3 sin ajuste", sinAjuste, 480_000)
	devolver(sinAjuste, "una", escNombre, 1000) // quedan 2

	for clave, quiero := range map[string]int{"DevueltaParcial": 3, "Anulada": 1} {
		if n := consultar(t, c.dir, "SELECT count(*) FROM venta WHERE estado = ?", clave); n != quiero {
			t.Fatalf("ventas %s = %d; quiero %d", clave, n, quiero)
		}
	}
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d/resultado", id))
	type fila struct {
		CantidadDesde int64 `json:"cantidad_desde"`
		Tickets       int64 `json:"tickets"`
	}
	var r struct {
		Filas []fila `json:"tickets_por_escalon"`
	}
	quiero := []fila{{1, 2}, {2, 2}, {3, 1}, {6, 1}}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || !slices.Equal(r.Filas, quiero) {
		t.Errorf("resultado = %d %s; quiero %+v", s, b, quiero)
	}
}

// CP-143 RN-18: escalera de grupo. Devolver un solo sabor de los que entraron juntos no se puede.
func TestCP143_DevolucionDeEscaleraDeGrupo(t *testing.T) {
	c := arrancarOfertas(t)
	cola := c.producto("Gaseosa Cola 1,5 L", "NORMAL", 200_000, 100_000, "7790001000011", 0)
	lima := c.producto("Gaseosa Lima 1,5 L", "NORMAL", 200_000, 100_000, "7790001000028", 0)
	s, b := c.post("/api/grupos-precio", map[string]any{"nombre": "Gaseosas 1,5 L", "producto_id": cola})
	if s != http.StatusCreated {
		t.Fatalf("grupo = %d %s", s, b)
	}
	grupo := idDe(t, b, "")
	if s, b := c.post(fmt.Sprintf("/api/grupos-precio/%d/productos", grupo), map[string]any{"producto_id": lima}); s >= 300 {
		t.Fatalf("sumar al grupo = %d %s", s, b)
	}
	if s, b := c.post("/api/ofertas", ofertaBody("Gaseosas por escalera", "ESCALERA", nil,
		map[string]any{"escalones": escalones(2, 170_000), "grupo_precio_id": grupo})); s != http.StatusCreated {
		t.Fatalf("oferta = %d %s", s, b)
	}
	c.leer("7790001000011", 1)
	v := c.leer("7790001000028", 1)
	exigirTotal(t, "cola + lima", v, 340_000)
	c.cobrarEfectivo(340_000)

	devolver := func(clave string, nombres ...string) (int, []byte) {
		var items []map[string]any
		for _, n := range nombres {
			items = append(items, map[string]any{"item_id": v.linea(t, n).ID, "cantidad_milesimas": 1000})
		}
		return c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", v.ID), map[string]any{"motivo": "No la quiso", "total": false,
			"clave_solicitud": clave, "pin": pinBueno, "items": items})
	}
	for clave, sabor := range map[string]string{"solo-cola": "Gaseosa Cola 1,5 L", "solo-lima": "Gaseosa Lima 1,5 L"} {
		s, b := devolver(clave, sabor)
		if s < 400 {
			t.Fatalf("devolver solo %s = %d %s; quiero rechazo", sabor, s, b)
		}
		quiereCodigo(t, s, b, s, "oferta_incompleta")
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM devolucion WHERE venta_id = ?", v.ID); n != 0 {
		t.Fatalf("devoluciones = %d; quiero 0", n)
	}
	if s, b := devolver("los-dos", "Gaseosa Cola 1,5 L", "Gaseosa Lima 1,5 L"); s != http.StatusCreated {
		t.Fatalf("devolver los dos = %d %s", s, b)
	}
	if m := consultar(t, c.dir, "SELECT monto_centavos FROM devolucion WHERE venta_id = ?", v.ID); m != 340_000 {
		t.Errorf("devuelto = %d; quiero 340000", m)
	}
}

// RF-16 RF-57: cartel propio, modelo subido rechazado, «imprimir las vigentes» y texto para mandar.
func TestEscalera_CartelYPublicacion(t *testing.T) {
	c := arrancarOfertas(t)
	leche := c.leche()
	id := c.crearEscalera(leche, nil)
	type partes struct {
		OfertaID  int64               `json:"oferta_id"`
		Version   string              `json:"version"`
		Tipo      string              `json:"tipo"`
		Precio    *int64              `json:"precio_centavos"`
		Antes     *int64              `json:"antes_centavos"`
		Escalones []escalonHTTP       `json:"escalones"`
		Modelos   map[string][]string `json:"modelos"`
	}
	cartel := func() partes {
		s, b := c.get(fmt.Sprintf("/api/ofertas/%d/cartel", id))
		var p partes
		if s != http.StatusOK || json.Unmarshal(b, &p) != nil {
			t.Fatalf("cartel = %d %s", s, b)
		}
		return p
	}
	todos := pesosEsc(2, 175_000, 3, 165_000, 6, 149_000)
	p := cartel()
	quieroModelos := map[string][]string{"vertical": {"escalera"}, "horizontal": {}, "tira": {}, "a4": {}}
	if p.Tipo != "ESCALERA" || p.Precio != nil || p.Antes == nil || *p.Antes != 185_000 || !slices.Equal(p.Escalones, todos) ||
		!reflect.DeepEqual(p.Modelos, quieroModelos) || len(p.Version) != 16 {
		t.Errorf("partes = %+v", p)
	}

	s, b := c.get("/api/ofertas/carteles?vigentes=1")
	var lote struct {
		Carteles []partes `json:"carteles"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &lote) != nil || len(lote.Carteles) != 1 || lote.Carteles[0].OfertaID != id ||
		!slices.Equal(lote.Carteles[0].Escalones, todos) {
		t.Errorf("vigentes = %d %s", s, b)
	}

	s, b = c.post("/api/carteles/modelos", map[string]any{"nombre": "Cartel grande", "svg": `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 576 200">` +
		`<text x="10" y="120" font-family="Liberation Sans" font-size="80" fill="black">{{precio}}</text>` +
		`<text x="10" y="180" font-size="20" fill="black">{{nombre}}</text></svg>`})
	var m struct {
		Modelo struct {
			ID int64 `json:"id"`
		} `json:"modelo"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &m) != nil || m.Modelo.ID == 0 {
		t.Fatalf("modelo = %d %s", s, b)
	}
	imprimir := fmt.Sprintf("/api/carteles/imprimir?copias=1&oferta_id=%d&version=%s", id, p.Version)
	s, _, b = c.pedirBinario("POST", fmt.Sprintf("%s&modelo_id=%d", imprimir, m.Modelo.ID), pngDeAlto(t, 200))
	if s != http.StatusBadRequest {
		t.Fatalf("con modelo subido = %d %s", s, b)
	}
	errorHTTP(t, b, "datos_invalidos", "Esta oferta usa su propio cartel.")
	if s, _, b := c.pedirBinario("POST", imprimir, pngDeCartel(t)); s != http.StatusCreated {
		t.Errorf("imprimir = %d %s", s, b)
	}

	s, pub, b := c.publicacion(id)
	var conEsc struct {
		Escalones []escalonHTTP `json:"escalones"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &conEsc) != nil || pub.PrecioCentavos != nil || !slices.Equal(conEsc.Escalones, todos) {
		t.Fatalf("publicación = %d %s", s, b)
	}
	linea := "• " + escNombre + ": 2 o más a $1.750 c/u, 3 o más a $1.650 c/u, 6 o más a $1.490 c/u"
	if texto := strings.ReplaceAll(pub.TextoPropuesto, "*", ""); !slices.Contains(strings.Split(texto, "\n"), linea) {
		t.Errorf("texto_propuesto = %q; quiero el renglón %q", pub.TextoPropuesto, linea)
	}

	// La versión cambia con un escalón.
	if s, b := c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", id),
		escalera("Leche por escalera", leche, escalones(2, 175_000, 3, 165_000, 6, 148_000), nil), c.origin); s != http.StatusOK {
		t.Fatalf("editar = %d %s", s, b)
	}
	if q := cartel(); q.Version == p.Version {
		t.Errorf("la versión no cambió con el escalón: %s", q.Version)
	}
}

// RF-95: la copia del celular no manda la escalera como oferta; la nombra en «no_aplican».
// RN-30: el Encargado y el celular no arman escaleras.
func TestEscalera_EnElCelular(t *testing.T) {
	p, marta, _ := conEncargado(t)
	yogures := p.ofertaDeYogures()
	leche := p.producto("Leche", "NORMAL", 185_000, 120_000)
	s, b := p.post("/api/ofertas", escalera("Leche por escalera", leche, escalones(2, 175_000), nil))
	if s != http.StatusCreated {
		t.Fatalf("escalera = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")

	for quien, tel := range map[string]*telefono{"Cajero": p.anaTel, "Encargado": marta} {
		r, crudo := tel.pide("GET", "/api/celular/copia/ofertas", nil, http.StatusOK)
		l := porID(lista(t, r, "ofertas"))
		if len(l) != 1 || l[yogures] == nil {
			t.Fatalf("%s: ofertas = %s", quien, crudo)
		}
		if _, esta := r["no_aplican"]; !esta {
			t.Fatalf("%s: falta no_aplican: %s", quien, crudo)
		}
		fuera := lista(t, r, "no_aplican")
		if len(fuera) != 1 {
			t.Fatalf("%s: no_aplican = %s", quien, crudo)
		}
		clavesDe(t, "no_aplican", fuera[0], "id", "titulo", "vigencia_desde", "vigencia_hasta", "dias_semana")
		campos(t, "no_aplican", fuera[0], map[string]any{"id": id, "titulo": "Leche por escalera"})
	}

	cuerpo := conClave(ofertaCel("Leche", "ESCALERA", leche, 0, map[string]any{"escalones": escalones(2, 175_000)}), "esc-1")
	s, b = marta.pedir("POST", "/api/celular/ofertas", cuerpo)
	quiereCodigo(t, s, b, http.StatusBadRequest, "datos_invalidos")
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE tipo = 'ESCALERA'"); n != 1 {
		t.Errorf("escaleras = %d; quiero solo la de la PC", n)
	}
}

// Las ofertas de siempre responden igual que antes, con «escalones» vacío.
func TestEscalera_LasDemasOfertas_SinEscalones(t *testing.T) {
	c := arrancarOfertas(t)
	_, id := c.ofertaPrecio("Yerba", "7795200000011", nil)
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d", id))
	var o struct {
		Escalones  json.RawMessage `json:"escalones"`
		Evaluacion struct {
			Escalones json.RawMessage `json:"escalones"`
		} `json:"evaluacion"`
		Precio int64 `json:"precio_centavos"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &o) != nil || string(o.Escalones) != "[]" ||
		string(o.Evaluacion.Escalones) != "[]" || o.Precio != 180_000 {
		t.Errorf("oferta de precio = %d %s", s, b)
	}
	s, b = c.get(fmt.Sprintf("/api/ofertas/%d/resultado", id))
	var r struct {
		Filas json.RawMessage `json:"tickets_por_escalon"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || string(r.Filas) != "[]" {
		t.Errorf("resultado = %d %s", s, b)
	}
}
