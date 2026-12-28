package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// RF-02, RN-21: POST /api/ventas/{id}/descartar cancela un ticket en espera sin retomarlo, lo audita
// como cancelación con su motivo y rechaza lo que no está en espera.
func TestHTTP_DescartarTicketEnEspera(t *testing.T) {
	a := nuevaAPI(t, true)
	a.sembrarProducto("Galletitas", 80_000, "7790005000001")
	a.post("/api/caja/ticket/escanear", `{"codigo":"7790005000001","origen":"lector"}`).quiere(t, http.StatusOK)
	var pausa struct {
		Pausada ventaEsperaJSON `json:"pausada"`
	}
	if err := json.Unmarshal(a.post("/api/caja/ticket/espera", "").quiere(t, http.StatusOK).cuerpo, &pausa); err != nil {
		t.Fatal(err)
	}
	ruta := fmt.Sprintf("/api/ventas/%d/descartar", pausa.Pausada.ID)

	for _, cuerpo := range []string{`{}`, `{"motivo":"porque sí"}`} {
		if cod := a.post(ruta, cuerpo).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s = %s", cuerpo, cod)
		}
	}
	a.post("/api/ventas/9999/descartar", `{"motivo":"otro"}`).quiere(t, http.StatusNotFound)
	a.post(ruta, `{"motivo":"no_lo_lleva"}`).quiere(t, http.StatusNoContent)
	if cod := a.post(ruta, `{"motivo":"no_lo_lleva"}`).quiere(t, http.StatusConflict).codigoError(t); cod != "transicion_invalida" {
		t.Errorf("descartar dos veces = %s", cod)
	}
	if r := a.get("/api/caja/espera").quiere(t, http.StatusOK); !strings.Contains(string(r.cuerpo), `"cantidad":0`) {
		t.Errorf("sigue en espera: %s", r.cuerpo)
	}

	var estado, motivo, detalle string
	var autorizado *int64
	if err := a.base.Escritor().QueryRowContext(t.Context(),
		`SELECT estado, motivo_cancelacion FROM venta WHERE id = ?`, pausa.Pausada.ID).Scan(&estado, &motivo); err != nil {
		t.Fatal(err)
	}
	if estado != "Cancelada" || motivo != "No lo lleva" {
		t.Errorf("venta = %s, %q", estado, motivo)
	}
	if err := a.base.Escritor().QueryRowContext(t.Context(),
		`SELECT detalle_json, autorizado_por FROM log_auditoria WHERE accion = 'TICKET_CANCELADO' AND entidad_id = ?`,
		pausa.Pausada.ID).Scan(&detalle, &autorizado); err != nil {
		t.Fatal(err)
	}
	if autorizado != nil || !strings.Contains(detalle, `"motivo":"No lo lleva"`) || !strings.Contains(detalle, `"en_espera":true`) {
		t.Errorf("auditoría = %s, autorizado %v", detalle, autorizado)
	}

	// El ticket abierto no se descarta por esta ruta.
	a.post("/api/caja/ticket/escanear", `{"codigo":"7790005000001","origen":"lector"}`).quiere(t, http.StatusOK)
	var actual struct {
		Venta ventaEsperaJSON `json:"venta"`
	}
	if err := json.Unmarshal(a.get("/api/caja/ticket").quiere(t, http.StatusOK).cuerpo, &actual); err != nil {
		t.Fatal(err)
	}
	a.post(fmt.Sprintf("/api/ventas/%d/descartar", actual.Venta.ID), `{"motivo":"otro"}`).quiere(t, http.StatusConflict)
}
