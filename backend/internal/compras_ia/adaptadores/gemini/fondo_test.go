// RF-56, RNF-04, RNF-07, RNF-08 (quitar el fondo de la foto con IA): adaptador
// real de Gemini (API Interactions con salida de imagen) probado solo contra
// httptest.Server (plan T-PC5-04, «Puertos» y «Plan de pruebas»).
//   - La clave va solo en x-goog-api-key; nunca en la URL, el cuerpo ni el log.
//   - Cuerpo: model = modelo_imagen, store:false, input = [texto fijo, imagen
//     base64], response_format {type:image, mime_type:image/png,
//     background:transparent}; sin reintentos ni redirecciones.
//   - Respuesta: toma el primer content de tipo image de un step
//     model_output; lee como mucho 16 MiB.
//   - 401/403 y 400 con API_KEY_INVALID → clave rechazada; otros HTTP, 3xx,
//     red y timeout → no disponible; sin imagen, base64 roto, no completed o
//     más de 16 MiB → respuesta inválida.
//
// Firma que fija esta prueba: gemini.Config suma ModeloImagen string.
package gemini_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/gemini"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

const modeloImagen = "gemini-nano-banana-3"

// pngTransparente son bytes que el modelo devuelve (el adaptador no los valida: lo hace el servicio).
var pngTransparente = append([]byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}, bytes.Repeat([]byte{0x00, 0x7F, 0xFF, 0x10}, 64)...)

func entradaImagen() dominio.ImagenEntrada {
	return dominio.ImagenEntrada{MimeType: "image/jpeg", Datos: append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, bytes.Repeat([]byte{0x01, 0x02, 0x03}, 90)...)}
}

func (p *proveedor) clienteImagen(t *testing.T) *gemini.Cliente {
	t.Helper()
	return gemini.Nuevo(gemini.Config{
		Endpoint:        p.srv.URL + rutaAPI,
		Modelo:          modelo,
		ModeloImagen:    modeloImagen,
		APIRevision:     revisionAPI,
		MaxOutputTokens: maxTokens,
	}, &http.Client{Timeout: 10 * time.Second}, nil)
}

// respuestaImagen arma una Interactions con un paso de pensamiento, texto e imagen en model_output.
func respuestaImagen(estado string, contenidos ...map[string]any) []byte {
	b, _ := json.Marshal(map[string]any{
		"id": "int-456", "object": "interaction", "status": estado, "model": modeloImagen,
		"steps": []map[string]any{
			{"type": "thought", "content": []map[string]any{{"type": "text", "text": "pensando"}}},
			{"type": "model_output", "content": contenidos},
		},
	})
	return b
}

func contenidoImagen(datos []byte) map[string]any {
	return map[string]any{"type": "image", "mime_type": "image/png", "data": base64.StdEncoding.EncodeToString(datos)}
}

func contenidoTexto(s string) map[string]any { return map[string]any{"type": "text", "text": s} }

func respuestaImagenOK() []byte {
	return respuestaImagen("completed", contenidoTexto("Listo."), contenidoImagen(pngTransparente))
}

