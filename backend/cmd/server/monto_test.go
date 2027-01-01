// T-NUE-160 (tanda 2a): la oferta por monto por la API, con el cableado real de main. RF-14, RF-93, RN-18, RN-30,
// RN-31, RN-21, CP-136. Base temporal, impresora y ARCA falsos, sin red.
//
// Más allá del contrato de 02-plan.md, se asume: «participantes.por_motivo» es un objeto {MOTIVO: cantidad} sin los
// motivos en cero, «participantes.para_sumar» es un número y «total» cuenta todos los productos activos (también los
// de precio libre que trae la base); simular devuelve «participantes» y «ejemplo» al lado de «evaluacion».
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"
)

const (
	mtTit     = "5 % llevando $30.000 o más"
	mtSinDesc = "El descuento va de 0,01 % a 99,99 %."
	mtSinImp  = "Escribí desde qué importe vale."
	mtSinPart = "Ningún producto llega a tu margen con ese descuento."

	mtCodYerba  = "7796000000014"
	mtCodAceite = "7796000000021"
	mtCodPan    = "7796000000038"
)

// cuerpoMonto es el alta de una oferta por monto, con margen mínimo del 10 % salvo que «extra» diga otro.
func cuerpoMonto(titulo string, minimo, pb int64, extra map[string]any) map[string]any {
	m := map[string]any{"monto_minimo_centavos": minimo, "descuento_pb": pb, "margen_minimo_pb": 1000}
	maps.Copy(m, extra)
	return ofertaBody(titulo, "MONTO", nil, m)
}

func (c cajaOfertas) crearMonto(minimo, pb int64, extra map[string]any) int64 {
	c.t.Helper()
	s, b := c.post("/api/ofertas", cuerpoMonto(mtTit, minimo, pb, extra))
	if s != http.StatusCreated {
		c.t.Fatalf("POST oferta por monto = %d %s", s, b)
	}
	return idDe(c.t, b, "oferta")
}

type mtParticipantes struct {
	Total      int64            `json:"total"`
	Participan int64            `json:"participan"`
	ParaSumar  *int64           `json:"para_sumar"`
	PorMotivo  map[string]int64 `json:"por_motivo"`
	Afuera     []catAfuera      `json:"afuera"`
}

func (p *mtParticipantes) de(producto int64) *catAfuera {
	for i := range p.Afuera {
		if p.Afuera[i].ProductoID == producto {
			return &p.Afuera[i]
		}
	}
	return nil
}

type mtLineaEjemplo struct {
	Descripcion string  `json:"descripcion"`
	Cantidad    int64   `json:"cantidad_milesimas"`
	Pesable     bool    `json:"pesable"`
	Importe     int64   `json:"importe_centavos"`
	Descuento   int64   `json:"descuento_centavos"`
	Motivo      *string `json:"motivo"`
	Gana        int64   `json:"gana_centavos"`
}

type mtEjemplo struct {
	Lineas      []mtLineaEjemplo `json:"lineas"`
	Total       int64            `json:"total_centavos"`
	Base        int64            `json:"base_centavos"`
	Descuento   int64            `json:"descuento_centavos"`
	Paga        int64            `json:"paga_centavos"`
	Gana        int64            `json:"gana_centavos"`
	GanaPB      int64            `json:"gana_pb"`
	SinDesc     int64            `json:"sin_descuento_gana_centavos"`
	ConComision int64            `json:"con_comision_gana_centavos"`
}

type mtOferta struct {
	ID            int64            `json:"id"`
	Titulo        string           `json:"titulo"`
	Tipo          string           `json:"tipo"`
	Estado        string           `json:"estado"`
	Vigente       bool             `json:"vigente"`
	Monto         *int64           `json:"monto_minimo_centavos"`
	DescuentoPB   *int64           `json:"descuento_pb"`
	Participantes *mtParticipantes `json:"participantes"`
	Ejemplo       *mtEjemplo       `json:"ejemplo"`
	SePisaCon     []struct {
		OfertaID int64 `json:"oferta_id"`
	} `json:"se_pisa_con"`
}

