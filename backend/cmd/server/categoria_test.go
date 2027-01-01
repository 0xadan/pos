// T-NUE-159 (tanda 2a): la oferta por categoría por la API, con el cableado real de main. RF-14, RN-31, RN-21, RN-30,
// CP-134, CP-135. Base temporal, impresora y ARCA falsos, sin red.
//
// Más allá del contrato de 02-plan.md, se asume: «campo» va dentro de {"error":{…}}; simular trae «participantes» al
// lado de «evaluacion»; la vista oferta_participante_vigente tiene las columnas de la tabla más «participo»; la fila de
// auditoría lleva la oferta en entidad_id.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

const (
	catCodA = "7795300000011" // Manteca A
	catCodB = "7795300000028" // Manteca B
	catCodE = "7795300000035" // Yogur E
	catTit  = "Lácteos 10 % menos"

	catNoCumple = "Ese producto ya no llega a tu margen."
	catSinVigor = "Esa oferta no está vigente."
)

type catProducto struct {
	ProductoID          int64  `json:"producto_id"`
	Nombre              string `json:"nombre"`
	PorKilo             bool   `json:"por_kilo"`
	PrecioCentavos      int64  `json:"precio_centavos"`
	PrecioOferta        int64  `json:"precio_oferta_centavos"`
	CostoCentavos       *int64 `json:"costo_centavos"`
	MargenCentavos      *int64 `json:"margen_centavos"`
	MargenPB            *int64 `json:"margen_pb"`
	ConComisionCentavos *int64 `json:"con_comision_centavos"`
}

type catAfuera struct {
	catProducto
	CostoEstimado bool    `json:"costo_estimado"`
	Situacion     string  `json:"situacion"`
	Motivo        *string `json:"motivo"`
	SalioEn       *string `json:"salio_en"`
	SubioCosto    bool    `json:"subio_costo"`
}

type catParticipantes struct {
	Total          int64 `json:"total"`
	Participan     int64 `json:"participan"`
	UltimaSalidaID int64 `json:"ultima_salida_id"`
	Comision       struct {
		PB       int64   `json:"pb"`
		Medio    *string `json:"medio"`
		CuotasPB int64   `json:"cuotas_pb"`
	} `json:"comision"`
	MenosDejan []catProducto `json:"menos_dejan"`
	MasDeja    *catProducto  `json:"mas_deja"`
	Afuera     []catAfuera   `json:"afuera"`
}

// de busca un producto entre los de afuera.
func (p *catParticipantes) de(producto int64) *catAfuera {
	if p == nil {
		return nil
	}
	for i := range p.Afuera {
		if p.Afuera[i].ProductoID == producto {
			return &p.Afuera[i]
		}
	}
	return nil
}

type catRef struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

type catOferta struct {
	ID            int64             `json:"id"`
	Tipo          string            `json:"tipo"`
	Estado        string            `json:"estado"`
	Vigente       bool              `json:"vigente"`
	DescuentoPB   *int64            `json:"descuento_pb"`
	Categoria     *catRef           `json:"categoria"`
	Participantes *catParticipantes `json:"participantes"`
	SePisaCon     []struct {
		OfertaID int64 `json:"oferta_id"`
	} `json:"se_pisa_con"`
}

func p64(v int64) *int64 { return &v }

func (c cajaOfertas) categoriaNueva(nombre string) int64 {
	c.t.Helper()
	rubro := consultar(c.t, c.dir, "SELECT rubro_id FROM categoria WHERE nombre = 'General'")
	s, b := c.post("/api/categorias", map[string]any{"rubro_id": rubro, "nombre": nombre, "margen_objetivo_pb": 3000})
	if s != http.StatusCreated {
		c.t.Fatalf("POST categoría %s = %d %s", nombre, s, b)
	}
	return int64(consultar(c.t, c.dir, "SELECT id FROM categoria WHERE nombre = ?", nombre))
}

// fichaCat es el cuerpo de alta o edición de un producto NORMAL o PESABLE; costo 0 = sin costo cargado.
func fichaCat(cat int64, nombre, tipo string, precio, costo int64, plu int) map[string]any {
	m := map[string]any{"referencia": nil, "nombre": nombre, "marca": nil, "categoria_id": cat, "proveedor_id": nil, "tipo": tipo,
		"codigo_generico": nil, "plu": nil, "costo_centavos": costo, "precio_venta_centavos": precio, "precio_kg_centavos": nil,
		"margen_estimado_pb": nil}
	if tipo == "PESABLE" {
		m["plu"], m["precio_venta_centavos"], m["precio_kg_centavos"] = plu, nil, precio
	}
	return m
}

func (c cajaOfertas) alta(cat int64, nombre, tipo string, precio, costo int64, codigo string, plu int) int64 {
	c.t.Helper()
	s, b := c.post("/api/productos", fichaCat(cat, nombre, tipo, precio, costo, plu))
	if s != http.StatusCreated {
		c.t.Fatalf("POST producto %s = %d %s", nombre, s, b)
	}
	id := idDe(c.t, b, "")
	if codigo != "" {
		if s, b := c.post(fmt.Sprintf("/api/productos/%d/codigos", id),
			map[string]any{"codigo": codigo, "unidades_por_pack": 1, "precio_pack_centavos": nil}); s != http.StatusCreated {
			c.t.Fatalf("código de %s = %d %s", nombre, s, b)
		}
	}
	return id
}

func (c cajaOfertas) editarProducto(id int64, ficha map[string]any) {
	c.t.Helper()
	if s, b := c.pedir("PUT", fmt.Sprintf("/api/productos/%d", id), ficha, c.origin); s != http.StatusOK {
		c.t.Fatalf("PUT producto %d = %d %s", id, s, b)
	}
}

// cuerpoCat es el alta de una oferta por categoría, con margen mínimo del 10 % salvo que «extra» diga otro.
func cuerpoCat(titulo string, cat, pb int64, extra map[string]any) map[string]any {
	m := map[string]any{"categoria_id": cat, "descuento_pb": pb, "margen_minimo_pb": 1000}
	for k, v := range extra {
		m[k] = v
	}
	return ofertaBody(titulo, "CATEGORIA", nil, m)
}

func (c cajaOfertas) crearCat(titulo string, cat, pb int64, extra map[string]any) int64 {
	c.t.Helper()
	s, b := c.post("/api/ofertas", cuerpoCat(titulo, cat, pb, extra))
	if s != http.StatusCreated {
		c.t.Fatalf("POST oferta por categoría = %d %s", s, b)
	}
	return idDe(c.t, b, "oferta")
}

func (c cajaOfertas) leerCat(id int64) catOferta {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d", id))
	var o catOferta
	if s != http.StatusOK || json.Unmarshal(b, &o) != nil || o.ID != id {
		c.t.Fatalf("GET oferta = %d %s", s, b)
	}
	return o
}

// participantesDe exige que la oferta traiga participantes.
func (c cajaOfertas) participantesDe(id int64) *catParticipantes {
	c.t.Helper()
	o := c.leerCat(id)
	if o.Participantes == nil {
		c.t.Fatalf("la oferta %d no trae participantes", id)
	}
	return o.Participantes
}

