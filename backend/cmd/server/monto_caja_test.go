// T-NUE-160 (tanda 2a): el descuento por monto en la caja. RF-14, RF-63, RF-84, RN-06, RN-08, RN-18, RN-31, RNF-14,
// CP-136, CP-137, CP-145.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

type mtItem struct {
	itemEsc
	Ajustado *int64 `json:"item_ajustado_id"`
}

type mtDescuento struct {
	OfertaID int64 `json:"oferta_id"`
	PB       int64 `json:"descuento_pb"`
	Minimo   int64 `json:"monto_minimo_centavos"`
	Base     int64 `json:"base_centavos"`
	Importe  int64 `json:"importe_centavos"`
}

type mtPausa struct {
	ItemID      int64  `json:"item_id"`
	Descripcion string `json:"descripcion"`
	Importe     int64  `json:"importe_centavos"`
}

type mtVenta struct {
	ID        int64        `json:"id"`
	Total     int64        `json:"total_final_centavos"`
	Items     []mtItem     `json:"items"`
	Descuento *mtDescuento `json:"descuento_monto"`
	Pausa     []mtPausa    `json:"descuentos_en_pausa"`
}

func (c cajaOfertas) mtPost(ruta string, cuerpo any) mtVenta {
	c.t.Helper()
	s, b := c.post(ruta, cuerpo)
	var r struct {
		Venta mtVenta `json:"venta"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Venta.ID == 0 {
		c.t.Fatalf("POST %s = %d %s", ruta, s, b)
	}
	return r.Venta
}

func (c cajaOfertas) mtLeer(codigo string, mult int) mtVenta {
	c.t.Helper()
	return c.mtPost("/api/caja/ticket/escanear", map[string]any{"codigo": codigo, "origen": "lector", "multiplicador": mult})
}

func (c cajaOfertas) mtAccion(id int64, accion string) mtVenta {
	c.t.Helper()
	return c.mtPost(fmt.Sprintf("/api/caja/ticket/items/%d/%s", id, accion), nil)
}

// lineas son los renglones vivos que no son ajustes, con ese nombre, en orden de carga.
func (v mtVenta) lineas(nombre string) []mtItem {
	var r []mtItem
	for _, it := range v.Items {
		if it.Tipo != "AJUSTE" && it.Cantidad > 0 && it.Descripcion == nombre {
			r = append(r, it)
		}
	}
	return r
}

// porRenglon suma el descuento por monto de cada renglón.
func (v mtVenta) porRenglon() map[int64]int64 {
	m := map[int64]int64{}
	for _, it := range v.Items {
		if it.Tipo == "AJUSTE" && it.OfertaTipo != nil && *it.OfertaTipo == "MONTO" && it.Importe != 0 && it.Ajustado != nil {
			m[*it.Ajustado] += it.Importe
		}
	}
	return m
}

// exigirMonto comprueba el total y el descuento por monto (negativo, o 0 si no hay), en los ajustes y en el resumen.
func exigirMonto(t *testing.T, donde string, v mtVenta, total, descuento int64) {
	t.Helper()
	var suma int64
	for _, n := range v.porRenglon() {
		suma += n
	}
	var resumen int64
	if v.Descuento != nil {
		resumen = v.Descuento.Importe
	}
	if v.Total != total || suma != descuento || resumen != descuento {
		t.Errorf("%s: total %d, ajustes %d, resumen %d; quiero %d y %d (%+v)", donde, v.Total, suma, resumen, total, descuento, v.Items)
	}
}

func (c cajaOfertas) marcas(item int64) int {
	c.t.Helper()
	return consultar(c.t, c.dir, "SELECT count(*) FROM item_venta_monto WHERE item_venta_id = ?", item)
}

// cp136: 2 Yerbas a $7.500 (participan), 3 Aceites en oferta a $4.000 y 1 Pan que no llega al margen ($5.000).
type cp136 struct {
	c             cajaOfertas
	oferta, yerba int64
	aceite, pan   int64
}

func armarCP136(t *testing.T) cp136 {
	t.Helper()
	c := arrancarOfertas(t)
	e := cp136{c: c,
		yerba:  c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0),
		aceite: c.producto("Aceite", "NORMAL", 450_000, 200_000, mtCodAceite, 0),
		pan:    c.producto("Pan caro", "NORMAL", 500_000, 480_000, mtCodPan, 0),
	}
	s, b := c.post("/api/ofertas", ofertaBody("Aceite a $4.000", "PRECIO", []itemOf{{e.aceite, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 400_000}))
	if s != http.StatusCreated {
		t.Fatalf("oferta de aceite = %d %s", s, b)
	}
	e.oferta = c.crearMonto(3_000_000, 500, nil)
	return e
}

func (e cp136) ticket() mtVenta {
	e.c.t.Helper()
	e.c.mtLeer(mtCodYerba, 2)
	e.c.mtLeer(mtCodAceite, 3)
	return e.c.mtLeer(mtCodPan, 1)
}

// CP-136 RN-18: $750 de descuento, solo entre los renglones que suman $15.000; total $31.250.
func TestMonto_CP136_PorLaAPI(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	v := e.ticket()
	exigirMonto(t, "CP-136", v, 3_125_000, -75_000)
	yerba := v.lineas("Yerba")[0]
	if r := v.porRenglon(); len(r) != 1 || r[yerba.ID] != -75_000 {
		t.Errorf("repartido = %v; quiero todo en la Yerba (%d)", r, yerba.ID)
	}
	quiero := mtDescuento{OfertaID: e.oferta, PB: 500, Minimo: 3_000_000, Base: 1_500_000, Importe: -75_000}
	if v.Descuento == nil || *v.Descuento != quiero || v.Pausa == nil || len(v.Pausa) != 0 {
		t.Errorf("descuento_monto = %+v, en pausa %+v; quiero %+v y []", v.Descuento, v.Pausa, quiero)
	}
	if c.marcas(yerba.ID) != 1 || c.marcas(v.lineas("Pan caro")[0].ID) != 0 {
		t.Errorf("marcas: Yerba %d, Pan %d", c.marcas(yerba.ID), c.marcas(v.lineas("Pan caro")[0].ID))
	}
	c.cobrarEfectivo(3_125_000)
	if n := consultar(t, c.dir, "SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); n != 3_125_000 {
		t.Errorf("venta = %d", n)
	}
	if n := consultar(t, c.dir, `SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE' AND oferta_id = ?
		AND importe_centavos = -75000 AND monto_minimo_centavos = 3000000 AND monto_descuento_pb = 500`, v.ID, e.oferta); n != 1 {
		t.Errorf("la venta no guardó la regla")
	}
	s, b := c.get(fmt.Sprintf("/api/ventas/%d", v.ID))
	var det struct {
		Venta mtVenta `json:"venta"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &det) != nil || det.Venta.Descuento == nil || *det.Venta.Descuento != quiero {
		t.Errorf("detalle = %d %s", s, b)
	}
}

