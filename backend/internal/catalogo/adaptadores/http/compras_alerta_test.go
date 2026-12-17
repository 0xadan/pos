// RF-72 RF-41 HU-20 @PC-5 T-PC5-09: alertas de costo en POST /api/compras y vista previa en
// POST /api/compras/revisar-costos (solo lectura).
package http_test

import (
	"net/http"
	"testing"
)

// apiConAlertas deja el umbral en 10 %, el múltiplo en $1 y una categoría con margen objetivo de 30 %,
// con una yerba de costo $1.000 y precio $4.500.
func apiConAlertas(t *testing.T) (a *api, prov, yerba int64) {
	t.Helper()
	a = nuevaAPI(t, true)
	a.svc.FijarAlertaCosto(1000)
	a.svc.FijarRedondeoPrecio(100)
	var rubro int64
	for _, r := range a.pedir("GET", "/api/rubros", nil).quiere(t, 200).lista(t) {
		if r["nombre"] == "Almacén" {
			rubro = id(t, r)
		}
	}
	cat := id(t, a.pedir("POST", "/api/categorias", map[string]any{
		"rubro_id": rubro, "nombre": "Con margen", "margen_objetivo_pb": 3000,
	}).quiere(t, http.StatusCreated).objeto(t))
	prov = id(t, a.pedir("POST", "/api/proveedores", sur()).quiere(t, 201).objeto(t))
	yerba = id(t, a.pedir("POST", "/api/productos", producto(map[string]any{
		"referencia": "7790387000013", "nombre": "Yerba Playadito 1 kg", "categoria_id": cat,
		"costo_centavos": 100000, "precio_venta_centavos": 450000,
	})).quiere(t, 201).objeto(t))
	return a, prov, yerba
}

// HU-20: «Subió 15 %» con el precio sugerido; la repetición de la clave trae la lista vacía.
func TestAPICompras_AlertasCosto(t *testing.T) {
	a, prov, yerba := apiConAlertas(t)
	cuerpo := compra("alerta-1", prov, nil, lineaUnidad(yerba, 1000, 115000))

	c := a.pedir("POST", "/api/compras", cuerpo).quiere(t, http.StatusCreated).objeto(t)
	if c["origen"] != "MANUAL" || c["archivo_path"] != nil {
		t.Errorf("compra = origen %v archivo %v", c["origen"], c["archivo_path"])
	}
	alertas, _ := c["alertas_costo"].([]any)
	if len(alertas) != 1 {
		t.Fatalf("alertas_costo = %v; quiero 1", c["alertas_costo"])
	}
	r := alertas[0].(map[string]any)
	if num(t, r, "producto_id") != yerba || num(t, r, "costo_anterior_centavos") != 100000 ||
		num(t, r, "costo_nuevo_centavos") != 115000 || num(t, r, "suba_pb") != 1500 || num(t, r, "variacion_pb") != 1500 || r["alerta_costo"] != true ||
		num(t, r, "precio_sugerido_centavos") != 149500 || num(t, r, "precio_vigente_centavos") != 450000 ||
		num(t, r, "margen_objetivo_pb") != 3000 || r["margen_bajo"] != false {
		t.Errorf("alerta = %v", r)
	}

	rep := a.pedir("POST", "/api/compras", cuerpo).quiere(t, http.StatusOK).objeto(t)
	if l, ok := rep["alertas_costo"].([]any); !ok || len(l) != 0 {
		t.Errorf("repetición: alertas_costo = %#v; quiero []", rep["alertas_costo"])
	}
}

// Una compra sin alertas devuelve [] (nunca null).
func TestAPICompras_SinAlertasEsListaVacia(t *testing.T) {
	a, prov, yerba := apiConAlertas(t)
	c := a.pedir("POST", "/api/compras", compra("alerta-2", prov, nil, lineaUnidad(yerba, 1000, 100000))).
		quiere(t, http.StatusCreated).objeto(t)
	if l, ok := c["alertas_costo"].([]any); !ok || len(l) != 0 {
		t.Errorf("alertas_costo = %#v; quiero []", c["alertas_costo"])
	}
}

// HU-20: la vista previa calcula igual y no escribe nada.
func TestAPICompras_RevisarCostos(t *testing.T) {
	a, _, yerba := apiConAlertas(t)
	historial := a.contar("SELECT count(*) FROM historial_precio")
	auditoria := a.contar("SELECT count(*) FROM log_auditoria")

	r := a.pedir("POST", "/api/compras/revisar-costos", map[string]any{"lineas": []map[string]any{
		{"producto_id": yerba, "costo_unitario_centavos": 115000},
	}}).quiere(t, 200).objeto(t)
	if num(t, r, "umbral_pb") != 1000 || num(t, r, "multiplo_centavos") != 100 {
		t.Errorf("respuesta = %v", r)
	}
	revs, _ := r["revisiones"].([]any)
	if len(revs) != 1 {
		t.Fatalf("revisiones = %v", r["revisiones"])
	}
	rv := revs[0].(map[string]any)
	if num(t, rv, "producto_id") != yerba || num(t, rv, "suba_pb") != 1500 || num(t, rv, "variacion_pb") != 1500 || rv["alerta_costo"] != true ||
		num(t, rv, "precio_sugerido_centavos") != 149500 {
		t.Errorf("revisión = %v", rv)
	}
	if n := a.contar("SELECT count(*) FROM historial_precio"); n != historial {
		t.Errorf("historial %d → %d", historial, n)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria"); n != auditoria {
		t.Errorf("auditoría %d → %d", auditoria, n)
	}
	if n := a.contar("SELECT count(*) FROM producto WHERE id = ? AND costo_centavos = 100000", yerba); n != 1 {
		t.Error("la vista previa cambió el costo")
	}
}

// Errores de la vista previa.
func TestAPICompras_RevisarCostos_Errores(t *testing.T) {
	a, _, yerba := apiConAlertas(t)
	pedir := func(lineas ...map[string]any) respuesta {
		return a.pedir("POST", "/api/compras/revisar-costos", map[string]any{"lineas": lineas})
	}
	pedir(map[string]any{"producto_id": 99999, "costo_unitario_centavos": 1}).quiereError(t, 400, "datos_invalidos")
	pedir(map[string]any{"producto_id": yerba, "costo_unitario_centavos": -1}).quiereError(t, 400, "datos_invalidos")
	pedir().quiereError(t, 400, "datos_invalidos")
	muchas := make([]map[string]any, 201)
	for i := range muchas {
		muchas[i] = map[string]any{"producto_id": yerba, "costo_unitario_centavos": 1}
	}
	pedir(muchas...).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/compras/revisar-costos", `{"lineas": [], "otro": 1}`).quiereError(t, 400, "datos_invalidos")
}

// RF-72: una bajada trae variacion_pb negativa y suba_pb null.
func TestAPICompras_RevisarCostos_Bajada(t *testing.T) {
	a, _, yerba := apiConAlertas(t)
	r := a.pedir("POST", "/api/compras/revisar-costos", map[string]any{"lineas": []map[string]any{
		{"producto_id": yerba, "costo_unitario_centavos": 78000},
	}}).quiere(t, 200).objeto(t)
	revs, _ := r["revisiones"].([]any)
	if len(revs) != 1 {
		t.Fatalf("revisiones = %v", r["revisiones"])
	}
	rv := revs[0].(map[string]any)
	if num(t, rv, "variacion_pb") != -2200 || rv["suba_pb"] != nil {
		t.Errorf("revisión = %v; quiero variacion_pb -2200 y suba_pb null", rv)
	}
}
