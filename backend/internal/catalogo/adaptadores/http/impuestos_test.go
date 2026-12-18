// RF-92 CP-75 @PC-6 (T-PC6-20, tanda 3):
//
//	POST /api/catalogo/costo-con-impuestos {lineas:[{neto_centavos, iva_pb, otros_impuestos_pb}]}
//	  → 200 {lineas:[{neto_centavos, iva_centavos, otros_impuestos_centavos, final_centavos}]}
package http_test

import (
	"net/http"
	"testing"
)

const rutaCostoImpuestos = "/api/catalogo/costo-con-impuestos"

func lineaImp(neto, iva, otros int) map[string]any {
	return map[string]any{"neto_centavos": neto, "iva_pb": iva, "otros_impuestos_pb": otros}
}

// CP-75: una sola llamada con dos líneas con su IVA; mismo orden.
func TestAPICostoConImpuestos_CP75(t *testing.T) {
	a := nuevaAPI(t, true)
	r := a.pedir("POST", rutaCostoImpuestos, map[string]any{"lineas": []any{
		lineaImp(120000, 2100, 300), lineaImp(120000, 1050, 300),
	}}).quiere(t, http.StatusOK).objeto(t)
	ls, _ := r["lineas"].([]any)
	if len(ls) != 2 {
		t.Fatalf("lineas = %v; quiero 2", r["lineas"])
	}
	quiero := [][4]int64{{120000, 25200, 3600, 148800}, {120000, 12600, 3600, 136200}}
	for i, q := range quiero {
		m := ls[i].(map[string]any)
		if num(t, m, "neto_centavos") != q[0] || num(t, m, "iva_centavos") != q[1] ||
			num(t, m, "otros_impuestos_centavos") != q[2] || num(t, m, "final_centavos") != q[3] {
			t.Errorf("línea %d = %v; quiero %v", i+1, m, q)
		}
	}

	// «Ya es el precio final» se calcula con (0, 0): $1.200.
	r = a.pedir("POST", rutaCostoImpuestos, map[string]any{"lineas": []any{lineaImp(120000, 0, 0)}}).
		quiere(t, 200).objeto(t)
	if m := r["lineas"].([]any)[0].(map[string]any); num(t, m, "final_centavos") != 120000 {
		t.Errorf("sin impuestos = %v; quiero 120000", m)
	}
	// No escribe nada.
	if n := a.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial = %d; el cálculo no escribe", n)
	}
}

// RF-92: errores 400 con su mensaje y el número de línea.
func TestAPICostoConImpuestos_Errores(t *testing.T) {
	a := nuevaAPI(t, true)
	mal := func(lineas ...any) respuesta {
		return a.pedir("POST", rutaCostoImpuestos, map[string]any{"lineas": lineas})
	}
	mal().quiereMensaje(t, "Mandá entre 1 y 200 costos.")
	muchas := make([]any, 201)
	for i := range muchas {
		muchas[i] = lineaImp(100, 2100, 0)
	}
	mal(muchas...).quiereMensaje(t, "Mandá entre 1 y 200 costos.")
	mal(lineaImp(100, 2100, 0), lineaImp(-1, 2100, 0)).quiereMensaje(t, "Línea 2: el costo no puede ser negativo.")
	mal(lineaImp(100, 2700, 0)).quiereMensaje(t, "Línea 1: el IVA tiene que ser 21 %, 10,5 % o sin IVA.")
	mal(lineaImp(100, 2100, 10001)).quiereMensaje(t, "Línea 1: los otros impuestos van de 0 a 100 %.")
	mal(lineaImp(8_064_516_130, 2100, 300)).quiereMensaje(t, "Línea 1: el costo con impuestos es demasiado alto.")
	if r := mal(lineaImp(8_064_516_129, 2100, 300)); r.codigo != http.StatusOK {
		t.Errorf("justo el tope = %d %s; quiero 200", r.codigo, r.cuerpo)
	}

	// Cuerpo roto, campo de más o faltante, decimal.
	for nombre, cuerpo := range map[string]any{
		"JSON roto":        "{no es json",
		"sin lineas":       map[string]any{},
		"campo de más":     map[string]any{"lineas": []any{map[string]any{"neto_centavos": 100, "iva_pb": 2100, "otros_impuestos_pb": 0, "x": 1}}},
		"falta iva_pb":     map[string]any{"lineas": []any{map[string]any{"neto_centavos": 100, "otros_impuestos_pb": 0}}},
		"neto decimal":     map[string]any{"lineas": []any{map[string]any{"neto_centavos": 10.5, "iva_pb": 2100, "otros_impuestos_pb": 0}}},
		"campo raíz extra": map[string]any{"lineas": []any{lineaImp(100, 2100, 0)}, "otro": true},
	} {
		t.Run(nombre, func(t *testing.T) {
			a.pedir("POST", rutaCostoImpuestos, cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		})
	}
}