type catFila struct {
	ID         int64
	Categoria  *catRef `json:"categoria"`
	Participan *int64  `json:"participan"`
	Salidos    *int64  `json:"salidos"`
}

func (c cajaOfertas) enLista(id int64) catFila {
	c.t.Helper()
	s, b := c.get("/api/ofertas")
	var l struct {
		Ofertas []catFila `json:"ofertas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &l) != nil {
		c.t.Fatalf("lista = %d %s", s, b)
	}
	for _, f := range l.Ofertas {
		if f.ID == id {
			return f
		}
	}
	c.t.Fatalf("la lista no trae la oferta %d: %s", id, b)
	return catFila{}
}

func (c cajaOfertas) exigirEnLista(id, participan, salidos int64) {
	c.t.Helper()
	f := c.enLista(id)
	if f.Participan == nil || f.Salidos == nil || *f.Participan != participan || *f.Salidos != salidos {
		c.t.Errorf("lista: participan %v salidos %v; quiero %d y %d", f.Participan, f.Salidos, participan, salidos)
	}
}

type salidaCat struct {
	OfertaID  int64    `json:"oferta_id"`
	Titulo    string   `json:"titulo"`
	PorCosto  bool     `json:"por_costo"`
	Productos []string `json:"productos"`
}

func (c cajaOfertas) salidas() []salidaCat {
	c.t.Helper()
	s, b := c.get("/api/ofertas/salidas")
	var r struct {
		Salidas []salidaCat `json:"salidas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Salidas == nil {
		c.t.Fatalf("salidas = %d %s", s, b)
	}
	return r.Salidas
}

func (c cajaOfertas) aceptar(oferta, producto int64) (int, []byte) {
	c.t.Helper()
	return c.post(fmt.Sprintf("/api/ofertas/%d/participantes/%d/aceptar", oferta, producto), nil)
}

// filasDeParticipante cuenta las filas del registro (solo agregado) de esa oferta y ese producto.
func (c cajaOfertas) filasDeParticipante(oferta, producto int64) int {
	c.t.Helper()
	return consultar(c.t, c.dir, "SELECT count(*) FROM oferta_participante WHERE oferta_id = ? AND producto_id = ?", oferta, producto)
}

func (c cajaOfertas) exigirSalio(oferta, producto int64, motivo string, subioCosto int) {
	c.t.Helper()
	if n := consultar(c.t, c.dir, `SELECT count(*) FROM oferta_participante_vigente WHERE oferta_id = ? AND producto_id = ?
		AND participa = 0 AND participo = 1 AND motivo = ? AND subio_costo = ?`, oferta, producto, motivo, subioCosto); n != 1 {
		c.t.Errorf("salida de %d por %s (subió costo %d) sin anotar en la misma operación", producto, motivo, subioCosto)
	}
}

// comisionQR carga una comisión de QR en una cuenta de cobro manual y devuelve el id de la cuenta.
func (c cajaOfertas) cuentaDeCobro() int64 {
	c.t.Helper()
	const cuit = "20123456786"
	if s, b := c.post("/api/cuits", map[string]any{"cuit": cuit, "razon_social": "Almacén", "pin": pinBueno}); s != http.StatusCreated {
		c.t.Fatalf("CUIT = %d %s", s, b)
	}
	if s, b := c.post("/api/cuentas-cobro", map[string]any{"cuit": cuit, "tipo": "MANUAL", "nombre": "Almacén MP",
		"admite_qr": true, "pin": pinBueno}); s != http.StatusCreated {
		c.t.Fatalf("cuenta = %d %s", s, b)
	}
	return int64(consultar(c.t, c.dir, "SELECT max(id) FROM cuenta_cobro"))
}

func (c cajaOfertas) comision(cuenta int64, medio string, cuotas any, pb int64) {
	c.t.Helper()
	if s, b := c.post(fmt.Sprintf("/api/cuentas-cobro/%d/comisiones", cuenta),
		map[string]any{"medio": medio, "cuotas": cuotas, "comision_pb": pb, "pin": pinBueno}); s != http.StatusCreated {
		c.t.Fatalf("comisión = %d %s", s, b)
	}
}

// lacteos: A participa (costo $700, precio $1.000), E también (costo $500) y la oferta al 10 % con mínimo del 10 %.
type lacteos struct {
	c                   cajaOfertas
	cat, a, e, ofertaID int64
}

func armarLacteos(t *testing.T) lacteos {
	t.Helper()
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Lácteos")
	l := lacteos{c: c, cat: cat,
		a: c.alta(cat, "Manteca A", "NORMAL", 100_000, 70_000, catCodA, 0),
		e: c.alta(cat, "Yogur E", "NORMAL", 100_000, 50_000, catCodE, 0),
	}
	l.ofertaID = c.crearCat(catTit, cat, 1000, nil)
	return l
}