func (c cajaOfertas) leerMonto(id int64) mtOferta {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d", id))
	var o mtOferta
	if s != http.StatusOK || json.Unmarshal(b, &o) != nil || o.ID != id || o.Participantes == nil {
		c.t.Fatalf("GET oferta por monto = %d %s", s, b)
	}
	return o
}

type mtError struct {
	Error struct {
		Codigo, Mensaje, Campo string
	} `json:"error"`
}

// CP-136 RF-14 RN-31: activar fija a todo el catálogo; queda afuera el que no llega al margen, el sin costo y el de
// precio libre; la lista y el detalle traen el monto.
func TestMonto_AltaYParticipantes(t *testing.T) {
	c := arrancarOfertas(t)
	a := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	caro := c.producto("Pan caro", "NORMAL", 500_000, 480_000, mtCodPan, 0) // $4.750 < $4.800 + 10 %
	sin := c.producto("Sin costo", "NORMAL", 100_000, 0, "", 0)
	activos := int64(consultar(t, c.dir, "SELECT count(*) FROM producto WHERE activo = 1"))
	libres := int64(consultar(t, c.dir, "SELECT count(*) FROM producto WHERE activo = 1 AND tipo = 'PRECIO_LIBRE'"))
	quieroMotivos := map[string]int64{"NO_LLEGA_AL_MARGEN": 1, "SIN_COSTO": 1}
	if libres > 0 {
		quieroMotivos["PRECIO_LIBRE"] = libres
	}
	exigir := func(donde string, p *mtParticipantes) {
		t.Helper()
		if p == nil || p.Total != activos || p.Participan != activos-libres-2 || p.ParaSumar == nil || *p.ParaSumar != 0 ||
			!maps.Equal(p.PorMotivo, quieroMotivos) {
			j, _ := json.Marshal(p)
			t.Fatalf("%s: participantes = %s; quiero total %d, participan %d, motivos %v", donde, j, activos, activos-libres-2, quieroMotivos)
		}
		for id, motivo := range map[int64]string{caro: "NO_LLEGA_AL_MARGEN", sin: "SIN_COSTO"} {
			if f := p.de(id); f == nil || f.Motivo == nil || *f.Motivo != motivo {
				t.Errorf("%s: afuera de %d = %+v; quiero %s", donde, id, f, motivo)
			}
		}
		if p.de(a) != nil {
			t.Errorf("%s: la Yerba figura afuera", donde)
		}
	}

	s, b := c.post("/api/ofertas/simular", cuerpoMonto(mtTit, 3_000_000, 500, nil))
	var sim struct {
		Participantes *mtParticipantes `json:"participantes"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &sim) != nil {
		t.Fatalf("simular = %d %s", s, b)
	}
	exigir("simular", sim.Participantes)
	if n := consultar(t, c.dir, "SELECT count(*) FROM oferta_participante"); n != 0 {
		t.Errorf("simular guardó %d filas", n)
	}

	id := c.crearMonto(3_000_000, 500, nil)
	o := c.leerMonto(id)
	if o.Tipo != "MONTO" || o.Estado != "ACTIVA" || !o.Vigente || o.Monto == nil || *o.Monto != 3_000_000 ||
		o.DescuentoPB == nil || *o.DescuentoPB != 500 || len(o.SePisaCon) != 0 {
		t.Fatalf("oferta = %+v", o)
	}
	exigir("detalle", o.Participantes)
	if n := consultar(t, c.dir, "SELECT count(*) FROM oferta WHERE id = ? AND monto_minimo_centavos = 3000000", id); n != 1 {
		t.Errorf("no se guardó el monto")
	}
	if n := c.filasDeParticipante(id, a); n != 1 {
		t.Errorf("filas de la Yerba = %d; quiero 1", n)
	}

	_, deYerba := c.ofertaPrecio("Aceite", mtCodAceite, nil)
	s, b = c.get("/api/ofertas")
	var l struct {
		Ofertas []map[string]json.RawMessage `json:"ofertas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &l) != nil || len(l.Ofertas) != 2 {
		t.Fatalf("lista = %d %s", s, b)
	}
	for _, f := range l.Ofertas {
		quiero := "null"
		if string(f["id"]) == fmt.Sprint(id) {
			quiero = "3000000"
		}
		if v, esta := f["monto_minimo_centavos"]; !esta || string(v) != quiero {
			t.Errorf("lista, oferta %s: monto_minimo_centavos = %s; quiero %s (la de precio es la %d)", f["id"], v, quiero, deYerba)
		}
	}
}

