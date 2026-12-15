// RN-24: bloque opcional "asistente" de config/ia.json (T-PC5-10, tanda 1).
// Cupo diario 1–200 (defecto 30). Sin enviar_costos (ajuste 1 de la ronda 1).
package servicio_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/servicio"
)

func conAsistente(bloque string) string {
	return strings.TrimSuffix(iaJSONValido, "}") + `,"asistente":` + bloque + "}"
}

// RN-24
func TestConfigIA_CupoDiarioAsistente(t *testing.T) {
	if got := servicio.ConfigPorDefecto().CupoDiario; got != 30 {
		t.Fatalf("cupo por defecto = %d; quiero 30", got)
	}
	validos := map[string]int{
		`{"cupo_diario":1}`:   1,
		`{"cupo_diario":30}`:  30,
		`{"cupo_diario":200}`: 200,
		`{}`:                  30,
	}
	for bloque, quiero := range validos {
		got, err := servicio.CargarConfig(escribirIA(t, conAsistente(bloque)))
		if err != nil || got.CupoDiario != quiero {
			t.Errorf("%s: cupo=%d err=%v; quiero %d", bloque, got.CupoDiario, err, quiero)
		}
	}
	got, err := servicio.CargarConfig(escribirIA(t, iaJSONValido))
	if err != nil || got.CupoDiario != 30 {
		t.Errorf("sin bloque: cupo=%d err=%v; quiero 30", got.CupoDiario, err)
	}
	malos := []string{
		`{"cupo_diario":0}`, `{"cupo_diario":201}`, `{"cupo_diario":-1}`, `{"cupo_diario":1.5}`,
		`{"cupo_diario":null}`, `{"cupo_diario":"30"}`,
		`{"enviar_costos":false}`, `{"cupo_diario":30,"extra":1}`, `null`,
	}
	for _, bloque := range malos {
		if _, err := servicio.CargarConfig(escribirIA(t, conAsistente(bloque))); err == nil {
			t.Errorf("%s: se aceptó", bloque)
		}
	}
}

// RN-24: el config/ia.json del repositorio trae el bloque y carga.
func TestConfigIA_RepoAsistente(t *testing.T) {
	ruta := filepath.Join("..", "..", "..", "..", "config", "ia.json")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"cupo_diario": 30`) || strings.Contains(string(b), "enviar_costos") {
		t.Errorf("ia.json del repo sin cupo_diario 30 o con enviar_costos:\n%s", b)
	}
	got, err := servicio.CargarConfig(ruta)
	if err != nil || got.CupoDiario != 30 {
		t.Errorf("CargarConfig(repo): cupo=%d err=%v", got.CupoDiario, err)
	}
}
