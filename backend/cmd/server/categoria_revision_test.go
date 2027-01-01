// T-NUE-159 F4: pruebas que faltaban según 04-revision.md (P1 a P7). RF-14, RN-06, RN-31, CP-134, CP-135.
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

// comisionQueRigeDesdeAyer deja una comisión de QR del 25 % ya vigente sin avisar a nadie, como una cargada con fecha
// futura que empezó a regir. La revisión periódica corre cada minuto: la prueba termina antes.
func comisionQueRigeDesdeAyer(c cajaOfertas) {
	c.t.Helper()
	cuenta := c.cuentaDeCobro()
	ayer := db.Fecha(time.Now().Add(-24 * time.Hour))
	ejecutar(c.t, c.dir, `INSERT INTO comision_cobro (cuenta_cobro_id, medio, cuotas, comision_pb, vigente_desde, usuario_id, created_at)
		SELECT ?, 'QR', NULL, 2500, ?, MIN(id), ? FROM usuario`, cuenta, ayer, ayer)
}

// vencer deja la oferta ACTIVA con la vigencia ya terminada.
func (c cajaOfertas) vencer(id int64) {
	c.t.Helper()
	ejecutar(c.t, c.dir, "UPDATE oferta SET vigencia_desde = ?, vigencia_hasta = ? WHERE id = ?",
		db.Fecha(time.Now().Add(-48*time.Hour)), db.Fecha(time.Now().Add(-24*time.Hour)), id)
	if o := c.leerCat(id); o.Estado != "ACTIVA" || o.Vigente {
		c.t.Fatalf("la oferta quedó %s, vigente %v; quiero ACTIVA y vencida", o.Estado, o.Vigente)
	}
}

// RN-31 (P1): A deja de cumplir por una comisión que empezó a regir y todavía no se anotó la salida: la caja no descuenta.
func TestCategoriaRev_ComisionQueEmpiezaARegir_LaCajaNoDescuenta_RN31(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	comisionQueRigeDesdeAyer(c)

	v := c.leer(catCodA, 1)
	exigirCat(t, "A con la comisión vigente", v, 100_000, 0)
	if it := lineaDe(t, v, "Manteca A", false); it.Importe != 100_000 || it.OfertaID != nil {
		t.Errorf("línea de A = %+v; quiero $1.000 sin oferta", it)
	}
	for _, it := range v.Items {
		if it.Tipo == "AJUSTE" {
			t.Errorf("hay un AJUSTE: %+v", it)
		}
	}
	// E sigue cumpliendo: la oferta está viva.
	exigirCat(t, "E", c.leer(catCodE, 1), 190_000, -10_000)
	if n := c.filasDeParticipante(l.ofertaID, l.a); n != 1 {
		t.Errorf("filas de A = %d; quiero solo la de entrada (la caja no depende de la salida anotada)", n)
	}
}

