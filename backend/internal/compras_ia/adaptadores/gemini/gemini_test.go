// RF-62, RNF-04, RNF-06: adaptador real del LLM (Gemini, API Interactions)
// probado solo contra httptest.Server, nunca contra el endpoint real (plan
// T-PC1-07, "Reglas de diseño" y "Ajustes"; 01b-investigacion-gemini.md).
//   - La clave va solo en x-goog-api-key; nunca en la URL ni en el cuerpo.
//   - store:false, thinking_level "minimal", esquema JSON, Api-Revision, sin
//     temperature/top_p/top_k.
//   - Sin redirecciones ni reintentos; lee como mucho 1 MiB.
//   - 401/403 y 400 con API_KEY_INVALID → clave rechazada; otros HTTP, 3xx,
//     red y timeout → no disponible; 2xx no completed, JSON inválido o
//     campos de más → respuesta inválida.
//   - Los errores nunca llevan el cuerpo ni las cabeceras (ni la clave).
//
// Formato que fija esta prueba para el texto JSON que devuelve el modelo
// (lo pide el esquema): {"sugerencias":[{"producto_id","rubro_id",
// "categoria","marca","confianza"}]} con confianza en por ciento.
// T-PC1-07 (a).
package gemini_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/gemini"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

const (
	centinela   = "CLAVE-CENTINELA-T07"
	rutaAPI     = "/v1beta/interactions"
	modelo      = "gemini-3.5-flash-lite"
	revisionAPI = "2026-05-20"
	maxTokens   = 8192
	// marcaCuerpo aparece en los cuerpos de error del proveedor simulado:
	// no puede llegar a ningún error ni log.
	marcaCuerpo = "CUERPO-DEL-PROVEEDOR"
)

var _ dominio.LLM = (*gemini.Cliente)(nil)

func pedidoDePrueba() dominio.PedidoCategorizacion {
	return dominio.PedidoCategorizacion{
		Productos: []dominio.ProductoACategorizar{
			{ID: 101, Nombre: "Yerba Playadito 1kg", Marca: "", Categoria: "General"},
			{ID: 205, Nombre: "Leche entera 1L", Marca: "La Serenisima", Categoria: "General"},
		},
		Rubros: []dominio.RubroDisponible{
			{ID: 1, Nombre: "Almacén", Categorias: []string{"General", "Yerbas", "Lácteos"}},
			{ID: 2, Nombre: "Verdulería", Categorias: []string{"General"}},
		},
	}
}

// textoModelo es la salida JSON del modelo que acompaña a pedidoDePrueba.
const textoModelo = `{"sugerencias":[` +
	`{"producto_id":101,"rubro_id":1,"categoria":"Yerbas","marca":"Playadito","confianza":90},` +
	`{"producto_id":205,"rubro_id":1,"categoria":"Lácteos","marca":"La Serenísima","confianza":75}]}`

var sugerenciasEsperadas = []dominio.SugerenciaCruda{
	{ProductoID: 101, RubroID: 1, Categoria: "Yerbas", Marca: "Playadito", ConfianzaPct: 90},
	{ProductoID: 205, RubroID: 1, Categoria: "Lácteos", Marca: "La Serenísima", ConfianzaPct: 75},
}

// respuestaInteraccion arma el cuerpo de una respuesta de Interactions con
// el texto partido en varios model_output y un paso de otro tipo en el medio.
func respuestaInteraccion(estado string, partes ...string) []byte {
	pasos := []map[string]any{
		{"type": "thought", "content": []map[string]any{{"type": "text", "text": "pensando { no es JSON"}}},
	}
	for _, p := range partes {
		pasos = append(pasos, map[string]any{
			"type": "model_output", "content": []map[string]any{{"type": "text", "text": p}},
		})
	}
	b, _ := json.Marshal(map[string]any{
		"id": "int-123", "object": "interaction", "status": estado, "model": modelo,
		"steps": pasos, "usage": map[string]any{"total_tokens": 321},
	})
	return b
}

func respuestaOK() []byte {
	corte := len(textoModelo) / 2
	return respuestaInteraccion("completed", textoModelo[:corte], textoModelo[corte:])
}

// pedidoVisto es lo que recibió el servidor simulado.
type pedidoVisto struct {
	metodo, ruta, consulta string
	cabeceras              http.Header
	cuerpo                 []byte
}

type proveedor struct {
	srv     *httptest.Server
	mu      sync.Mutex
	vistos  []pedidoVisto
	llamado atomic.Int64
}

