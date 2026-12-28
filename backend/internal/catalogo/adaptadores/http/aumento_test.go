// RF-13 RF-40 @PC-1 HU-06 (T-PC1-20, 02-plan.md "Diseño > API"): aumento
// masivo por HTTP con vista previa obligatoria y huella.
//
//	POST /api/catalogo/aumento/previsualizar
//	  {filtro:{categoria_id,rubro_id,marca,proveedor_id}, tipo: PORCENTAJE|IMPORTE, valor_pb, valor_centavos}
//	  → 200 {filas:[{producto_id,nombre,campo,antes_centavos,despues_centavos}], packs_con_precio, multiplo_centavos, huella}
//	POST /api/catalogo/aumento  (mismo cuerpo + huella) → 200 {cambiados}
//
// 409 vista_previa_vencida | nada_para_aumentar | aumento_fuera_de_rango;
// 400 datos_invalidos (valor no entero, tipo desconocido, sin filtros, pb 0).
package http_test

import (
	"fmt"
	"net/http"
	"testing"
)

const (
	rutaVistaAumento = "/api/catalogo/aumento/previsualizar"
	rutaAumento      = "/api/catalogo/aumento"
)

// apiBebidas arma la API con redondeo de $50, la categoría Bebidas y una
// Coca-Cola a $3.300 en ella. Devuelve el id de Bebidas y el de la Coca.
func apiBebidas(t *testing.T) (*api, int64, int64) {
	t.Helper()
	a := nuevaAPI(t, true)
	a.svc.FijarRedondeoPrecio(5000)
	var rubro int64
	for _, r := range a.pedir("GET", "/api/rubros", nil).quiere(t, 200).lista(t) {
		if r["nombre"] == "Almacén" {
			rubro = id(t, r)
		}
	}
	cat := id(t, a.pedir("POST", "/api/categorias", map[string]any{
		"rubro_id": rubro, "nombre": "Bebidas", "margen_objetivo_pb": 3000,
	}).quiere(t, http.StatusCreated).objeto(t))
	coca := id(t, a.pedir("POST", "/api/productos", producto(map[string]any{
		"nombre": "Coca-Cola 2,25 L", "marca": "Coca-Cola", "categoria_id": cat, "precio_venta_centavos": 330_000,
	})).quiere(t, http.StatusCreated).objeto(t))
	return a, cat, coca
}

func pedidoAumento(cat int64, pb int64) map[string]any {
	return map[string]any{
		"filtro": map[string]any{"categoria_id": cat, "rubro_id": 0, "marca": "", "proveedor_id": 0},
		"tipo":   "PORCENTAJE", "valor_pb": pb, "valor_centavos": 0,
	}
}

func conHuella(p map[string]any, h any) map[string]any {
	c := map[string]any{}
	for k, v := range p {
		c[k] = v
	}
	c["huella"] = h
	return c
}

// RF-13 RF-40 HU-06: Bebidas +10% → $3.300 a $3.650 (363.000 → 365.000).
func TestHTTP_Aumento_HU06(t *testing.T) {
	a, cat, coca := apiBebidas(t)
	p := pedidoAumento(cat, 1000)

	v := a.pedir("POST", rutaVistaAumento, p).quiere(t, http.StatusOK).objeto(t)
	huella, _ := v["huella"].(string)
	if huella == "" || num(t, v, "multiplo_centavos") != 5000 || num(t, v, "packs_con_precio") != 0 {
		t.Fatalf("vista previa = %v; quiero huella, multiplo_centavos 5000 y packs_con_precio 0", v)
	}
	filas, _ := v["filas"].([]any)
	if len(filas) != 1 {
		t.Fatalf("filas = %v; quiero una", v["filas"])
	}
	f, _ := filas[0].(map[string]any)
	if num(t, f, "producto_id") != coca || f["nombre"] != "Coca-Cola 2,25 L" || f["campo"] != "PRECIO" ||
		num(t, f, "antes_centavos") != 330_000 || num(t, f, "despues_centavos") != 365_000 {
		t.Errorf("fila = %v; quiero Coca PRECIO 330000 → 365000", f)
	}

	r := a.pedir("POST", rutaAumento, conHuella(p, huella)).quiere(t, http.StatusOK).objeto(t)
	if num(t, r, "cambiados") != 1 {
		t.Errorf("cambiados = %v; quiero 1", r["cambiados"])
	}
	prod := a.pedir("GET", fmt.Sprintf("/api/productos/%d", coca), nil).quiere(t, 200).objeto(t)
	if num(t, prod, "precio_venta_centavos") != 365_000 {
		t.Errorf("precio = %v; quiero 365000", prod["precio_venta_centavos"])
	}
	// Doble envío.
	a.pedir("POST", rutaAumento, conHuella(p, huella)).quiereError(t, http.StatusConflict, "vista_previa_vencida")
}