// RN-18 RN-06: el ticket de la lámina: $1.147,50 sobre $22.950 y se cobra $30.202,50.
func TestMonto_TicketDeLaLamina_PorLaAPI(t *testing.T) {
	c := arrancarOfertas(t)
	armar := mtTicketDeLaLamina(t, c)
	id := c.crearMonto(3_000_000, 500, nil)
	v := armar()
	exigirMonto(t, "lámina", v, 3_020_250, -114_750)
	if d := v.Descuento; d == nil || d.OfertaID != id || d.Base != 2_295_000 {
		t.Errorf("descuento_monto = %+v", d)
	}
	c.cobrarEfectivo(3_020_250)
}

// CP-145 RN-18: $20.000 de mercadería y $10.000 de envases: no hay descuento.
func TestMonto_CP145_LosEnvasesNoSuman(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 2_000_000, 1_000_000, mtCodYerba, 0)
	c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodYerba, 1)
	v := c.mtPost("/api/caja/ticket/senas-envases", map[string]any{"tipo": "ENVASE", "monto_centavos": 1_000_000})
	exigirMonto(t, "CP-145", v, 3_000_000, 0)
	if v.Descuento != nil {
		t.Errorf("descuento_monto = %+v; quiero null", v.Descuento)
	}
}

// RN-31 decisión 34: escaneo, botón o búsqueda, pesable por gramos y «+» marcan el renglón.
func TestMonto_CadaCaminoDeCargaMarca(t *testing.T) {
	c := arrancarOfertas(t)
	yerba := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	queso := c.producto("Queso", "PESABLE", 1_000_000, 500_000, "", 101)
	c.crearMonto(3_000_000, 500, nil)
	unica := func(donde string, v mtVenta, nombre string, cantidad int64) int64 {
		t.Helper()
		l := v.lineas(nombre)
		if len(l) != 1 || l[0].Cantidad != cantidad || c.marcas(l[0].ID) != 1 {
			t.Fatalf("%s: líneas %+v, marcas %d", donde, l, c.marcas(l[0].ID))
		}
		return l[0].ID
	}
	unica("escaneo", c.mtLeer(mtCodYerba, 1), "Yerba", 1000)
	unica("botón o búsqueda", c.mtPost("/api/caja/ticket/productos", map[string]any{"producto_id": yerba}), "Yerba", 2000)
	v := c.mtPost("/api/caja/ticket/pesables", map[string]any{"producto_id": queso, "gramos_milesimas": 1500})
	q := unica("pesable", v, "Queso", 1500)
	id := unica("yerba", v, "Yerba", 2000)
	v = c.mtAccion(id, "sumar")
	unica("+", v, "Yerba", 3000)
	// $22.500 + $15.000 = $37.500; 5 % = $1.875.
	exigirMonto(t, "los cuatro", v, 3_562_500, -187_500)
	if r := v.porRenglon(); r[id] != -112_500 || r[q] != -75_000 {
		t.Errorf("repartido = %v", r)
	}
}

