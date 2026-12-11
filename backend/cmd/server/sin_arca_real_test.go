// RF-09 (T-PC3-01) y CLAUDE.md "Pruebas automáticas": ninguna prueba habla con ARCA
// (WSAA/WSFE, producción ni homologación). Las ayudas de cmd/server fijan POS_ARCA=falso,
// igual que `make dev-backend` y el servidor de Playwright (frontend/e2e/servidor.sh).
// Modelo: sin_ean_real_test.go.
//
// Contrato fijado: POS_ARCA = homologacion (por defecto en producción) | produccion | falso;
// cualquier otro valor corta el arranque nombrando POS_ARCA. Con "falso", GET /api/fiscal/cuits
// responde 200 con "entorno":"falso".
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

	fiscalfalso "pos/backend/internal/fiscal/adaptadores/falso"
)

// RF-09
func TestSinARCAReal(t *testing.T) {
	t.Run("las ayudas de cmd/server usan el WSAA falso", func(t *testing.T) {
		if got := entorno(nil)("POS_ARCA"); got != "falso" {
			t.Fatalf("entorno(nil)(POS_ARCA) = %q; quiero falso", got)
		}
		if got := entorno(map[string]string{"POS_ARCA": "homologacion"})("POS_ARCA"); got != "homologacion" {
			t.Fatalf("con POS_ARCA explícita = %q; quiero homologacion", got)
		}
	})

	t.Run("wsfeDe(falso) devuelve el WSFE falso y los otros modos no", func(t *testing.T) {
		if _, ok := wsfeDe("falso").(*fiscalfalso.WSFE); !ok {
			t.Errorf("wsfeDe(falso) = %T; quiero *falso.WSFE", wsfeDe("falso"))
		}
		for _, modo := range []string{"homologacion", "produccion"} {
			w := wsfeDe(modo)
			if w == nil {
				t.Fatalf("wsfeDe(%s) = nil; quiero el cliente real", modo)
			}
			if _, ok := w.(*fiscalfalso.WSFE); ok {
				t.Errorf("wsfeDe(%s) devolvió el falso", modo)
			}
		}
	})

	t.Run("ninguna prueba del backend nombra un host de ARCA", func(t *testing.T) {
		// Armados por partes para que este archivo no se encuentre a sí mismo.
		prohibidas := []string{"afip" + ".gov.ar", "arca" + ".gob.ar"}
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
			for _, h := range prohibidas {
				if strings.Contains(string(b), h) {
					t.Errorf("%s nombra %s: las pruebas usan el WSAA falso o httptest", p, h)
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

	t.Run("make dev-backend y el servidor de Playwright fijan POS_ARCA=falso", func(t *testing.T) {
		receta := recetaMake(t, filepath.Join(raizRepo, "Makefile"), "dev-backend")
		if !strings.Contains(receta, "POS_ARCA=falso") {
			t.Errorf("la receta dev-backend del Makefile no fija POS_ARCA=falso:\n%s", receta)
		}
		sh, err := os.ReadFile(filepath.Join(raizRepo, "frontend", "e2e", "servidor.sh"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(sh), "export POS_ARCA=falso") {
			t.Error("frontend/e2e/servidor.sh no exporta POS_ARCA=falso")
		}
	})

	t.Run("POS_ARCA inválida no arranca", func(t *testing.T) {
		env, _ := envBase(t)
		env["POS_ARCA"] = "afip"
		if salida := esperarError(t, env); !strings.Contains(salida, "POS_ARCA") {
			t.Errorf("stderr no nombra POS_ARCA:\n%s", salida)
		}
	})

	t.Run("con POS_ARCA=falso el endpoint fiscal usa el falso", func(t *testing.T) {
		env, dir := envBase(t)
		e := arrancar(t, env)
		defer apagar(t, e)
		c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}, cookie: sembrarSesion(t, dir)}
		s, b := c.pedir("GET", "/api/fiscal/cuits", nil, nil)
		if s != http.StatusOK {
			t.Fatalf("GET /api/fiscal/cuits = %d %s", s, b)
		}
		var r struct {
			Entorno string            `json:"entorno"`
			Cuits   []json.RawMessage `json:"cuits"`
		}
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatalf("respuesta %s: %v", b, err)
		}
		if r.Entorno != "falso" || r.Cuits == nil {
			t.Errorf("GET /api/fiscal/cuits = %s; quiero entorno falso y la lista de CUITs (aunque esté vacía)", b)
		}
	})
}