// nuevoProveedor levanta un httptest.Server que registra cada pedido a
// rutaAPI y responde con atender.
func nuevoProveedor(t *testing.T, atender http.HandlerFunc) *proveedor {
	t.Helper()
	p := &proveedor{}
	mux := http.NewServeMux()
	mux.HandleFunc(rutaAPI, func(w http.ResponseWriter, r *http.Request) {
		p.llamado.Add(1)
		cuerpo, _ := io.ReadAll(r.Body)
		p.mu.Lock()
		p.vistos = append(p.vistos, pedidoVisto{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), cuerpo})
		p.mu.Unlock()
		atender(w, r)
	})
	p.srv = httptest.NewServer(mux)
	t.Cleanup(p.srv.Close)
	return p
}

func (p *proveedor) cliente(t *testing.T) *gemini.Cliente {
	t.Helper()
	return p.clienteConLog(t, nil)
}

// clienteConLog arma el cliente con el logger inyectado (nil = descarta).
func (p *proveedor) clienteConLog(t *testing.T, logger *slog.Logger) *gemini.Cliente {
	t.Helper()
	return gemini.Nuevo(gemini.Config{
		Endpoint:        p.srv.URL + rutaAPI,
		Modelo:          modelo,
		APIRevision:     revisionAPI,
		MaxOutputTokens: maxTokens,
	}, &http.Client{Timeout: 10 * time.Second}, logger)
}

func (p *proveedor) unPedido(t *testing.T) pedidoVisto {
	t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.vistos) != 1 {
		t.Fatalf("el proveedor recibió %d pedidos; quiero 1", len(p.vistos))
	}
	return p.vistos[0]
}

func responder(estado int, cuerpo []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(estado)
		_, _ = w.Write(cuerpo)
	}
}

// clavesDe junta todas las claves de objetos de un JSON decodificado.
func clavesDe(v any, en map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, h := range x {
			en[k] = true
			clavesDe(h, en)
		}
	case []any:
		for _, h := range x {
			clavesDe(h, en)
		}
	}
}

// RF-62 RNF-04 RNF-06: forma del pedido.
func TestGemini_Pedido(t *testing.T) {
	p := nuevoProveedor(t, responder(200, respuestaOK()))
	if _, err := p.cliente(t).SugerirCategorias(t.Context(), registro.Secreto(centinela), pedidoDePrueba()); err != nil {
		t.Fatalf("SugerirCategorias = %v", err)
	}
	v := p.unPedido(t)

	if v.metodo != http.MethodPost || v.ruta != rutaAPI {
		t.Errorf("pedido = %s %s; quiero POST %s", v.metodo, v.ruta, rutaAPI)
	}
	if v.consulta != "" {
		t.Errorf("la URL lleva consulta %q; la clave nunca va en la URL", v.consulta)
	}
	if got := v.cabeceras.Get("x-goog-api-key"); got != centinela {
		t.Errorf("x-goog-api-key = %q; quiero la clave", got)
	}
	if got := v.cabeceras.Get("Api-Revision"); got != revisionAPI {
		t.Errorf("Api-Revision = %q; quiero %q", got, revisionAPI)
	}
	if ct := v.cabeceras.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q; quiero application/json", ct)
	}
	for nombre, valores := range v.cabeceras {
		if strings.EqualFold(nombre, "x-goog-api-key") {
			continue
		}
		for _, val := range valores {
			if strings.Contains(val, centinela) {
				t.Errorf("la clave aparece en la cabecera %s", nombre)
			}
		}
	}
	if bytes.Contains(v.cuerpo, []byte(centinela)) {
		t.Error("la clave aparece en el cuerpo del pedido")
	}

	var cuerpo map[string]any
	if err := json.Unmarshal(v.cuerpo, &cuerpo); err != nil {
		t.Fatalf("el cuerpo no es JSON: %v", err)
	}
	if cuerpo["model"] != modelo {
		t.Errorf("model = %v; quiero %q", cuerpo["model"], modelo)
	}
	if st, ok := cuerpo["store"]; !ok || st != false {
		t.Errorf("store = %v (presente=%v); quiero false explícito", st, ok)
	}
	if si, _ := cuerpo["system_instruction"].(string); strings.TrimSpace(si) == "" {
		t.Errorf("system_instruction = %v; quiero un texto", cuerpo["system_instruction"])
	}
	if _, ok := cuerpo["input"]; !ok {
		t.Error("falta input")
	}
	gc, _ := cuerpo["generation_config"].(map[string]any)
	if gc["thinking_level"] != "minimal" {
		t.Errorf("generation_config.thinking_level = %v; quiero minimal", gc["thinking_level"])
	}
	if gc["max_output_tokens"] != float64(maxTokens) {
		t.Errorf("generation_config.max_output_tokens = %v; quiero %d", gc["max_output_tokens"], maxTokens)
	}
	rf, _ := cuerpo["response_format"].(map[string]any)
	if rf["mime_type"] != "application/json" {
		t.Errorf("response_format.mime_type = %v; quiero application/json", rf["mime_type"])
	}
	if esquema, ok := rf["schema"].(map[string]any); !ok || len(esquema) == 0 {
		t.Errorf("response_format.schema = %v; quiero un esquema JSON", rf["schema"])
	}
	claves := map[string]bool{}
	clavesDe(cuerpo, claves)
	for _, prohibida := range []string{"temperature", "top_p", "top_k", "topP", "topK"} {
		if claves[prohibida] {
			t.Errorf("el pedido manda %s (el modelo no lo admite)", prohibida)
		}
	}
	// Solo nombre, marca y categoría de cada producto, y los rubros.
	for _, s := range []string{"Yerba Playadito 1kg", "Leche entera 1L", "La Serenisima", "Verdulería", "Yerbas", "101", "205"} {
		if !bytes.Contains(v.cuerpo, []byte(s)) {
			t.Errorf("el pedido no menciona %q", s)
		}
	}
}