// RN-31 decisión 34 D1: importe libre, pack, etiqueta con importe, importe tecleado y alta rápida suman para llegar
// (el pack, el libre, la etiqueta y el importe) y no reciben descuento.
func TestMonto_LoQueNoRecibe(t *testing.T) {
	c := arrancarOfertas(t)
	yerba := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	jamon := c.producto("Jamón", "PESABLE", 1_000_000, 500_000, "", 101)
	const pack = "7796000000045"
	if s, b := c.post(fmt.Sprintf("/api/productos/%d/codigos", yerba),
		map[string]any{"codigo": pack, "unidades_por_pack": 6, "precio_pack_centavos": 1_800_000}); s != http.StatusCreated {
		t.Fatalf("pack = %d %s", s, b)
	}
	c.crearMonto(3_000_000, 500, nil)
	marca := c.mtLeer(mtCodYerba, 1).lineas("Yerba")[0].ID // $7.500, la única que recibe

	c.mtLeer(pack, 1) // $18.000
	c.mtPost("/api/caja/ticket/escanear", map[string]any{"codigo": "02", "origen": "teclado", "multiplicador": 1,
		"importe_centavos": 150_000}) // $1.500
	c.mtPost("/api/caja/ticket/pesables", map[string]any{"producto_id": jamon, "importe_centavos": 180_000}) // $1.800
	c.mtLeer(etiquetaJamon1200, 1)                                                                           // $1.200
	catGeneral := consultar(t, c.dir, "SELECT id FROM categoria WHERE nombre = 'General'")
	s, b := c.post("/api/caja/ticket/producto-rapido", map[string]any{"codigo": "7796000000052", "nombre": "Alfajor",
		"precio_venta_centavos": 80_000, "costo_centavos": 10_000, "categoria_id": catGeneral}) // $800, producto nuevo
	var alta struct {
		Venta mtVenta `json:"venta"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &alta) != nil {
		t.Fatalf("alta rápida = %d %s", s, b)
	}
	v := alta.Venta

	// $7.500 + 18.000 + 1.500 + 1.800 + 1.200 + 800 = $30.800; 5 % solo de los $7.500.
	exigirMonto(t, "lo que no recibe", v, 3_042_500, -37_500)
	if d := v.Descuento; d == nil || d.Base != 750_000 {
		t.Errorf("descuento_monto = %+v; quiero sobre $7.500", d)
	}
	for _, it := range v.Items {
		if it.Tipo == "AJUSTE" {
			continue
		}
		quiero := 0
		if it.ID == marca {
			quiero = 1
		}
		if n := c.marcas(it.ID); n != quiero {
			t.Errorf("%q (%d): marcas %d; quiero %d", it.Descripcion, it.ID, n, quiero)
		}
	}
}

// D5: lo cargado antes de que empiece la oferta no recibe; lo de después, sí, en otro renglón.
func TestMonto_LaMarcaSeFijaAlCargar(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	id := c.crearMonto(1_000_000, 500, map[string]any{"estado": "BORRADOR"})
	c.mtLeer(mtCodYerba, 2)
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/activar", id), nil); s != http.StatusOK {
		t.Fatalf("activar = %d %s", s, b)
	}
	v := c.mtLeer(mtCodYerba, 1)
	exigirMonto(t, "2 sin marca + 1 marcada", v, 2_212_500, -37_500)
	if l := v.lineas("Yerba"); len(l) != 2 || c.marcas(l[0].ID) != 0 || c.marcas(l[1].ID) != 1 {
		t.Errorf("renglones = %+v", l)
	}
}

// RN-31 CP-135: el producto que sale con el ticket abierto conserva lo cargado; la unidad nueva va en otro renglón.
func TestMonto_ProductoQueSaleConElTicketAbierto(t *testing.T) {
	c := arrancarOfertas(t)
	yerba := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	prov := c.proveedor()
	c.crearMonto(1_000_000, 500, nil)
	exigirMonto(t, "antes", c.mtLeer(mtCodYerba, 2), 1_425_000, -75_000)
	c.comprar("sube", prov, costoDe{yerba, 700_000})
	v := c.mtLeer(mtCodYerba, 1)
	exigirMonto(t, "la nueva a precio lleno", v, 2_175_000, -75_000)
	if l := v.lineas("Yerba"); len(l) != 2 || c.marcas(l[1].ID) != 0 {
		t.Errorf("renglones = %+v", l)
	}
}

// RNF-14 decisión 34: en espera y retomado, y descartado y recuperado, conserva marcas y descuento.
func TestMonto_EnEsperaYRecuperado(t *testing.T) {
	for _, descartar := range []bool{false, true} {
		t.Run(fmt.Sprintf("descartado_%v", descartar), func(t *testing.T) {
			e := armarCP136(t)
			c := e.c
			e.ticket()
			s, b := c.post("/api/caja/ticket/espera", nil)
			if s != http.StatusOK {
				t.Fatalf("espera = %d %s", s, b)
			}
			id := idDe(t, b, "pausada")
			var v mtVenta
			if descartar {
				ruta := fmt.Sprintf("/api/ventas/%d/", id)
				if s, b := c.post(ruta+"descartar", map[string]any{"motivo": "otro"}); s >= 300 {
					t.Fatalf("descartar = %d %s", s, b)
				}
				v = c.mtPost(ruta+"recuperar", nil)
				v = c.mtPost(fmt.Sprintf("/api/caja/espera/%d/retomar", v.ID), nil)
			} else {
				v = c.mtPost(fmt.Sprintf("/api/caja/espera/%d/retomar", id), nil)
			}
			exigirMonto(t, "retomado", v, 3_125_000, -75_000)
			yerba := v.lineas("Yerba")[0].ID
			if c.marcas(yerba) != 1 {
				t.Errorf("la Yerba perdió la marca")
			}
			exigirMonto(t, "supr y sigue llegando o no", c.mtAccion(yerba, "supr"), 2_450_000, 0)
			exigirMonto(t, "vuelve a subir", c.mtAccion(yerba, "sumar"), 3_125_000, -75_000)
		})
	}
}

// Decisión 36: terminada con el ticket abierto, lo que tenía descuento lo conserva mientras llegue; lo nuevo no.
func TestMonto_TerminadaConElTicketAbierto(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 2_000_000, 1_000_000, mtCodYerba, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	exigirMonto(t, "2 cajones", c.mtLeer(mtCodYerba, 2), 3_800_000, -200_000)
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/finalizar", id), nil); s != http.StatusOK {
		t.Fatalf("finalizar = %d %s", s, b)
	}
	v := c.mtLeer(mtCodYerba, 1)
	exigirMonto(t, "el nuevo a precio lleno", v, 5_800_000, -200_000)
	l := v.lineas("Cajón")
	if len(l) != 2 || c.marcas(l[1].ID) != 0 {
		t.Fatalf("renglones = %+v", l)
	}
	c.mtAccion(l[1].ID, "supr")
	exigirMonto(t, "baja del monto", c.mtAccion(l[0].ID, "supr"), 2_000_000, 0)
	exigirMonto(t, "vuelve a llegar", c.mtLeer(mtCodYerba, 1), 3_900_000, -100_000)
}

type mtAviso struct {
	Aviso *struct {
		OfertaID    int64           `json:"oferta_id"`
		Tipo        string          `json:"tipo"`
		Falta       int64           `json:"falta_centavos"`
		Texto       string          `json:"texto"`
		Complemento json.RawMessage `json:"complemento"`
	} `json:"aviso"`
}

func (c cajaOfertas) mtAviso(query string) mtAviso {
	c.t.Helper()
	s, b := c.get("/api/caja/ofertas/aviso" + query)
	var a mtAviso
	if s != http.StatusOK || json.Unmarshal(b, &a) != nil {
		c.t.Fatalf("aviso = %d %s", s, b)
	}
	return a
}

// RF-84 decisión 36: «Le faltan $2.400…» desde el 90 %; «No, gracias» lo calla; mostrado y aceptado.
func TestMonto_Aviso(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Casi", "NORMAL", 2_760_000, 1_000_000, mtCodYerba, 0)
	c.producto("Chico", "NORMAL", 240_000, 100_000, mtCodAceite, 0)
	c.producto("Lejos", "NORMAL", 2_699_999, 1_000_000, mtCodPan, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodPan, 1)
	if a := c.mtAviso(""); a.Aviso != nil {
		t.Fatalf("un centavo bajo el 90 %%: aviso = %+v", a.Aviso)
	}
	if s, b := c.post("/api/caja/ticket/cancelar", map[string]any{"motivo": "Error de carga"}); s != http.StatusOK {
		t.Fatalf("cancelar = %d %s", s, b)
	}
	c.mtLeer(mtCodYerba, 1)
	a := c.mtAviso("").Aviso
	if a == nil || a.OfertaID != id || a.Tipo != "MONTO" || a.Falta != 240_000 || string(a.Complemento) != "null" ||
		a.Texto != "Le faltan $2.400 para el 5 % de descuento." {
		t.Fatalf("aviso = %+v", a)
	}
	if b := c.mtAviso(fmt.Sprintf("?omitir=%d", id)); b.Aviso != nil {
		t.Errorf("«No, gracias»: %+v", b.Aviso)
	}
	for _, que := range []string{"mostrado", "aceptado"} {
		if s, b := c.post("/api/caja/ofertas/aviso/"+que, map[string]any{"oferta_id": id}); s >= 300 {
			t.Errorf("%s = %d %s", que, s, b)
		}
	}
	v := c.mtLeer(mtCodAceite, 1)
	exigirMonto(t, "llegó", v, 2_850_000, -150_000)
	if a := c.mtAviso(""); a.Aviso != nil {
		t.Errorf("ya alcanzado: aviso = %+v", a.Aviso)
	}
}

type mtPrevia struct {
	previaHTTP
	Vale  json.RawMessage `json:"vale"`
	Monto *int64          `json:"descuento_monto_centavos"`
}

func mtAjuste(tipo, alcance, modo string, valor int64, item any) map[string]any {
	return map[string]any{"tipo": tipo, "alcance": alcance, "modo": modo, "valor": valor, "item_id": item}
}

func mtAMano(valor int64) map[string]any {
	return mtAjuste("DESCUENTO", "TOTAL", "IMPORTE", valor, nil)
}

// mtConPIN: aplicar un descuento a mano pide el PIN del Dueño (RN-21); la previa no.
func mtConPIN(cuerpo map[string]any) map[string]any {
	cuerpo["pin"] = pinBueno
	return cuerpo
}

func (c cajaOfertas) mtPrevia(cuerpo map[string]any) mtPrevia {
	c.t.Helper()
	s, b := c.post("/api/caja/ticket/ajustes/previa", cuerpo)
	var p mtPrevia
	if s != http.StatusOK || json.Unmarshal(b, &p) != nil {
		c.t.Fatalf("previa = %d %s", s, b)
	}
	return p
}

const mtAjustes = "/api/caja/ticket/ajustes"

// CP-137 RN-18: con $1.000 a mano queda solo el de $1.000; con $500 queda el de $750 y el de mano en pausa.
func TestMonto_CP137_DescuentoAMano(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	e.ticket()
	p := c.mtPrevia(mtAMano(100_000))
	if string(p.Vale) != `"MANO"` || p.TotalActual != 3_125_000 || p.TotalNuevo != 3_100_000 {
		t.Errorf("previa $1.000 = %+v vale %s", p, p.Vale)
	}
	v := c.mtPost(mtAjustes, mtConPIN(mtAMano(100_000)))
	exigirMonto(t, "$1.000", v, 3_100_000, 0)
	if v.Descuento != nil || len(v.Pausa) != 0 {
		t.Errorf("$1.000: descuento_monto %+v, pausa %+v", v.Descuento, v.Pausa)
	}

	e = armarCP136(t)
	c = e.c
	e.ticket()
	p = c.mtPrevia(mtAMano(50_000))
	if string(p.Vale) != `"MONTO"` || p.TotalNuevo != 3_125_000 || p.Monto == nil || (*p.Monto != 75_000 && *p.Monto != -75_000) {
		t.Errorf("previa $500 = %+v vale %s, monto %v", p, p.Vale, p.Monto)
	}
	v = c.mtPost(mtAjustes, mtConPIN(mtAMano(50_000)))
	exigirMonto(t, "$500", v, 3_125_000, -75_000)
	if len(v.Pausa) != 1 || v.Pausa[0].Importe != -50_000 || v.Pausa[0].Descripcion == "" {
		t.Fatalf("en pausa = %+v", v.Pausa)
	}
	if n := consultar(t, c.dir, `SELECT count(*) FROM item_venta WHERE id = ? AND en_pausa = 1 AND importe_centavos = 0
		AND cantidad_milesimas = 0 AND precio_unitario_centavos = -50000`, v.Pausa[0].ItemID); n != 1 {
		t.Errorf("la pausa no quedó guardada con su valor y en 0")
	}
	// Baja del monto: vuelve el de mano. Vuelve a llegar: otra vez en pausa.
	pan := v.lineas("Pan caro")[0].ID
	v = c.mtAccion(pan, "quitar")
	exigirMonto(t, "sin el pan", v, 2_650_000, 0)
	if len(v.Pausa) != 0 {
		t.Errorf("sin monto, en pausa = %+v", v.Pausa)
	}
	v = c.mtLeer(mtCodPan, 1)
	exigirMonto(t, "de nuevo", v, 3_125_000, -75_000)
	if len(v.Pausa) != 1 {
		t.Fatalf("en pausa = %+v", v.Pausa)
	}
	c.cobrarEfectivo(3_125_000)
}

// Decisión 35: el descuento en pausa se quita con la cruz y con Supr.
func TestMonto_QuitarElDescuentoEnPausa(t *testing.T) {
	for _, accion := range []string{"quitar", "supr"} {
		t.Run(accion, func(t *testing.T) {
			e := armarCP136(t)
			c := e.c
			e.ticket()
			v := c.mtPost(mtAjustes, mtConPIN(mtAMano(50_000)))
			if len(v.Pausa) != 1 {
				t.Fatalf("en pausa = %+v", v.Pausa)
			}
			v = c.mtAccion(v.Pausa[0].ItemID, accion)
			if len(v.Pausa) != 0 {
				t.Errorf("sigue en pausa: %+v", v.Pausa)
			}
			exigirMonto(t, "sin el de mano", v, 3_125_000, -75_000)
			exigirMonto(t, "y no vuelve", c.mtAccion(v.lineas("Pan caro")[0].ID, "quitar"), 2_700_000, 0)
		})
	}
}

// D2: un descuento a mano que le haría pagar más al cliente se rechaza, en la previa y al aplicar.
func TestMonto_RechazaSiElClientePagariaMas(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Cajón", "NORMAL", 3_000_000, 1_000_000, mtCodYerba, 0)
	c.crearMonto(3_000_000, 500, nil)
	item := c.mtLeer(mtCodYerba, 1).lineas("Cajón")[0].ID
	cuerpo := mtAjuste("DESCUENTO", "ITEM", "IMPORTE", 10_000, item)
	for _, ruta := range []string{mtAjustes + "/previa", mtAjustes} {
		s, b := c.post(ruta, cuerpo)
		if s != http.StatusBadRequest {
			t.Errorf("%s = %d %s; quiero 400", ruta, s, b)
			continue
		}
		errorHTTP(t, b, "datos_invalidos", "Con ese descuento el cliente pagaría más: pierde el descuento por monto.")
	}
	s, b := c.get("/api/caja/ticket")
	var r struct {
		Venta mtVenta `json:"venta"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		t.Fatalf("ticket = %d %s", s, b)
	}
	exigirMonto(t, "sin cambios", r.Venta, 2_850_000, -150_000)
}

