package http_test

import (
	"fmt"
	"net/http"
	"testing"
)

// RF-92 (T-NUE-26): «otros impuestos» como porcentaje libre en la ficha del producto.
func TestHTTP_CostoConPorcentajesSueltos_RF92(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.normalGrupo("Coca-Cola 2,25 L", 395_000, 200_000)
	ruta := fmt.Sprintf("/api/productos/%d", id(t, p))
	// $2.480 + IVA 21 % + otros 3 % = $3.075,20.
	cuerpo := cuerpoDe(p)
	cuerpo["costo_centavos"] = 307_520
	cuerpo["costo_neto_centavos"] = 248_000
	cuerpo["costo_iva_pb"] = 2100
	cuerpo["costo_otros_impuestos_pb"] = 300
	g := a.pedir("PUT", ruta, cuerpo).quiere(t, http.StatusOK).objeto(t)
	if num(t, g, "costo_neto_centavos") != 248_000 || num(t, g, "costo_iva_pb") != 2100 || num(t, g, "costo_otros_impuestos_pb") != 300 {
		t.Fatalf("ficha = %v", g)
	}
	cuerpo["costo_centavos"] = 300_000
	a.pedir("PUT", ruta, cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	cuerpo["costo_centavos"] = 307_520
	cuerpo["costo_impuestos_ids"] = []int64{1}
	a.pedir("PUT", ruta, cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	// Sin desglose: el costo es el final y los porcentajes se limpian.
	for _, k := range []string{"costo_neto_centavos", "costo_iva_pb", "costo_otros_impuestos_pb", "costo_impuestos_ids"} {
		cuerpo[k] = nil
	}
	delete(cuerpo, "costo_impuestos_ids")
	g = a.pedir("PUT", ruta, cuerpo).quiere(t, http.StatusOK).objeto(t)
	if g["costo_neto_centavos"] != nil || g["costo_iva_pb"] != nil {
		t.Errorf("quedó el desglose: %v", g)
	}
}