// RN-31 CP-135 (P2): la evaluación de una oferta activa se calcula sin el que volvió a cumplir y no fue aceptado.
func TestCategoriaRev_EvaluacionSinElNoAceptado_RN31(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	prov := c.proveedor()
	c.comprar("sube", prov, costoDe{l.a, 85_000})
	c.comprar("baja", prov, costoDe{l.a, 70_000})
	if f := c.participantesDe(l.ofertaID).de(l.a); f == nil || f.Situacion != "VUELVE_A_CUMPLIR" {
		t.Fatalf("A = %+v; quiero VUELVE_A_CUMPLIR", f)
	}

	s, b := c.get(fmt.Sprintf("/api/ofertas/%d", l.ofertaID))
	var o struct {
		Evaluacion struct {
			Oferta int64 `json:"precio_oferta_centavos"`
			Costo  int64 `json:"costo_total_centavos"`
			Margen int64 `json:"margen_centavos"`
		} `json:"evaluacion"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &o) != nil {
		t.Fatalf("GET oferta = %d %s", s, b)
	}
	// Solo E: $900 sobre costo $500. Con A contada sería costo $700 y margen $200.
	if e := o.Evaluacion; e.Oferta != 90_000 || e.Costo != 50_000 || e.Margen != 40_000 {
		t.Errorf("evaluación = %+v; quiero 90000, 50000 y 40000", e)
	}
}

// RF-14 RN-31 (P3): editar el porcentaje o el margen hasta dejar la oferta sin ninguno responde 409 y no guarda nada.
func TestCategoriaRev_EditarHastaVaciar_409_RN31(t *testing.T) {
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Lácteos")
	a := c.alta(cat, "Manteca A", "NORMAL", 100_000, 70_000, catCodA, 0)
	c.alta(cat, "Yogur E", "NORMAL", 100_000, 50_000, catCodE, 0)
	vig := map[string]any{
		"vigencia_desde": time.Now().UTC().Add(-24 * time.Hour).Format(formatoFecha),
		"vigencia_hasta": time.Now().UTC().Add(10 * 24 * time.Hour).Format(formatoFecha),
	}
	id := c.crearCat(catTit, cat, 1000, vig)

	for nombre, caso := range map[string]struct{ pb, margen int64 }{
		"porcentaje": {6000, 1000}, // $400, bajo los dos costos
		"margen":     {1000, 9000}, // quedan 28,57 % y 80 %
	} {
		extra := map[string]any{"vigencia_desde": vig["vigencia_desde"], "vigencia_hasta": vig["vigencia_hasta"],
			"margen_minimo_pb": caso.margen}
		s, b := c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", id), cuerpoCat("Vaciada", cat, caso.pb, extra), c.origin)
		if s != http.StatusConflict {
			t.Errorf("%s: editar = %d %s; quiero 409", nombre, s, b)
			continue
		}
		errorHTTP(t, b, "sin_participantes", "Ningún producto de Lácteos llega a tu margen con ese descuento.")
		o := c.leerCat(id)
		if o.DescuentoPB == nil || *o.DescuentoPB != 1000 || o.Participantes == nil || o.Participantes.Participan != 2 {
			t.Errorf("%s: tras el 409 = %+v", nombre, o)
		}
		if n := c.filasDeParticipante(id, a); n != 1 {
			t.Errorf("%s: filas de A = %d; quiero 1", nombre, n)
		}
	}
}

// RN-31 (P4): una oferta vencida, todavía ACTIVA, no anota salidas al cambiar el costo.
func TestCategoriaRev_VencidaNoAnotaSalidas_RN31(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	prov := c.proveedor()
	c.vencer(l.ofertaID)
	c.comprar("sube", prov, costoDe{l.a, 85_000})
	if n := c.filasDeParticipante(l.ofertaID, l.a); n != 1 {
		t.Errorf("filas de A = %d; quiero 1: la oferta ya venció", n)
	}
}

// RN-31 (P4): «Sumarlo» en una oferta vencida, todavía ACTIVA, se rechaza sin anotar nada.
func TestCategoriaRev_VencidaNoSuma_RN31(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	nuevo := c.alta(l.cat, "Queso crema", "NORMAL", 100_000, 50_000, catCodB, 0)
	c.vencer(l.ofertaID)
	s, b := c.aceptar(l.ofertaID, nuevo)
	if s != http.StatusConflict {
		t.Errorf("sumarlo a una vencida = %d %s; quiero 409", s, b)
	} else {
		errorHTTP(t, b, "transicion_invalida", catSinVigor)
	}
	if n := c.filasDeParticipante(l.ofertaID, nuevo); n != 0 {
		t.Errorf("filas del nuevo = %d; quiero 0", n)
	}
}

// RN-31 (P5): editar una oferta con ventas también anota la salida del que dejó de cumplir.
func TestCategoriaRev_EditarConVentasAnotaSalida_RN31(t *testing.T) {
	c := arrancarOfertas(t)
	cat := c.categoriaNueva("Lácteos")
	a := c.alta(cat, "Manteca A", "NORMAL", 100_000, 70_000, catCodA, 0)
	c.alta(cat, "Yogur E", "NORMAL", 100_000, 50_000, catCodE, 0)
	vig := map[string]any{
		"vigencia_desde": time.Now().UTC().Add(-24 * time.Hour).Format(formatoFecha),
		"vigencia_hasta": time.Now().UTC().Add(10 * 24 * time.Hour).Format(formatoFecha),
	}
	id := c.crearCat(catTit, cat, 1000, vig)
	c.leer(catCodA, 1)
	c.cobrarEfectivo(90_000)
	comisionQueRigeDesdeAyer(c)
	if n := c.filasDeParticipante(id, a); n != 1 {
		t.Fatalf("filas de A antes de editar = %d; quiero 1", n)
	}

	s, b := c.pedir("PUT", fmt.Sprintf("/api/ofertas/%d", id), cuerpoCat("Lácteos en oferta", cat, 1000, vig), c.origin)
	if s != http.StatusOK {
		t.Fatalf("editar el título = %d %s", s, b)
	}
	c.exigirSalio(id, a, "NO_CUBRE_COMISION", 0)
	if n := c.filasDeParticipante(id, a); n != 2 {
		t.Errorf("filas de A = %d; quiero 2", n)
	}
}

// RN-06 RN-31 (P6): en el consultor, la etiqueta con importe de un producto en una categoría en oferta dice 120 g (al
// precio normal), no 133 g.
func TestCategoriaRev_ConsultorEtiquetaConImporte_RN06(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	queso := c.alta(l.cat, "Queso", "PESABLE", 1_000_000, 500_000, "", 101)
	if s, b := c.aceptar(l.ofertaID, queso); s != http.StatusOK {
		t.Fatalf("sumar el queso = %d %s", s, b)
	}
	s, b := c.get("/api/caja/consultor/" + etiquetaJamon1200 + "?origen=lector")
	var r struct {
		Producto struct {
			Gramos *int64 `json:"gramos_etiqueta_milesimas"`
		} `json:"producto"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Producto.Gramos == nil {
		t.Fatalf("consultor = %d %s", s, b)
	}
	// $1.200 impresos a $10.000/kg.
	if *r.Producto.Gramos != 120 {
		t.Errorf("gramos de la etiqueta = %d; quiero 120", *r.Producto.Gramos)
	}
}

// RN-31 CP-135 (P7): un hasta_id mayor que la última salida no tapa las que vengan después.
func TestCategoriaRev_VistasConNumeroInventado_RN31(t *testing.T) {
	l := armarLacteos(t)
	c := l.c
	prov := c.proveedor()
	c.comprar("sube-a", prov, costoDe{l.a, 85_000})
	s, b := c.post(fmt.Sprintf("/api/ofertas/%d/salidas/vistas", l.ofertaID), map[string]any{"hasta_id": 1_000_000_000})
	if s != http.StatusNoContent {
		t.Fatalf("vistas = %d %s", s, b)
	}
	if x := c.salidas(); len(x) != 0 {
		t.Fatalf("salidas tras verlas = %+v", x)
	}
	c.comprar("sube-e", prov, costoDe{l.e, 85_000})
	x := c.salidas()
	if len(x) != 1 || x[0].OfertaID != l.ofertaID || !slices.Equal(x[0].Productos, []string{"Yogur E"}) {
		t.Errorf("salidas = %+v; quiero solo Yogur E", x)
	}
}