// CP-134 RN-31 RF-14: A cuesta $700 y B $900, las dos a $1.000, 10 % con mínimo 10 %: A queda en $900 y B afuera.
func TestCP134_CategoriaProductoPorProducto(t *testing.T) {
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Lácteos")
	a := c.alta(cat, "Manteca A", "NORMAL", 100_000, 70_000, catCodA, 0)
	b := c.alta(cat, "Manteca B", "NORMAL", 100_000, 90_000, catCodB, 0)

	quieroA := catProducto{ProductoID: a, Nombre: "Manteca A", PrecioCentavos: 100_000, PrecioOferta: 90_000,
		CostoCentavos: p64(70_000), MargenCentavos: p64(20_000), MargenPB: p64(2857), ConComisionCentavos: p64(20_000)}
	quieroB := catAfuera{catProducto: catProducto{ProductoID: b, Nombre: "Manteca B", PrecioCentavos: 100_000,
		PrecioOferta: 90_000, CostoCentavos: p64(90_000), MargenCentavos: p64(0), MargenPB: p64(0), ConComisionCentavos: p64(0)},
		Situacion: "NO_CUMPLE"}
	exigir := func(donde string, p *catParticipantes) {
		t.Helper()
		if p == nil || p.Total != 2 || p.Participan != 1 || p.Comision.PB != 0 || p.Comision.Medio != nil || p.Comision.CuotasPB != 0 {
			t.Fatalf("%s: participantes = %+v", donde, p)
		}
		igual := func(x, y catProducto) bool {
			xj, _ := json.Marshal(x)
			yj, _ := json.Marshal(y)
			return string(xj) == string(yj)
		}
		if len(p.MenosDejan) != 1 || !igual(p.MenosDejan[0], quieroA) || p.MasDeja == nil || !igual(*p.MasDeja, quieroA) {
			t.Errorf("%s: menos_dejan %+v, mas_deja %+v; quiero %+v", donde, p.MenosDejan, p.MasDeja, quieroA)
		}
		if len(p.Afuera) != 1 {
			t.Fatalf("%s: afuera = %+v", donde, p.Afuera)
		}
		f := p.Afuera[0]
		if !igual(f.catProducto, quieroB.catProducto) || f.Situacion != "NO_CUMPLE" || f.Motivo == nil ||
			*f.Motivo != "NO_LLEGA_AL_MARGEN" || f.SalioEn != nil || f.SubioCosto || f.CostoEstimado {
			t.Errorf("%s: afuera = %+v motivo %v", donde, f, f.Motivo)
		}
	}

	s, cuerpo := c.post("/api/ofertas/simular", cuerpoCat(catTit, cat, 1000, nil))
	var sim struct {
		Participantes *catParticipantes `json:"participantes"`
	}
	if s != http.StatusOK || json.Unmarshal(cuerpo, &sim) != nil {
		t.Fatalf("simular = %d %s", s, cuerpo)
	}
	exigir("simular", sim.Participantes)
	if n := consultar(t, c.dir, "SELECT count(*) FROM oferta_participante"); n != 0 {
		t.Errorf("simular guardó %d filas", n)
	}

	id := c.crearCat(catTit, cat, 1000, nil)
	o := c.leerCat(id)
	if o.Tipo != "CATEGORIA" || o.Estado != "ACTIVA" || !o.Vigente || o.Categoria == nil || *o.Categoria != (catRef{cat, "Lácteos"}) ||
		o.DescuentoPB == nil || *o.DescuentoPB != 1000 {
		t.Fatalf("oferta = %+v", o)
	}
	exigir("detalle", o.Participantes)
	// Al activar se guarda una fila por producto, también la de los que quedan afuera.
	if c.filasDeParticipante(id, a) != 1 || c.filasDeParticipante(id, b) != 1 {
		t.Errorf("filas: A %d, B %d; quiero una de cada uno", c.filasDeParticipante(id, a), c.filasDeParticipante(id, b))
	}
	if f := c.enLista(id); f.Categoria == nil || *f.Categoria != (catRef{cat, "Lácteos"}) {
		t.Errorf("lista: categoria = %+v", f.Categoria)
	}
	c.exigirEnLista(id, 1, 0) // B nunca entró: no es un salido

	// En la caja: A con el 10 % como AJUSTE y B a su precio; se cobra al centavo.
	c.leer(catCodA, 1)
	v := c.leer(catCodB, 1)
	exigirTotal(t, "A + B", v, 190_000)
	var ajustes []itemEsc
	for _, it := range v.Items {
		if it.Tipo == "AJUSTE" {
			ajustes = append(ajustes, it)
		}
	}
	if len(ajustes) != 1 || ajustes[0].Importe != -10_000 || ajustes[0].Descripcion != "Oferta: "+catTit || ajustes[0].OfertaID == nil ||
		*ajustes[0].OfertaID != id || ajustes[0].OfertaTipo == nil || *ajustes[0].OfertaTipo != "CATEGORIA" {
		t.Errorf("ajustes = %+v", ajustes)
	}
	c.cobrarEfectivo(190_000)
	if total := consultar(t, c.dir, "SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); total != 190_000 {
		t.Errorf("venta guardada = %d; quiero 190000", total)
	}
}

// RN-31: los motivos van en orden SIN_COSTO > NO_LLEGA_AL_MARGEN > NO_CUBRE_COMISION y así llega «afuera»; la comisión
// más alta se muestra con la de las cuotas aparte.
func TestCategoria_MotivosYComision_RN31(t *testing.T) {
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Lácteos")
	cuenta := c.cuentaDeCobro()
	c.comision(cuenta, "QR", nil, 630)
	c.comision(cuenta, "TARJETA", 3, 1800)
	a := c.alta(cat, "A", "NORMAL", 100_000, 70_000, catCodA, 0)
	cubre := c.alta(cat, "B no cubre", "NORMAL", 150_000, 127_000, "", 0) // margen $80, comisión $85,05
	ambos := c.alta(cat, "C ni margen ni comisión", "NORMAL", 150_000, 130_000, "", 0)
	sin := c.alta(cat, "D sin costo", "NORMAL", 100_000, 0, "", 0)
	// Toda categoría tiene margen estimado: sin costo ni estimado solo queda el de precio libre (sin precio).
	fichaLibre := fichaCat(cat, "E precio libre", "PRECIO_LIBRE", 0, 0, 0)
	fichaLibre["precio_venta_centavos"], fichaLibre["codigo_generico"], fichaLibre["margen_estimado_pb"] = nil, "09", 3000
	st, cuerpo := c.post("/api/productos", fichaLibre)
	if st != http.StatusCreated {
		t.Fatalf("alta precio libre = %d %s", st, cuerpo)
	}
	libre := idDe(t, cuerpo, "")
	id := c.crearCat(catTit, cat, 1000, map[string]any{"margen_minimo_pb": 500})

	p := c.participantesDe(id)
	if p.Total != 5 || p.Participan != 1 || p.Comision.PB != 630 || p.Comision.Medio == nil || *p.Comision.Medio != "QR" ||
		p.Comision.CuotasPB != 1800 {
		t.Fatalf("participantes = %+v", p)
	}
	var orden []int64
	var motivos []string
	for _, f := range p.Afuera {
		orden = append(orden, f.ProductoID)
		if f.Motivo != nil {
			motivos = append(motivos, *f.Motivo)
		}
	}
	// Orden de la lista, como en las láminas: comisión, margen, sin costo y, al final, el que no admite oferta.
	if !slices.Equal(orden, []int64{cubre, ambos, sin, libre}) ||
		!slices.Equal(motivos, []string{"NO_CUBRE_COMISION", "NO_LLEGA_AL_MARGEN", "SIN_COSTO", "NO_ADMITIDO"}) {
		t.Fatalf("afuera = %v %v", orden, motivos)
	}
	// Sin costo cargado: se muestra el estimado (⌈$1.000 / 1,30⌉ = $769,24), pero no habilita.
	if f := p.de(sin); !f.CostoEstimado || f.CostoCentavos == nil || *f.CostoCentavos != 76_924 || f.MargenCentavos == nil ||
		*f.MargenCentavos != 13_076 || f.MargenPB == nil || *f.MargenPB != 1699 || f.ConComisionCentavos == nil || *f.ConComisionCentavos != 7_406 {
		j, _ := json.Marshal(f)
		t.Errorf("sin costo: %s; quiero estimado $769,24, margen $130,76 (16,99 %%) y $74,06 con comisión", j)
	}
	if f := p.de(libre); f.CostoEstimado || f.CostoCentavos != nil || f.MargenCentavos != nil || f.MargenPB != nil || f.ConComisionCentavos != nil {
		t.Errorf("sin costo ni estimado: %+v; quiero costo y márgenes en null", f)
	}
	if f := p.de(cubre); f.MargenCentavos == nil || *f.MargenCentavos != 8_000 || f.ConComisionCentavos == nil || *f.ConComisionCentavos != -505 {
		t.Errorf("no cubre: margen %v, con comisión %v; quiero 8000 y -505", f.MargenCentavos, f.ConComisionCentavos)
	}
	if m := p.MasDeja; m == nil || m.ProductoID != a || m.ConComisionCentavos == nil || *m.ConComisionCentavos != 14_330 {
		t.Errorf("mas_deja = %+v; quiero A con $143,30", m)
	}
}

