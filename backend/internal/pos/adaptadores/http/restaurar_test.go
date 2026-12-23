package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// RF-02, RN-21: deshacer el último renglón quitado mientras el ticket siga como quedó.
func TestHTTP_RestaurarRenglon(t *testing.T) {
	a := nuevaAPI(t, true)
	a.sembrarProducto("Galletitas", 80_000, "7790005000001")
	a.sembrarProducto("Coca-Cola 2.25L", 150_000, "7790895000997")
	ticket := func(r respuesta) ventaEsperaJSON {
		var cuerpo struct {
			Venta ventaEsperaJSON `json:"venta"`
		}
		if err := json.Unmarshal(r.cuerpo, &cuerpo); err != nil {
			t.Fatalf("%v (%s)", err, r.cuerpo)
		}
		return cuerpo.Venta
	}
	escanear := func(cod string) ventaEsperaJSON {
		a.post("/api/caja/ticket/escanear", `{"codigo":"`+cod+`","origen":"lector"}`).quiere(t, http.StatusOK)
		return ticket(a.get("/api/caja/ticket").quiere(t, http.StatusOK))
	}
	escanear("7790005000001")
	v := escanear("7790005000001")
	item := v.Items[0].ID
	supr := fmt.Sprintf("/api/caja/ticket/items/%d/supr", item)
	restaurar := fmt.Sprintf("/api/ventas/%d/items/%d/restaurar", v.ID, item)
	sinDeshacer := func(cuando string) {
		if cod := a.post(restaurar, "").quiere(t, http.StatusConflict).codigoError(t); cod != "sin_deshacer" {
			t.Errorf("%s: %s", cuando, cod)
		}
	}
	sinDeshacer("sin haber quitado nada")

	// Una unidad, y después la línea entera: deshacer vuelve un solo paso.
	for _, quiero := range []int64{2000, 1000} {
		a.post(supr, "").quiere(t, http.StatusOK)
		got := ticket(a.post(restaurar, "").quiere(t, http.StatusOK))
		if len(got.Items) != 1 || got.Items[0].CantidadMilesimas != quiero || got.TotalFinalCentavos != quiero*80 {
			t.Errorf("restaurado = %+v; quiero %d", got, quiero)
		}
		sinDeshacer("dos veces")
		if quiero == 2000 {
			a.post(supr, "").quiere(t, http.StatusOK)
		}
	}

	a.post(supr, "").quiere(t, http.StatusOK)
	escanear("7790895000997")
	sinDeshacer("después de agregar otro producto")

	var n int
	if err := a.base.Escritor().QueryRowContext(t.Context(),
		`SELECT count(*) FROM log_auditoria WHERE accion = 'ITEM_RESTAURADO' AND entidad_id = ?`, item).Scan(&n); err != nil || n != 2 {
		t.Errorf("auditoría = %d, %v", n, err)
	}
}