// RN-18: el recargo a mano va sobre el total ya con el descuento; sin oferta de monto, «vale» es null.
func TestMonto_RecargoYPreviaSinMonto(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	e.ticket()
	v := c.mtPost(mtAjustes, mtAjuste("RECARGO", "TOTAL", "PORCENTAJE", 1000, nil))
	exigirMonto(t, "recargo 10 %", v, 3_437_500, -75_000)
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/finalizar", e.oferta), nil); s != http.StatusOK {
		t.Fatalf("finalizar = %d %s", s, b)
	}
	if s, b := c.post("/api/caja/ticket/cancelar", map[string]any{"motivo": "Error de carga"}); s != http.StatusOK {
		t.Fatalf("cancelar = %d %s", s, b)
	}
	c.mtLeer(mtCodYerba, 1)
	if p := c.mtPrevia(mtAMano(50_000)); string(p.Vale) != "null" || p.TotalNuevo != 700_000 {
		t.Errorf("previa sin monto = %+v vale %s", p, p.Vale)
	}
}

// mtEsperarNC espera «cuantos» comprobantes de ese tipo con CAE para la venta.
func mtEsperarNC(t *testing.T, c cajaOfertas, venta int64, tipo, cuantos int) {
	t.Helper()
	esperarQue(t, "comprobante con CAE", func() bool {
		return consultar(t, c.dir, `SELECT count(*) FROM comprobante_fiscal
			WHERE venta_id = ? AND tipo_cbte = ? AND estado = 'FacturadaCAE'`, venta, tipo) == cuantos
	})
}