// RF-14: cada 400 del contrato con su «campo», y 409 sin_participantes con sus dos textos; el PIN no fuerza nada.
func TestCategoria_AltaInvalida(t *testing.T) {
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Lácteos")
	vacia := c.categoriaNueva("Librería")
	a := c.alta(cat, "A", "NORMAL", 100_000, 90_000, catCodA, 0)
	const pctMalo = "El descuento va de 0,01 % a 99,99 %."
	sinCategoria := cuerpoCat("Mal", cat, 1000, nil)
	delete(sinCategoria, "categoria_id")

	for nombre, caso := range map[string]struct {
		cuerpo         map[string]any
		mensaje, campo string
	}{
		"sin categoría":         {sinCategoria, "Elegí una categoría.", "categoria_id"},
		"categoría inexistente": {cuerpoCat("Mal", 99_999, 1000, nil), "Elegí una categoría.", "categoria_id"},
		"0 %":                   {cuerpoCat("Mal", cat, 0, nil), pctMalo, "descuento_pb"},
		"100 %":                 {cuerpoCat("Mal", cat, 10_000, nil), pctMalo, "descuento_pb"},
		"con precio":            {cuerpoCat("Mal", cat, 1000, map[string]any{"precio_centavos": 90_000}), "", ""},
		"con productos":         {cuerpoCat("Mal", cat, 1000, map[string]any{"items": []map[string]any{{"producto_id": a, "cantidad_milesimas": 1000, "rol": "ITEM"}}}), "", ""},
		"categoría en una de precio": {ofertaBody("Mal", "PRECIO", []itemOf{{a, 1000, "ITEM"}},
			map[string]any{"precio_centavos": 95_000, "categoria_id": cat}), "", ""},
	} {
		for _, ruta := range []string{"/api/ofertas", "/api/ofertas/simular"} {
			s, b := c.post(ruta, caso.cuerpo)
			var r struct {
				Error struct {
					Codigo, Mensaje, Campo string
				} `json:"error"`
			}
			if s != http.StatusBadRequest || json.Unmarshal(b, &r) != nil || r.Error.Codigo != "datos_invalidos" {
				t.Errorf("%s %s = %d %s; quiero 400 datos_invalidos", nombre, ruta, s, b)
				continue
			}
			if caso.mensaje != "" && (r.Error.Mensaje != caso.mensaje || r.Error.Campo != caso.campo) {
				t.Errorf("%s %s = %s; quiero %q en %q", nombre, ruta, b, caso.mensaje, caso.campo)
			}
		}
	}

	for nombre, caso := range map[string]struct {
		cat     int64
		mensaje string
	}{
		"ninguno cumple": {cat, "Ningún producto de Lácteos llega a tu margen con ese descuento."},
		"sin productos":  {vacia, "Librería no tiene productos para esta oferta."},
	} {
		for _, extra := range []map[string]any{nil, {"forzar_bajo_piso": true, "pin": pinBueno}} {
			s, b := c.post("/api/ofertas", cuerpoCat("Mal", caso.cat, 1000, extra))
			if s != http.StatusConflict {
				t.Errorf("%s = %d %s; quiero 409", nombre, s, b)
				continue
			}
			errorHTTP(t, b, "sin_participantes", caso.mensaje)
		}
	}
	if n := c.cantidadOfertas(); n != 0 {
		t.Fatalf("quedaron %d ofertas", n)
	}

	// «Guardar borrador» anda igual: sin filas, y activar responde lo mismo.
	id := c.crearCat("Borrador", cat, 1000, map[string]any{"estado": "BORRADOR"})
	if p := c.participantesDe(id); p.Total != 1 || p.Participan != 0 {
		t.Errorf("borrador: %+v", p)
	}
	s, b := c.post(fmt.Sprintf("/api/ofertas/%d/activar", id), nil)
	if s != http.StatusConflict {
		t.Fatalf("activar sin participantes = %d %s", s, b)
	}
	errorHTTP(t, b, "sin_participantes", "Ningún producto de Lácteos llega a tu margen con ese descuento.")
	if n := consultar(t, c.dir, "SELECT count(*) FROM oferta_participante"); n != 0 || c.leerCat(id).Estado != "BORRADOR" {
		t.Errorf("activar rechazado: %d filas, estado %s", n, c.leerCat(id).Estado)
	}
}

// RF-14 RN-31: activar fija los participantes; editar solo saca, nunca hace entrar; con ventas no cambian categoría ni
// porcentaje.
func TestCategoria_ActivarYEditar(t *testing.T) {
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Lácteos")
	otra := c.categoriaNueva("Fiambres")
	a := c.alta(cat, "A", "NORMAL", 100_000, 70_000, catCodA, 0)
	b := c.alta(cat, "B", "NORMAL", 100_000, 85_000, catCodB, 0) // al 10 % deja 5,88 %
	salame := c.alta(otra, "Salame", "NORMAL", 100_000, 50_000, catCodE, 0)
	desde := time.Now().UTC().Add(-24 * time.Hour).Format(formatoFecha)
	hasta := time.Now().UTC().Add(10 * 24 * time.Hour).Format(formatoFecha)
	vig := map[string]any{"vigencia_desde": desde, "vigencia_hasta": hasta, "estado": "BORRADOR"}
	// Uno barato en cada categoría: la oferta nunca queda sin participantes al editar.
	c.alta(cat, "C", "NORMAL", 100_000, 30_000, "", 0)
	c.alta(otra, "Jamón", "NORMAL", 100_000, 10_000, "", 0)
	id := c.crearCat(catTit, cat, 1000, vig)

	if p := c.participantesDe(id); p.Total != 3 || p.Participan != 2 || c.filasDeParticipante(id, a) != 0 {
		t.Fatalf("borrador: %+v, filas %d; se calcula al leer, sin guardar", p, c.filasDeParticipante(id, a))
	}
	if s, b := c.post(fmt.Sprintf("/api/ofertas/%d/activar", id), nil); s != http.StatusOK {
		t.Fatalf("activar = %d %s", s, b)
	}
	if c.filasDeParticipante(id, a) != 1 || c.filasDeParticipante(id, b) != 1 {
		t.Fatalf("activar no fijó los participantes")
	}

	put := func(categoria, pb, margen int64, titulo string) (int, []byte) {
		return c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", id), cuerpoCat(titulo, categoria, pb,
			map[string]any{"vigencia_desde": desde, "vigencia_hasta": hasta, "margen_minimo_pb": margen}), c.origin)
	}
	debe := func(categoria, pb, margen int64) {
		t.Helper()
		if s, b := put(categoria, pb, margen, catTit); s != http.StatusOK {
			t.Fatalf("editar = %d %s", s, b)
		}
	}
	// Baja el margen mínimo: B pasa a cumplir, pero no entra sola.
	debe(cat, 1000, 500)
	p := c.participantesDe(id)
	if f := p.de(b); p.Participan != 2 || f == nil || f.Situacion != "VUELVE_A_CUMPLIR" || f.Motivo != nil || f.SalioEn != nil {
		t.Fatalf("margen 5 %%: %+v, B %+v", p, f)
	}
	// Baja el porcentaje: sigue afuera.
	debe(cat, 500, 500)
	if p := c.participantesDe(id); p.Participan != 2 {
		t.Fatalf("al 5 %%: participan %d; quiero 2", p.Participan)
	}
	// Sube el porcentaje hasta que A deja de llegar: sale.
	debe(cat, 2800, 500) // $720 sobre costo $700: 2,8 %
	c.exigirSalio(id, a, "NO_LLEGA_AL_MARGEN", 0)
	if p := c.participantesDe(id); p.Participan != 1 {
		t.Fatalf("al 28 %%: participan %d; quiero 1", p.Participan)
	}
	debe(cat, 1000, 500)
	if p := c.participantesDe(id); p.Participan != 1 {
		t.Fatalf("de vuelta al 10 %%: participan %d; el que salió no vuelve solo", p.Participan)
	}
	// Sin ventas, cambiar la categoría fija de nuevo y los anteriores salen.
	debe(otra, 1000, 500)
	if p := c.participantesDe(id); p.Total != 2 || p.Participan != 2 || c.filasDeParticipante(id, salame) != 1 {
		t.Fatalf("a Fiambres: %+v", p)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM oferta_participante_vigente WHERE oferta_id = ? AND participa = 1", id); n != 2 {
		t.Errorf("participantes vigentes = %d; quiero solo los dos de Fiambres", n)
	}
	// Y subir el margen también saca.
	debe(otra, 1000, 9000)
	c.exigirSalio(id, salame, "NO_LLEGA_AL_MARGEN", 0)
	debe(cat, 1000, 500) // vuelve a Lácteos: se fija de nuevo

	c.leer(catCodA, 1)
	c.cobrarEfectivo(90_000)
	for nombre, v := range map[string][2]int64{"categoría": {otra, 1000}, "porcentaje": {cat, 1500}} {
		s, b := put(v[0], v[1], 500, catTit)
		if s != http.StatusConflict {
			t.Errorf("cambiar %s con ventas = %d %s", nombre, s, b)
			continue
		}
		quiereCodigo(t, s, b, http.StatusConflict, "oferta_con_ventas")
	}
	if s, b := put(cat, 1000, 500, "Lácteos en oferta"); s != http.StatusOK {
		t.Errorf("cambiar el título con ventas = %d %s", s, b)
	}
}

