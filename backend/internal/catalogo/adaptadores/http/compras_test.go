// API de compras (T-PC1-21): RF-65, RF-66, CP-32. El ABM de proveedores (ver,
// modificar, baja, reactivar) ya está cubierto en proveedores_test.go.
package http_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

func lineaUnidad(producto, milesimas, costo int64) map[string]any {
	return map[string]any{"producto_id": producto, "modo": "UNIDAD",
		"cantidad_milesimas": milesimas, "costo_unitario_centavos": costo}
}

func lineaPack(producto, packs, unidades, costoPack int64) map[string]any {
	return map[string]any{"producto_id": producto, "modo": "PACK",
		"packs": packs, "unidades_por_pack": unidades, "costo_pack_centavos": costoPack}
}

func compra(clave string, proveedorID int64, numero any, lineas ...map[string]any) map[string]any {
	return map[string]any{"clave_solicitud": clave, "proveedor_id": proveedorID, "fecha": "2026-11-30",
		"numero_comprobante": numero, "aceptar_numero_repetido": false, "lineas": lineas}
}

// base de las pruebas: Distribuidora Sur y la yerba.
func (a *api) paraComprar() (prov, yerba int64) {
	a.t.Helper()
	prov = id(a.t, a.pedir("POST", "/api/proveedores", sur()).quiere(a.t, 201).objeto(a.t))
	yerba = id(a.t, a.pedir("POST", "/api/productos", a.yerba("7790387000013")).quiere(a.t, 201).objeto(a.t))
	return prov, yerba
}

// RF-65 CP-32: 201, detalle y 200 al repetir la clave.
func TestAPI_Compra_AltaRepetidaYDetalle_CP32(t *testing.T) {
	a := nuevaAPI(t, true)
	prov, yerba := a.paraComprar()
	cuerpo := compra("clave-1", prov, "A-0001", lineaPack(yerba, 1, 12, 1000))

	c := a.pedir("POST", "/api/compras", cuerpo).quiere(t, http.StatusCreated).objeto(t)
	comprobar := func(m map[string]any) {
		t.Helper()
		if num(t, m, "proveedor_id") != prov || m["fecha"] != "2026-11-30" || m["numero_comprobante"] != "A-0001" ||
			num(t, m, "total_centavos") != 996 || m["origen"] != "MANUAL" || num(t, m, "usuario_id") != a.dueno ||
			!strings.HasPrefix(fmt.Sprint(m["created_at"]), "2026-11-30T12:00:00") {
			t.Errorf("compra = %v", m)
		}
		items, _ := m["items"].([]any)
		if len(items) != 1 {
			t.Fatalf("items = %v", m["items"])
		}
		it := items[0].(map[string]any)
		if num(t, it, "producto_id") != yerba || it["descripcion"] != "Yerba Playadito 1 kg" ||
			num(t, it, "cantidad_milesimas") != 12000 || num(t, it, "unidades_por_pack") != 12 ||
			num(t, it, "costo_unitario_centavos") != 83 {
			t.Errorf("item = %v", it)
		}
	}
	comprobar(c)
	rep := a.pedir("POST", "/api/compras", cuerpo).quiere(t, http.StatusOK).objeto(t)
	comprobar(rep)
	if id(t, rep) != id(t, c) || a.contar("SELECT count(*) FROM compra") != 1 {
		t.Errorf("la clave repetida creó otra compra")
	}
	comprobar(a.pedir("GET", fmt.Sprintf("/api/compras/%d", id(t, c)), nil).quiere(t, 200).objeto(t))
	a.pedir("GET", "/api/compras/99999", nil).quiereError(t, 404, "no_existe")
	a.pedir("GET", "/api/compras/cero", nil).quiereError(t, 400, "datos_invalidos")
}

// RF-65: 409 numero_repetido y alta al aceptar.
func TestAPI_Compra_NumeroRepetido(t *testing.T) {
	a := nuevaAPI(t, true)
	prov, yerba := a.paraComprar()
	a.pedir("POST", "/api/compras", compra("c1", prov, "A-1", lineaUnidad(yerba, 1000, 320000))).quiere(t, 201)
	c := compra("c2", prov, "A-1", lineaUnidad(yerba, 1000, 320000))
	a.pedir("POST", "/api/compras", c).quiereError(t, 409, "numero_repetido")
	c["aceptar_numero_repetido"] = true
	a.pedir("POST", "/api/compras", c).quiere(t, 201)
}

