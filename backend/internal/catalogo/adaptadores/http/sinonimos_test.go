// API de sinónimos de búsqueda (RF-87, CP-65, T-PC5-11).
package http_test

import (
	"fmt"
	"net/http"
	"testing"
)

func TestAPI_Sinonimos_CP65(t *testing.T) {
	a := nuevaAPI(t, true)
	if l := a.pedir("GET", "/api/sinonimos", nil).quiere(t, 200).lista(t); len(l) != 0 {
		t.Errorf("al principio hay %v", l)
	}
	p := a.pedir("POST", "/api/sinonimos", map[string]any{
		"termino": "Cloro", "tipo": "PALABRA", "equivalente": "lavandina", "categoria_id": nil, "ambos_sentidos": true,
	}).quiere(t, http.StatusCreated).objeto(t)
	if p["termino"] != "cloro" || p["equivalente"] != "lavandina" || p["ambos_sentidos"] != true || p["activo"] != true || p["categoria_id"] != nil {
		t.Errorf("alta de palabra = %v", p)
	}
	var fiambreria int64
	for _, c := range a.pedir("GET", "/api/categorias", nil).quiere(t, 200).lista(t) {
		if c["nombre"] == "Fiambrería" {
			fiambreria = id(t, c)
		}
	}
	c := a.pedir("POST", "/api/sinonimos", map[string]any{
		"termino": "fiambre", "tipo": "CATEGORIA", "equivalente": nil, "categoria_id": fiambreria, "ambos_sentidos": false,
	}).quiere(t, http.StatusCreated).objeto(t)
	if c["categoria_nombre"] != "Fiambrería" || c["equivalente"] != nil {
		t.Errorf("alta de categoría = %v", c)
	}
	a.pedir("POST", "/api/sinonimos", map[string]any{
		"termino": "cloro", "tipo": "PALABRA", "equivalente": "lavandina", "categoria_id": nil, "ambos_sentidos": false,
	}).quiereError(t, 409, "sinonimo_repetido")
	a.pedir("POST", "/api/sinonimos", map[string]any{
		"termino": "dos palabras", "tipo": "PALABRA", "equivalente": "x", "categoria_id": nil, "ambos_sentidos": false,
	}).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", "/api/sinonimos", map[string]any{"termino": "x"}).quiereError(t, 400, "datos_invalidos")

	ruta := fmt.Sprintf("/api/sinonimos/%d", id(t, p))
	if o := a.pedir("POST", ruta+"/desactivar", nil).quiere(t, 200).objeto(t); o["activo"] != false {
		t.Errorf("desactivar = %v", o)
	}
	if l := a.pedir("GET", "/api/sinonimos?solo_activos=true", nil).quiere(t, 200).lista(t); len(l) != 1 {
		t.Errorf("solo activos = %v; quiero 1", l)
	}
	if l := a.pedir("GET", "/api/sinonimos", nil).quiere(t, 200).lista(t); len(l) != 2 {
		t.Errorf("todos = %v; quiero 2", l)
	}
	if o := a.pedir("POST", ruta+"/activar", nil).quiere(t, 200).objeto(t); o["activo"] != true {
		t.Errorf("activar = %v", o)
	}
	a.pedir("POST", "/api/sinonimos/99999/activar", nil).quiereError(t, 404, "no_existe")
}
