// Lectura y respuesta JSON de la API (plan T-PC1-05 a, "API" y
// json.go): tope de 64 KiB, campos desconocidos rechazados, importes enteros
// en centavos (RNF-12: nunca decimales) y errores {"error":{"codigo","mensaje"}}.
// NuevoMux acepta registradores de rutas de cada módulo (RNF-07).
package servidor_test

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/shared/servidor"
)

type cuerpoPrueba struct {
	Nombre         string `json:"nombre"`
	PrecioCentavos int64  `json:"precio_centavos"`
	MargenPB       *int64 `json:"margen_pb"`
}

func pedido(cuerpo string) (*httptest.ResponseRecorder, *http.Request) {
	r := httptest.NewRequest(http.MethodPost, "/api/prueba", strings.NewReader(cuerpo))
	r.Header.Set("Content-Type", "application/json")
	return httptest.NewRecorder(), r
}

// cuerpoDe arma {"nombre":"aaa…"} de exactamente n bytes.
func cuerpoDe(n int) string {
	const marco = `{"nombre":""}`
	return `{"nombre":"` + strings.Repeat("a", n-len(marco)) + `"}`
}

func TestLeerJSON(t *testing.T) {
	t.Run("válido", func(t *testing.T) {
		w, r := pedido(`{"nombre":"Jamón cocido","precio_centavos":1200000,"margen_pb":null}`)
		var c cuerpoPrueba
		if err := servidor.LeerJSON(w, r, &c); err != nil {
			t.Fatalf("LeerJSON = %v", err)
		}
		if c.Nombre != "Jamón cocido" || c.PrecioCentavos != 1_200_000 || c.MargenPB != nil {
			t.Errorf("leído %+v", c)
		}
	})

	t.Run("64 KiB justos", func(t *testing.T) {
		w, r := pedido(cuerpoDe(64 << 10))
		var c cuerpoPrueba
		if err := servidor.LeerJSON(w, r, &c); err != nil {
			t.Errorf("cuerpo de 65536 bytes: %v; quiero aceptado", err)
		}
	})

	malos := map[string]string{
		"un byte más de 64 KiB":      cuerpoDe(64<<10 + 1),
		"campo desconocido":          `{"nombre":"x","origen":"IMPORTACION"}`,
		"centavos con decimales":     `{"nombre":"x","precio_centavos":1250.5}`,
		"centavos con .0":            `{"nombre":"x","precio_centavos":1250.0}`,
		"centavos en exponente":      `{"nombre":"x","precio_centavos":1e3}`,
		"centavos como texto":        `{"nombre":"x","precio_centavos":"1250"}`,
		"centavos fuera de int64":    `{"nombre":"x","precio_centavos":9223372036854775808}`,
		"dos valores":                `{"nombre":"x"} {"nombre":"y"}`,
		"JSON roto":                  `{"nombre":`,
		"vacío":                      ``,
		"arreglo en lugar de objeto": `[]`,
	}
	for nombre, cuerpo := range malos {
		t.Run("rechaza "+nombre, func(t *testing.T) {
			w, r := pedido(cuerpo)
			var c cuerpoPrueba
			if err := servidor.LeerJSON(w, r, &c); err == nil {
				t.Errorf("LeerJSON(%.60q) = nil; quiero error", cuerpo)
			}
		})
	}
}

// Formato de error de la API (plan T-PC1-04, ADR 0003; plan T-PC1-05 "API").
func TestResponderError_Formato(t *testing.T) {
	w := httptest.NewRecorder()
	servidor.ResponderError(w, http.StatusConflict, "plu_repetido", "Ese PLU ya lo tiene otro producto.")
	if w.Code != http.StatusConflict {
		t.Errorf("status = %d; quiero 409", w.Code)
	}
	if mt, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type")); mt != "application/json" {
		t.Errorf("Content-Type = %q", w.Header().Get("Content-Type"))
	}
	var cuerpo map[string]map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("cuerpo %q: %v", w.Body.String(), err)
	}
	e, ok := cuerpo["error"]
	if len(cuerpo) != 1 || !ok || len(e) != 2 || e["codigo"] != "plu_repetido" || e["mensaje"] != "Ese PLU ya lo tiene otro producto." {
		t.Errorf("cuerpo = %s; quiero {\"error\":{\"codigo\",\"mensaje\"}}", w.Body.String())
	}
}

// L1 (simulación 2026-12-29): el carácter nulo se rechaza al leer. Go lo cuenta como letra y SQLite no, así que un nombre
// que era solo eso pasaba la validación y la base lo frenaba con «Algo falló».
func TestLeerJSON_CaracterNulo_L1(t *testing.T) {
	for cuerpo, vale := range map[string]bool{
		`{"nombre":"\u0000"}`:       false,
		`{"nombre":"a\u0000b"}`:     false,
		`{"nombre":"\\\u0000"}`:     false, // barra escapada y después el nulo
		`{"nombre":"\\u0000"}`:      true,  // el texto \u0000 escrito tal cual, no el carácter
		`{"nombre":"\\\\u0000"}`:    true,
		`{"nombre":"\u00001"}`:      false,
		`{"nombre":"\u0001"}`:       true,
		`{"nombre":"Jamón cocido"}`: true,
	} {
		w, r := pedido(cuerpo)
		var c cuerpoPrueba
		if err := servidor.LeerJSON(w, r, &c); (err == nil) != vale {
			t.Errorf("LeerJSON(%s) = %v; quiero válido = %v", cuerpo, err, vale)
		}
	}
}

func TestResponderJSON(t *testing.T) {
	w := httptest.NewRecorder()
	servidor.ResponderJSON(w, http.StatusCreated, map[string]int64{"precio_kg_centavos": 1_200_000})
	if w.Code != http.StatusCreated {
		t.Errorf("status = %d; quiero 201", w.Code)
	}
	if mt, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type")); mt != "application/json" {
		t.Errorf("Content-Type = %q", w.Header().Get("Content-Type"))
	}
	if strings.TrimSpace(w.Body.String()) != `{"precio_kg_centavos":1200000}` {
		t.Errorf("cuerpo = %q", w.Body.String())
	}
}

// RNF-07: cada módulo registra sus rutas en el mux común; /salud sigue.
func TestNuevoMux_Registradores(t *testing.T) {
	var llamado int
	reg := func(mux *http.ServeMux) {
		llamado++
		mux.HandleFunc("GET /api/prueba", func(w http.ResponseWriter, _ *http.Request) {
			servidor.ResponderJSON(w, http.StatusOK, map[string]string{"ok": "si"})
		})
	}
	mux := servidor.NuevoMux("v", reg)
	if llamado != 1 {
		t.Errorf("registrador llamado %d veces; quiero 1", llamado)
	}
	for _, ruta := range []string{"/api/prueba", "/salud"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, ruta, nil))
		if w.Code != http.StatusOK {
			t.Errorf("GET %s = %d; quiero 200", ruta, w.Code)
		}
	}
}