// RF-62: concatena el texto de los pasos model_output (en orden) e ignora los
// demás pasos.
func TestGemini_RespuestaOK(t *testing.T) {
	p := nuevoProveedor(t, responder(200, respuestaOK()))
	got, err := p.cliente(t).SugerirCategorias(t.Context(), registro.Secreto(centinela), pedidoDePrueba())
	if err != nil {
		t.Fatalf("SugerirCategorias = %v", err)
	}
	if !reflect.DeepEqual(got, sugerenciasEsperadas) {
		t.Errorf("sugerencias =\n %+v\nquiero\n %+v", got, sugerenciasEsperadas)
	}

	t.Run("un solo model_output", func(t *testing.T) {
		p := nuevoProveedor(t, responder(200, respuestaInteraccion("completed", textoModelo)))
		got, err := p.cliente(t).SugerirCategorias(t.Context(), registro.Secreto(centinela), pedidoDePrueba())
		if err != nil || !reflect.DeepEqual(got, sugerenciasEsperadas) {
			t.Errorf("= %+v, %v", got, err)
		}
	})
	t.Run("sugerencias vacías", func(t *testing.T) {
		p := nuevoProveedor(t, responder(200, respuestaInteraccion("completed", `{"sugerencias":[]}`)))
		got, err := p.cliente(t).SugerirCategorias(t.Context(), registro.Secreto(centinela), pedidoDePrueba())
		if err != nil || len(got) != 0 {
			t.Errorf("= %+v, %v; quiero ninguna sin error", got, err)
		}
	})
}

// corteDeRed cierra la conexión sin responder.
func corteDeRed(w http.ResponseWriter, _ *http.Request) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		panic("sin Hijacker")
	}
	c, _, err := hj.Hijack()
	if err == nil {
		_ = c.Close()
	}
}

const cuerpoClaveInvalida = `{"error":{"code":400,"message":"API key not valid. Please pass a valid API key. ` + marcaCuerpo + `",` +
	`"status":"INVALID_ARGUMENT","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"API_KEY_INVALID","domain":"googleapis.com"}]}}`

func cuerpoError(code any, msj string) []byte {
	b, _ := json.Marshal(map[string]any{"error": map[string]any{"code": code, "message": msj + " " + marcaCuerpo}})
	return b
}

