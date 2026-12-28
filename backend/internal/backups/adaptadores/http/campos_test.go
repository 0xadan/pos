package http_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

// T-NUE-75, RF-25: cada copia dice de quién fue el turno y el estado de Drive, cuánto se subió.
func TestCopias_CajeroYEspacio_RF25(t *testing.T) {
	a := nuevaAPI(t)
	a.conectar()
	a.registrar(7)
	if _, err := a.svc.ProcesarSiguiente(a.conCaja()); err != nil {
		t.Fatal(err)
	}
	var e struct {
		Espacio *int64 `json:"espacio_usado_bytes"`
	}
	if err := json.Unmarshal(a.esperar(http.StatusOK, "GET", "/api/backups/drive", nil), &e); err != nil {
		t.Fatal(err)
	}
	if e.Espacio == nil || *e.Espacio != 1024 {
		t.Errorf("espacio_usado_bytes = %v; quiero 1024", e.Espacio)
	}
	var l struct {
		Backups []struct {
			Cajero *string `json:"cajero_nombre"`
			Subida struct {
				Estado   string `json:"estado"`
				Progreso *int   `json:"progreso_pb"`
			} `json:"subida"`
		} `json:"backups"`
	}
	if err := json.Unmarshal(a.esperar(http.StatusOK, "GET", "/api/backups", nil), &l); err != nil {
		t.Fatal(err)
	}
	if len(l.Backups) != 1 || l.Backups[0].Cajero == nil || l.Backups[0].Subida.Estado != "SUBIDO" || l.Backups[0].Subida.Progreso != nil {
		t.Fatalf("copias = %+v", l.Backups)
	}
}
