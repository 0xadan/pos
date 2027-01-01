package http_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/backups/dominio"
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

// FIX-20270101-copias, RF-25: cada copia dice si su archivo sigue en la PC; la fila queda aunque ya no esté.
func TestCopias_EnDisco_RF25(t *testing.T) {
	a := nuevaAPI(t)
	borrada, sigue := a.registrar(7), a.registrar(8)
	enDisco := func() map[int64]bool {
		t.Helper()
		var l struct {
			Backups []struct {
				ID      int64  `json:"id"`
				Archivo string `json:"archivo"`
				EnDisco *bool  `json:"en_disco"`
			} `json:"backups"`
		}
		if err := json.Unmarshal(a.esperar(http.StatusOK, "GET", "/api/backups", nil), &l); err != nil {
			t.Fatal(err)
		}
		out := map[int64]bool{}
		for _, b := range l.Backups {
			if b.EnDisco == nil {
				t.Fatalf("la copia %d no trae en_disco", b.ID)
			}
			out[b.ID] = *b.EnDisco
			if b.ID == borrada && *b.EnDisco {
				if err := os.Remove(filepath.Join(a.dir, b.Archivo)); err != nil {
					t.Fatal(err)
				}
			}
		}
		return out
	}
	if e := enDisco(); len(e) != 2 || !e[borrada] || !e[sigue] {
		t.Fatalf("con los dos archivos, en_disco = %v; quiero los dos en true", e)
	}
	if e := enDisco(); len(e) != 2 || e[borrada] || !e[sigue] {
		t.Errorf("sin el archivo de la %d, en_disco = %v; quiero solo la %d en true", borrada, e, sigue)
	}
}

// Una copia que no se pudo hacer no tiene archivo: el nombre vacío no puede confundirse con la carpeta.
func TestCopias_EnDiscoSinArchivo_RF25(t *testing.T) {
	a := nuevaAPI(t)
	if a.svc.EnDisco(dominio.Backup{Estado: dominio.BackupFallido}) {
		t.Error("una copia FALLIDO no está en la PC")
	}
}
