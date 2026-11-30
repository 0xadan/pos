// API de productos (plan T-PC1-05 a, "API"): ABM con PUT completo, baja y
// reactivar por POST, filtros y paginación, historial (RF-37, origen MANUAL
// por HTTP), errores 400/404/409 y resoluciones 1, 7 y 8. Precondiciones de
// HU-02 (PLU 101 Jamón cocido $12.000/kg → $13.000) y HU-06 (historial),
// RF-59 (genéricos). Criterio Acepta de T-PC1-05. T-PC1-05 (a).
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Acepta + HU-02 + HU-06 + RF-37: alta del Jamón cocido, cambio a $13.000/kg
// y el historial con una fila MANUAL. Es la prueba manual del plan.
func TestAPI_ProductoPrecioEHistorial_RF37(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.pedir("POST", "/api/productos", a.jamon()).quiere(t, http.StatusCreated).objeto(t)
	pid := id(t, p)
	if p["nombre"] != "Jamón cocido" || p["tipo"] != "PESABLE" || num(t, p, "plu") != 101 ||
		num(t, p, "precio_kg_centavos") != 1_200_000 || p["precio_venta_centavos"] != nil ||
		p["activo"] != true || p["costo_real"] != false || num(t, p, "costo_centavos") != 0 {
		t.Errorf("alta = %v", p)
	}
	for _, f := range []string{"precio_actualizado_en", "created_at", "updated_at"} {
		if p[f] != "2026-11-30T12:00:00.000Z" && p[f] != "2026-11-30T12:00:00Z" {
			t.Errorf("%s = %v; quiero la hora del alta en UTC (RFC 3339)", f, p[f])
		}
	}
	if p["deleted_at"] != nil {
		t.Errorf("deleted_at = %v; quiero null", p["deleted_at"])
	}
	if h := a.pedir("GET", fmt.Sprintf("/api/productos/%d/historial", pid), nil).quiere(t, 200).lista(t); len(h) != 0 {
		t.Errorf("historial del alta = %v; quiero vacío (criterio 8)", h)
	}

	a.reloj.Avanzar(time.Minute)
	c := cuerpoDe(p)
	c["precio_kg_centavos"] = 1_300_000
	m := a.pedir("PUT", fmt.Sprintf("/api/productos/%d", pid), c).quiere(t, 200).objeto(t)
	if num(t, m, "precio_kg_centavos") != 1_300_000 {
		t.Errorf("PUT = %v", m)
	}
	g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", pid), nil).quiere(t, 200).objeto(t)
	if num(t, g, "precio_kg_centavos") != 1_300_000 {
		t.Errorf("GET después del PUT = %v", g)
	}

	h := a.pedir("GET", fmt.Sprintf("/api/productos/%d/historial", pid), nil).quiere(t, 200).lista(t)
	if len(h) != 1 {
		t.Fatalf("historial = %v; quiero 1 fila", h)
	}
	f := h[0]
	if f["campo"] != "PRECIO_KG" || f["origen"] != "MANUAL" || num(t, f, "valor_anterior_centavos") != 1_200_000 ||
		num(t, f, "valor_nuevo_centavos") != 1_300_000 || num(t, f, "producto_id") != pid || num(t, f, "usuario_id") != a.dueno {
		t.Errorf("historial = %v; quiero PRECIO_KG 1200000→1300000 MANUAL del Dueño", f)
	}
	if _, ok := f["fecha_hora"].(string); !ok {
		t.Errorf("fecha_hora = %v", f["fecha_hora"])
	}

	var n int
	_ = a.base.Lector().QueryRowContext(t.Context(),
		"SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_CAMBIADO' AND entidad_id = ?", pid).Scan(&n)
	if n != 1 {
		t.Errorf("auditorías PRECIO_CAMBIADO = %d; quiero 1 (RN-21)", n)
	}
}

// RF-37: por HTTP el origen es siempre MANUAL; un campo "origen" se rechaza.
func TestAPI_OrigenSiempreManual(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t)
	c := cuerpoDe(p)
	c["precio_venta_centavos"] = 480000
	c["origen"] = "IMPORTACION"
	a.pedir("PUT", fmt.Sprintf("/api/productos/%d", id(t, p)), c).quiereError(t, 400, "datos_invalidos")
	delete(c, "origen")
	a.pedir("PUT", fmt.Sprintf("/api/productos/%d", id(t, p)), c).quiere(t, 200)
	h := a.pedir("GET", fmt.Sprintf("/api/productos/%d/historial", id(t, p)), nil).quiere(t, 200).lista(t)
	if len(h) != 1 || h[0]["origen"] != "MANUAL" {
		t.Errorf("historial = %v; quiero una fila MANUAL", h)
	}
}