// RF-14: cada 400 con su «campo», 409 sin_participantes sin forzar con PIN, y el borrador que igual se guarda.
func TestMonto_AltaInvalida(t *testing.T) {
	c := arrancarOfertas(t)
	a := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	cat := c.categoriaNueva("Lácteos")
	sinMonto := cuerpoMonto("Mal", 3_000_000, 500, nil)
	delete(sinMonto, "monto_minimo_centavos")

	for nombre, caso := range map[string]struct {
		cuerpo         map[string]any
		mensaje, campo string
	}{
		"sin monto":      {sinMonto, mtSinImp, "monto_minimo_centavos"},
		"monto 0":        {cuerpoMonto("Mal", 0, 500, nil), mtSinImp, "monto_minimo_centavos"},
		"monto negativo": {cuerpoMonto("Mal", -1, 500, nil), mtSinImp, "monto_minimo_centavos"},
		"0 %":            {cuerpoMonto("Mal", 3_000_000, 0, nil), mtSinDesc, "descuento_pb"},
		"100 %":          {cuerpoMonto("Mal", 3_000_000, 10_000, nil), mtSinDesc, "descuento_pb"},
		"con precio":     {cuerpoMonto("Mal", 3_000_000, 500, map[string]any{"precio_centavos": 90_000}), "", ""},
		"con productos": {cuerpoMonto("Mal", 3_000_000, 500, map[string]any{"items": []map[string]any{
			{"producto_id": a, "cantidad_milesimas": 1000, "rol": "ITEM"}}}), "", ""},
		"con categoría": {cuerpoMonto("Mal", 3_000_000, 500, map[string]any{"categoria_id": cat}), "", ""},
		"monto en una de precio": {ofertaBody("Mal", "PRECIO", []itemOf{{a, 1000, "ITEM"}},
			map[string]any{"precio_centavos": 700_000, "monto_minimo_centavos": 3_000_000}), "", ""},
	} {
		for _, ruta := range []string{"/api/ofertas", "/api/ofertas/simular"} {
			s, b := c.post(ruta, caso.cuerpo)
			var r mtError
			if s != http.StatusBadRequest || json.Unmarshal(b, &r) != nil || r.Error.Codigo != "datos_invalidos" {
				t.Errorf("%s %s = %d %s; quiero 400 datos_invalidos", nombre, ruta, s, b)
				continue
			}
			if caso.mensaje != "" && (r.Error.Mensaje != caso.mensaje || r.Error.Campo != caso.campo) {
				t.Errorf("%s %s = %s; quiero %q en %q", nombre, ruta, b, caso.mensaje, caso.campo)
			}
		}
	}

	for _, extra := range []map[string]any{nil, {"forzar_bajo_piso": true, "pin": pinBueno}} {
		s, b := c.post("/api/ofertas", cuerpoMonto("Mal", 3_000_000, 9999, extra))
		if s != http.StatusConflict {
			t.Fatalf("ninguno cumple = %d %s; quiero 409", s, b)
		}
		errorHTTP(t, b, "sin_participantes", mtSinPart)
	}
	if n := c.cantidadOfertas(); n != 0 {
		t.Fatalf("quedaron %d ofertas", n)
	}
	id := c.crearMonto(3_000_000, 9999, map[string]any{"estado": "BORRADOR"})
	s, b := c.post(fmt.Sprintf("/api/ofertas/%d/activar", id), nil)
	if s != http.StatusConflict {
		t.Fatalf("activar sin participantes = %d %s", s, b)
	}
	errorHTTP(t, b, "sin_participantes", mtSinPart)
}

