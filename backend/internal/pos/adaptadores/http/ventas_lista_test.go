// T-DIS-04 (decisión 6): GET /api/ventas trae "medios" y "factura" por venta
// y acepta total_centavos (importe exacto, AND con los demás filtros).
//
//	GET /api/ventas?desde&hasta&numero_ticket&total_centavos&limite
//	→ {"ventas":[{…, "medios":["EFECTIVO"], "factura":"SIN"}]}
//	400 datos_invalidos si total_centavos no es un entero > 0.
package http_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

// RF-47 T-DIS-04
func TestHTTPVentas_MediosFacturaYTotal(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Galletitas", 150_000, "7790000000101")
	a.sembrarProducto("Fideos", 99_000, "7790000000102")
	a.escanear("7790000000101")
	id1, _ := a.cobrarEfectivo(150_000)
	a.escanear("7790000000102")
	a.cobrarEfectivo(99_000)

	type venta struct {
		ID      int64    `json:"id"`
		Medios  []string `json:"medios"`
		Factura string   `json:"factura"`
	}
	leer := func(ruta string) []venta {
		s, b := a.get(ruta)
		var r struct {
			Ventas []venta `json:"ventas"`
		}
		if err := json.Unmarshal(b, &r); s != http.StatusOK || err != nil {
			t.Fatalf("GET %s = %d %s", ruta, s, b)
		}
		return r.Ventas
	}
	todas := leer("/api/ventas")
	if len(todas) != 2 {
		t.Fatalf("ventas = %+v", todas)
	}
	for _, v := range todas {
		if !slices.Equal(v.Medios, []string{"EFECTIVO"}) || v.Factura != "SIN" {
			t.Errorf("venta %d: medios %v factura %q", v.ID, v.Medios, v.Factura)
		}
	}
	if solo := leer("/api/ventas?total_centavos=150000"); len(solo) != 1 || solo[0].ID != id1 {
		t.Fatalf("total_centavos=150000 → %+v", solo)
	}
	if nada := leer("/api/ventas?total_centavos=150001"); len(nada) != 0 {
		t.Fatalf("total_centavos=150001 → %+v", nada)
	}
	for _, malo := range []string{"0", "-5", "15,5", "abc"} {
		if s, b := a.get("/api/ventas?total_centavos=" + malo); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Errorf("total_centavos=%s → %d %s", malo, s, b)
		}
	}
}
