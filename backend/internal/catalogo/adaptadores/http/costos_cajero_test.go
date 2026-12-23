package http_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/shared/operador"
)

// clavesDeCosto recorre un JSON decodificado y junta las claves que hablan de costos, márgenes o impuestos.
func clavesDeCosto(v any, ruta string, out *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, h := range x {
			for _, parte := range []string{"costo", "margen", "impuesto", "iva"} {
				if strings.Contains(strings.ToLower(k), parte) {
					*out = append(*out, ruta+"."+k)
					break
				}
			}
			clavesDeCosto(h, ruta+"."+k, out)
		}
	case []any:
		for _, h := range x {
			clavesDeCosto(h, ruta+"[]", out)
		}
	}
}

// RF-26 PC-4 RF-92 RN-21 (auditoría M7): ninguna respuesta real de la ficha, la lista ni las categorías le
// lleva al Cajero una clave de costo, margen o impuesto, tampoco el costo sin impuestos.
func TestHTTP_Cajero_SinClavesDeCosto(t *testing.T) {
	a := nuevaAPI(t, true)
	p := a.normalGrupo("Coca-Cola 1,5 L", 250_000, 180_000)
	pid := id(t, p)
	// Costo sin impuestos cargado directo (la lista de impuestos se siembra con la migración).
	if _, err := a.base.Escritor().ExecContext(t.Context(), `UPDATE producto SET costo_neto_centavos = 150000,
		costo_impuestos_ids = (SELECT json_array(id) FROM impuesto_compra WHERE activo = 1 LIMIT 1) WHERE id = ?`, pid); err != nil {
		t.Fatal(err)
	}
	rutas := []string{fmt.Sprintf("/api/productos/%d", pid), "/api/productos", "/api/categorias"}

	// Control: el Dueño sí las recibe, con el neto cargado.
	a.como(operador.RolDueno, true)
	ficha := a.pedir("GET", rutas[0], nil).quiere(t, 200).objeto(t)
	if ficha["costo_neto_centavos"] == nil {
		t.Fatalf("el Dueño no recibió costo_neto_centavos: %v", ficha)
	}

	a.como(operador.RolCajero, false)
	for _, ruta := range rutas {
		cuerpo := a.pedir("GET", ruta, nil).quiere(t, 200)
		var halladas []string
		clavesDeCosto(decodificar(t, cuerpo.cuerpo), ruta, &halladas)
		if len(halladas) > 0 {
			t.Errorf("el Cajero recibió %v", halladas)
		}
	}
}

func decodificar(t *testing.T, b []byte) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}
