package http_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

// RF-49: pasos «Archivo» y «Columnas» de la pantalla: formato detectado, mapeo sugerido y primeras filas, sin
// escribir. El Dueño puede pisar el separador y la codificación.
func TestAPI_AnalizarArchivoStarPOS(t *testing.T) {
	a := nuevaAPI(t, true)
	const ruta = "/api/catalogo/importar/starpos/analizar"
	archivo := []byte("codigo;descripcion;precio;costo;rubro\n7790895000997;COCA COLA 2.25L;3950,00;2480,00;BEBIDAS\nA12;BOLSA DE HIELO;2500,00;1100,00;VARIOS\n")

	res := a.pedirMultipart(ruta, "a.csv", archivo, "").aRespuesta().quiere(t, 200).objeto(t)
	if res["codificacion"] != "UTF-8" || res["separador"] != ";" || num(t, res, "filas_total") != 2 {
		t.Fatalf("análisis = %v", res)
	}
	mapeo := res["mapeo_sugerido"].(map[string]any)
	for campo, col := range map[string]string{"barra": "codigo", "nombre": "descripcion", "precio": "precio", "costo": "costo", "categoria_nombre": "rubro"} {
		if mapeo[campo] != col {
			t.Errorf("mapeo %s = %v, quiero %s", campo, mapeo[campo], col)
		}
	}
	if len(mapeo) != 5 || len(res["primeras_filas"].([]any)) != 2 {
		t.Errorf("mapeo = %v, filas = %v", mapeo, res["primeras_filas"])
	}

	// Con coma, «codigo;descripcion;…» es una sola columna.
	res = a.pedirMultipart(ruta, "a.csv", archivo, `{"separador":",","codificacion":"Windows-1252"}`).aRespuesta().quiere(t, 200).objeto(t)
	if res["separador"] != "," || res["codificacion"] != "Windows-1252" {
		t.Errorf("formato elegido = %v", res)
	}
	a.pedirMultipart(ruta, "a.csv", archivo, `{"separador":"|"}`).aRespuesta().quiere(t, 400)

	// El archivo real de StarPOS se reconoce solo.
	res = a.pedirMultipart(ruta, "ARTICULOS1.csv", leerCSVRepoHTTP(t, "ARTICULOS1.csv"), "").aRespuesta().quiere(t, 200).objeto(t)
	mapeo = res["mapeo_sugerido"].(map[string]any)
	if mapeo["referencia"] != "referencia" || mapeo["barra"] != "barra" || mapeo["marca_nombre"] != "marca_nombre" ||
		len(res["primeras_filas"].([]any)) != 10 {
		t.Errorf("mapeo StarPOS = %v", mapeo)
	}
	if n := a.contar("SELECT count(*) FROM producto"); n != 6 {
		t.Fatalf("analizar escribió productos (%d)", n)
	}
}

// RF-49, CP-12: estado por fila en la vista previa y códigos con letras; con una sola columna de código, sin
// referencia, reimportar no duplica lo renumerado.
func TestAPI_VistaPreviaPorEstadoYReimportar(t *testing.T) {
	a := nuevaAPI(t, true)
	const ruta = "/api/catalogo/importar/starpos"
	archivo := []byte("codigo;descripcion;precio\n7790895000997;COCA COLA 2.25L;3950,00\nVer1356;VERDULERIA;0,00\nA12;BOLSA DE HIELO;2500,00\n05;PAN FRANCES;2800,00\n;SIN CODIGO;100,00\n7798085680019;SIN PRECIO;x\n")
	opts := `{"mapeo":{"barra":"codigo","nombre":"descripcion","precio":"precio"}}`

	estados := func(r map[string]any) []string {
		var out []string
		for _, f := range r["detalle"].([]any) {
			out = append(out, f.(map[string]any)["estado"].(string))
		}
		return out
	}
	comparar := func(r map[string]any, filas string, nuevos, existentes, conError, descartados int64) {
		t.Helper()
		b, _ := json.Marshal(estados(r))
		tot := r["totales"].(map[string]any)
		if string(b) != filas || num(t, tot, "nuevos") != nuevos || num(t, tot, "existentes") != existentes ||
			num(t, tot, "con_error") != conError || num(t, tot, "descartados") != descartados {
			t.Fatalf("estados = %s, totales = %v", b, tot)
		}
	}

	prev := a.pedirMultipart(ruta+"/previsualizar", "a.csv", archivo, opts).aRespuesta().quiere(t, 200).objeto(t)
	comparar(prev, `["nuevo","descartado","nuevo","nuevo","nuevo","error"]`, 4, 0, 1, 1)

	a.pedirMultipart(ruta, "a.csv", archivo, opts).aRespuesta().quiere(t, 200)
	antes := a.contar("SELECT count(*) FROM producto")
	otra := a.pedirMultipart(ruta, "a.csv", archivo, opts).aRespuesta().quiere(t, 200).objeto(t)
	comparar(otra, `["existe","descartado","existe","existe","existe","error"]`, 0, 4, 1, 1)
	if n := a.contar("SELECT count(*) FROM producto"); n != antes {
		t.Fatalf("reimportar duplicó: %d → %d", antes, n)
	}

	a.pedir(http.MethodPost, ruta+"/analizar", nil).quiere(t, 400)
}
