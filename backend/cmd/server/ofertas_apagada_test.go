// T-NUE-157 (tanda 2): la oferta que se apaga sola bajo el costo, por la API y con el cableado real de main (puerto de
// catálogo y revisión al arrancar). Base temporal; sin hardware ni red.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"
	"time"
)

type apagadaHTTP struct {
	Motivo         string    `json:"motivo"`
	Desde          time.Time `json:"desde"`
	ProductoNombre *string   `json:"producto_nombre"`
	CostoCentavos  int64     `json:"costo_centavos"`
	PrecioCentavos int64     `json:"precio_centavos"`
	PorKilo        bool      `json:"por_kilo"`
	CartelSacado   bool      `json:"cartel_sacado"`
	Grupo          bool      `json:"grupo"`
}

type ofertaApagadaHTTP struct {
	ID       int64        `json:"id"`
	Estado   string       `json:"estado"`
	Vigente  bool         `json:"vigente"`
	Apagada  *apagadaHTTP `json:"apagada"`
	presente bool
}

func (c cajaOfertas) oferta(id int64) ofertaApagadaHTTP {
	c.t.Helper()
	s, b := c.get(fmt.Sprintf("/api/ofertas/%d", id))
	// La oferta viene suelta, sin envoltorio.
	var campos map[string]json.RawMessage
	var o ofertaApagadaHTTP
	if s != http.StatusOK || json.Unmarshal(b, &campos) != nil || json.Unmarshal(b, &o) != nil || o.ID != id {
		c.t.Fatalf("GET oferta = %d %s", s, b)
	}
	if _, o.presente = campos["apagada"]; !o.presente {
		c.t.Fatalf("la oferta no trae el campo «apagada»: %s", b)
	}
	return o
}

type avisoColgadoHTTP struct {
	OfertaID  int64        `json:"oferta_id"`
	Tipo      string       `json:"tipo"`
	ImpresoEn *string      `json:"impreso_en"`
	Apagada   *apagadaHTTP `json:"apagada"`
}