// RF-14 RN-18: editar y terminar; con ventas no cambian el importe ni el porcentaje, sí el título.
func TestMonto_EditarActivarYTerminar(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	desde := time.Now().UTC().Add(-24 * time.Hour).Format(formatoFecha)
	hasta := time.Now().UTC().Add(10 * 24 * time.Hour).Format(formatoFecha)
	vig := map[string]any{"vigencia_desde": desde, "vigencia_hasta": hasta}
	id := c.crearMonto(3_000_000, 500, map[string]any{"vigencia_desde": desde, "vigencia_hasta": hasta, "estado": "BORRADOR"})
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/activar", id), nil); s != http.StatusOK {
		t.Fatalf("activar = %d %s", s, b)
	}
	put := func(titulo string, minimo, pb int64) (int, []byte) {
		return c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", id), cuerpoMonto(titulo, minimo, pb, vig), c.origin)
	}
	if s, b := put(mtTit, 2_000_000, 500); s != http.StatusOK {
		t.Fatalf("editar el monto = %d %s", s, b)
	}
	if o := c.leerMonto(id); o.Monto == nil || *o.Monto != 2_000_000 {
		t.Fatalf("monto = %+v", o.Monto)
	}
	v := c.mtLeer(mtCodYerba, 4)
	exigirMonto(t, "4 yerbas", v, 2_850_000, -150_000)
	c.cobrarEfectivo(2_850_000)

	for nombre, caso := range map[string][2]int64{"monto": {3_000_000, 500}, "porcentaje": {2_000_000, 600}} {
		s, b := put(mtTit, caso[0], caso[1])
		if s != http.StatusConflict {
			t.Errorf("cambiar %s con ventas = %d %s", nombre, s, b)
			continue
		}
		quiereCodigo(t, s, b, http.StatusConflict, "oferta_con_ventas")
	}
	if s, b := put("Otro título", 2_000_000, 500); s != http.StatusOK {
		t.Errorf("cambiar el título con ventas = %d %s", s, b)
	}
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/finalizar", id), nil); s != http.StatusOK {
		t.Fatalf("finalizar = %d %s", s, b)
	}
	if o := c.leerMonto(id); o.Estado != "FINALIZADA" || o.Vigente {
		t.Errorf("terminada = %+v", o)
	}
	exigirMonto(t, "terminada", c.mtLeer(mtCodYerba, 4), 3_000_000, 0)
}