// RF-56 RNF-04: forma del pedido.
func TestGeminiFondo_Pedido(t *testing.T) {
	p := nuevoProveedor(t, responder(200, respuestaImagenOK()))
	entrada := entradaImagen()
	if _, err := p.clienteImagen(t).QuitarFondo(t.Context(), registro.Secreto(centinela), entrada); err != nil {
		t.Fatalf("QuitarFondo = %v", err)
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
	if cuerpo["model"] != modeloImagen {
		t.Errorf("model = %v; quiero modelo_imagen %q (no el de texto)", cuerpo["model"], modeloImagen)
	}
	if st, ok := cuerpo["store"]; !ok || st != false {
		t.Errorf("store = %v (presente=%v); quiero false explícito", st, ok)
	}
	entradas, _ := cuerpo["input"].([]any)
	if len(entradas) != 2 {
		t.Fatalf("input = %v; quiero [texto, imagen]", cuerpo["input"])
	}
	var texto string
	switch x := entradas[0].(type) {
	case string:
		texto = x
	case map[string]any:
		if x["type"] != "text" {
			t.Errorf("input[0].type = %v; quiero text", x["type"])
		}
		texto, _ = x["text"].(string)
	}
	if strings.TrimSpace(texto) == "" {
		t.Errorf("input[0] = %v; quiero un texto fijo con la instrucción", entradas[0])
	}
	img, _ := entradas[1].(map[string]any)
	if img["type"] != "image" || img["mime_type"] != entrada.MimeType {
		t.Errorf("input[1] = type %v mime_type %v; quiero image %s", img["type"], img["mime_type"], entrada.MimeType)
	}
	if got, err := base64.StdEncoding.DecodeString(fmt.Sprint(img["data"])); err != nil || !bytes.Equal(got, entrada.Datos) {
		t.Errorf("input[1].data no es la imagen enviada en base64 (err %v)", err)
	}
	rf, _ := cuerpo["response_format"].(map[string]any)
	if rf["type"] != "image" || rf["mime_type"] != "image/png" || rf["background"] != "transparent" {
		t.Errorf("response_format = %v; quiero {type:image, mime_type:image/png, background:transparent}", rf)
	}
	claves := map[string]bool{}
	clavesDe(cuerpo, claves)
	for _, prohibida := range []string{"temperature", "top_p", "top_k", "topP", "topK"} {
		if claves[prohibida] {
			t.Errorf("el pedido manda %s", prohibida)
		}
	}
}

// RF-56: devuelve los bytes de la primera imagen de model_output, ignorando texto y otros pasos.
func TestGeminiFondo_RespuestaOK(t *testing.T) {
	casos := map[string][]byte{
		"texto e imagen":           respuestaImagenOK(),
		"solo la imagen":           respuestaImagen("completed", contenidoImagen(pngTransparente)),
		"imagen antes del texto":   respuestaImagen("completed", contenidoImagen(pngTransparente), contenidoTexto("Listo.")),
		"dos imágenes: la primera": respuestaImagen("completed", contenidoImagen(pngTransparente), contenidoImagen([]byte("otra"))),
	}
	for nombre, cuerpo := range casos {
		t.Run(nombre, func(t *testing.T) {
			p := nuevoProveedor(t, responder(200, cuerpo))
			got, err := p.clienteImagen(t).QuitarFondo(t.Context(), registro.Secreto(centinela), entradaImagen())
			if err != nil || !bytes.Equal(got, pngTransparente) {
				t.Errorf("QuitarFondo = %d bytes, %v; quiero los %d bytes de la imagen", len(got), err, len(pngTransparente))
			}
		})
	}
}

// RF-56 RNF-04 RNF-06: clasificación de errores, sin reintentos y sin fuga.
func TestGeminiFondo_ClasificaErrores(t *testing.T) {
	grande, _ := json.Marshal(map[string]any{
		"status": "completed", "relleno": strings.Repeat("x", (16<<20)+1024),
		"steps": []map[string]any{{"type": "model_output", "content": []map[string]any{contenidoImagen(pngTransparente)}}},
	})
	imagenEnOtroPaso, _ := json.Marshal(map[string]any{
		"status": "completed", "steps": []map[string]any{
			{"type": "thought", "content": []map[string]any{contenidoImagen(pngTransparente)}},
			{"type": "model_output", "content": []map[string]any{contenidoTexto("no pude")}},
		},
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
		{"404 modelo", responder(404, cuerpoError("not_found", "modelo inexistente")), dominio.ErrLLMNoDisponible},
		{"429", responder(429, cuerpoError("resource_exhausted", "cuota")), dominio.ErrLLMNoDisponible},
		{"500", responder(500, cuerpoError(500, "interno")), dominio.ErrLLMNoDisponible},
		{"503", responder(503, cuerpoError("unavailable", "saturado")), dominio.ErrLLMNoDisponible},
		{"red cortada", corteDeRed, dominio.ErrLLMNoDisponible},
		{"incomplete", responder(200, respuestaImagen("incomplete", contenidoImagen(pngTransparente))), dominio.ErrLLMRespuestaInvalida},
		{"sin status", responder(200, []byte(`{"steps":[]}`)), dominio.ErrLLMRespuestaInvalida},
		{"cuerpo no JSON", responder(200, []byte("<html>"+marcaCuerpo+"</html>")), dominio.ErrLLMRespuestaInvalida},
		{"sin imagen (solo texto)", responder(200, respuestaImagen("completed", contenidoTexto("No puedo hacerlo "+marcaCuerpo))), dominio.ErrLLMRespuestaInvalida},
		{"sin contenido", responder(200, respuestaImagen("completed")), dominio.ErrLLMRespuestaInvalida},
		{"imagen solo en un paso que no es model_output", responder(200, imagenEnOtroPaso), dominio.ErrLLMRespuestaInvalida},
		{"base64 roto", responder(200, respuestaImagen("completed",
			map[string]any{"type": "image", "mime_type": "image/png", "data": "@@@no-es-base64@@@"})), dominio.ErrLLMRespuestaInvalida},
		{"data vacío", responder(200, respuestaImagen("completed",
			map[string]any{"type": "image", "mime_type": "image/png", "data": ""})), dominio.ErrLLMRespuestaInvalida},
		{"imagen sin data", responder(200, respuestaImagen("completed",
			map[string]any{"type": "image", "mime_type": "image/png"})), dominio.ErrLLMRespuestaInvalida},
		{"respuesta de más de 16 MiB", responder(200, grande), dominio.ErrLLMRespuestaInvalida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := nuevoProveedor(t, c.atender)
			got, err := p.clienteImagen(t).QuitarFondo(t.Context(), registro.Secreto(centinela), entradaImagen())
			if !errors.Is(err, c.quiero) {
				t.Fatalf("error = %v; quiero %v", err, c.quiero)
			}
			for _, otro := range []error{dominio.ErrLLMClaveRechazada, dominio.ErrLLMNoDisponible, dominio.ErrLLMRespuestaInvalida} {
				if otro != c.quiero && errors.Is(err, otro) {
					t.Errorf("el error también es %v", otro)
				}
			}
			if got != nil {
				t.Errorf("devolvió %d bytes junto con el error", len(got))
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
				_, _ = w.Write(respuestaImagenOK())
			}))
			t.Cleanup(destino.Close)
			p := nuevoProveedor(t, func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, destino.URL+rutaAPI+"?robada=1", estado)
			})
			_, err := p.clienteImagen(t).QuitarFondo(t.Context(), registro.Secreto(centinela), entradaImagen())
			if !errors.Is(err, dominio.ErrLLMNoDisponible) {
				t.Errorf("error = %v; quiero ErrLLMNoDisponible", err)
			}
			if n := seguido.Load(); n != 0 {
				t.Errorf("siguió la redirección (%d pedidos al destino): la clave y la foto saldrían a otro lado", n)
			}
			revisarSinFuga(t, err)
		})
	}

	t.Run("timeout del contexto", func(t *testing.T) {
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
		_, err := p.clienteImagen(t).QuitarFondo(ctx, registro.Secreto(centinela), entradaImagen())
		if !errors.Is(err, dominio.ErrLLMNoDisponible) {
			t.Errorf("error = %v; quiero ErrLLMNoDisponible", err)
		}
		if d := time.Since(inicio); d > 5*time.Second {
			t.Errorf("tardó %v: no respetó el plazo del contexto", d)
		}
		revisarSinFuga(t, err)
	})
}

