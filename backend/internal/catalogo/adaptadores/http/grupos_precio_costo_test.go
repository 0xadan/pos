package http_test

import (
	"fmt"
	"testing"
)

// RF-92 RF-93 (T-NUE-81): el grupo muestra y cambia el costo sin impuestos de sus productos; el costo final
// lo calcula el sistema y se copia a todos.
func TestHTTP_GrupoCostoSinImpuestos_RF93(t *testing.T) {
	a := nuevaAPI(t, true)
	p1 := a.normalGrupo("Coca-Cola 2,25 L", 395_000, 300_000)
	p2 := a.normalGrupo("Sprite 2,25 L", 395_000, 300_000)
	g := id(t, a.crearGrupo("Gaseosas 2,25", id(t, p1)))
	a.pedir("POST", rutaGrupo(g)+"/productos", map[string]any{"producto_id": id(t, p2), "confirmar_diferencia": false}).quiere(t, 200)
	ficha := a.pedir("GET", rutaGrupo(g), nil).quiere(t, 200).objeto(t)
	if ficha["costo_neto_centavos"] != nil || ficha["costo_iva_pb"] != nil {
		t.Fatalf("sin desglose = %v", ficha)
	}

	cuerpo := map[string]any{"nombre": "Gaseosas 2,25", "costo_neto_centavos": 248_000, "costo_iva_pb": 2100,
		"costo_otros_impuestos_pb": 0}
	a.pedir("PUT", rutaGrupo(g), cuerpo).quiereError(t, 409, "confirmar_grupo")
	cuerpo["confirmar_grupo"] = true
	r := a.pedir("PUT", rutaGrupo(g), cuerpo).quiere(t, 200).objeto(t)
	if num(t, r, "costo_centavos") != 300_080 || num(t, r, "costo_neto_centavos") != 248_000 || num(t, r, "costo_iva_pb") != 2100 {
		t.Fatalf("respuesta = %v", r)
	}
	for _, p := range []map[string]any{p1, p2} {
		leido := a.pedir("GET", "/api/productos/"+fmt.Sprint(id(t, p)), nil).quiere(t, 200).objeto(t)
		if num(t, leido, "costo_centavos") != 300_080 || num(t, leido, "costo_neto_centavos") != 248_000 {
			t.Errorf("producto = %v", leido)
		}
	}

	// Un costo final que no coincide con el desglose se rechaza.
	mal := map[string]any{"nombre": "Gaseosas 2,25", "costo_neto_centavos": 248_000, "costo_iva_pb": 2100,
		"costo_otros_impuestos_pb": 0, "costo_centavos": 1, "confirmar_grupo": true}
	a.pedir("PUT", rutaGrupo(g), mal).quiereError(t, 400, "datos_invalidos")
	// Cambiar el costo por otro camino borra el desglose.
	r = a.pedir("PUT", rutaGrupo(g), map[string]any{"nombre": "Gaseosas 2,25", "costo_centavos": 320_000, "confirmar_grupo": true}).
		quiere(t, 200).objeto(t)
	if r["costo_neto_centavos"] != nil {
		t.Errorf("tras cambiar el costo = %v", r)
	}
}