// RF-13: errores del aumento.
func TestHTTP_Aumento_Errores(t *testing.T) {
	a, cat, _ := apiBebidas(t)

	nada := pedidoAumento(cat, 1000)
	nada["filtro"] = map[string]any{"categoria_id": 0, "rubro_id": 0, "marca": "No existe", "proveedor_id": 0}
	a.pedir("POST", rutaVistaAumento, nada).quiereError(t, http.StatusConflict, "nada_para_aumentar")

	v := a.pedir("POST", rutaVistaAumento, pedidoAumento(cat, 1000)).quiere(t, 200).objeto(t)
	a.pedir("POST", rutaAumento, conHuella(pedidoAumento(cat, 2000), v["huella"])).
		quiereError(t, http.StatusConflict, "vista_previa_vencida")

	sinFiltro := pedidoAumento(0, 1000)
	tipoMalo := pedidoAumento(cat, 1000)
	tipoMalo["tipo"] = "BAJA"
	decimal := pedidoAumento(cat, 1000)
	decimal["valor_pb"] = 10.5
	texto := pedidoAumento(cat, 1000)
	texto["valor_pb"] = "1000"
	for nombre, cuerpo := range map[string]any{
		"sin filtros": sinFiltro, "pb 0": pedidoAumento(cat, 0), "baja del 100 %": pedidoAumento(cat, -10_000),
		"tipo desconocido": tipoMalo, "pb decimal": decimal, "pb como texto": texto, "no JSON": "{",
	} {
		t.Run(nombre, func(t *testing.T) {
			a.pedir("POST", rutaVistaAumento, cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		})
	}
}

// RF-13 RF-40 (T-NUE-29): «Aumentar también el costo», redondeo elegido y bajar precios.
func TestHTTP_Aumento_CostoRedondeoYBaja_RF13(t *testing.T) {
	a, cat, coca := apiBebidas(t)
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET costo_centavos = 200000 WHERE id = ?", coca); err != nil {
		t.Fatal(err)
	}
	p := pedidoAumento(cat, -700)
	p["aumentar_costo"] = true
	p["multiplo_centavos"] = 10_000
	v := a.pedir("POST", rutaVistaAumento, p).quiere(t, http.StatusOK).objeto(t)
	f := v["filas"].([]any)[0].(map[string]any)
	if num(t, f, "despues_centavos") != 310_000 || num(t, f, "costo_antes_centavos") != 200_000 ||
		num(t, f, "costo_despues_centavos") != 186_000 || num(t, v, "multiplo_centavos") != 10_000 {
		t.Fatalf("vista = %v", v)
	}
	a.pedir("POST", rutaAumento, conHuella(p, v["huella"])).quiere(t, http.StatusOK)
	g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", coca), nil).quiere(t, 200).objeto(t)
	if num(t, g, "precio_venta_centavos") != 310_000 || num(t, g, "costo_centavos") != 186_000 {
		t.Errorf("producto = %v", g)
	}
	a.pedir("POST", rutaVistaAumento, pedidoAumento(cat, -10_000)).quiereError(t, 400, "datos_invalidos")
}
