package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
)

// RF-47: GET /api/ventas filtra por medio y cliente en la base, antes del límite.
func TestHTTPVentas_FiltrosMedioYCliente(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Galletitas", 150_000, "7790000000101")
	a.escanear("7790000000101")
	efectivo, _ := a.cobrarEfectivo(150_000)
	marta := a.crearCliente("Marta", 1_000_000, 0)
	a.escanear("7790000000101")
	a.asignarCliente(marta)
	if status, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":150000}]}`); status != http.StatusOK {
		t.Fatalf("fiado = %d %s", status, b)
	}

	ids := func(consulta string) []int64 {
		status, b := a.get("/api/ventas?" + consulta)
		if status != http.StatusOK {
			t.Fatalf("%s = %d %s", consulta, status, b)
		}
		var r struct {
			Ventas []struct {
				ID int64 `json:"id"`
			} `json:"ventas"`
		}
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatal(err)
		}
		out := []int64{}
		for _, v := range r.Ventas {
			out = append(out, v.ID)
		}
		return out
	}
	todas := ids("")
	if len(todas) != 2 || todas[1] != efectivo {
		t.Fatalf("todas = %v", todas)
	}
	fiada := todas[0]
	for consulta, quiero := range map[string][]int64{
		"medio=efectivo&limite=1":           {efectivo}, // no es la más nueva: el filtro va antes del límite
		"medio=fiado":                       {fiada},
		"medio=qr":                          {},
		fmt.Sprintf("cliente_id=%d", marta): {fiada},
		fmt.Sprintf("cliente_id=%d&medio=efectivo", marta):       {},
		fmt.Sprintf("cliente_id=%d&medio=fiado&limite=5", marta): {fiada},
		"cliente_id=9999": {},
	} {
		if got := ids(consulta); !slices.Equal(got, quiero) {
			t.Errorf("%s = %v; quiero %v", consulta, got, quiero)
		}
	}
	for _, mala := range []string{"medio=cheque", "cliente_id=0", "cliente_id=abc"} {
		if status, b := a.get("/api/ventas?" + mala); status != http.StatusBadRequest {
			t.Errorf("%s = %d %s", mala, status, b)
		}
	}
}
