package http_test

import (
	"fmt"
	"testing"
	"time"
)

// U-014 (RF-37, RF-49): la lista dice de dónde salió el último cambio de precio, para que no marque «Cambió hoy» lo
// que cambió por la importación. El costo no cuenta: no es un cambio de precio.
func TestAPI_ListaPrecioOrigen(t *testing.T) {
	a := nuevaAPI(t, true)
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("5001")).quiere(t, 201).objeto(t))
	nombre := a.yerba("5001")["nombre"]
	otro := a.yerba("5002")
	otro["nombre"] = "Yerba sin tocar"
	o := id(t, a.pedir("POST", "/api/productos", otro).quiere(t, 201).objeto(t))
	j := id(t, a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t))

	quiereOrigen := func(paso, q string, producto int64, quiero any) {
		t.Helper()
		for _, p := range a.pedir("GET", "/api/productos"+q, nil).quiere(t, 200).lista(t) {
			if id(t, p) != producto {
				continue
			}
			if v, ok := p["precio_origen"]; !ok || v != quiero {
				t.Errorf("%s: precio_origen = %v (viene: %v); quiero %v", paso, v, ok, quiero)
			}
			return
		}
		t.Errorf("%s: el producto %d no está en la lista", paso, producto)
	}
	// Cada cambio es posterior al alta: con la fecha de precio del alta, para la lista no cambió.
	importar := func(csv string) {
		t.Helper()
		a.reloj.Avanzar(time.Minute)
		r := a.pedirMultipart("/api/catalogo/importar/starpos", "a.csv", []byte(csv), `{"actualizar_existentes":true}`).
			aRespuesta().quiere(t, 200).objeto(t)
		if n := num(t, r["totales"].(map[string]any), "actualizados"); n != 1 {
			t.Fatalf("actualizados = %d; quiero 1", n)
		}
	}
	cambiar := func(producto int64, datos map[string]any, campo string, precio int) {
		t.Helper()
		a.reloj.Avanzar(time.Minute)
		datos[campo] = precio
		a.pedir("PUT", fmt.Sprintf("/api/productos/%d", producto), datos).quiere(t, 200)
	}

	quiereOrigen("recién creado", "", y, nil)

	importar(fmt.Sprintf("referencia;nombre;precio\n5001;%s;7777.0\n", nombre))
	quiereOrigen("después de importar", "", y, "IMPORTACION")
	quiereOrigen("con el buscador", "?buscar=5001", y, "IMPORTACION")
	quiereOrigen("el que no se importó", "", o, nil)

	cambiar(y, a.yerba("5001"), "precio_venta_centavos", 888_800)
	quiereOrigen("cambio a mano después de importar", "", y, "MANUAL")

	importar(fmt.Sprintf("referencia;nombre;costo;precio\n5001;%s;1234.0;8888.0\n", nombre))
	quiereOrigen("la importación solo cambió el costo", "", y, "MANUAL")

	cambiar(j, a.jamon(), "precio_kg_centavos", 1_999_900)
	quiereOrigen("precio por kilo de un pesable", "?tipo=PESABLE", j, "MANUAL")
}
