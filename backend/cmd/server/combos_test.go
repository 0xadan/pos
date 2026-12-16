package main

import (
	"os"
	"path/filepath"
	"testing"

	ofdom "pos/backend/internal/ofertas/dominio"
)

// RF-85 a (T-PC5-12): config/combos.json. Sin archivo rigen los valores iniciales ({5, 20, 30}); los campos ausentes toman
// el valor inicial; uno inválido, desconocido o con datos de más da error (main usa el defecto, ADR 0075).
//
// API que dev-backend tiene que crear en cmd/server/combos.go:
//
//	func decodificarConfigCombos(b []byte) (ofdom.ConfigCombos, error)
//	func cargarConfigCombos(ruta string) (ofdom.ConfigCombos, error)
func TestConfigCombos_SinArchivoPorDefecto(t *testing.T) {
	c, err := cargarConfigCombos(filepath.Join(t.TempDir(), "no-existe.json"))
	if err != nil || c != ofdom.ConfigCombosPorDefecto() || c.MinimoTickets != 5 || c.MaximoSugerencias != 20 || c.VigenciaDias != 30 {
		t.Fatalf("%+v %v", c, err)
	}
	c, err = decodificarConfigCombos([]byte(`{"minimo_tickets": 8}`))
	if err != nil || c.MinimoTickets != 8 || c.MaximoSugerencias != 20 || c.VigenciaDias != 30 {
		t.Fatalf("campo ausente toma el inicial: %+v %v", c, err)
	}
	ruta := filepath.Join(t.TempDir(), "combos.json")
	if err := os.WriteFile(ruta, []byte(`{"minimo_tickets":5,"maximo_sugerencias":20,"vigencia_dias":30}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if c, err = cargarConfigCombos(ruta); err != nil || c != ofdom.ConfigCombosPorDefecto() {
		t.Fatalf("archivo del repositorio: %+v %v", c, err)
	}
}

func TestConfigCombos_InvalidoDaError(t *testing.T) {
	for _, mal := range []string{`{`, `{"minimo_tickets": 0}`, `{"maximo_sugerencias": -1}`, `{"vigencia_dias": 0}`, `{"otro": 1}`, `{} {}`, `{"minimo_tickets": "5"}`} {
		if _, err := decodificarConfigCombos([]byte(mal)); err == nil {
			t.Errorf("%s debería fallar", mal)
		}
	}
	ruta := filepath.Join(t.TempDir(), "combos.json")
	if err := os.WriteFile(ruta, []byte(`{"vigencia_dias": 0}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := cargarConfigCombos(ruta); err == nil {
		t.Error("un combos.json inválido en disco tiene que dar error")
	}
}
