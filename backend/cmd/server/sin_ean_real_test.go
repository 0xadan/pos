// RF-12 (T-PC1-20) y CLAUDE.md "Pruebas automáticas": ninguna prueba consulta
// Open Food Facts real. Las ayudas de cmd/server fijan POS_EAN=falso, igual
// que `make dev-backend` y el servidor de Playwright (frontend/e2e/servidor.sh,
// que arranca playwright.config.ts). Modelo: sin_impresora_real_test.go.
package main

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// RF-12
func TestSinEANReal(t *testing.T) {
	t.Run("las ayudas de cmd/server usan el consultor falso", func(t *testing.T) {
		if got := entorno(nil)("POS_EAN"); got != "falso" {
			t.Fatalf("entorno(nil)(POS_EAN) = %q; quiero falso", got)
		}
		if got := entorno(map[string]string{"POS_EAN": "apagado"})("POS_EAN"); got != "apagado" {
			t.Fatalf("con POS_EAN explícita = %q; quiero apagado", got)
		}
	})

	t.Run("ninguna prueba del backend nombra el host real", func(t *testing.T) {
		// Armadas por partes para que este archivo no se encuentre a sí mismo. T-DIS-22 (ADR 0080): también las
		// otras bases de la familia y el host de Precios Claros.
		// ADR 0135: tampoco los catálogos ni las fotos de los supermercados.
		prohibidas := []string{"d3e6htiiul5ek9" + ".cloudfront", "carre" + "four.com.ar", "jum" + "bo.com.ar", "vtex" + "img.com"}
		for _, base := range []string{"food", "beauty", "products", "petfood"} {
			prohibidas = append(prohibidas, "open"+base+"facts"+".org")
		}
		revisados := 0
		err := filepath.WalkDir(filepath.Join(raizRepo, "backend"), func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(d.Name(), "_test.go") {
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			revisados++
			for _, prohibida := range prohibidas {
				if strings.Contains(string(b), prohibida) {
					t.Errorf("%s nombra %s: las pruebas usan el falso o httptest", p, prohibida)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if revisados < 50 {
			t.Fatalf("revisé solo %d archivos de prueba: ¿cambió la estructura del repositorio?", revisados)
		}
	})

	t.Run("make dev-backend y el servidor de Playwright fijan POS_EAN=falso", func(t *testing.T) {
		receta := recetaMake(t, filepath.Join(raizRepo, "Makefile"), "dev-backend")
		if !strings.Contains(receta, "POS_EAN=falso") {
			t.Errorf("la receta dev-backend del Makefile no fija POS_EAN=falso:\n%s", receta)
		}
		sh, err := os.ReadFile(filepath.Join(raizRepo, "frontend", "e2e", "servidor.sh"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(sh), "export POS_EAN=falso") {
			t.Error("frontend/e2e/servidor.sh no exporta POS_EAN=falso")
		}
	})

	t.Run("POS_EAN inválida no arranca", func(t *testing.T) {
		env, _ := envMigrada(t)
		env["POS_EAN"] = "off"
		if salida := esperarError(t, env); !strings.Contains(salida, "POS_EAN") {
			t.Errorf("stderr no nombra POS_EAN:\n%s", salida)
		}
	})

	t.Run("con POS_EAN=falso el endpoint usa el falso", func(t *testing.T) {
		env, dir := envMigrada(t)
		e := arrancar(t, env)
		defer apagar(t, e)
		c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}, cookie: sembrarSesion(t, dir)}
		s, b := c.pedir("GET", "/api/catalogo/ean/7790000000010", nil, nil)
		if s != http.StatusOK {
			t.Fatalf("GET /api/catalogo/ean = %d %s", s, b)
		}
		var r struct {
			Estado string `json:"estado"`
			Nombre string `json:"nombre"`
			Fuente string `json:"fuente"`
		}
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatalf("respuesta %s: %v", b, err)
		}
		if r.Estado != "encontrado" || r.Fuente != "falso" || r.Nombre != "Galletitas de agua 300 g" {
			t.Errorf("GET /api/catalogo/ean = %+v; quiero encontrado del falso", r)
		}
		// T-DIS-22 (RF-12, ADR 0080): el falso trae la fuente de cada dato y una foto sugerida que baja el
		// servidor (descargador falso: nada sale a la red).
		var ext struct {
			Fuentes      map[string]string `json:"fuentes"`
			FotoSugerida *struct {
				URL    string `json:"url"`
				Fuente string `json:"fuente"`
			} `json:"foto_sugerida"`
		}
		if err := json.Unmarshal(b, &ext); err != nil || ext.Fuentes["nombre"] != "falso" || ext.FotoSugerida == nil ||
			ext.FotoSugerida.URL != "/api/catalogo/ean/7790000000010/foto-sugerida" || ext.FotoSugerida.Fuente != "falso" {
			t.Fatalf("GET /api/catalogo/ean = %s; quiero fuentes y foto_sugerida del falso", b)
		}
		s, img := c.pedir("GET", ext.FotoSugerida.URL, nil, nil)
		if s != http.StatusOK || !strings.HasPrefix(string(img), "\x89PNG") {
			t.Errorf("GET %s = %d con %d bytes; quiero el PNG del falso", ext.FotoSugerida.URL, s, len(img))
		}
	})
}