// RNF-04: con 401 y 500 que devuelven la clave en el cuerpo y las cabeceras,
// la clave no aparece en el error ni en el log; el 500 sí queda registrado.
func TestGeminiFondo_SinFuga(t *testing.T) {
	logger, log := capturarSlog(t)
	for _, estado := range []int{401, 500} {
		t.Run(fmt.Sprint(estado), func(t *testing.T) {
			p := nuevoProveedor(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("X-Eco-Clave", r.Header.Get("x-goog-api-key"))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(estado)
				_, _ = w.Write(cuerpoError(estado, "la clave "+r.Header.Get("x-goog-api-key")+" no sirve"))
			})
			c := gemini.Nuevo(gemini.Config{
				Endpoint: p.srv.URL + rutaAPI, Modelo: modelo, ModeloImagen: modeloImagen,
				APIRevision: revisionAPI, MaxOutputTokens: maxTokens,
			}, &http.Client{Timeout: 10 * time.Second}, logger)
			_, err := c.QuitarFondo(t.Context(), registro.Secreto(centinela), entradaImagen())
			if err == nil {
				t.Fatal("QuitarFondo = nil; quiero error")
			}
			revisarSinFuga(t, err)
		})
	}
	s := log.String()
	if s == "" {
		t.Errorf("el 500 no quedó en el logger inyectado:\n%s", s)
	}
	if strings.Contains(s, centinela) || strings.Contains(s, marcaCuerpo) {
		t.Errorf("el log lleva la clave o el cuerpo:\n%s", s)
	}
	// Tampoco la foto (base64) ni sus bytes.
	if strings.Contains(s, base64.StdEncoding.EncodeToString(entradaImagen().Datos)[:40]) {
		t.Errorf("el log lleva la foto en base64:\n%.300s", s)
	}
}
