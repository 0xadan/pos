package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// RF-04 11.1: PUT /api/ventas/{id}/nota guarda la nota solo en el ticket abierto; la nota sobrevive a la espera.
func TestHTTP_NotaDelTicket(t *testing.T) {
	a := nuevaAPI(t, true)
	a.sembrarProducto("Galletitas", 80_000, "7790005000001")
	a.post("/api/caja/ticket/escanear", `{"codigo":"7790005000001","origen":"lector"}`).quiere(t, http.StatusOK)
	var actual struct {
		Venta ventaEsperaJSON `json:"venta"`
	}
	if err := json.Unmarshal(a.get("/api/caja/ticket").quiere(t, http.StatusOK).cuerpo, &actual); err != nil {
		t.Fatal(err)
	}
	ruta := fmt.Sprintf("/api/ventas/%d/nota", actual.Venta.ID)
	poner := func(ruta, cuerpo string) respuesta {
		return a.hacer(pedido{metodo: "PUT", ruta: ruta, cuerpo: &cuerpo})
	}

	if r := poner(ruta, `{"nota":" retira a las 18 "}`).quiere(t, http.StatusOK); !strings.Contains(string(r.cuerpo), `"nota":"retira a las 18"`) {
		t.Errorf("guardar = %s", r.cuerpo)
	}
	poner(ruta, fmt.Sprintf(`{"nota":%q}`, strings.Repeat("a", 121))).quiere(t, http.StatusBadRequest)
	poner("/api/ventas/9999/nota", `{"nota":"x"}`).quiere(t, http.StatusNotFound)

	a.post("/api/caja/ticket/espera", "").quiere(t, http.StatusOK)
	if cod := poner(ruta, `{"nota":"x"}`).quiere(t, http.StatusConflict).codigoError(t); cod != "transicion_invalida" {
		t.Errorf("nota en espera = %s", cod)
	}
	r := a.post(fmt.Sprintf("/api/caja/espera/%d/retomar", actual.Venta.ID), "").quiere(t, http.StatusOK)
	if !strings.Contains(string(r.cuerpo), `"nota":"retira a las 18"`) {
		t.Errorf("la nota no volvió con el ticket: %s", r.cuerpo)
	}
	if r := poner(ruta, `{"nota":""}`).quiere(t, http.StatusOK); !strings.Contains(string(r.cuerpo), `"nota":null`) {
		t.Errorf("borrar = %s", r.cuerpo)
	}
	// La base no deja cambiar la nota fuera del ticket en curso.
	a.post("/api/caja/ticket/espera", "").quiere(t, http.StatusOK)
	if _, err := a.base.Escritor().ExecContext(t.Context(), `UPDATE venta SET nota = 'x' WHERE id = ?`, actual.Venta.ID); err == nil {
		t.Error("la base dejó cambiar la nota de un ticket en espera")
	}
}
