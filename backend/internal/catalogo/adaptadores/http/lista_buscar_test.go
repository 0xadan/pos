// T-DIS-20: GET /api/productos y /api/productos/total aceptan ?buscar=, el texto del buscador de Gestión › Productos,
// que busca con el motor de la caja (RF-87) y se combina con los filtros de siempre, incluir_bajas, limite y desde_id.
package http_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func nombresDe(l []map[string]any) []string {
	out := []string{}
	for _, p := range l {
		out = append(out, p["nombre"].(string))
	}
	return out
}

// RF-87: «yrba» encuentra «Yerba» con filtros y dados de baja, con todas las columnas de la lista (fecha de precio,
// nota de vencimiento y código principal), paginado y contado.
func TestAPI_ListaBuscar_RF87(t *testing.T) {
	a := nuevaAPI(t, true)
	prov := id(t, a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": "Distribuidora Sur"})).quiere(t, 201).objeto(t))
	y := a.yerba("5001")
	y["proveedor_id"] = prov
	yerba := id(t, a.pedir("POST", "/api/productos", y).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", yerba), codigo("7790387000013", 1, nil)).quiere(t, 201)
	a.pedir("PUT", rutaNota(yerba), map[string]any{"nota_vencimiento": "Vence en marzo"}).quiere(t, 200)
	r := a.yerba("5002")
	r["nombre"], r["marca"] = "Yerba Rosamonte 500 g", "Rosamonte"
	rosamonte := id(t, a.pedir("POST", "/api/productos", r).quiere(t, 201).objeto(t))
	v := a.yerba("5003")
	v["nombre"], v["marca"] = "Yerba Vieja", nil
	vieja := id(t, a.pedir("POST", "/api/productos", v).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/baja", vieja), nil).quiere(t, 204)
	a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201)

	const nYerba, nRosamonte, nVieja = "Yerba Playadito 1 kg", "Yerba Rosamonte 500 g", "Yerba Vieja"
	casos := []struct {
		q      string
		quiero []string
	}{
		{"buscar=yrba", []string{nYerba, nRosamonte}},
		{"buscar=yrba&incluir_bajas=true", []string{nYerba, nRosamonte, nVieja}},
		{fmt.Sprintf("buscar=yrba&proveedor_id=%d", prov), []string{nYerba}},
		{"buscar=yrba&marca=rosamonte", []string{nRosamonte}},
		{fmt.Sprintf("buscar=yrba&rubro_id=%d", a.rubroID("Almacén")), []string{nYerba, nRosamonte}},
		{fmt.Sprintf("buscar=yrba&rubro_id=%d", a.rubroID("Fiambrería")), []string{}},
		{fmt.Sprintf("buscar=yrba&categoria_id=%d&incluir_bajas=true", a.categoria("Almacén", "General")), []string{nYerba, nRosamonte, nVieja}},
		{"buscar=yrba&tipo=PESABLE", []string{}},
		{"buscar=" + url.QueryEscape("jamon cosido"), []string{"Jamón cocido"}},
		{"buscar=7790387000013", []string{nYerba}},
		{"buscar=5002", []string{nRosamonte}},
		{"buscar=yrba&limite=1", []string{nYerba}},
		{fmt.Sprintf("buscar=yrba&limite=1&desde_id=%d", yerba), []string{nRosamonte}},
		{fmt.Sprintf("buscar=yrba&limite=1&desde_id=%d", rosamonte), []string{}},
		{fmt.Sprintf("buscar=yrba&incluir_bajas=true&desde_id=%d", rosamonte), []string{nVieja}},
		// texto sigue como siempre (contiene, sin tolerancia): lo usan el lector y las demás pantallas.
		{"texto=yrba", []string{}},
		{"texto=7790387000013", []string{nYerba}},
		{"texto=yerba", []string{nYerba, nRosamonte}},
	}
	for _, c := range casos {
		l := a.pedir("GET", "/api/productos?"+c.q, nil).quiere(t, 200).lista(t)
		if got := nombresDe(l); !slices.Equal(got, c.quiero) {
			t.Errorf("%s = %q; quiero %q", c.q, got, c.quiero)
		}
		if strings.Contains(c.q, "limite") || strings.Contains(c.q, "desde_id") {
			continue
		}
		if n := num(t, a.pedir("GET", "/api/productos/total?"+c.q, nil).quiere(t, 200).objeto(t), "total"); n != int64(len(c.quiero)) {
			t.Errorf("total?%s = %d; quiero %d", c.q, n, len(c.quiero))
		}
	}
	// El total no mira la paginación.
	if n := num(t, a.pedir("GET", fmt.Sprintf("/api/productos/total?buscar=yrba&limite=1&desde_id=%d", yerba), nil).quiere(t, 200).objeto(t), "total"); n != 2 {
		t.Errorf("total con paginación = %d; quiero 2", n)
	}

	// La fila de la búsqueda es la misma que la de la lista común.
	comun := a.pedir("GET", "/api/productos?texto=playadito", nil).quiere(t, 200).lista(t)
	buscada := a.pedir("GET", "/api/productos?buscar=pleyadito", nil).quiere(t, 200).lista(t)
	if len(comun) != 1 || len(buscada) != 1 {
		t.Fatalf("playadito: %d en la lista común y %d en la búsqueda; quiero 1 y 1", len(comun), len(buscada))
	}
	f := buscada[0]
	if fmt.Sprint(f) != fmt.Sprint(comun[0]) {
		t.Errorf("fila de la búsqueda = %v; quiero la de la lista común %v", f, comun[0])
	}
	if f["precio_actualizado_en"] == "" || f["precio_actualizado_en"] == nil || f["nota_vencimiento"] != "Vence en marzo" ||
		f["codigo_principal"] != "7790387000013" || num(t, f, "proveedor_id") != prov {
		t.Errorf("fila de la búsqueda sin fecha de precio, nota, código o proveedor: %v", f)
	}

	a.pedir("GET", "/api/productos?buscar="+strings.Repeat("a", 101), nil).quiereError(t, 400, "datos_invalidos")
	a.pedir("GET", "/api/productos/total?buscar="+strings.Repeat("a", 101), nil).quiereError(t, 400, "datos_invalidos")
}
