// RNF-06 (el LLM se llama a pedido, con tope por llamada) y 10.1
// (configuración en config/): carga estricta de config/ia.json (plan
// T-PC1-07, "Datos"). Sin archivo, valores por defecto. Topes: endpoint
// https://, lote 1–100, timeout 5–300 s, tokens 256–65536. T-PC1-07 (a).
package servicio_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/servicio"
)

// porDefecto es el config/ia.json del plan.
var porDefecto = servicio.Config{
	Modelo:          "gemini-3.5-flash-lite",
	Endpoint:        "https://generativelanguage.googleapis.com/v1beta/interactions",
	APIRevision:     "2026-05-20",
	Lote:            50,
	TimeoutSegundos: 60,
	MaxOutputTokens: 8192,
	ModeloImagen:    "gemini-nano-banana-3",
	CupoDiario:      30,
	Borradores:      servicio.BorradoresPorDefecto(), // T-PC6-09
	// T-PC5-09 (RF-41, RN-24): boletas.
	BoletaConfianzaMinima: 80,
	BoletaLecturasPorDia:  30,
	FotoQuitarFondoPorDia: 30,
	ListaConfianzaMinima:  80,
	ListaLecturasPorDia:   30,
	ListaMaxOutputTokens:  65536,
}

const iaJSONValido = `{"modelo":"gemini-3.5-flash-lite","endpoint":"https://generativelanguage.googleapis.com/v1beta/interactions","api_revision":"2026-05-20","lote":50,"timeout_segundos":60,"max_output_tokens":8192}`

func escribirIA(t *testing.T, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "ia.json")
	if err := os.WriteFile(ruta, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// conCampo reemplaza el valor de un campo del JSON válido.
func conCampo(campo, valor string) string {
	inicio := strings.Index(iaJSONValido, `"`+campo+`":`)
	if inicio < 0 {
		panic("campo inexistente: " + campo)
	}
	desde := inicio + len(campo) + 3
	hasta := desde + strings.IndexAny(iaJSONValido[desde:], ",}")
	return iaJSONValido[:desde] + valor + iaJSONValido[hasta:]
}

// RNF-06 10.1
func TestConfigIA(t *testing.T) {
	t.Run("por defecto", func(t *testing.T) {
		if got := servicio.ConfigPorDefecto(); got != porDefecto {
			t.Errorf("ConfigPorDefecto = %+v; quiero %+v", got, porDefecto)
		}
	})

	t.Run("sin archivo = por defecto", func(t *testing.T) {
		got, err := servicio.CargarConfig(filepath.Join(t.TempDir(), "ia.json"))
		if err != nil {
			t.Fatalf("CargarConfig sin archivo: %v", err)
		}
		if got != porDefecto {
			t.Errorf("CargarConfig sin archivo = %+v; quiero %+v", got, porDefecto)
		}
	})

	t.Run("config/ia.json del repositorio", func(t *testing.T) {
		ruta := filepath.Join("..", "..", "..", "..", "config", "ia.json")
		if _, err := os.Stat(ruta); err != nil {
			t.Fatalf("falta config/ia.json en el repositorio: %v", err)
		}
		got, err := servicio.CargarConfig(ruta)
		if err != nil {
			t.Fatalf("CargarConfig(config/ia.json): %v", err)
		}
		if got != porDefecto {
			t.Errorf("config/ia.json = %+v; quiero los valores por defecto %+v", got, porDefecto)
		}
	})

	t.Run("archivo válido con otros valores", func(t *testing.T) {
		contenido := `{"modelo":"otro-modelo","endpoint":"https://ejemplo.invalid/v1beta/interactions","api_revision":"2026-06-01","lote":20,"timeout_segundos":30,"max_output_tokens":4096}`
		got, err := servicio.CargarConfig(escribirIA(t, contenido))
		if err != nil {
			t.Fatalf("CargarConfig: %v", err)
		}
		quiero := servicio.Config{Modelo: "otro-modelo", Endpoint: "https://ejemplo.invalid/v1beta/interactions",
			APIRevision: "2026-06-01", Lote: 20, TimeoutSegundos: 30, MaxOutputTokens: 4096, ModeloImagen: "gemini-nano-banana-3",
			CupoDiario: 30, BoletaConfianzaMinima: 80, BoletaLecturasPorDia: 30, FotoQuitarFondoPorDia: 30,
			ListaConfianzaMinima: 80, ListaLecturasPorDia: 30, ListaMaxOutputTokens: 65536, Borradores: servicio.BorradoresPorDefecto()}
		if got != quiero {
			t.Errorf("CargarConfig = %+v; quiero %+v", got, quiero)
		}
	})

	casos := []struct {
		nombre    string
		contenido string
		ok        bool
	}{
		{"válido", iaJSONValido, true},
		{"campo desconocido", strings.TrimSuffix(iaJSONValido, "}") + `,"temperatura":1}`, false},
		{"falta un campo", strings.Replace(iaJSONValido, `,"lote":50`, "", 1), false},
		{"campo nulo", conCampo("modelo", "null"), false},
		{"modelo vacío", conCampo("modelo", `""`), false},
		{"api_revision vacía", conCampo("api_revision", `""`), false},
		{"JSON roto", iaJSONValido[:20], false},
		{"dos objetos", iaJSONValido + iaJSONValido, false},
		{"no es objeto", `[]`, false},
		{"endpoint http", conCampo("endpoint", `"http://generativelanguage.googleapis.com/v1beta/interactions"`), false},
		{"endpoint sin esquema", conCampo("endpoint", `"generativelanguage.googleapis.com/v1beta/interactions"`), false},
		{"endpoint vacío", conCampo("endpoint", `""`), false},
		{"lote 0", conCampo("lote", "0"), false},
		{"lote 1", conCampo("lote", "1"), true},
		{"lote 100", conCampo("lote", "100"), true},
		{"lote 101", conCampo("lote", "101"), false},
		{"lote negativo", conCampo("lote", "-1"), false},
		{"lote decimal", conCampo("lote", "1.5"), false},
		{"timeout 4", conCampo("timeout_segundos", "4"), false},
		{"timeout 5", conCampo("timeout_segundos", "5"), true},
		{"timeout 300", conCampo("timeout_segundos", "300"), true},
		{"timeout 301", conCampo("timeout_segundos", "301"), false},
		{"tokens 255", conCampo("max_output_tokens", "255"), false},
		{"tokens 256", conCampo("max_output_tokens", "256"), true},
		{"tokens 65536", conCampo("max_output_tokens", "65536"), true},
		{"tokens 65537", conCampo("max_output_tokens", "65537"), false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := servicio.CargarConfig(escribirIA(t, c.contenido))
			if c.ok && err != nil {
				t.Errorf("CargarConfig(%s) = %v; quiero nil", c.nombre, err)
			}
			if !c.ok && err == nil {
				t.Errorf("CargarConfig(%s) = nil; quiero error", c.nombre)
			}
		})
	}
}