// RF-65: cuerpo incompleto, con campos de más o importes sobre el tope.
func TestAPI_Compra_DatosInvalidos(t *testing.T) {
	a := nuevaAPI(t, true)
	prov, yerba := a.paraComprar()
	ok := lineaUnidad(yerba, 1000, 100)
	tope := int64(dinero.MaxImporteCentavos)
	for campo := range compra("c", prov, nil, ok) {
		c := compra("c", prov, nil, ok)
		delete(c, campo)
		a.pedir("POST", "/api/compras", c).quiereError(t, 400, "datos_invalidos")
	}
	extra := compra("c", prov, nil, ok)
	extra["total_centavos"] = 1
	a.pedir("POST", "/api/compras", extra).quiereError(t, 400, "datos_invalidos")
	conDecimal := lineaUnidad(yerba, 1000, 100)
	conDecimal["costo_unitario_centavos"] = 10.5
	sobra := lineaUnidad(yerba, 1000, 100)
	sobra["importe_centavos"] = 1
	for nombre, l := range map[string]map[string]any{
		"decimal":        conDecimal,
		"campo de más":   sobra,
		"unitario":       lineaUnidad(yerba, 1000, tope+1),
		"pack":           lineaPack(yerba, 1, 12, tope+1),
		"total":          lineaUnidad(yerba, 2000, tope),
		"modo inventado": {"producto_id": yerba, "modo": "CAJON"},
	} {
		t.Run(nombre, func(t *testing.T) {
			a.pedir("POST", "/api/compras", compra("c", prov, nil, l)).quiereError(t, 400, "datos_invalidos")
		})
	}
	if n := a.contar("SELECT count(*) FROM compra"); n != 0 {
		t.Errorf("compras = %d; quiero 0", n)
	}
}

// RF-65 RF-66: filtros de la lista.
func TestAPI_Compras_Filtros(t *testing.T) {
	a := nuevaAPI(t, true)
	prov, yerba := a.paraComprar()
	otro := id(t, a.pedir("POST", "/api/proveedores", proveedor(map[string]any{"nombre": "Oeste"})).quiere(t, 201).objeto(t))
	if l := a.pedir("GET", "/api/compras", nil).quiere(t, 200).lista(t); l == nil || len(l) != 0 {
		t.Errorf("lista vacía = %v; quiero []", l)
	}
	alta := func(clave, fecha string, p int64) int64 {
		c := compra(clave, p, nil, lineaUnidad(yerba, 1000, 100))
		c["fecha"] = fecha
		return id(t, a.pedir("POST", "/api/compras", c).quiere(t, 201).objeto(t))
	}
	x, y := alta("x", "2026-11-01", prov), alta("y", "2026-11-30", otro)
	for consulta, quiero := range map[string][]int64{
		"":                                    {x, y},
		"?desde=2026-11-02":                   {y},
		"?hasta=2026-11-02":                   {x},
		fmt.Sprintf("?proveedor_id=%d", otro): {y},
	} {
		var ids []int64
		for _, m := range a.pedir("GET", "/api/compras"+consulta, nil).quiere(t, 200).lista(t) {
			ids = append(ids, id(t, m))
		}
		slices.Sort(ids)
		if !slices.Equal(ids, quiero) {
			t.Errorf("%q = %v; quiero %v", consulta, ids, quiero)
		}
	}
	a.pedir("GET", "/api/compras?desde=ayer", nil).quiereError(t, 400, "datos_invalidos")
	a.pedir("GET", "/api/compras?proveedor_id=x", nil).quiereError(t, 400, "datos_invalidos")
}

type sinSesion struct{}

func (sinSesion) Verificar(context.Context, registro.Secreto) (sesion.Dispositivo, error) {
	return sesion.Dispositivo{}, sesion.ErrSinSesion
}

// RF-65, RNF-04: sin sesión no se lee ni se carga.
func TestAPI_Compras_SinSesion(t *testing.T) {
	a := nuevaAPI(t, true)
	h := sesion.Exigir(sinSesion{}, servidor.NuevoMux("v-prueba", catalogohttp.Rutas(a.svc)), nil)
	for _, p := range [][2]string{{"GET", "/api/compras"}, {"GET", "/api/compras/1"}, {"POST", "/api/compras"}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(p[0], p[1], strings.NewReader("{}")))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s = %d; quiero 401", p[0], p[1], w.Code)
		}
	}
}