func avisosDe(t *testing.T, s int, b []byte) []avisoColgadoHTTP {
	t.Helper()
	var r struct {
		Avisos []avisoColgadoHTTP `json:"avisos"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Avisos == nil {
		t.Fatalf("avisos = %d %s", s, b)
	}
	return r.Avisos
}

func (c cajaOfertas) colgados() []avisoColgadoHTTP {
	c.t.Helper()
	s, b := c.get("/api/ofertas/carteles/colgados")
	return avisosDe(c.t, s, b)
}

func (c cajaOfertas) proveedor() int64 {
	c.t.Helper()
	s, b := c.post("/api/proveedores", map[string]any{"nombre": "Distribuidora Sur", "cuit": nil, "telefono": nil, "contacto": nil,
		"dias_visita": nil, "notas": nil})
	if s != http.StatusCreated {
		c.t.Fatalf("proveedor = %d %s", s, b)
	}
	return idDe(c.t, b, "")
}

type costoDe struct{ producto, costo int64 }

// comprar registra una compra de una unidad de cada producto, en el orden dado.
func (c cajaOfertas) comprar(clave string, proveedor int64, lineas ...costoDe) {
	c.t.Helper()
	ls := []map[string]any{}
	for _, l := range lineas {
		ls = append(ls, map[string]any{"producto_id": l.producto, "cantidad_milesimas": 1000, "costo_unitario_centavos": l.costo,
			"modo": "UNIDAD", "packs": 0, "unidades_por_pack": 0})
	}
	s, b := c.post("/api/compras", map[string]any{"clave_solicitud": clave, "proveedor_id": proveedor, "fecha": "2026-01-02",
		"numero_comprobante": nil, "aceptar_numero_repetido": false, "pedido_id": nil, "pago": nil, "iva_centavos": nil,
		"percepciones_centavos": nil, "descuento_centavos": nil, "lineas": ls})
	if s >= 300 {
		c.t.Fatalf("compra %s = %d %s", clave, s, b)
	}
}

func quiereCodigo(t *testing.T, s int, b []byte, estado int, codigo string) {
	t.Helper()
	var r struct {
		Error struct {
			Codigo string `json:"codigo"`
		} `json:"error"`
		Codigo string `json:"codigo"`
	}
	_ = json.Unmarshal(b, &r)
	if s != estado || (r.Error.Codigo != codigo && r.Codigo != codigo) {
		t.Fatalf("respuesta = %d %s; quiero %d %s", s, b, estado, codigo)
	}
}

// CP-150 RN-25: oferta a $1.650,00 con costo $1.380,00; el costo sube a $1.700,00. Deja de aplicarse sola a lo que se
// cargue después y avisa «Sacá el cartel»; vuelve cuando el Dueño la guarda (con PIN si sigue bajo el costo).
func TestCP150_OfertaBajoCosto_DePuntaAPunta(t *testing.T) {
	c := arrancarOfertas(t)
	yerba := c.producto("Yerba 1 kg", "NORMAL", 200_000, 138_000, "7795200000011", 0)
	cuerpo := ofertaBody("Yerba a $1.650", "PRECIO", []itemOf{{yerba, 1000, "ITEM"}}, map[string]any{"precio_centavos": 165_000})
	s, b := c.post("/api/ofertas", cuerpo)
	if s != http.StatusCreated {
		t.Fatalf("POST /api/ofertas = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")
	if o := c.oferta(id); o.Apagada != nil || !o.Vigente {
		t.Fatalf("antes del aumento: %+v; quiero vigente y apagada null", o)
	}
	if v := c.escanear("7795200000011", 1); v.TotalFinalCentavos != 165_000 {
		t.Fatalf("con la oferta = %d; quiero 165000", v.TotalFinalCentavos)
	}

	prov := c.proveedor()
	c.comprar("cp150-sube", prov, costoDe{yerba, 170_000})

	// Lo que ya estaba en el ticket no cambia; la unidad nueva entra a precio normal, en otra línea.
	v := c.escanear("7795200000011", 1)
	if v.TotalFinalCentavos != 365_000 {
		t.Fatalf("ticket tras el aumento = %d; quiero 365000 (165000 + 200000)", v.TotalFinalCentavos)
	}
	var conOferta, sinOferta int64
	for _, it := range v.Items {
		if it.OfertaID != nil {
			conOferta += it.ImporteCentavos
		} else {
			sinOferta += it.ImporteCentavos
		}
	}
	if conOferta != 165_000 || sinOferta != 200_000 {
		t.Fatalf("con oferta %d, sin oferta %d; quiero 165000 y 200000", conOferta, sinOferta)
	}

	o := c.oferta(id)
	if o.Estado != "ACTIVA" || o.Vigente || o.Apagada == nil {
		t.Fatalf("oferta = %+v; quiero ACTIVA, sin regir y apagada", o)
	}
	a := *o.Apagada
	if a.Motivo != "SUBIO_COSTO" || a.CostoCentavos != 170_000 || a.PrecioCentavos != 165_000 || a.PorKilo || a.CartelSacado || a.Desde.IsZero() {
		t.Fatalf("apagada = %+v", a)
	}
	s, b = c.get("/api/ofertas")
	if s != http.StatusOK {
		t.Fatalf("lista = %d %s", s, b)
	}
	var lista struct {
		Ofertas []ofertaApagadaHTTP `json:"ofertas"`
	}
	if err := json.Unmarshal(b, &lista); err != nil || len(lista.Ofertas) != 1 || lista.Ofertas[0].Apagada == nil ||
		lista.Ofertas[0].Apagada.CostoCentavos != 170_000 {
		t.Fatalf("lista = %s (%v)", b, err)
	}

	// Las alertas marcan la apagada y el simulador dice que queda bajo el costo.
	s, b = c.get("/api/ofertas/alertas")
	var al struct {
		Alertas []struct {
			OfertaID int64 `json:"oferta_id"`
			Apagada  bool  `json:"apagada"`
		} `json:"alertas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &al) != nil || len(al.Alertas) != 1 || al.Alertas[0].OfertaID != id || !al.Alertas[0].Apagada {
		t.Fatalf("alertas = %d %s", s, b)
	}
	s, b = c.post("/api/ofertas/simular", cuerpo)
	var sim struct {
		Evaluacion struct {
			BajoCosto bool `json:"bajo_costo"`
		} `json:"evaluacion"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &sim) != nil || !sim.Evaluacion.BajoCosto {
		t.Fatalf("simular = %d %s; quiero bajo_costo", s, b)
	}

	// El aviso sale aunque nunca se imprimió un cartel; «Ya lo saqué» lo cierra, dos veces igual, y sigue apagada.
	as := c.colgados()
	if len(as) != 1 || as[0].OfertaID != id || as[0].Tipo != "APAGADA" || as[0].ImpresoEn != nil || as[0].Apagada == nil ||
		as[0].Apagada.CostoCentavos != 170_000 || as[0].Apagada.PrecioCentavos != 165_000 {
		t.Fatalf("avisos = %+v", as)
	}
	for vez := range 2 {
		s, b := c.post("/api/ofertas/carteles/sacados", map[string]any{"oferta_ids": []int64{id}})
		if quedan := avisosDe(t, s, b); len(quedan) != 0 {
			t.Fatalf("sacar (vez %d) = %+v; quiero vacío", vez+1, quedan)
		}
	}
	if o := c.oferta(id); o.Apagada == nil || !o.Apagada.CartelSacado {
		t.Fatalf("tras «Ya lo saqué»: %+v; quiero apagada con cartel_sacado", o.Apagada)
	}

	// El costo vuelve a bajar: sigue apagada hasta que el Dueño la guarda.
	c.comprar("cp150-baja", prov, costoDe{yerba, 138_000})
	if o := c.oferta(id); o.Apagada == nil || o.Vigente {
		t.Fatalf("con el costo de vuelta: %+v; quiero apagada", o)
	}
	if v := c.escanear("7795200000011", 1); v.TotalFinalCentavos != 565_000 {
		t.Fatalf("ticket = %d; quiero 565000", v.TotalFinalCentavos)
	}
	c.comprar("cp150-sube-2", prov, costoDe{yerba, 170_000})
	if s, b := c.post("/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{
		{"medio": "EFECTIVO", "monto_centavos": 565_000, "efectivo_recibido_centavos": 565_000}}}); s != http.StatusOK {
		t.Fatalf("cobrar = %d %s", s, b)
	}

	// Con ventas y todavía bajo el costo: «Guardar» sin cambios pide forzar y PIN.
	put := func(extra map[string]any) (int, []byte) {
		m := map[string]any{}
		for k, v := range cuerpo {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", id), m, c.origin)
	}
	s, b = put(nil)
	quiereCodigo(t, s, b, http.StatusConflict, "bajo_piso")
	s, b = put(map[string]any{"forzar_bajo_piso": true})
	quiereCodigo(t, s, b, http.StatusConflict, "pin_requerido")
	if o := c.oferta(id); o.Apagada == nil {
		t.Fatal("un guardado rechazado prendió la oferta")
	}
	s, b = put(map[string]any{"forzar_bajo_piso": true, "pin": pinBueno})
	var guardada struct {
		Oferta map[string]json.RawMessage `json:"oferta"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &guardada) != nil || string(guardada.Oferta["apagada"]) != "null" {
		t.Fatalf("forzar con PIN = %d %s; quiero 200 y apagada null", s, b)
	}
	if as := c.colgados(); len(as) != 0 {
		t.Errorf("avisos tras prender = %+v", as)
	}

	// Forzada con PIN: con el costo aprobado o uno más bajo sigue; si sube, se apaga como las demás (0193).
	c.comprar("cp150-aprobado", prov, costoDe{yerba, 168_000})
	if o := c.oferta(id); o.Apagada != nil || !o.Vigente {
		t.Fatalf("forzada: %+v; quiero vigente", o)
	}
	if v := c.escanear("7795200000011", 1); v.TotalFinalCentavos != 165_000 {
		t.Fatalf("forzada en caja = %d; quiero 165000", v.TotalFinalCentavos)
	}
	c.comprar("cp150-sube-3", prov, costoDe{yerba, 175_000})
	if o := c.oferta(id); o.Apagada == nil || o.Vigente || o.Apagada.Motivo != "SUBIO_COSTO" || o.Apagada.CostoCentavos != 175_000 {
		t.Fatalf("forzada con un costo nuevo: %+v; quiero apagada", o)
	}
	if as := c.colgados(); len(as) != 1 || as[0].OfertaID != id {
		t.Errorf("avisos con el costo nuevo = %+v; quiero uno", as)
	}
	// La unidad que ya estaba en el ticket conserva la oferta; la que se suma va a precio normal.
	if v := c.escanear("7795200000011", 1); v.TotalFinalCentavos != 165_000+200_000 {
		t.Fatalf("ticket tras apagarse = %d; quiero 365000", v.TotalFinalCentavos)
	}

	apagar(t, c.e)
	base := abrirBase(t, c.dir)
	var n int
	if err := base.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO'
		AND entidad_id = ? AND autorizado_por IS NOT NULL AND json_extract(detalle_json, '$.accion') = 'reactivacion'`, id).Scan(&n); err != nil || n != 1 {
		t.Errorf("auditoría de reactivación = %d (%v); quiero 1", n, err)
	}
}

// RN-25: una boleta que sube un costo y baja otro del mismo combo no lo apaga si el conjunto termina sobre el costo
// (se mira al final de la transacción); igual al costo tampoco.
func TestOfertaBajoCosto_BoletaQueCompensa(t *testing.T) {
	c := arrancarOfertas(t)
	ham := c.producto("Hamburguesa", "NORMAL", 170_000, 120_000, "7795000000011", 0)
	pan := c.producto("Pan", "NORMAL", 102_000, 80_000, "7795000000028", 0)
	s, b := c.post("/api/ofertas", ofertaBody("Combo", "COMBO", []itemOf{{ham, 1000, "ITEM"}, {pan, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 240_000}))
	if s != http.StatusCreated {
		t.Fatalf("combo = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")
	prov := c.proveedor()

	// A mitad de la boleta el conjunto costaría $2.500; al final, $2.100.
	c.comprar("compensa", prov, costoDe{ham, 170_000}, costoDe{pan, 40_000})
	if o := c.oferta(id); o.Apagada != nil {
		t.Fatalf("se apagó con la boleta a medias: %+v", *o.Apagada)
	}
	c.comprar("igual", prov, costoDe{ham, 200_000})
	if o := c.oferta(id); o.Apagada != nil {
		t.Fatalf("costo igual al precio no apaga: %+v", *o.Apagada)
	}
	c.comprar("pasa", prov, costoDe{ham, 200_001})
	o := c.oferta(id)
	if o.Apagada == nil || o.Apagada.CostoCentavos != 240_001 || o.Apagada.PrecioCentavos != 240_000 || o.Apagada.ProductoNombre != nil {
		t.Fatalf("combo = %+v; quiero apagado, costo del conjunto 240001 sin producto", o.Apagada)
	}
}

// RN-25: las que ya estaban bajo el costo al actualizar se apagan al arrancar, una sola vez.
func TestOfertaBajoCosto_AlArrancar(t *testing.T) {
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
	yerba := c.producto("Yerba 1 kg", "NORMAL", 200_000, 138_000, "7795200000011", 0)
	s, b := c.post("/api/ofertas", ofertaBody("Yerba a $1.650", "PRECIO", []itemOf{{yerba, 1000, "ITEM"}},
		map[string]any{"precio_centavos": 165_000}))
	if s != http.StatusCreated {
		t.Fatalf("oferta = %d %s", s, b)
	}
	id := idDe(t, b, "oferta")
	apagar(t, c.e)
	base := abrirBase(t, dir)
	if _, err := base.Escritor().ExecContext(t.Context(), "UPDATE producto SET costo_centavos = 170000 WHERE id = ?", yerba); err != nil {
		t.Fatal(err)
	}
	if err := base.Cerrar(); err != nil {
		t.Fatal(err)
	}

	var primera apagadaHTTP
	for vez := range 2 {
		c = abrir()
		o := c.oferta(id)
		if o.Apagada == nil || o.Apagada.Motivo != "BAJO_COSTO" || o.Apagada.CostoCentavos != 170_000 {
			t.Fatalf("arranque %d: %+v", vez+1, o.Apagada)
		}
		if vez == 0 {
			primera = *o.Apagada
		} else if !reflect.DeepEqual(primera, *o.Apagada) {
			t.Errorf("el segundo arranque cambió el apagado: %+v != %+v", *o.Apagada, primera)
		}
		apagar(t, c.e)
	}
	base = abrirBase(t, dir)
	var n int
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM oferta_apagada WHERE oferta_id = ?", id).Scan(&n); err != nil || n != 1 {
		t.Errorf("filas de apagado = %d (%v); quiero 1", n, err)
	}
}

// RN-25 RF-93: la API marca «grupo» y nombra el producto, en la oferta y en el aviso; en una de un solo producto, no.
func TestOfertaBajoCosto_GrupoEnLaAPI(t *testing.T) {
	c := arrancarOfertas(t)
	cola := c.producto("Gaseosa Cola 1,5 L", "NORMAL", 200_000, 100_000, "7790001000011", 0)
	s, b := c.post("/api/grupos-precio", map[string]any{"nombre": "Gaseosas 1,5 L", "producto_id": cola})
	if s != http.StatusCreated {
		t.Fatalf("grupo = %d %s", s, b)
	}
	s, b = c.post("/api/ofertas", ofertaBody("Gaseosas a $1.800", "PRECIO", nil,
		map[string]any{"precio_centavos": 180_000, "grupo_precio_id": idDe(t, b, "")}))
	if s != http.StatusCreated {
		t.Fatalf("oferta del grupo = %d %s", s, b)
	}
	deGrupo := idDe(t, b, "oferta")
	yerba, sola := c.ofertaPrecio("Yerba", "7795200000011", nil) // costo $1.000, oferta a $1.800
	c.comprar("sube", c.proveedor(), costoDe{cola, 190_000}, costoDe{yerba, 190_000})

	avisos := map[int64]*apagadaHTTP{}
	for _, a := range c.colgados() {
		avisos[a.OfertaID] = a.Apagada
	}
	for _, caso := range []struct {
		id       int64
		grupo    bool
		producto string
	}{{deGrupo, true, "Gaseosa Cola 1,5 L"}, {sola, false, "Yerba"}} {
		for donde, a := range map[string]*apagadaHTTP{"oferta": c.oferta(caso.id).Apagada, "aviso": avisos[caso.id]} {
			if a == nil || a.Grupo != caso.grupo || a.ProductoNombre == nil || *a.ProductoNombre != caso.producto {
				t.Errorf("oferta %d, %s: %+v; quiero grupo %v y %q", caso.id, donde, a, caso.grupo, caso.producto)
			}
		}
	}
}

// RN-25 RF-57 CP-150: una oferta apagada no se difunde: ni en una pieza ni marcándola «publicada».
func TestOfertaBajoCosto_NoSePublica(t *testing.T) {
	c := arrancarOfertas(t)
	yerba, id := c.ofertaPrecio("Yerba", "7795200000011", nil) // costo $1.000, oferta a $1.800
	c.comprar("sube", c.proveedor(), costoDe{yerba, 190_000})
	if o := c.oferta(id); o.Apagada == nil {
		t.Fatalf("oferta = %+v; quiero apagada", o)
	}
	s, b := c.post("/api/ofertas/publicacion", map[string]any{"oferta_ids": []int64{id}})
	quiereCodigo(t, s, b, http.StatusConflict, "oferta_no_publicable")
	s, b = c.post(fmt.Sprintf("/api/ofertas/%d/publicada", id), nil)
	quiereCodigo(t, s, b, http.StatusConflict, "oferta_no_publicable")
	s, p, b := c.publicacion(id)
	if s == http.StatusOK && p.PublicadaEn != nil {
		t.Errorf("quedó marcada como publicada: %s", b)
	}
}