// CP-135 RN-31: sube el costo de A: sale sola, queda anotada y avisada; no vuelve hasta «Sumarlo».
func TestCategoria_SalidasYVistas_CP135(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	if s := c.salidas(); len(s) != 0 {
		t.Fatalf("salidas al crear = %+v", s)
	}
	prov := c.proveedor()
	c.comprar("cp135", prov, costoDe{l.a, 85_000})

	// La fila está sin haber leído nada: se anota en la misma transacción.
	c.exigirSalio(l.ofertaID, l.a, "NO_LLEGA_AL_MARGEN", 1)
	if n := consultar(t, c.dir, "SELECT costo_centavos FROM oferta_participante_vigente WHERE oferta_id = ? AND producto_id = ?",
		l.ofertaID, l.a); n != 85_000 {
		t.Errorf("costo anotado = %d; quiero 85000", n)
	}
	c.exigirEnLista(l.ofertaID, 1, 1)
	s := c.salidas()
	if len(s) != 1 || s[0].OfertaID != l.ofertaID || s[0].Titulo != catTit || !s[0].PorCosto || !slices.Equal(s[0].Productos, []string{"Manteca A"}) {
		t.Fatalf("salidas = %+v", s)
	}
	p := c.participantesDe(l.ofertaID)
	if f := p.de(l.a); f == nil || f.Situacion != "NO_CUMPLE" || !f.SubioCosto || f.SalioEn == nil || p.UltimaSalidaID <= 0 {
		t.Fatalf("A = %+v, ultima_salida_id %d", f, p.UltimaSalidaID)
	}

	// Vistas: 204, repetible y nunca baja; el estado de la lista sigue.
	vistas := func(oferta, hasta int64) (int, []byte) {
		return c.post(fmt.Sprintf("/api/ofertas/%d/salidas/vistas", oferta), map[string]any{"hasta_id": hasta})
	}
	for i, hasta := range []int64{p.UltimaSalidaID, p.UltimaSalidaID, 0} {
		if s, b := vistas(l.ofertaID, hasta); s != http.StatusNoContent {
			t.Fatalf("vistas (vez %d) = %d %s", i+1, s, b)
		}
		if s := c.salidas(); len(s) != 0 {
			t.Fatalf("salidas tras vistas (vez %d) = %+v", i+1, s)
		}
	}
	st, b := vistas(99_999, 1)
	quiereCodigo(t, st, b, http.StatusNotFound, "no_existe")
	c.exigirEnLista(l.ofertaID, 1, 1)

	// El costo vuelve a bajar: sigue afuera, sin fila nueva.
	filas := c.filasDeParticipante(l.ofertaID, l.a)
	c.comprar("cp135-baja", prov, costoDe{l.a, 70_000})
	p = c.participantesDe(l.ofertaID)
	if f := p.de(l.a); p.Participan != 1 || f == nil || f.Situacion != "VUELVE_A_CUMPLIR" || f.Motivo != nil || f.SalioEn == nil {
		t.Fatalf("con el costo de vuelta: %+v, A %+v", p, p.de(l.a))
	}
	if n := c.filasDeParticipante(l.ofertaID, l.a); n != filas {
		t.Errorf("filas de A = %d; quiero %d (nunca entra solo)", n, filas)
	}
	exigirTotal(t, "A afuera", c.leer(catCodA, 1), 100_000)

	// Un producto nuevo en la categoría tampoco entra solo.
	nuevo := c.alta(l.cat, "Queso crema", "NORMAL", 100_000, 50_000, catCodB, 0)
	p = c.participantesDe(l.ofertaID)
	if f := p.de(nuevo); p.Participan != 1 || f == nil || f.Situacion != "NUEVO" || f.Motivo != nil {
		t.Fatalf("nuevo = %+v", f)
	}
	if n := c.filasDeParticipante(l.ofertaID, nuevo); n != 0 {
		t.Errorf("filas del nuevo = %d; quiero 0", n)
	}
	exigirTotal(t, "A + nuevo", c.leer(catCodB, 1), 200_000)
	// Los que se pueden sumar van al final; «Sumarlo» también vale para el nuevo.
	if s, b := c.aceptar(l.ofertaID, nuevo); s != http.StatusOK {
		t.Fatalf("sumar el nuevo = %d %s", s, b)
	}
	if p := c.participantesDe(l.ofertaID); p.Participan != 2 || p.de(nuevo) != nil {
		t.Errorf("tras sumar el nuevo: %+v", p)
	}
}

