// RF-22, RN-26, CP-66, CP-67 (T-PC5-06): contrato de GET /api/informes/rentabilidad y /mapa-productos.
package http_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestRentabilidadHTTP_Contrato(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Yerba", 1_000_000, "7790387000019")
	a.escanear("7790387000019")
	a.cobrarEfectivo(1_000_000)

	if s, _ := a.hacer("GET", "/api/informes/rentabilidad?desde=2026-12-01&hasta=2026-12-01", nil, nil, false); s != http.StatusUnauthorized {
		t.Errorf("sin sesión = %d; quiero 401", s)
	}
	s, b := a.get("/api/informes/rentabilidad?desde=2026-12-01&hasta=2026-12-01")
	if s != http.StatusOK {
		t.Fatalf("status %d: %s", s, b)
	}
	var r struct {
		Totales   map[string]int64 `json:"totales"`
		Productos []struct {
			Nombre       string `json:"nombre"`
			Monto        int64  `json:"monto_centavos"`
			Neta         int64  `json:"neta_centavos"`
			GananciaTipo string `json:"ganancia_tipo"`
			ComisionTipo string `json:"comision_tipo"`
		} `json:"productos"`
		Rubros []map[string]any `json:"rubros"`
		Aparte map[string]int64 `json:"comisiones_aparte"`
		Avisos []map[string]any `json:"avisos"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Productos) != 1 || r.Productos[0].Monto != 1_000_000 || r.Productos[0].ComisionTipo != "ninguna" ||
		r.Productos[0].GananciaTipo != "real" || r.Productos[0].Neta != r.Totales["ganancia_centavos"] ||
		r.Totales["comision_centavos"] != 0 || len(r.Rubros) != 1 || r.Avisos == nil || len(r.Aparte) != 3 {
		t.Fatalf("respuesta: %s", b)
	}
	for _, q := range []string{"", "desde=2026-12-02&hasta=2026-12-01", "desde=2026-01-01&hasta=2027-12-31", "desde=x&hasta=2026-12-01"} {
		if s, _ := a.get("/api/informes/rentabilidad?" + q); s != http.StatusBadRequest {
			t.Errorf("%q = %d; quiero 400", q, s)
		}
	}
}

func TestMapaHTTP_Dias(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Yerba", 1_000_000, "7790387000019")
	a.escanear("7790387000019")
	a.cobrarEfectivo(1_000_000)
	for _, dias := range []string{"30", "60"} {
		s, b := a.get("/api/informes/mapa-productos?dias=" + dias)
		var m struct {
			Dias      int `json:"dias"`
			Productos []struct {
				Categoria string `json:"categoria"`
				Tickets   int    `json:"tickets"`
			} `json:"productos"`
			Umbrales map[string]int64 `json:"umbrales"`
		}
		if s != http.StatusOK || json.Unmarshal(b, &m) != nil || len(m.Productos) != 1 || m.Productos[0].Tickets != 1 ||
			m.Umbrales["margen_alto_pb"] != 2500 {
			t.Fatalf("dias=%s: %d %s", dias, s, b)
		}
	}
	for _, q := range []string{"", "dias=45", "dias=x"} {
		if s, _ := a.get("/api/informes/mapa-productos?" + q); s != http.StatusBadRequest {
			t.Errorf("%q = %d; quiero 400", q, s)
		}
	}
}
