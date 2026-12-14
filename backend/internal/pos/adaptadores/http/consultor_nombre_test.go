// T-DIS-04 (relevamiento §16.3), RF-30: el consultor de precios (V) busca
// también por nombre y funciona sin turno abierto, como el consultor por
// código. Misma forma que GET /api/caja/busqueda.
//
//	GET /api/caja/consultor?q=<texto> → 200 {"resultados":[…], "hay_mas": bool}
//	    (búsqueda «articulo»: nombre, marca o código; sin turno; no escribe nada)
//	400 datos_invalidos si q falta o es muy corto (la regla de la búsqueda).
package http_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
)

// RF-30 T-DIS-04
func TestGetConsultorPorNombre_SinTurno(t *testing.T) {
	a := nuevaAPI(t, false) // sin turno abierto
	yerba := a.sembrarCompleto("Yerba Mate 1 kg", sp("Playadito"), nil, 450_000, codigoSemilla{"7793704000928", 1, nil})
	a.sembrarCompleto("Fideos moñito", nil, nil, 120_000)

	r := a.get("/api/caja/consultor?"+url.Values{"q": {"yerba"}}.Encode()).quiere(t, http.StatusOK)
	var out respuestaBusquedaJSON
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		t.Fatal(err)
	}
	if out.HayMas == nil || len(out.Resultados) != 1 || out.Resultados[0].ProductoID != yerba ||
		out.Resultados[0].PrecioVentaCentavos == nil || *out.Resultados[0].PrecioVentaCentavos != 450_000 {
		t.Fatalf("consultor por nombre = %s", r.cuerpo)
	}
	// Por marca también (búsqueda de artículo).
	r = a.get("/api/caja/consultor?q=playadito").quiere(t, http.StatusOK)
	if err := json.Unmarshal(r.cuerpo, &out); err != nil || len(out.Resultados) != 1 {
		t.Fatalf("por marca = %s", r.cuerpo)
	}
	if cod := a.get("/api/caja/consultor").quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
		t.Errorf("sin q = %s; quiero datos_invalidos", cod)
	}
	// El consultor por código sigue igual.
	a.get("/api/caja/consultor/7793704000928?origen=teclado").quiere(t, http.StatusOK)
}