// RF-62 RNF-04 RNF-06: clasificación de errores.
func TestGemini_ClasificaErrores(t *testing.T) {
	relleno := strings.Repeat("x", (1<<20)+1024)
	grande, _ := json.Marshal(map[string]any{
		"status": "completed", "relleno": relleno,
		"steps": []map[string]any{{"type": "model_output", "content": []map[string]any{{"type": "text", "text": textoModelo}}}},
	})

	casos := []struct {
		nombre  string
		atender http.HandlerFunc
		quiero  error
	}{
		{"401", responder(401, cuerpoError("UNAUTHENTICATED", "clave mala "+centinela)), dominio.ErrLLMClaveRechazada},
		{"403", responder(403, cuerpoError(403, "sin permiso")), dominio.ErrLLMClaveRechazada},
		{"400 API_KEY_INVALID", responder(400, []byte(cuerpoClaveInvalida)), dominio.ErrLLMClaveRechazada},
		{"400 otro", responder(400, cuerpoError("invalid_request", "pedido mal armado")), dominio.ErrLLMNoDisponible},
		{"400 sin cuerpo JSON", responder(400, []byte("Bad Request "+marcaCuerpo)), dominio.ErrLLMNoDisponible},
		{"404 modelo", responder(404, cuerpoError("not_found", "modelo inexistente")), dominio.ErrLLMNoDisponible},
		{"429", responder(429, cuerpoError("resource_exhausted", "cuota")), dominio.ErrLLMNoDisponible},
		{"500", responder(500, cuerpoError(500, "interno")), dominio.ErrLLMNoDisponible},
		{"503", responder(503, cuerpoError("unavailable", "saturado")), dominio.ErrLLMNoDisponible},
		{"red cortada", corteDeRed, dominio.ErrLLMNoDisponible},
		{"incomplete", responder(200, respuestaInteraccion("incomplete", textoModelo[:30])), dominio.ErrLLMRespuestaInvalida},
		{"incomplete con JSON entero", responder(200, respuestaInteraccion("incomplete", textoModelo)), dominio.ErrLLMRespuestaInvalida},
		{"sin status", responder(200, []byte(`{"steps":[]}`)), dominio.ErrLLMRespuestaInvalida},
		{"cuerpo no JSON", responder(200, []byte("<html>"+marcaCuerpo+"</html>")), dominio.ErrLLMRespuestaInvalida},
		{"texto del modelo no JSON", responder(200, respuestaInteraccion("completed", "Claro, acá van: "+marcaCuerpo)), dominio.ErrLLMRespuestaInvalida},
		{"sin model_output", responder(200, respuestaInteraccion("completed")), dominio.ErrLLMRespuestaInvalida},
		{"campo de más en la sugerencia", responder(200, respuestaInteraccion("completed",
			`{"sugerencias":[{"producto_id":101,"rubro_id":1,"categoria":"Yerbas","marca":"","confianza":90,"precio":1}]}`)), dominio.ErrLLMRespuestaInvalida},
		{"campo de más arriba", responder(200, respuestaInteraccion("completed",
			`{"sugerencias":[],"nota":"`+marcaCuerpo+`"}`)), dominio.ErrLLMRespuestaInvalida},
		{"dos valores JSON", responder(200, respuestaInteraccion("completed", `{"sugerencias":[]}{"sugerencias":[]}`)), dominio.ErrLLMRespuestaInvalida},
		{"tipo equivocado", responder(200, respuestaInteraccion("completed",
			`{"sugerencias":[{"producto_id":"101","rubro_id":1,"categoria":"Yerbas","marca":"","confianza":90}]}`)), dominio.ErrLLMRespuestaInvalida},
		{"cuerpo de más de 1 MiB", responder(200, grande), dominio.ErrLLMRespuestaInvalida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := nuevoProveedor(t, c.atender)
			got, err := p.cliente(t).SugerirCategorias(t.Context(), registro.Secreto(centinela), pedidoDePrueba())
			if !errors.Is(err, c.quiero) {
				t.Fatalf("error = %v; quiero %v", err, c.quiero)
			}
			for _, otro := range []error{dominio.ErrLLMClaveRechazada, dominio.ErrLLMNoDisponible, dominio.ErrLLMRespuestaInvalida} {
				if otro != c.quiero && errors.Is(err, otro) {
					t.Errorf("el error también es %v", otro)
				}
			}
			if got != nil {
				t.Errorf("devolvió sugerencias junto con el error: %+v", got)
			}
			revisarSinFuga(t, err)
			if n := p.llamado.Load(); n != 1 {
				t.Errorf("el proveedor recibió %d pedidos; quiero 1 (sin reintentos)", n)
			}
		})
	}

	for _, estado := range []int{301, 302, 307, 308} {
		t.Run(fmt.Sprintf("redirección %d sin seguir", estado), func(t *testing.T) {
			var seguido atomic.Int64
			destino := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				seguido.Add(1)
				_, _ = w.Write(respuestaOK())
			}))
			t.Cleanup(destino.Close)
			p := nuevoProveedor(t, func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, destino.URL+rutaAPI+"?robada=1", estado)
			})
			_, err := p.cliente(t).SugerirCategorias(t.Context(), registro.Secreto(centinela), pedidoDePrueba())
			if !errors.Is(err, dominio.ErrLLMNoDisponible) {
				t.Errorf("error = %v; quiero ErrLLMNoDisponible", err)
			}
			if n := seguido.Load(); n != 0 {
				t.Errorf("siguió la redirección (%d pedidos al destino): la clave saldría a otro lado", n)
			}
			revisarSinFuga(t, err)
		})
	}

	t.Run("timeout", func(t *testing.T) {
		liberar := make(chan struct{})
		t.Cleanup(func() { close(liberar) })
		p := nuevoProveedor(t, func(_ http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
			case <-liberar:
			}
		})
		ctx, cancelar := context.WithTimeout(t.Context(), 200*time.Millisecond)
		defer cancelar()
		inicio := time.Now()
		_, err := p.cliente(t).SugerirCategorias(ctx, registro.Secreto(centinela), pedidoDePrueba())
		if !errors.Is(err, dominio.ErrLLMNoDisponible) {
			t.Errorf("error = %v; quiero ErrLLMNoDisponible", err)
		}
		if d := time.Since(inicio); d > 5*time.Second {
			t.Errorf("tardó %v: no respetó el plazo del contexto", d)
		}
		if n := p.llamado.Load(); n != 1 {
			t.Errorf("el proveedor recibió %d pedidos; quiero 1", n)
		}
		revisarSinFuga(t, err)
	})
}