// RF-65, RF-92, RF-37 (T-NUE-35): IVA y percepciones aparte, quién cargó y anuló, y la compra en el historial.
func TestAPI_Compra_DesgloseAutorEHistorial(t *testing.T) {
	a := nuevaAPI(t, true)
	prov, yerba := a.paraComprar()
	cuerpo := compra("clave-d", prov, "A-0045871", lineaUnidad(yerba, 10000, 25000))
	cuerpo["iva_centavos"], cuerpo["percepciones_centavos"] = 43000, 3000
	c := a.pedir("POST", "/api/compras", cuerpo).quiere(t, http.StatusCreated).objeto(t)
	total := num(t, c, "total_centavos")
	if num(t, c, "subtotal_centavos") != total-46000 || num(t, c, "iva_centavos") != 43000 || num(t, c, "percepciones_centavos") != 3000 ||
		c["usuario_nombre"] == "" {
		t.Fatalf("compra = %v", c)
	}
	hist := a.pedir("GET", fmt.Sprintf("/api/productos/%d/historial", yerba), nil).quiere(t, 200).lista(t)
	u := hist[len(hist)-1]
	if num(t, u, "compra_id") != id(t, c) || u["compra_numero"] != "A-0045871" || u["proveedor"] == "" || u["usuario"] == "" {
		t.Errorf("historial = %v", u)
	}
	sin := a.pedir("POST", "/api/compras", compra("clave-e", prov, "A-2", lineaUnidad(yerba, 1000, 25000))).quiere(t, 201).objeto(t)
	if sin["subtotal_centavos"] != nil || sin["iva_centavos"] != nil {
		t.Errorf("sin desglose = %v", sin)
	}
	for _, malo := range [][2]any{{-1, 0}, {25000, 1}} {
		p := compra("clave-f", prov, "A-3", lineaUnidad(yerba, 1000, 25000))
		p["iva_centavos"], p["percepciones_centavos"] = malo[0], malo[1]
		a.pedir("POST", "/api/compras", p).quiereError(t, 400, "datos_invalidos")
	}
}

// RF-41, RF-65 (T-NUE-36): la bonificación baja el total y la deuda, no los costos.
func TestAPI_Compra_Descuento(t *testing.T) {
	a := nuevaAPI(t, true)
	prov, yerba := a.paraComprar()
	cuerpo := compra("clave-b", prov, "A-9", lineaUnidad(yerba, 10000, 25000))
	cuerpo["descuento_centavos"] = 42000
	c := a.pedir("POST", "/api/compras", cuerpo).quiere(t, http.StatusCreated).objeto(t)
	if num(t, c, "total_centavos") != 208000 || num(t, c, "descuento_centavos") != 42000 {
		t.Fatalf("compra = %v", c)
	}
	if n := a.contar("SELECT costo_centavos FROM producto WHERE id = ?", yerba); n != 25000 {
		t.Errorf("costo = %d; quiero 25000 (sin prorratear el descuento)", n)
	}
	malo := compra("clave-c", prov, "A-10", lineaUnidad(yerba, 1000, 25000))
	malo["descuento_centavos"] = 25000
	a.pedir("POST", "/api/compras", malo).quiereError(t, 400, "datos_invalidos")
}

// RF-92, RN-17: el precio sin impuestos de cada renglón se guarda para mostrarlo; los renglones suman el subtotal y el
// costo del producto sigue siendo el final.
func TestAPI_Compra_CostoNetoPorRenglon(t *testing.T) {
	a := nuevaAPI(t, true)
	prov, yerba := a.paraComprar()
	linea := lineaUnidad(yerba, 3000, 12100)
	linea["neto_centavos"] = 10000
	cuerpo := compra("clave-n", prov, "A-7", linea)
	cuerpo["iva_centavos"] = 6300
	alta := a.pedir("POST", "/api/compras", cuerpo).quiere(t, http.StatusCreated).objeto(t)
	c := a.pedir("GET", fmt.Sprintf("/api/compras/%d", id(t, alta)), nil).quiere(t, 200).objeto(t)
	it := c["items"].([]any)[0].(map[string]any)
	if num(t, it, "costo_unitario_centavos") != 12100 || num(t, it, "costo_neto_unitario_centavos") != 10000 ||
		num(t, it, "importe_neto_centavos") != 30000 || num(t, c, "subtotal_centavos") != 30000 {
		t.Errorf("compra = %v", c)
	}
	sin := a.pedir("POST", "/api/compras", compra("clave-o", prov, "A-8", lineaUnidad(yerba, 1000, 25000))).quiere(t, 201).objeto(t)
	if s := sin["items"].([]any)[0].(map[string]any); s["costo_neto_unitario_centavos"] != nil || s["importe_neto_centavos"] != nil {
		t.Errorf("sin neto = %v", s)
	}
	mala := lineaUnidad(yerba, 1000, 100)
	mala["neto_centavos"] = 101
	a.pedir("POST", "/api/compras", compra("clave-p", prov, "A-10", mala)).quiereError(t, 400, "datos_invalidos")
}
