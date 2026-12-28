package http_test

import (
	"net/http"
	"testing"
)

// RF-62: categoría sugerida para filas del importador que todavía no son productos. No escribe nada.
func TestAPI_SugerirFilas(t *testing.T) {
	const ruta = "/api/ia/categorizacion/sugerir-filas"
	a := nuevaAPICat(t, true)
	a.cargarClave()
	antes := a.idDe("SELECT count(*) FROM categoria")

	s, b := a.pedir("POST", ruta, `{"filas":[{"fila":2,"nombre":"COCA COLA 2.25L","marca":""},{"fila":3,"nombre":"YERBA 1KG"}]}`)
	if s != http.StatusOK {
		t.Fatalf("= %d %s", s, b)
	}
	sug := objetoJSON(t, b)["sugerencias"].([]any)
	if len(sug) != 2 || entero(t, sug[0].(map[string]any)["fila"]) != 2 || sug[0].(map[string]any)["categoria"] == "" {
		t.Fatalf("sugerencias = %s", b)
	}
	if p := a.llm.Llamadas()[0].Pedido.Productos; len(p) != 2 || p[0].Nombre != "COCA COLA 2.25L" {
		t.Errorf("pedido = %+v", p)
	}
	if n := a.idDe("SELECT count(*) FROM categoria"); n != antes {
		t.Errorf("escribió categorías: %d → %d", antes, n)
	}

	for _, mal := range []string{`{"filas":[]}`, `{"filas":[{"fila":0,"nombre":"x"}]}`, `{"filas":[{"fila":1,"nombre":" "}]}`,
		`{"filas":[{"fila":1,"nombre":"a"},{"fila":1,"nombre":"b"}]}`} {
		if s, b := a.pedir("POST", ruta, mal); s != http.StatusBadRequest {
			t.Errorf("%s = %d %s", mal, s, b)
		}
	}

	apagada := nuevaAPICat(t, false)
	if s, b := apagada.pedir("POST", ruta, `{"filas":[{"fila":1,"nombre":"x"}]}`); s != http.StatusConflict {
		t.Errorf("IA apagada = %d %s", s, b)
	}
}
