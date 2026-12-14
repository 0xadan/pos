// T-DIS-04 (relevamiento §7.7), RF-35, RN-08: previa del ajuste. Calcula el
// ajuste y el total nuevo con la misma regla del dominio, sin aplicarlo, sin
// PIN y sin auditar.
//
//	POST /api/caja/ticket/ajustes/previa {"tipo","alcance","item_id"?,"modo","valor"}
//	→ 200 {"total_actual_centavos","ajuste_centavos","total_nuevo_centavos"} (ajuste con signo)
//	400 datos_invalidos con los mismos mensajes que POST /api/caja/ticket/ajustes.
package http_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

// RF-35 RN-08 T-DIS-04
func TestHTTPAjustePrevia(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Yerba", 2_320_000, "7790000000101")
	a.escanear("7790000000101")

	type previa struct {
		Actual int64 `json:"total_actual_centavos"`
		Ajuste int64 `json:"ajuste_centavos"`
		Nuevo  int64 `json:"total_nuevo_centavos"`
	}
	casos := []struct {
		nombre, cuerpo string
		want           previa
	}{
		{"descuento 10 %", `{"tipo":"DESCUENTO","alcance":"TOTAL","modo":"PORCENTAJE","valor":1000}`, previa{2_320_000, -232_000, 2_088_000}},
		{"recargo por importe", `{"tipo":"RECARGO","alcance":"TOTAL","modo":"IMPORTE","valor":50000}`, previa{2_320_000, 50_000, 2_370_000}},
		{"descuento 3,33 %", `{"tipo":"DESCUENTO","alcance":"TOTAL","modo":"PORCENTAJE","valor":333}`, previa{2_320_000, -77_256, 2_242_744}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s, b := a.post("/api/caja/ticket/ajustes/previa", c.cuerpo)
			var got previa
			if err := json.Unmarshal(b, &got); s != http.StatusOK || err != nil {
				t.Fatalf("previa = %d %s", s, b)
			}
			if got != c.want {
				t.Errorf("previa = %+v, quiero %+v", got, c.want)
			}
		})
	}

	// No aplica nada: el ticket sigue igual y sin líneas de ajuste.
	s, b := a.get("/api/caja/ticket")
	var tk struct {
		Venta struct {
			Total int64 `json:"total_final_centavos"`
			Items []struct {
				Tipo string `json:"tipo"`
			} `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &tk); s != http.StatusOK || err != nil {
		t.Fatalf("ticket = %d %s", s, b)
	}
	if tk.Venta.Total != 2_320_000 || len(tk.Venta.Items) != 1 {
		t.Errorf("la previa cambió el ticket: %s", b)
	}

	// Errores del dominio: el total no puede quedar en $0 o menos.
	if s, b := a.post("/api/caja/ticket/ajustes/previa", `{"tipo":"DESCUENTO","alcance":"TOTAL","modo":"PORCENTAJE","valor":10000}`); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
		t.Errorf("descuento del 100 %% = %d %s", s, b)
	}
	if s, b := a.post("/api/caja/ticket/ajustes/previa", `{"tipo":"DESCUENTO"}`); s != http.StatusBadRequest {
		t.Errorf("incompleto = %d %s", s, b)
	}
}