// Resolución 7: PUT completo; si falta un campo, 400 (los opcionales van null).
// RNF-12: importes enteros, nunca decimales.
func TestAPI_PUTCompleto_Resolucion7(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t)
	ruta := fmt.Sprintf("/api/productos/%d", id(t, p))
	for campo := range producto(nil) {
		t.Run("sin "+campo, func(t *testing.T) {
			c := cuerpoDe(p)
			delete(c, campo)
			a.pedir("PUT", ruta, c).quiereError(t, 400, "datos_invalidos")
		})
	}
	c := cuerpoDe(p)
	a.pedir("PUT", ruta, strings.Replace(mustJSON(t, c), `"precio_venta_centavos":450000`, `"precio_venta_centavos":4500.5`, 1)).
		quiereError(t, 400, "datos_invalidos")
	a.pedir("PUT", ruta, `{"nombre":`).quiereError(t, 400, "datos_invalidos")
	// El producto no cambió.
	g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t)
	if num(t, g, "precio_venta_centavos") != 450000 || g["marca"] != "Playadito" {
		t.Errorf("un PUT rechazado cambió el producto: %v", g)
	}
	// Mandar null explícito en un opcional sí vale (borra la marca).
	c["marca"] = nil
	if m := a.pedir("PUT", ruta, c).quiere(t, 200).objeto(t); m["marca"] != nil && m["marca"] != "" {
		t.Errorf("marca = %v; quiero null", m["marca"])
	}
}

// Plan "API": 404 no_existe, 400 datos_invalidos y 409 de unicidad.
func TestAPI_Errores(t *testing.T) {
	a := nuevaAPI(t, true)
	a.pedir("GET", "/api/productos/99999", nil).quiereError(t, 404, "no_existe")
	a.pedir("GET", "/api/productos/99999/historial", nil).quiereError(t, 404, "no_existe")
	a.pedir("PUT", "/api/productos/99999", a.yerba("7790387000013")).quiereError(t, 404, "no_existe")
	a.pedir("POST", "/api/productos/99999/baja", nil).quiereError(t, 404, "no_existe")
	a.pedir("POST", "/api/productos/99999/reactivar", nil).quiereError(t, 404, "no_existe")
	if r := a.pedir("GET", "/api/productos/abc", nil); r.codigo != 400 && r.codigo != 404 {
		t.Errorf("GET /api/productos/abc = %d; quiero 400 o 404", r.codigo)
	}

	a.pedir("POST", "/api/productos", a.yerba("05")).quiereError(t, 400, "datos_invalidos") // RN-20
	sinPrecio := a.yerba("7790387000013")
	sinPrecio["precio_venta_centavos"] = nil
	a.pedir("POST", "/api/productos", sinPrecio).quiereError(t, 400, "datos_invalidos")
	conExtra := a.yerba("7790387000013")
	conExtra["stock_milesimas"] = 1000
	a.pedir("POST", "/api/productos", conExtra).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/productos", `{"nombre":"`+strings.Repeat("a", 70_000)+`"}`).quiereError(t, 400, "datos_invalidos")

	a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201)
	a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiereError(t, 409, "referencia_repetida")
	a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201)
	a.pedir("POST", "/api/productos", a.jamon()).quiereError(t, 409, "plu_repetido")
	pan := producto(map[string]any{"nombre": "Pan casero", "categoria_id": a.categoria("Panadería", "Panadería"),
		"tipo": "PRECIO_LIBRE", "codigo_generico": "02", "margen_estimado_pb": 3000})
	a.pedir("POST", "/api/productos", pan).quiereError(t, 409, "codigo_generico_repetido")
}

// Criterio 11: baja y reactivar por POST; reactivar con choque da 409.
func TestAPI_BajaYReactivar(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t)
	ruta := fmt.Sprintf("/api/productos/%d", id(t, p))
	if r := a.pedir("POST", ruta+"/baja", nil); r.codigo != 200 && r.codigo != 204 {
		t.Fatalf("baja = %d %s", r.codigo, r.cuerpo)
	}
	g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t)
	if g["activo"] != false || g["deleted_at"] == nil {
		t.Errorf("después de la baja: %v", g)
	}
	otra := a.yerba("7790387000013")
	otra["nombre"] = "Yerba Taragüi 1 kg"
	o := a.pedir("POST", "/api/productos", otra).quiere(t, 201).objeto(t)
	a.pedir("POST", ruta+"/reactivar", nil).quiereError(t, 409, "referencia_repetida")
	if r := a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", id(t, o)), nil); r.codigo != 200 && r.codigo != 204 {
		t.Fatalf("baja = %d", r.codigo)
	}
	if r := a.pedir("POST", ruta+"/reactivar", nil); r.codigo != 200 && r.codigo != 204 {
		t.Fatalf("reactivar = %d %s", r.codigo, r.cuerpo)
	}
	if g := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t); g["activo"] != true || g["deleted_at"] != nil {
		t.Errorf("después de reactivar: %v", g)
	}
	if r := a.pedir("DELETE", ruta, nil); r.codigo != http.StatusMethodNotAllowed {
		t.Errorf("DELETE de un producto = %d; quiero 405 (la baja es lógica)", r.codigo)
	}
}

