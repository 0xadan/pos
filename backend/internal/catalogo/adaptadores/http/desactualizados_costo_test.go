// RF-45 RN-24 (T-NUE-10): cuánto subió el costo desde el último cambio de precio.
package http_test

import (
	"fmt"
	"testing"
	"time"
)

// RF-45: sin compras, null; con una compra posterior al precio, la suba; anulada la compra, vuelve a null.
func TestHTTP_Desactualizados_CostoVariacion_RF45(t *testing.T) {
	a := nuevaAPI(t, true)
	a.svc.FijarDiasPrecioDesactualizado(func() int { return 30 })
	prov := a.altaProveedor("Sur", nil)
	p := a.altaProducto("Arroz", prov, 10_000)
	variacion := func() any {
		t.Helper()
		l := a.pedir("GET", rutaDesact(""), nil).quiere(t, 200).objeto(t)["productos"].([]any)
		if len(l) != 1 {
			t.Fatalf("productos = %v", l)
		}
		v, ok := l[0].(map[string]any)["costo_variacion_pb"]
		if !ok {
			t.Fatalf("falta costo_variacion_pb: %v", l[0])
		}
		return v
	}
	a.reloj.Avanzar(40 * 24 * time.Hour)
	if v := variacion(); v != nil {
		t.Errorf("sin compras = %v", v)
	}
	compra := a.compraConPago("c-1", prov, "0001-1", nil, lineaUnidad(p, 1000, 11_200)).quiere(t, 201).objeto(t)
	if v := variacion(); v == nil || num(t, map[string]any{"v": v}, "v") != 1200 {
		t.Errorf("con la compra = %v; quiero 1200", v)
	}
	a.reloj.Avanzar(time.Hour)
	a.compraConPago("c-2", prov, "0001-2", nil, lineaUnidad(p, 1000, 12_000)).quiere(t, 201)
	if v := variacion(); v == nil || num(t, map[string]any{"v": v}, "v") != 2000 {
		t.Errorf("dos compras = %v; quiero 2000 contra el costo del precio", v)
	}
	a.pedir("POST", fmt.Sprintf("/api/compras/%d/anular", id(t, compra)), nil).quiere(t, 200)
	if v := variacion(); v == nil || num(t, map[string]any{"v": v}, "v") != 2000 {
		t.Errorf("anulada la primera = %v; quiero 2000", v)
	}
}
