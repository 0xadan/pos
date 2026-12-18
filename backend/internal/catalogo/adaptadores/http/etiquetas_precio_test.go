// T-DIS-04 (decisión 6), RF-15: la cola de etiquetas trae el precio actual y,
// si la etiqueta nació de un cambio de precio, el anterior (del historial).
//
//	GET /api/etiquetas → [{…, "pesable": bool, "precio_centavos": int|null,
//	                       "precio_anterior_centavos": int|null}]
//
// precio_centavos es el precio de venta (por kg en PESABLE); null sin precio
// fijo. precio_anterior_centavos es null en las agregadas a mano (MANUAL), sin
// historial o si el historial no tenía precio anterior.
package http_test

import (
	"fmt"
	"testing"
	"time"
)

// RF-15 RF-13 T-DIS-04
func TestHTTP_EtiquetasPrecios(t *testing.T) {
	a, _ := apiEtiquetas(t)
	yerba := a.pedir("POST", "/api/productos", a.yerba("1001")).quiere(t, 201).objeto(t)
	jamon := a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t)

	// Jamón: agregada a mano, sin cambio de precio.
	a.pedir("POST", rutaEtiquetas, map[string]any{"producto_id": id(t, jamon)}).quiere(t, 201)
	// Yerba: cambio de precio manual (encola PRECIO_MANUAL) de $4.500 a $4.800.
	a.reloj.Avanzar(time.Minute)
	c := cuerpoDe(yerba)
	c["precio_venta_centavos"] = 480_000
	a.pedir("PUT", fmt.Sprintf("/api/productos/%d", id(t, yerba)), c).quiere(t, 200)

	l := a.pedir("GET", rutaEtiquetas, nil).quiere(t, 200).lista(t)
	if len(l) != 2 {
		t.Fatalf("pendientes = %v; quiero 2", l)
	}
	porProducto := map[int64]map[string]any{}
	for _, e := range l {
		porProducto[num(t, e, "producto_id")] = e
	}
	ey, ej := porProducto[id(t, yerba)], porProducto[id(t, jamon)]
	if ey["motivo"] != "PRECIO_MANUAL" || num(t, ey, "precio_centavos") != 480_000 ||
		num(t, ey, "precio_anterior_centavos") != 450_000 || ey["pesable"] != false {
		t.Errorf("yerba = %v; quiero $4.800 con anterior $4.500", ey)
	}
	if ej["motivo"] != "PRODUCTO_NUEVO" || num(t, ej, "precio_centavos") != 1_200_000 ||
		ej["precio_anterior_centavos"] != nil || ej["pesable"] != true {
		t.Errorf("jamón = %v; quiero $12.000/kg, pesable, sin anterior", ej)
	}

	// Una MANUAL de un producto con historial tampoco lleva anterior.
	a.pedir("POST", fmt.Sprintf("%s/%d/descartar", rutaEtiquetas, id(t, ey)), nil).quiere(t, 204)
	a.pedir("POST", rutaEtiquetas, map[string]any{"producto_id": id(t, yerba)}).quiere(t, 201)
	for _, e := range a.pedir("GET", rutaEtiquetas, nil).quiere(t, 200).lista(t) {
		if num(t, e, "producto_id") == id(t, yerba) && (e["motivo"] != "MANUAL" || e["precio_anterior_centavos"] != nil) {
			t.Errorf("yerba a mano = %v; quiero sin anterior", e)
		}
	}
}