// Plan "API": filtros tipo, categoria_id, incluir_bajas y paginación con
// desde_id y limite ≤ 500 (resolución 8), en orden de id.
func TestAPI_ListaFiltrosYPaginacion(t *testing.T) {
	a := nuevaAPI(t, true)
	todos := a.pedir("GET", "/api/productos", nil).quiere(t, 200).lista(t)
	if len(todos) != 6 {
		t.Fatalf("lista inicial = %d productos; quiero los 6 genéricos", len(todos))
	}
	j := a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t)
	y := a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t)

	pes := a.pedir("GET", "/api/productos?tipo=PESABLE", nil).quiere(t, 200).lista(t)
	if len(pes) != 1 || id(t, pes[0]) != id(t, j) {
		t.Errorf("tipo=PESABLE = %v", pes)
	}
	libres := a.pedir("GET", "/api/productos?tipo=PRECIO_LIBRE", nil).quiere(t, 200).lista(t)
	if len(libres) != 6 {
		t.Errorf("tipo=PRECIO_LIBRE = %d; quiero 6", len(libres))
	}
	gen := a.pedir("GET", fmt.Sprintf("/api/productos?categoria_id=%d", a.categoria("Almacén", "General")), nil).quiere(t, 200).lista(t)
	if len(gen) != 1 || id(t, gen[0]) != id(t, y) {
		t.Errorf("categoria_id=General = %v", gen)
	}

	// Paginación en orden de id.
	p1 := a.pedir("GET", "/api/productos?limite=3", nil).quiere(t, 200).lista(t)
	if len(p1) != 3 {
		t.Fatalf("limite=3 = %d", len(p1))
	}
	ultimo := id(t, p1[2])
	p2 := a.pedir("GET", fmt.Sprintf("/api/productos?limite=3&desde_id=%d", ultimo), nil).quiere(t, 200).lista(t)
	p3 := a.pedir("GET", fmt.Sprintf("/api/productos?limite=3&desde_id=%d", id(t, p2[len(p2)-1])), nil).quiere(t, 200).lista(t)
	var ids []int64
	for _, l := range [][]map[string]any{p1, p2, p3} {
		for _, p := range l {
			ids = append(ids, id(t, p))
		}
	}
	if len(ids) != 8 {
		t.Errorf("tres páginas de 3 = %d productos; quiero 8", len(ids))
	}
	for i := 1; i < len(ids); i++ {
		if ids[i] <= ids[i-1] {
			t.Errorf("ids fuera de orden o repetidos: %v", ids)
			break
		}
	}
	a.pedir("GET", "/api/productos?limite=500", nil).quiere(t, 200)

	// Bajas.
	if r := a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", id(t, y)), nil); r.codigo != 200 && r.codigo != 204 {
		t.Fatal(r.codigo)
	}
	if l := a.pedir("GET", "/api/productos", nil).quiere(t, 200).lista(t); len(l) != 7 {
		t.Errorf("sin bajas = %d; quiero 7", len(l))
	}
	if l := a.pedir("GET", "/api/productos?incluir_bajas=true", nil).quiere(t, 200).lista(t); len(l) != 8 {
		t.Errorf("incluir_bajas=true = %d; quiero 8", len(l))
	}

	for _, malo := range []string{"limite=501", "limite=-1", "limite=abc", "desde_id=abc",
		"tipo=OTRO", "categoria_id=abc", "incluir_bajas=quizas"} {
		a.pedir("GET", "/api/productos?"+malo, nil).quiereError(t, 400, "datos_invalidos")
	}
}

// Resolución 1: sin usuario Dueño, un cambio de precio da 409 falta_dueno
// con «Primero configurá el PIN del Dueño».
func TestAPI_FaltaDueno_Resolucion1(t *testing.T) {
	a := nuevaAPI(t, false)
	p := a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t)
	c := cuerpoDe(p)
	c["precio_venta_centavos"] = 480000
	r := a.pedir("PUT", fmt.Sprintf("/api/productos/%d", id(t, p)), c)
	r.quiereError(t, 409, "falta_dueno")
	if !strings.Contains(string(r.cuerpo), "Primero configurá el PIN del Dueño") {
		t.Errorf("mensaje = %s", r.cuerpo)
	}
}

// Resolución 1 y revisión (a) hallazgo 1: con el Dueño sin PIN (primer
// arranque real) también da 409 falta_dueno.
func TestAPI_DuenoSinPIN_Resolucion1(t *testing.T) {
	a := armarAPI(t, true)
	p := a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t)
	c := cuerpoDe(p)
	c["precio_venta_centavos"] = 480000
	a.pedir("PUT", fmt.Sprintf("/api/productos/%d", id(t, p)), c).quiereError(t, 409, "falta_dueno")
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