// RN-31 RN-21 CP-135: «Sumarlo» entra, audita en la misma transacción y repetirlo no hace nada.
func TestCategoria_Aceptar(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	prov := c.proveedor()
	c.comprar("sube", prov, costoDe{l.a, 85_000})

	st, b := c.aceptar(l.ofertaID, l.a)
	if st != http.StatusConflict {
		t.Fatalf("aceptar sin cumplir = %d %s", st, b)
	}
	errorHTTP(t, b, "no_cumple", catNoCumple)
	c.comprar("baja", prov, costoDe{l.a, 70_000})
	filas := c.filasDeParticipante(l.ofertaID, l.a)
	const auditados = "SELECT count(*) FROM log_auditoria WHERE accion = 'OFERTA_PRODUCTO_ACEPTADO' AND entidad_id = ?"

	// Si la auditoría no se puede escribir, tampoco entra.
	ejecutar(t, c.dir, `CREATE TRIGGER prueba_sin_auditoria BEFORE INSERT ON log_auditoria
		WHEN NEW.accion = 'OFERTA_PRODUCTO_ACEPTADO' BEGIN SELECT RAISE(ABORT, 'prueba'); END`)
	if st, b := c.aceptar(l.ofertaID, l.a); st < 400 {
		t.Fatalf("aceptar sin auditoría = %d %s", st, b)
	}
	if n := c.filasDeParticipante(l.ofertaID, l.a); n != filas {
		t.Fatalf("quedó una fila sin auditoría: %d; quiero %d", n, filas)
	}
	ejecutar(t, c.dir, "DROP TRIGGER prueba_sin_auditoria")

	var primera []byte
	for vez := range 2 {
		st, b := c.aceptar(l.ofertaID, l.a)
		var r struct {
			Participantes *catParticipantes `json:"participantes"`
		}
		if st != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Participantes == nil || r.Participantes.Participan != 2 ||
			r.Participantes.de(l.a) != nil {
			t.Fatalf("aceptar (vez %d) = %d %s", vez+1, st, b)
		}
		if vez == 0 {
			primera = b
		} else if string(b) != string(primera) {
			t.Errorf("repetir respondió distinto:\n%s\n%s", primera, b)
		}
		if n := consultar(t, c.dir, auditados, l.ofertaID); n != 1 {
			t.Errorf("auditorías (vez %d) = %d; quiero 1", vez+1, n)
		}
		if n := c.filasDeParticipante(l.ofertaID, l.a); n != filas+1 {
			t.Errorf("filas (vez %d) = %d; quiero %d", vez+1, n, filas+1)
		}
	}
	if n := consultar(t, c.dir, `SELECT count(*) FROM oferta_participante_vigente WHERE oferta_id = ? AND producto_id = ?
		AND participa = 1 AND motivo IS NULL AND usuario_id IS NOT NULL`, l.ofertaID, l.a); n != 1 {
		t.Errorf("la fila aceptada no lleva quién la aceptó")
	}
	// El detalle dice el producto, el costo y el margen.
	for que, valor := range map[string]int64{"costo": 70_000, "margen": 20_000} {
		if n := consultar(t, c.dir, `SELECT count(DISTINCT l.id) FROM log_auditoria l, json_tree(l.detalle_json) j
			WHERE l.accion = 'OFERTA_PRODUCTO_ACEPTADO' AND j.atom = ?`, valor); n != 1 {
			t.Errorf("la auditoría no lleva el %s %d", que, valor)
		}
	}
	c.exigirEnLista(l.ofertaID, 2, 0)
	exigirTotal(t, "A sumada", c.leer(catCodA, 1), 90_000)

	st, b = c.aceptar(99_999, l.a)
	quiereCodigo(t, st, b, http.StatusNotFound, "no_existe")

	// Con la oferta terminada no se suma nada.
	c.comprar("sube-2", prov, costoDe{l.a, 85_000})
	c.comprar("baja-2", prov, costoDe{l.a, 70_000})
	if st, b := c.post(fmt.Sprintf("/api/ofertas/%d/finalizar", l.ofertaID), nil); st != http.StatusOK {
		t.Fatalf("finalizar = %d %s", st, b)
	}
	st, b = c.aceptar(l.ofertaID, l.a)
	if st != http.StatusConflict {
		t.Fatalf("aceptar terminada = %d %s", st, b)
	}
	errorHTTP(t, b, "transicion_invalida", catSinVigor)
}

