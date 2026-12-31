// RF-82, RN-21, RN-24, T-NUE-156: lista y prueba de modelos contra un servidor local.
package gemini_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/gemini"
	"pos/backend/internal/compras_ia/dominio"
)

func clienteModelos(t *testing.T, atender http.HandlerFunc) *gemini.Cliente {
	t.Helper()
	srv := httptest.NewServer(atender)
	t.Cleanup(srv.Close)
	return gemini.Nuevo(gemini.Config{Endpoint: srv.URL + rutaAPI, Modelo: modelo, APIRevision: revisionAPI,
		MaxOutputTokens: 8192, ListaMaxOutputTokens: 65536}, &http.Client{Timeout: 10 * time.Second}, nil)
}

func TestListarModelos(t *testing.T) {
	const secreto = "AIza-secreta"
	pedidos := 0
	cli := clienteModelos(t, func(w http.ResponseWriter, r *http.Request) {
		pedidos++
		if r.Method != http.MethodGet || r.URL.Path != "/v1beta/models" || r.Header.Get("x-goog-api-key") != secreto ||
			strings.Contains(r.URL.String(), secreto) {
			t.Errorf("pedido %s %s", r.Method, r.URL)
		}
		if b, _ := io.ReadAll(r.Body); len(b) != 0 {
			t.Errorf("el GET manda cuerpo: %s", b)
		}
		m := func(n string, metodos ...string) map[string]any {
			return map[string]any{"name": "models/" + n, "displayName": "D " + n, "supportedGenerationMethods": metodos}
		}
		if r.URL.Query().Get("pageToken") == "" {
			_ = json.NewEncoder(w).Encode(map[string]any{"nextPageToken": "2", "models": []any{
				m("gemini-9-flash", "generateContent"), m("gemini-9-flash-image", "generateContent"),
				m("gemini-9-flash-tts", "generateContent"), m("gemini-embedding-1", "embedContent"),
				m("gemma-4-31b-it", "generateContent"),
			}})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"models": []any{m("gemini-nano-banana-9", "generateContent")}})
	})
	l, err := cli.ListarModelos(t.Context(), secreto)
	if err != nil || pedidos != 2 {
		t.Fatalf("%v; %d pedidos", err, pedidos)
	}
	var texto, imagen []string
	for _, m := range l {
		if m.Texto {
			texto = append(texto, m.ID)
		}
		if m.Imagen {
			imagen = append(imagen, m.ID)
		}
	}
	if strings.Join(texto, ",") != "gemini-9-flash" || strings.Join(imagen, ",") != "gemini-9-flash-image,gemini-nano-banana-9" {
		t.Fatalf("texto %v imagen %v", texto, imagen)
	}
}

func TestProbarModelo(t *testing.T) {
	funcion := `{"status":"requires_action","steps":[{"type":"function_call","id":"1","name":"prueba","arguments":{}}]}`
	texto := func(s string) string {
		b, _ := json.Marshal(s)
		return `{"status":"completed","steps":[{"type":"model_output","content":[{"type":"text","text":` + string(b) + `}]}]}`
	}
	casos := []struct {
		nombre   string
		estado   int
		primero  string
		segundo  string
		quiero   error
		nPedidos int
	}{
		{"anda", 200, funcion, texto(`{"ok":true}`), nil, 2},
		{"no llama a la función", 200, texto("hola"), "", dominio.ErrModeloNoSirve, 1},
		{"sin salida estructurada", 200, funcion, texto("claro que sí"), dominio.ErrModeloNoSirve, 2},
		{"no existe", 404, "{}", "", dominio.ErrModeloNoExiste, 1},
		{"no acepta el pedido", 400, "{}", "", dominio.ErrModeloNoSirve, 1},
		{"sin cupo", 429, "{}", "", dominio.ErrModeloSinCupo, 1},
		{"caído", 503, "{}", "", dominio.ErrLLMNoDisponible, 1},
		{"clave", 403, "{}", "", dominio.ErrLLMClaveRechazada, 1},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var cuerpos []map[string]any
			cli := clienteModelos(t, func(w http.ResponseWriter, r *http.Request) {
				var m map[string]any
				_ = json.NewDecoder(r.Body).Decode(&m)
				cuerpos = append(cuerpos, m)
				w.WriteHeader(c.estado)
				if len(cuerpos) == 1 {
					_, _ = io.WriteString(w, c.primero)
					return
				}
				_, _ = io.WriteString(w, c.segundo)
			})
			err := cli.ProbarModelo(t.Context(), "clave", "gemini-9-flash")
			if !errors.Is(err, c.quiero) || len(cuerpos) != c.nPedidos {
				t.Fatalf("error %v (quiero %v), %d pedidos", err, c.quiero, len(cuerpos))
			}
			for _, m := range cuerpos {
				if m["model"] != "gemini-9-flash" || m["store"] != false {
					t.Errorf("pedido %v", m)
				}
			}
		})
	}
}