// mtCobrarMixto: CP-136 con $10.000 en efectivo y $21.250 por QR a mano (se factura solo ese cobro).
func mtCobrarMixto(t *testing.T, e cp136) mtVenta {
	t.Helper()
	c := e.c
	configurarFacturaC(t, c)
	if s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": "Almacén MP",
		"admite_qr": true, "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cuenta = %d %s", s, b)
	}
	cuenta := consultar(t, c.dir, "SELECT max(id) FROM cuenta_cobro")
	v := e.ticket()
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 1_000_000, "efectivo_recibido_centavos": 1_000_000},
		{"medio": "QR", "monto_centavos": 2_125_000, "cuenta_cobro_id": cuenta},
	}}); s != http.StatusOK {
		t.Fatalf("cobro mixto = %d %s", s, b)
	}
	mtEsperarNC(t, c, v.ID, 11, 1)
	return v
}

// RN-08 CP-136: cobro mixto: la factura del pago digital va por su neto.
func TestMonto_CobroMixtoYFactura(t *testing.T) {
	e := armarCP136(t)
	c := e.c
	v := mtCobrarMixto(t, e)
	if n := consultar(t, c.dir, "SELECT sum(monto_centavos) FROM comprobante_fiscal WHERE venta_id = ? AND tipo_cbte = 11", v.ID); n != 2_125_000 {
		t.Errorf("facturado = %d; quiero 2125000", n)
	}
	if n := consultar(t, c.dir, "SELECT sum(monto_centavos) FROM pago WHERE venta_id = ?", v.ID); n != 3_125_000 {
		t.Errorf("pagado = %d; quiero 3125000", n)
	}
}

// mtFiar cobra CP-136 en fiado y devuelve la venta.
func mtFiar(t *testing.T, e cp136) mtVenta {
	t.Helper()
	c := e.c
	s, b := c.post("/api/clientes", map[string]any{"nombre": "Marta", "limite_centavos": 100_000_000})
	if s != http.StatusCreated {
		t.Fatalf("cliente = %d %s", s, b)
	}
	cliente := idDe(t, b, "cliente")
	e.ticket()
	v := c.mtPost("/api/caja/ticket/cliente", map[string]any{"cliente_id": cliente})
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "FIADO", "monto_centavos": 3_125_000}}}); s != http.StatusOK {
		t.Fatalf("fiar = %d %s", s, b)
	}
	return v
}

// CP-136: el fiado anota la deuda con el descuento puesto.
func TestMonto_Fiado(t *testing.T) {
	e := armarCP136(t)
	v := mtFiar(t, e)
	if n := consultar(t, e.c.dir, "SELECT sum(monto_centavos) FROM pago WHERE venta_id = ? AND medio = 'FIADO'", v.ID); n != 3_125_000 {
		t.Errorf("fiado = %d", n)
	}
}