// RN-31 RN-21: sale sola al subir el costo, se avisa, «Sumarlo» la vuelve a meter; un producto nuevo espera «Sumarlo».
func TestMonto_SalidasYSumarlo(t *testing.T) {
	c := arrancarOfertas(t)
	a := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	c.producto("Aceite", "NORMAL", 450_000, 200_000, mtCodAceite, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	base := c.leerMonto(id).Participantes.Participan
	prov := c.proveedor()
	c.comprar("sube", prov, costoDe{a, 700_000})
	c.exigirSalio(id, a, "NO_LLEGA_AL_MARGEN", 1)
	if s := c.salidas(); len(s) != 1 || s[0].OfertaID != id || !s[0].PorCosto {
		t.Fatalf("salidas = %+v", s)
	}
	s, b := c.aceptar(id, a)
	if s != http.StatusConflict {
		t.Fatalf("sumar sin cumplir = %d %s", s, b)
	}
	errorHTTP(t, b, "no_cumple", catNoCumple)
	c.comprar("baja", prov, costoDe{a, 400_000})
	nuevo := c.producto("Nuevo", "NORMAL", 100_000, 50_000, mtCodPan, 0)
	p := c.leerMonto(id).Participantes
	vuelve, nue := p.de(a), p.de(nuevo)
	if p.Participan != base-1 || p.ParaSumar == nil || *p.ParaSumar != 2 || vuelve == nil || vuelve.Situacion != "VUELVE_A_CUMPLIR" ||
		nue == nil || nue.Situacion != "NUEVO" {
		j, _ := json.Marshal(p)
		t.Fatalf("participantes = %s", j)
	}
	for _, prod := range []int64{a, nuevo} {
		if s, b := c.aceptar(id, prod); s != http.StatusOK {
			t.Fatalf("sumar %d = %d %s", prod, s, b)
		}
	}
	if p := c.leerMonto(id).Participantes; p.Participan != base+1 || *p.ParaSumar != 0 {
		t.Errorf("tras sumar: %+v", p)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'OFERTA_PRODUCTO_ACEPTADO' AND entidad_id = ?", id); n != 2 {
		t.Errorf("auditorías = %d; quiero 2", n)
	}
}

// RF-14 RN-31: por monto, los que esperan «Sumarlo» van primero; después los salidos (el último primero) y el resto.
func TestMonto_LosQueSePuedenSumarVanPrimero(t *testing.T) {
	c := arrancarOfertas(t)
	vuelve := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	sale1 := c.producto("Aceite", "NORMAL", 450_000, 200_000, mtCodAceite, 0)
	sale2 := c.producto("Arroz", "NORMAL", 450_000, 200_000, "7796000000045", 0)
	id := c.crearMonto(3_000_000, 500, nil)
	prov := c.proveedor()
	c.comprar("yerba-sube", prov, costoDe{vuelve, 700_000})
	c.comprar("aceite-sube", prov, costoDe{sale1, 440_000})
	c.comprar("arroz-sube", prov, costoDe{sale2, 440_000})
	c.comprar("yerba-baja", prov, costoDe{vuelve, 400_000})
	nuevo := c.producto("Nuevo", "NORMAL", 100_000, 50_000, mtCodPan, 0)

	exigir := func(donde string, p *mtParticipantes, sumar []int64) {
		t.Helper()
		var orden []int64
		for _, a := range p.Afuera {
			orden = append(orden, a.ProductoID)
		}
		n := len(sumar)
		if len(orden) <= n+2 { // la base trae productos de precio libre: el resto nunca está vacío
			t.Fatalf("%s: afuera = %v", donde, orden)
		}
		primeros := slices.Sorted(slices.Values(orden[:n]))
		if !slices.Equal(primeros, slices.Sorted(slices.Values(sumar))) || !slices.Equal(orden[n:n+2], []int64{sale2, sale1}) {
			t.Fatalf("%s: afuera = %v; quiero %v, después %d y %d, y el resto", donde, orden, sumar, sale2, sale1)
		}
	}
	exigir("ficha", c.leerMonto(id).Participantes, []int64{vuelve, nuevo})
	s, b := c.aceptar(id, vuelve)
	if s != http.StatusOK {
		t.Fatalf("sumar = %d %s", s, b)
	}
	exigir("tras sumar uno", c.leerMonto(id).Participantes, []int64{nuevo})
}

// mtTicketDeLaLamina carga los productos de C-Venta-descuento-por-monto-1920 (con la Coca en oferta) y devuelve cómo
// armar ese ticket: $31.350 de mercadería, $1.147,50 de descuento sobre $22.950 y $30.202,50 a pagar.
func mtTicketDeLaLamina(t *testing.T, c cajaOfertas) (armar func() mtVenta) {
	t.Helper()
	codigo := func(i int) string { return fmt.Sprintf("779600000%04d", 100+i) }
	coca := c.producto("Coca-Cola 2,25 L", "NORMAL", 395_000, 300_080, codigo(1), 0)
	c.producto("Yerba Playadito 1 kg", "NORMAL", 465_000, 340_000, codigo(2), 0)
	jamon := c.producto("Jamón cocido Paladini", "PESABLE", 1_490_000, 1_040_000, "", 110)
	c.producto("Pan lactal Fargo blanco", "NORMAL", 320_000, 235_000, codigo(3), 0)
	tomate := c.producto("Tomate redondo", "PESABLE", 240_000, 150_000, "", 305)
	c.producto("Leche La Serenísima 1 L", "NORMAL", 185_000, 138_000, codigo(4), 0)
	banana := c.producto("Banana", "PESABLE", 220_000, 140_000, "", 320)
	c.producto("Azúcar Ledesma 1 kg", "NORMAL", 140_000, 129_000, codigo(5), 0) // no llega al margen
	c.producto("Galletitas Criollitas 3 u.", "NORMAL", 235_000, 170_000, codigo(6), 0)
	s, b := c.post("/api/ofertas", ofertaBody("Coca a $3.500", "PRECIO", []itemOf{{coca, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 350_000}))
	if s != http.StatusCreated {
		t.Fatalf("oferta de la Coca = %d %s", s, b)
	}
	pesar := func(producto, gramos int64) {
		c.t.Helper()
		c.mtPost("/api/caja/ticket/pesables", map[string]any{"producto_id": producto, "gramos_milesimas": gramos})
	}
	return func() mtVenta {
		c.mtLeer(codigo(1), 2)
		c.mtLeer(codigo(2), 1)
		pesar(jamon, 300)
		c.mtLeer(codigo(3), 1)
		pesar(tomate, 725)
		c.mtLeer(codigo(4), 3)
		pesar(banana, 450)
		c.mtLeer(codigo(5), 1)
		return c.mtLeer(codigo(6), 1)
	}
}

// RF-14 decisión 37: «Ganás con este ticket de ejemplo» usa el último ticket real que llega al monto.
func TestMonto_EjemploConElUltimoTicketReal(t *testing.T) {
	c := arrancarOfertas(t)
	c.comision(c.cuentaDeCobro(), "QR", nil, 630)
	armar := mtTicketDeLaLamina(t, c)
	id := c.crearMonto(3_000_000, 500, map[string]any{"estado": "BORRADOR"})
	if e := c.leerMonto(id).Ejemplo; e != nil {
		t.Fatalf("sin ventas, ejemplo = %+v; quiero null", e)
	}
	armar()
	c.cobrarEfectivo(3_135_000)
	// Después hubo un ticket que no llega: el ejemplo sigue siendo el grande.
	c.mtLeer("7796000000102", 1)
	c.cobrarEfectivo(465_000)

	quiere := func(donde string, e *mtEjemplo) {
		t.Helper()
		if e == nil || e.Total != 3_135_000 || e.Base != 2_295_000 || e.Descuento != 114_750 || e.Paga != 3_020_250 ||
			e.Gana != 648_340 || e.GanaPB != 2733 || e.SinDesc != 763_090 || e.ConComision != 458_064 || len(e.Lineas) != 9 {
			j, _ := json.Marshal(e)
			t.Fatalf("%s: ejemplo = %s", donde, j)
		}
		lineas := map[string]mtLineaEjemplo{}
		for _, l := range e.Lineas {
			lineas[l.Descripcion] = l
		}
		motivo := func(l mtLineaEjemplo) string {
			if l.Motivo == nil {
				return ""
			}
			return *l.Motivo
		}
		for nombre, q := range map[string]struct {
			cantidad, importe, descuento, gana int64
			pesable                            bool
			motivo                             string
		}{
			"Coca-Cola 2,25 L":      {2000, 700_000, 0, 99_840, false, "YA_TIENE_OFERTA"},
			"Yerba Playadito 1 kg":  {1000, 465_000, 23_250, 101_750, false, ""},
			"Jamón cocido Paladini": {300, 447_000, 22_350, 112_650, true, ""},
			"Azúcar Ledesma 1 kg":   {1000, 140_000, 0, 11_000, false, "NO_LLEGA_AL_MARGEN"},
		} {
			l := lineas[nombre]
			if l.Cantidad != q.cantidad || l.Importe != q.importe || l.Descuento != q.descuento || l.Gana != q.gana ||
				l.Pesable != q.pesable || motivo(l) != q.motivo {
				t.Errorf("%s: línea %q = %+v motivo %q; quiero %+v", donde, nombre, l, motivo(l), q)
			}
		}
	}
	quiere("borrador", c.leerMonto(id).Ejemplo)
	s, b := c.post("/api/ofertas/simular", cuerpoMonto(mtTit, 3_000_000, 500, nil))
	var sim struct {
		Ejemplo *mtEjemplo `json:"ejemplo"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &sim) != nil {
		t.Fatalf("simular = %d %s", s, b)
	}
	quiere("simular", sim.Ejemplo)
	// Con un importe al que ningún ticket llegó, no hay ejemplo.
	alto := c.crearMonto(10_000_000, 500, map[string]any{"estado": "BORRADOR"})
	if e := c.leerMonto(alto).Ejemplo; e != nil {
		t.Errorf("sin un ticket que llegue, ejemplo = %+v", e)
	}
}

// RF-14 decisión 37: «Cómo le fue» cuenta los tickets del monto o más, los que tuvieron descuento y lo descontado.
func TestMonto_ResultadoComoLeFue(t *testing.T) {
	c := arrancarOfertas(t)
	c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	c.mtLeer(mtCodYerba, 5) // $37.500 → $35.625
	c.cobrarEfectivo(3_562_500)
	c.mtLeer(mtCodYerba, 1)
	c.cobrarEfectivo(750_000)
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d/resultado", id))
	var r struct {
		Monto *struct {
			Tickets    int64 `json:"tickets"`
			Dias       int64 `json:"dias"`
			Antes      int64 `json:"antes_tickets"`
			AntesDias  int64 `json:"antes_dias"`
			ConDesc    int64 `json:"con_descuento"`
			Descontado int64 `json:"descontado_centavos"`
		} `json:"monto"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Monto == nil {
		t.Fatalf("resultado = %d %s", s, b)
	}
	if m := r.Monto; m.Tickets != 1 || m.ConDesc != 1 || m.Descontado != 187_500 || m.Antes != 0 || m.Dias < 1 || m.AntesDias != m.Dias {
		t.Errorf("monto = %+v; quiero 1 ticket, 1 con descuento, $1.875 descontados y el período anterior igual", m)
	}
	_, deAceite := c.ofertaPrecio("Aceite", mtCodAceite, nil)
	s, b = c.get(fmt.Sprintf("/api/ofertas/%d/resultado", deAceite))
	var otra map[string]json.RawMessage
	if s != http.StatusOK || json.Unmarshal(b, &otra) != nil || string(otra["monto"]) != "null" {
		t.Errorf("resultado de una de precio = %d %s; quiero monto null", s, b)
	}
}

// RF-30 RF-63 RN-31: la de monto no es un precio: búsqueda, consultor y ficha no rebajan nada.
func TestMonto_NoEsUnPrecio(t *testing.T) {
	c := arrancarOfertas(t)
	a := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	c.crearMonto(3_000_000, 500, nil)
	s, b := c.get("/api/caja/busqueda?tipo=nombre&texto=yerba")
	var bus struct {
		Resultados []map[string]json.RawMessage `json:"resultados"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &bus) != nil || len(bus.Resultados) != 1 ||
		string(bus.Resultados[0]["precio_oferta_centavos"]) != "null" {
		t.Errorf("búsqueda = %d %s", s, b)
	}
	s, b = c.get(fmt.Sprintf("/api/productos/%d/ventas-resumen", a))
	var ficha map[string]json.RawMessage
	if s != http.StatusOK || json.Unmarshal(b, &ficha) != nil || string(ficha["oferta_vigente"]) != "null" {
		t.Errorf("ficha = %d %s; quiero oferta_vigente null", s, b)
	}
}

// RN-30 RN-21: la arma solo el Dueño; el Cajero no crea, no suma y en la caja no ve costos ni motivos.
func TestMonto_SoloElDueno_RN30(t *testing.T) {
	c := arrancarOfertas(t)
	a := c.producto("Yerba", "NORMAL", 750_000, 400_000, mtCodYerba, 0)
	c.producto("Pan caro", "NORMAL", 500_000, 480_000, mtCodPan, 0)
	id := c.crearMonto(3_000_000, 500, nil)
	filas := c.filasDeParticipante(id, a)
	c.cajeroEnCaja()
	st, b := c.post("/api/ofertas", cuerpoMonto("Del cajero", 3_000_000, 500, nil))
	quiereCodigo(t, st, b, http.StatusForbidden, "sin_permiso")
	st, b = c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", id), cuerpoMonto("Del cajero", 1_000, 500, nil), c.origin)
	quiereCodigo(t, st, b, http.StatusForbidden, "sin_permiso")
	st, b = c.aceptar(id, a)
	quiereCodigo(t, st, b, http.StatusForbidden, "sin_permiso")
	if c.filasDeParticipante(id, a) != filas {
		t.Error("el Cajero cambió los participantes")
	}
	c.mtLeer(mtCodYerba, 4) // le faltan $0: 30.000 justo
	c.mtLeer(mtCodPan, 1)
	for _, ruta := range []string{"/api/caja/ticket", "/api/caja/ofertas/aviso", "/api/caja/busqueda?tipo=nombre&texto=yerba",
		"/api/caja/panel", "/api/caja/consultor/" + mtCodYerba + "?origen=lector"} {
		st, b := c.get(ruta)
		if st != http.StatusOK {
			t.Fatalf("GET %s = %d %s", ruta, st, b)
		}
		for _, mal := range []string{`"motivo"`, "costo", "NO_LLEGA", `"margen`, `"participantes"`} {
			if contiene(b, mal) {
				t.Errorf("%s le muestra %s al Cajero: %s", ruta, mal, b)
			}
		}
	}
}

// RN-30: ni el Encargado ni el celular arman este tipo.
func TestMonto_EncargadoYCelularNo_RN30(t *testing.T) {
	p, marta, _ := conEncargado(t)
	leche := p.producto("Leche", "NORMAL", 100_000, 70_000)
	for quien, tel := range map[string]*telefono{"Encargado": marta, "Dueño en el celular": p.duenoTel, "Cajero": p.anaTel} {
		cuerpo := conClave(ofertaCel("Otra", "MONTO", leche, 0,
			map[string]any{"monto_minimo_centavos": 3_000_000, "descuento_pb": 500}), "monto-"+quien)
		if st, b := tel.pedir("POST", "/api/celular/ofertas", cuerpo); st < 400 {
			t.Errorf("%s armó una por monto: %d %s", quien, st, b)
		}
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE tipo = 'MONTO'"); n != 0 {
		t.Errorf("ofertas por monto = %d; quiero 0", n)
	}
}

// RNF-01: con 1.300 productos se fijan todos y el escaneo sigue andando con 60 renglones (los tiempos se anotan).
func TestMonto_MilTrescientosProductos(t *testing.T) {
	c := arrancarOfertas(t)
	var csv bytes.Buffer
	csv.WriteString("referencia;nombre;barra;precio;costo;iva;tipo;activo")
	codigo := func(i int) string { return fmt.Sprintf("779632%07d", i) }
	for i := 1; i <= 1300; i++ {
		fmt.Fprintf(&csv, "\n%d;Artículo %04d;%s;1000.0;600.0;21.0;NORMAL;S", 8000+i, i, codigo(i))
	}
	if s, b := c.pedirMultipart("/api/catalogo/importar/starpos", "a.csv", csv.Bytes(), "", c.origin); s != http.StatusOK {
		t.Fatalf("importar = %d %s", s, b)
	}
	medir := func(que string, f func()) {
		inicio := time.Now()
		f()
		d := time.Since(inicio)
		t.Logf("%s: %s", que, d)
		if d > 5*time.Second {
			t.Errorf("%s tardó %s", que, d)
		}
	}
	var id int64
	medir("activar", func() { id = c.crearMonto(3_000_000, 500, nil) })
	medir("abrir la ficha", func() {
		if p := c.leerMonto(id).Participantes; p.Participan != 1300 {
			t.Fatalf("participan %d; quiero 1300", p.Participan)
		}
	})
	medir("lista", func() { c.get("/api/ofertas") })
	for i := 1; i < 60; i++ {
		c.mtLeer(codigo(i), 1)
	}
	var v mtVenta
	medir("escaneo 60", func() { v = c.mtLeer(codigo(1300), 1) })
	// $1.000 cada uno (60 renglones, $60.000): 5 % = $3.000.
	exigirMonto(t, "60 renglones", v, 5_700_000, -300_000)
}