// RN-31: cada camino de re-evaluación saca al producto en el momento; ninguno mete a nadie solo.
func TestCategoria_CadaCaminoSacaAlProducto_RN31(t *testing.T) {
	for _, caso := range []struct {
		nombre     string
		cambio     func(t *testing.T, l lacteos)
		motivo     string
		subioCosto int
		// salidos es lo que cuenta la lista: los que cambiaron de categoría o se dieron de baja no.
		salidos int64
	}{
		{"compra", func(t *testing.T, l lacteos) {
			l.c.comprar("sube", l.c.proveedor(), costoDe{l.a, 85_000})
		}, "NO_LLEGA_AL_MARGEN", 1, 1},
		{"edición de la ficha", func(t *testing.T, l lacteos) {
			l.c.editarProducto(l.a, fichaCat(l.cat, "Manteca A", "NORMAL", 100_000, 85_000, 0))
		}, "NO_LLEGA_AL_MARGEN", 1, 1},
		{"aumento masivo", func(t *testing.T, l lacteos) {
			// Baja el 20 % los precios de Lácteos: A queda en $720 con costo $700; E sigue.
			cuerpo := map[string]any{"filtro": map[string]any{"categoria_id": l.cat}, "tipo": "PORCENTAJE",
				"valor_pb": -2000, "aumentar_costo": false}
			s, b := l.c.post("/api/catalogo/aumento/previsualizar", cuerpo)
			var v struct {
				Huella string `json:"huella"`
			}
			if s != http.StatusOK || json.Unmarshal(b, &v) != nil {
				t.Fatalf("previsualizar = %d %s", s, b)
			}
			cuerpo["huella"] = v.Huella
			if s, b := l.c.post("/api/catalogo/aumento", cuerpo); s != http.StatusOK {
				t.Fatalf("aumento = %d %s", s, b)
			}
		}, "NO_LLEGA_AL_MARGEN", 0, 1},
		{"grupo de precio", func(t *testing.T, l lacteos) {
			barata := l.c.alta(l.c.categoriaNueva("Otros"), "Manteca del grupo", "NORMAL", 75_000, 70_000, "", 0)
			s, b := l.c.post("/api/grupos-precio", map[string]any{"nombre": "Mantecas", "producto_id": barata})
			if s != http.StatusCreated {
				t.Fatalf("grupo = %d %s", s, b)
			}
			if s, b := l.c.post(fmt.Sprintf("/api/grupos-precio/%d/productos", idDe(t, b, "")),
				map[string]any{"producto_id": l.a, "confirmar_diferencia": true}); s != http.StatusOK {
				t.Fatalf("sumar al grupo = %d %s", s, b)
			}
		}, "NO_LLEGA_AL_MARGEN", 0, 1},
		{"importador", func(t *testing.T, l lacteos) {
			ejecutar(t, l.c.dir, "UPDATE producto SET referencia = '6001' WHERE id = ?", l.a)
			csv := []byte("referencia;nombre;barra;precio;costo;iva;tipo;activo\n6001;Manteca A;" + catCodA + ";1000.0;850.0;21.0;NORMAL;S")
			if s, b := l.c.pedirMultipart("/api/catalogo/importar/starpos", "a.csv", csv, `{"actualizar_existentes":true}`, l.c.origin); s != http.StatusOK {
				t.Fatalf("importar = %d %s", s, b)
			}
		}, "NO_LLEGA_AL_MARGEN", 1, 1},
		{"comisión más alta", func(t *testing.T, l lacteos) {
			l.c.comision(l.c.cuentaDeCobro(), "QR", nil, 2500) // $900 − $225 < $700
		}, "NO_CUBRE_COMISION", 0, 1},
		{"cambio de categoría", func(t *testing.T, l lacteos) {
			l.c.editarProducto(l.a, fichaCat(l.c.categoriaNueva("Otros"), "Manteca A", "NORMAL", 100_000, 70_000, 0))
		}, "OTRA_CATEGORIA", 0, 0},
		{"categorización en lote", func(t *testing.T, l lacteos) {
			otra := l.c.categoriaNueva("Otros")
			s, b := l.c.post("/api/catalogo/categorizacion/aplicar", map[string]any{"items": []map[string]any{{
				"producto_id": l.a, "categoria_id_actual": l.cat, "marca_actual": nil, "categoria_id": otra,
				"categoria_nueva": nil, "marca": nil}}})
			if s != http.StatusOK {
				t.Fatalf("categorizar = %d %s", s, b)
			}
		}, "OTRA_CATEGORIA", 0, 0},
		{"baja del producto", func(t *testing.T, l lacteos) {
			if s, b := l.c.post(fmt.Sprintf("/api/productos/%d/baja", l.a), nil); s >= 300 {
				t.Fatalf("baja = %d %s", s, b)
			}
		}, "DADO_DE_BAJA", 0, 0},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			l := armarLacteos(t)
			l.c.t = t
			caso.cambio(t, l)
			l.c.exigirSalio(l.ofertaID, l.a, caso.motivo, caso.subioCosto)
			if n := l.c.filasDeParticipante(l.ofertaID, l.a); n != 2 {
				t.Errorf("filas de A = %d; quiero la de entrada y la de salida", n)
			}
			l.c.exigirEnLista(l.ofertaID, 1, caso.salidos)
			if caso.salidos == 1 {
				if s := l.c.salidas(); len(s) != 1 || s[0].PorCosto != (caso.subioCosto == 1) {
					t.Errorf("salidas = %+v; por_costo %v", s, caso.subioCosto == 1)
				}
				return
			}
			// De otra categoría o de baja no se lista; al volver es «NUEVO» y no entra solo.
			if f := l.c.participantesDe(l.ofertaID).de(l.a); f != nil {
				t.Errorf("A se sigue listando: %+v", f)
			}
			if caso.motivo == "DADO_DE_BAJA" {
				if s, b := l.c.post(fmt.Sprintf("/api/productos/%d/reactivar", l.a), nil); s >= 300 {
					t.Fatalf("reactivar = %d %s", s, b)
				}
			} else {
				l.c.editarProducto(l.a, fichaCat(l.cat, "Manteca A", "NORMAL", 100_000, 70_000, 0))
			}
			p := l.c.participantesDe(l.ofertaID)
			if f := p.de(l.a); p.Participan != 1 || f == nil || f.Situacion != "NUEVO" {
				t.Errorf("al volver: %+v, A %+v", p, f)
			}
			if n := l.c.filasDeParticipante(l.ofertaID, l.a); n != 2 {
				t.Errorf("filas de A al volver = %d; quiero 2", n)
			}
		})
	}
}

// RN-31: reactivar una cuenta de cobro con una comisión más alta saca en el momento; darla de baja no mete a nadie.
func TestCategoria_ReactivarCuentaSacaAlProducto_RN31(t *testing.T) {
	c := arrancarOfertas(t)
	cuenta := c.cuentaDeCobro()
	c.comision(cuenta, "QR", nil, 2500)
	estado := func(accion string) {
		t.Helper()
		if s, b := c.post(fmt.Sprintf("/api/cuentas-cobro/%d/%s", cuenta, accion), map[string]any{"pin": pinBueno}); s != http.StatusOK {
			t.Fatalf("%s = %d %s", accion, s, b)
		}
	}
	estado("baja")
	cat := c.categoriaNueva("Lácteos")
	a := c.alta(cat, "A", "NORMAL", 100_000, 70_000, catCodA, 0)
	id := c.crearCat(catTit, cat, 1000, nil)
	if p := c.participantesDe(id); p.Participan != 1 || p.Comision.PB != 0 {
		t.Fatalf("con la cuenta de baja: %+v", p)
	}
	estado("reactivar")
	c.exigirSalio(id, a, "NO_CUBRE_COMISION", 0)
	estado("baja")
	p := c.participantesDe(id)
	if f := p.de(a); p.Participan != 0 || f == nil || f.Situacion != "VUELVE_A_CUMPLIR" {
		t.Errorf("tras la baja: %+v, A %+v", p, f)
	}
}

// RN-31: una comisión con fecha futura que ya rige se revisa al arrancar, con la comisión de «pagos» cableada.
func TestCategoria_AlArrancarConLaComision_RN31(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	abrir := func() cajaOfertas {
		e := arrancar(t, env)
		return cajaOfertas{e: e, cajaOperador: cajaOperador{
			clienteAPI: clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 10 * time.Second}, cookie: sembrarSesion(t, dir)},
			origin:     map[string]string{"Origin": "http://" + e.addr},
			dir:        dir,
		}}
	}
	c := abrir()
	cuenta := c.cuentaDeCobro()
	cat := c.categoriaNueva("Lácteos")
	a := c.alta(cat, "A", "NORMAL", 100_000, 70_000, catCodA, 0)
	id := c.crearCat(catTit, cat, 1000, nil)
	apagar(t, c.e)
	ayer := db.Fecha(time.Now().Add(-24 * time.Hour))
	ejecutar(t, dir, `INSERT INTO comision_cobro (cuenta_cobro_id, medio, cuotas, comision_pb, vigente_desde, usuario_id, created_at)
		SELECT ?, 'QR', NULL, 2500, ?, MIN(id), ? FROM usuario`, cuenta, ayer, ayer)

	c = abrir()
	c.exigirSalio(id, a, "NO_CUBRE_COMISION", 0)
	apagar(t, c.e)
	c = abrir()
	if n := c.filasDeParticipante(id, a); n != 2 {
		t.Errorf("filas tras dos arranques = %d; quiero 2", n)
	}
}

