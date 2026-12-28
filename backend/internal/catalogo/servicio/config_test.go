// RF-49: carga estricta de config/importador_starpos.json y validación de sus
// reglas (equivalencias 01–09, referencia_inicial libre, max_archivo_bytes > 0).
// T-PC1-06.
package servicio_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

const configImportadorBase = `{
  "equivalencias": {
    "prefijos": {
      "Ver": "04",
      "HU": "05"
    },
    "exactos": {
      "01": "01",
      "02": "02",
      "000000002": "02"
    }
  },
  "sumar_iva_al_costo": true,
  "incluir_inactivos": false,
  "actualizar_existentes": false,
  "referencia_inicial": 4000,
  "max_archivo_bytes": 10485760
}`

func escribirConfigImportador(t *testing.T, contenido []byte) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "importador_starpos.json")
	if err := os.WriteFile(ruta, contenido, 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func mutarConfigImportador(t *testing.T, fn func(map[string]any)) []byte {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader([]byte(configImportadorBase)))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		t.Fatal(err)
	}
	fn(m)
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// RF-49: carga estricta de config/importador_starpos.json y rechazo de configs inválidas.
func TestCargarConfigImportador_ArchivoRealYValidacion(t *testing.T) {
	t.Run("config/importador_starpos.json del repositorio coincide con defaults", func(t *testing.T) {
		ruta := filepath.Join("..", "..", "..", "..", "config", "importador_starpos.json")
		if _, err := os.Stat(ruta); err != nil {
			t.Fatalf("falta config/importador_starpos.json en el repositorio: %v", err)
		}
		cfg, err := servicio.CargarConfigImportador(ruta)
		if err != nil {
			t.Fatalf("CargarConfigImportador(%s): %v", ruta, err)
		}
		def := dominio.ConfigImportadorPorDefecto()
		if !reflect.DeepEqual(cfg, def) {
			t.Errorf("config del repo = %+v; quiero igual a ConfigImportadorPorDefecto() = %+v", cfg, def)
		}
		if cfg.ReferenciaInicial != 50000 || cfg.MaxArchivoBytes != 10<<20 || !cfg.SumarIVAAlCosto || cfg.IncluirInactivos || cfg.ActualizarExistentes {
			t.Errorf("valores inesperados: %+v", cfg)
		}
	})

	invalidos := []struct {
		nombre string
		cambio func(map[string]any)
	}{
		{"campo desconocido raíz", func(m map[string]any) { m["extra"] = 1 }},
		{"campo desconocido en equivalencias", func(m map[string]any) { m["equivalencias"].(map[string]any)["otros"] = map[string]any{} }},
		{"falta referencia_inicial", func(m map[string]any) { delete(m, "referencia_inicial") }},
		{"falta sumar_iva_al_costo", func(m map[string]any) { delete(m, "sumar_iva_al_costo") }},
		{"falta equivalencias", func(m map[string]any) { delete(m, "equivalencias") }},
		{"destino prefijo fuera de 01-09 (10)", func(m map[string]any) { m["equivalencias"].(map[string]any)["prefijos"].(map[string]any)["X"] = "10" }},
		{"destino prefijo un dígito (4)", func(m map[string]any) { m["equivalencias"].(map[string]any)["prefijos"].(map[string]any)["X"] = "4" }},
		{"destino exacto fuera de 01-09 (00)", func(m map[string]any) { m["equivalencias"].(map[string]any)["exactos"].(map[string]any)["00"] = "00" }},
		{"clave prefijo vacía", func(m map[string]any) { m["equivalencias"].(map[string]any)["prefijos"].(map[string]any)[""] = "04" }},
		{"clave exacto vacía", func(m map[string]any) { m["equivalencias"].(map[string]any)["exactos"].(map[string]any)[""] = "01" }},
		{"referencia_inicial reservada 100", func(m map[string]any) { m["referencia_inicial"] = 100 }},
		{"referencia_inicial reservada 250", func(m map[string]any) { m["referencia_inicial"] = 250 }},
		{"referencia_inicial reservada 399", func(m map[string]any) { m["referencia_inicial"] = 399 }},
		{"referencia_inicial cero", func(m map[string]any) { m["referencia_inicial"] = 0 }},
		{"referencia_inicial negativa", func(m map[string]any) { m["referencia_inicial"] = -1 }},
		{"max_archivo_bytes cero", func(m map[string]any) { m["max_archivo_bytes"] = 0 }},
		{"max_archivo_bytes negativo", func(m map[string]any) { m["max_archivo_bytes"] = -100 }},
	}
	for _, c := range invalidos {
		t.Run("rechaza "+c.nombre, func(t *testing.T) {
			ruta := escribirConfigImportador(t, mutarConfigImportador(t, c.cambio))
			if _, err := servicio.CargarConfigImportador(ruta); err == nil {
				t.Errorf("CargarConfigImportador con %s devolvió nil; quiero error", c.nombre)
			}
		})
	}

	t.Run("JSON truncado, vacío, trailing o inexistente", func(t *testing.T) {
		for _, crudo := range []string{"", "null", "{", configImportadorBase + "\n{}"} {
			if _, err := servicio.CargarConfigImportador(escribirConfigImportador(t, []byte(crudo))); err == nil {
				t.Errorf("CargarConfigImportador(%q) = nil; quiero error", crudo)
			}
		}
		if _, err := servicio.CargarConfigImportador(filepath.Join(t.TempDir(), "no-existe.json")); err == nil {
			t.Error("CargarConfigImportador sobre archivo inexistente = nil; quiero error")
		}
	})
}