// revisarSinFuga exige que el error no lleve la clave ni nada del cuerpo.
func revisarSinFuga(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		return
	}
	for _, s := range []string{err.Error(), fmt.Sprintf("%+v", err), fmt.Sprintf("%#v", err)} {
		for _, prohibido := range []string{centinela, marcaCuerpo, "API_KEY_INVALID", "UNAUTHENTICATED", "x-goog-api-key"} {
			if strings.Contains(s, prohibido) {
				t.Errorf("el error lleva %q: %s", prohibido, s)
			}
		}
	}
}

// capturarSlog arma un logger sin filtro de secretos (más estricto que el
// de registro.Nuevo) que escribe en el buffer, para inyectarlo al cliente.
func capturarSlog(t *testing.T) (*slog.Logger, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	return slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})), &buf
}

// RNF-04: con 401 y 500 que devuelven la clave en el cuerpo y en las
// cabeceras, la clave no aparece en el error ni en el log.
func TestGemini_SinFuga(t *testing.T) {
	logger, log := capturarSlog(t)
	for _, estado := range []int{401, 500} {
		t.Run(fmt.Sprint(estado), func(t *testing.T) {
			p := nuevoProveedor(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Eco-Clave", r.Header.Get("x-goog-api-key"))
				w.Header().Set("Www-Authenticate", "Bearer "+centinela)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(estado)
				_, _ = w.Write(cuerpoError(estado, "la clave "+r.Header.Get("x-goog-api-key")+" no sirve"))
			})
			_, err := p.clienteConLog(t, logger).SugerirCategorias(t.Context(), registro.Secreto(centinela), pedidoDePrueba())
			if err == nil {
				t.Fatal("SugerirCategorias = nil; quiero error")
			}
			revisarSinFuga(t, err)
		})
	}
	if !strings.Contains(log.String(), "ia: respuesta HTTP inesperada") {
		t.Errorf("el 500 no quedó en el logger inyectado:\n%s", log.String())
	}
	if s := log.String(); strings.Contains(s, centinela) || strings.Contains(s, marcaCuerpo) {
		t.Errorf("el log lleva la clave o el cuerpo:\n%s", s)
	}
}

// RNF-06: nunca reintenta (costo; "nunca reintentar a ciegas").
func TestGemini_SinReintentos(t *testing.T) {
	for _, estado := range []int{429, 500, 503} {
		t.Run(fmt.Sprint(estado), func(t *testing.T) {
			p := nuevoProveedor(t, responder(estado, cuerpoError(estado, "falla")))
			_, _ = p.cliente(t).SugerirCategorias(t.Context(), registro.Secreto(centinela), pedidoDePrueba())
			if n := p.llamado.Load(); n != 1 {
				t.Errorf("el proveedor recibió %d pedidos; quiero 1", n)
			}
		})
	}
	t.Run("red cortada", func(t *testing.T) {
		p := nuevoProveedor(t, corteDeRed)
		_, _ = p.cliente(t).SugerirCategorias(t.Context(), registro.Secreto(centinela), pedidoDePrueba())
		if n := p.llamado.Load(); n != 1 {
			t.Errorf("el proveedor recibió %d pedidos; quiero 1", n)
		}
	})
}
