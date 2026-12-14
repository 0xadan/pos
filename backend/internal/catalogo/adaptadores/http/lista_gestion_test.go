// T-DIS-06 (decisión 1): la lista de Productos de gestión trae el código principal de cada producto y hay un total
// con los mismos filtros para el contador de la barra lateral. RF-12, RF-13.
package http_test

import (
	"fmt"
	"testing"
)

func codigoPrincipal(t *testing.T, l []map[string]any, id_ int64) any {
	t.Helper()
	for _, p := range l {
		if id(t, p) == id_ {
			v, ok := p["codigo_principal"]
			if !ok {
				t.Fatalf("el producto %d no trae codigo_principal: %v", id_, p)
			}
			return v
		}
	}
	t.Fatalf("el producto %d no está en la lista", id_)
	return nil
}

// RF-12: codigo_principal es el primer código de unidad (por código); si solo hay packs, el primer pack; sin códigos, null.
func TestAPI_ListaCodigoPrincipal(t *testing.T) {
	a := nuevaAPI(t, true)
	j := id(t, a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t))
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("5001")).quiere(t, 201).objeto(t))
	p := id(t, a.pedir("POST", "/api/productos", a.yerba("5002")).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", y), codigo("17790387000010", 6, 2_500_000)).quiere(t, 201)
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", y), codigo("7790387000099", 1, nil)).quiere(t, 201)
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", y), codigo("7790387000013", 1, nil)).quiere(t, 201)
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", p), codigo("27790387000017", 12, nil)).quiere(t, 201)
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", p), codigo("17790387000027", 6, nil)).quiere(t, 201)

	l := a.pedir("GET", "/api/productos", nil).quiere(t, 200).lista(t)
	casos := []struct {
		nombre string
		id     int64
		quiero any
	}{
		{"unidad antes que pack, el menor código", y, "7790387000013"},
		{"solo packs: el menor código", p, "17790387000027"},
		{"pesable sin códigos", j, nil},
	}
	for _, c := range casos {
		if got := codigoPrincipal(t, l, c.id); got != c.quiero {
			t.Errorf("%s: codigo_principal = %v; quiero %v", c.nombre, got, c.quiero)
		}
	}
	for _, g := range a.pedir("GET", "/api/productos?tipo=PRECIO_LIBRE", nil).quiere(t, 200).lista(t) {
		if v, ok := g["codigo_principal"]; !ok || v != nil {
			t.Errorf("genérico %v: codigo_principal = %v; quiero null", g["nombre"], v)
		}
	}
	// Con paginación también viene.
	pag := a.pedir("GET", fmt.Sprintf("/api/productos?limite=1&desde_id=%d", j), nil).quiere(t, 200).lista(t)
	if len(pag) != 1 || codigoPrincipal(t, pag, y) != "7790387000013" {
		t.Errorf("página después del jamón = %v", pag)
	}
}

// Contador de la barra lateral: GET /api/productos/total cuenta con los mismos filtros que la lista, sin límite.
func TestAPI_TotalProductos(t *testing.T) {
	a := nuevaAPI(t, true)
	total := func(q string) int64 {
		t.Helper()
		ruta := "/api/productos/total"
		if q != "" {
			ruta += "?" + q
		}
		o := a.pedir("GET", ruta, nil).quiere(t, 200).objeto(t)
		return num(t, o, "total")
	}
	if n := total(""); n != 6 {
		t.Fatalf("total inicial = %d; quiero los 6 genéricos", n)
	}
	a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201)
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("5001")).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", y), codigo("7790387000013", 1, nil)).quiere(t, 201)

	casos := map[string]int64{
		"":                            8,
		"tipo=PESABLE":                1,
		"tipo=NORMAL":                 1,
		"tipo=PRECIO_LIBRE":           6,
		"texto=7790387000013":         1,
		"texto=playadito":             1,
		"limite=1":                    8, // el límite y desde_id no cuentan para el total
		fmt.Sprintf("desde_id=%d", y): 8,
	}
	for q, quiero := range casos {
		if n := total(q); n != quiero {
			t.Errorf("total?%s = %d; quiero %d", q, n, quiero)
		}
	}
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", y), nil)
	if n := total(""); n != 7 {
		t.Errorf("sin bajas = %d; quiero 7", n)
	}
	if n := total("incluir_bajas=true"); n != 8 {
		t.Errorf("con bajas = %d; quiero 8", n)
	}
	for _, malo := range []string{"tipo=OTRO", "categoria_id=abc", "incluir_bajas=quizas", "rubro_id=x"} {
		a.pedir("GET", "/api/productos/total?"+malo, nil).quiereError(t, 400, "datos_invalidos")
	}
}