// RN-31 RF-57: con 0 participantes sigue vigente, no aplica, no entra en «las vigentes» y pide sacar el cartel impreso.
func TestCategoria_SinNingunParticipante(t *testing.T) {
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Galletitas")
	a := c.alta(cat, "A", "NORMAL", 100_000, 70_000, catCodA, 0)
	id := c.crearCat("Galletitas 10 % menos", cat, 1000, nil)
	c.comprar("sube", c.proveedor(), costoDe{a, 120_000}) // hasta bajo el costo: esta oferta nunca se apaga entera

	o := c.leerCat(id)
	if o.Estado != "ACTIVA" || !o.Vigente || o.Participantes == nil || o.Participantes.Participan != 0 {
		t.Fatalf("oferta = %+v", o)
	}
	if n := consultar(t, c.dir, "SELECT count(*) FROM oferta_apagada"); n != 0 {
		t.Errorf("se apagó entera: %d filas", n)
	}
	exigirTotal(t, "A", c.leer(catCodA, 1), 100_000)
	s, b := c.get("/api/ofertas/carteles?vigentes=1")
	var lote struct {
		Carteles []json.RawMessage `json:"carteles"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &lote) != nil || len(lote.Carteles) != 0 {
		t.Errorf("vigentes = %d %s; quiero ninguna", s, b)
	}
	if as := c.colgados(); len(as) != 0 {
		t.Errorf("sin cartel impreso no hay aviso: %+v", as)
	}
	ejecutar(t, c.dir, "INSERT INTO oferta_cartel (oferta_id, impreso_en, sacado_en, sacado_por) VALUES (?, ?, NULL, NULL)",
		id, db.Fecha(time.Now()))
	if as := c.colgados(); len(as) != 1 || as[0].OfertaID != id || as[0].Tipo != "SIN_PRODUCTOS" {
		t.Fatalf("avisos = %+v; quiero SIN_PRODUCTOS", as)
	}
	s, b = c.post("/api/ofertas/carteles/sacados", map[string]any{"oferta_ids": []int64{id}})
	if quedan := avisosDe(t, s, b); len(quedan) != 0 {
		t.Errorf("«Ya lo saqué» = %+v", quedan)
	}
}

// RN-18: dos categorías que se pisan: gana la mayor y la ficha lo avisa.
func TestCategoria_DosQueSePisan_RN18(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	mayor := c.crearCat("Lácteos 20 % menos", l.cat, 2000, nil)
	v := c.leer(catCodA, 1)
	exigirTotal(t, "A", v, 80_000)
	for _, it := range v.Items {
		if it.Tipo == "AJUSTE" && (it.OfertaID == nil || *it.OfertaID != mayor || it.Importe != -20_000) {
			t.Errorf("ajuste = %+v; quiero uno solo, de la de 20 %%", it)
		}
	}
	for _, par := range [][2]int64{{l.ofertaID, mayor}, {mayor, l.ofertaID}} {
		o := c.leerCat(par[0])
		if len(o.SePisaCon) != 1 || o.SePisaCon[0].OfertaID != par[1] {
			t.Errorf("oferta %d: se_pisa_con = %+v; quiero la %d", par[0], o.SePisaCon, par[1])
		}
	}
}

// Las ofertas de siempre responden como antes, con «categoria» y «participantes» en null.
func TestCategoria_LasDemasOfertas_EnNull(t *testing.T) {
	c := arrancarOfertas(t)
	_, id := c.ofertaPrecio("Yerba", "7795200000011", nil)
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d", id))
	var campos map[string]json.RawMessage
	if s != http.StatusOK || json.Unmarshal(b, &campos) != nil || string(campos["categoria"]) != "null" ||
		string(campos["participantes"]) != "null" || string(campos["precio_centavos"]) != "180000" {
		t.Errorf("oferta de precio = %d %s", s, b)
	}
	s, b = c.get("/api/ofertas")
	var l struct {
		Ofertas []map[string]json.RawMessage `json:"ofertas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &l) != nil || len(l.Ofertas) != 1 {
		t.Fatalf("lista = %d %s", s, b)
	}
	for _, k := range []string{"categoria", "participan", "salidos"} {
		if v, esta := l.Ofertas[0][k]; !esta || string(v) != "null" {
			t.Errorf("lista: %s = %s (presente %v); quiero null", k, v, esta)
		}
	}
}

// RN-30 RN-21: «Sumarlo» y las salidas son solo del Dueño; el Cajero no ve costos ni motivos en la caja.
func TestCategoria_SoloElDueno_RN30(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	prov := c.proveedor()
	c.comprar("sube", prov, costoDe{l.a, 85_000})
	c.comprar("baja", prov, costoDe{l.a, 70_000})
	filas := c.filasDeParticipante(l.ofertaID, l.a)
	c.cajeroEnCaja()

	st, b := c.aceptar(l.ofertaID, l.a)
	quiereCodigo(t, st, b, http.StatusForbidden, "sin_permiso")
	st, b = c.get("/api/ofertas/salidas")
	quiereCodigo(t, st, b, http.StatusForbidden, "sin_permiso")
	st, b = c.post(fmt.Sprintf("/api/ofertas/%d/salidas/vistas", l.ofertaID), map[string]any{"hasta_id": 1})
	quiereCodigo(t, st, b, http.StatusForbidden, "sin_permiso")
	st, b = c.post("/api/ofertas", cuerpoCat("Del cajero", l.cat, 500, nil))
	quiereCodigo(t, st, b, http.StatusForbidden, "sin_permiso")
	if c.filasDeParticipante(l.ofertaID, l.a) != filas {
		t.Error("el Cajero cambió los participantes")
	}

	c.leer(catCodA, 1)
	c.leer(catCodE, 1)
	for _, ruta := range []string{"/api/caja/ticket", "/api/caja/busqueda?tipo=nombre&texto=yogur", "/api/caja/panel",
		"/api/caja/consultor/" + catCodE + "?origen=lector", "/api/caja/consultor/" + catCodE + "/extra?origen=lector"} {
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

// RN-30: ni el Encargado ni el celular crean este tipo ni usan sus rutas.
func TestCategoria_EncargadoYCelularNo_RN30(t *testing.T) {
	p, marta, _ := conEncargado(t)
	leche := p.producto("Leche", "NORMAL", 100_000, 70_000)
	s, b := p.post("/api/ofertas", cuerpoCat(catTit, p.categoria(), 1000, nil))
	if s != http.StatusCreated {
		t.Fatalf("oferta = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")
	for quien, tel := range map[string]*telefono{"Encargado": marta, "Dueño en el celular": p.duenoTel, "Cajero": p.anaTel} {
		cuerpo := conClave(ofertaCel("Otra", "CATEGORIA", leche, 0,
			map[string]any{"categoria_id": p.categoria(), "descuento_pb": 1000}), "cat-"+quien)
		if st, b := tel.pedir("POST", "/api/celular/ofertas", cuerpo); st < 400 {
			t.Errorf("%s armó una por categoría: %d %s", quien, st, b)
		}
		for _, r := range []struct{ metodo, ruta string }{
			{"POST", fmt.Sprintf("/api/ofertas/%d/participantes/%d/aceptar", id, leche)},
			{"GET", "/api/ofertas/salidas"},
			{"POST", fmt.Sprintf("/api/ofertas/%d/salidas/vistas", id)},
		} {
			if st, b := tel.pedir(r.metodo, r.ruta, nil); st != http.StatusForbidden {
				t.Errorf("%s %s %s = %d %s; quiero 403", quien, r.metodo, r.ruta, st, b)
			}
		}
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM oferta WHERE tipo = 'CATEGORIA'"); n != 1 {
		t.Errorf("ofertas por categoría = %d; quiero solo la de la PC", n)
	}
}
