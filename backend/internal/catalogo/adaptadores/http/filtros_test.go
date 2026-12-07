// GET /api/productos con texto, rubro_id, marca y proveedor_id, y
// GET /api/productos/{id}/codigos (plan T-PC1-20, "API"). RF-12, RF-13.
package http_test

import (
	"fmt"
	"net/url"
	"testing"
)

func idsDe(t *testing.T, l []map[string]any) []int64 {
	t.Helper()
	out := []int64{}
	for _, p := range l {
		out = append(out, id(t, p))
	}
	return out
}

func (a *api) rubroID(nombre string) int64 {
	a.t.Helper()
	for _, r := range a.pedir("GET", "/api/rubros", nil).quiere(a.t, 200).lista(a.t) {
		if r["nombre"] == nombre {
			return id(a.t, r)
		}
	}
	a.t.Fatalf("no está el rubro %s", nombre)
	return 0
}

// RF-13: filtros nuevos combinables en Y; valores inválidos → 400.
func TestAPI_ListaFiltrosNuevos_RF13(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := id(t, a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": "Distribuidora Sur"})).quiere(t, 201).objeto(t))
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("5001")).quiere(t, 201).objeto(t))
	g := a.yerba("6002")
	g["nombre"], g["marca"], g["proveedor_id"] = "Galletitas de agua", "Terrabusi", prov
	gal := id(t, a.pedir("POST", "/api/productos", g).quiere(t, 201).objeto(t))

	casos := map[string][]int64{
		"texto=" + url.QueryEscape("PLAYADITO 1"):                                {y},
		"marca=" + url.QueryEscape(" terrabusi "):                                {gal},
		fmt.Sprintf("proveedor_id=%d", prov):                                     {gal},
		fmt.Sprintf("rubro_id=%d&marca=playadito", a.rubroID("Almacén")):         {y},
		fmt.Sprintf("rubro_id=%d&marca=playadito", a.rubroID("Fiambrería")):      {},
		fmt.Sprintf("rubro_id=%d&tipo=NORMAL&texto=galle", a.rubroID("Almacén")): {gal},
	}
	for q, quiero := range casos {
		got := idsDe(t, a.pedir("GET", "/api/productos?"+q, nil).quiere(t, 200).lista(t))
		if fmt.Sprint(got) != fmt.Sprint(quiero) {
			t.Errorf("?%s = %v; quiero %v", q, got, quiero)
		}
	}
	for _, malo := range []string{"rubro_id=abc", "proveedor_id=x"} {
		a.pedir("GET", "/api/productos?"+malo, nil).quiereError(t, 400, "datos_invalidos")
	}
}

// RF-12: códigos del producto con su pack (mismo JSON que POST codigos); 404 si no existe.
func TestAPI_CodigosDeProducto_RF12(t *testing.T) {
	a := nuevaAPI(t, true)
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(t, 201).objeto(t))
	ruta := fmt.Sprintf("/api/productos/%d/codigos", y)
	if l := a.pedir("GET", ruta, nil).quiere(t, 200).lista(t); len(l) != 0 {
		t.Errorf("sin códigos = %v; quiero []", l)
	}
	a.pedir("POST", ruta, codigo("7790387000013", 1, nil)).quiere(t, 201)
	a.pedir("POST", ruta, codigo("17790387000010", 6, 2_500_000)).quiere(t, 201)

	l := a.pedir("GET", ruta, nil).quiere(t, 200).lista(t)
	if len(l) != 2 {
		t.Fatalf("códigos = %v; quiero 2", l)
	}
	p := l[0]
	if p["codigo"] != "17790387000010" || num(t, p, "producto_id") != y || num(t, p, "unidades_por_pack") != 6 ||
		num(t, p, "precio_pack_centavos") != 2_500_000 || p["created_at"] == nil || p["updated_at"] == nil {
		t.Errorf("pack = %v", p)
	}
	if l[1]["codigo"] != "7790387000013" || l[1]["precio_pack_centavos"] != nil {
		t.Errorf("unidad = %v", l[1])
	}
	a.pedir("GET", "/api/productos/9999/codigos", nil).quiereError(t, 404, "no_existe")
	a.pedir("GET", "/api/productos/abc/codigos", nil).quiereError(t, 400, "datos_invalidos")
}
