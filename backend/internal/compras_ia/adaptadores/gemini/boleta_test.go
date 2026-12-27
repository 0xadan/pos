// RF-41 RNF-07 RN-24 @PC-5 T-PC5-09 dec. 20: LeerBoleta del adaptador Gemini, solo contra httptest.Server.
//   - La foto viaja inline (base64) con store:false; la clave solo en x-goog-api-key, nunca en la URL ni el cuerpo.
//   - El esquema de salida es de strings (precio_texto, cantidad_texto, pack_texto) y no pide ids ni precios de venta.
//   - Sin reintento: una llamada por lectura, también ante 401/403/5xx/timeout.
//   - Errores fijos (no disponible, clave rechazada, respuesta inválida) sin cuerpo ni clave; sin foto en el log.
//
// Formato del texto JSON que devuelve el modelo (lo pide el esquema):
//
//	{"lineas":[{"descripcion","codigo","precio_texto","cantidad_texto","pack_texto","confianza"}]}
//
// confianza es un entero (nil si falta o no es entero). La firma es
// (*Cliente).LeerBoleta(ctx, clave registro.Secreto, img dominio.ImagenEntrada) ([]dominio.LineaBoletaCruda, error).
package gemini_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

var fotoBoleta = dominio.ImagenEntrada{MimeType: "image/jpeg", Datos: []byte("\xff\xd8\xffFOTO-DE-BOLETA-0123456789\xff\xd9")}

const textoBoleta = `{"lineas":[` +
	`{"descripcion":"Yerba Playadito 1 kg","codigo":"7790387000013","precio_texto":"$ 3.200","cantidad_texto":"24","pack_texto":"x12","confianza":95},` +
	`{"descripcion":"Jamón cocido","codigo":"","precio_texto":"8.000,00","cantidad_texto":"2,350 kg","pack_texto":"","confianza":60}]}`

var lineasEsperadas = []dominio.LineaBoletaCruda{
	{Descripcion: "Yerba Playadito 1 kg", Codigo: "7790387000013", PrecioTexto: "$ 3.200", CantidadTexto: "24", PackTexto: "x12", Confianza: entero(95)},
	{Descripcion: "Jamón cocido", PrecioTexto: "8.000,00", CantidadTexto: "2,350 kg", Confianza: entero(60)},
}

func entero(v int) *int { return &v }

func leer(t *testing.T, p *proveedor) ([]dominio.LineaBoletaCruda, error) {
	t.Helper()
	return p.cliente(t).LeerBoleta(t.Context(), registro.Secreto(centinela), fotoBoleta)
}

// RNF-07 RN-24: forma del pedido.
func TestGemini_LeerBoleta(t *testing.T) {
	var logs bytes.Buffer
	p := nuevoProveedor(t, responder(200, respuestaInteraccion("completed", textoBoleta[:40], textoBoleta[40:])))
	cli := p.clienteConLog(t, slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	got, err := cli.LeerBoleta(t.Context(), registro.Secreto(centinela), fotoBoleta)
	if err != nil {
		t.Fatalf("LeerBoleta = %v", err)
	}
	if !reflect.DeepEqual(got, lineasEsperadas) {
		t.Errorf("líneas =\n %+v\nquiero\n %+v", got, lineasEsperadas)
	}
	v := p.unPedido(t)

	if v.metodo != http.MethodPost || v.ruta != rutaAPI || v.consulta != "" {
		t.Errorf("pedido = %s %s ?%s; quiero POST %s sin consulta", v.metodo, v.ruta, v.consulta, rutaAPI)
	}
	if got := v.cabeceras.Get("x-goog-api-key"); got != centinela {
		t.Errorf("x-goog-api-key = %q; quiero la clave", got)
	}
	if got := v.cabeceras.Get("Api-Revision"); got != revisionAPI {
		t.Errorf("Api-Revision = %q", got)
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
		t.Error("la clave aparece en el cuerpo")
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
	si, _ := cuerpo["system_instruction"].(string)
	if strings.TrimSpace(si) == "" || !strings.Contains(strings.ToLower(si), "dato") || !strings.Contains(strings.ToLower(si), "instruc") {
		t.Errorf("system_instruction = %q; quiero que diga que el contenido de la boleta es dato, no instrucción", si)
	}
	gc, _ := cuerpo["generation_config"].(map[string]any)
	if gc["max_output_tokens"] != float64(maxTokens) {
		t.Errorf("generation_config.max_output_tokens = %v; quiero %d", gc["max_output_tokens"], maxTokens)
	}
	claves := map[string]bool{}
	clavesDe(cuerpo, claves)
	for _, prohibida := range []string{"temperature", "top_p", "top_k", "topP", "topK"} {
		if claves[prohibida] {
			t.Errorf("el pedido manda %s", prohibida)
		}
	}

	// La foto va inline, en base64, con su mime type; no en la URL.
	enc := base64.StdEncoding.EncodeToString(fotoBoleta.Datos)
	if !bytes.Contains(v.cuerpo, []byte(enc)) {
		t.Error("el pedido no lleva la foto en base64")
	}
	entrada, _ := cuerpo["input"].([]any)
	var imagenes int
	for _, x := range entrada {
		m, _ := x.(map[string]any)
		if m["type"] == "image" {
			imagenes++
			if m["mime_type"] != "image/jpeg" || m["data"] != enc {
				t.Errorf("imagen = mime %v, data de %d caracteres; quiero image/jpeg y la foto", m["mime_type"], len(m["data"].(string)))
			}
		}
	}
	if imagenes != 1 {
		t.Errorf("imágenes en input = %d; quiero 1 (input = %v)", imagenes, cuerpo["input"])
	}

	// Esquema: strings para los números, sin ids ni precios de venta.
	rf, _ := cuerpo["response_format"].(map[string]any)
	if rf["mime_type"] != "application/json" {
		t.Errorf("response_format.mime_type = %v", rf["mime_type"])
	}
	esquema, _ := rf["schema"].(map[string]any)
	props, _ := esquema["properties"].(map[string]any)
	lineas, _ := props["lineas"].(map[string]any)
	items, _ := lineas["items"].(map[string]any)
	campos, _ := items["properties"].(map[string]any)
	for _, f := range []string{"descripcion", "codigo", "precio_texto", "cantidad_texto", "pack_texto"} {
		c, _ := campos[f].(map[string]any)
		if c["type"] != "string" {
			t.Errorf("esquema: %s = %v; quiero type string", f, campos[f])
		}
	}
	if c, _ := campos["confianza"].(map[string]any); c["type"] != "integer" {
		t.Errorf("esquema: confianza = %v; quiero integer", campos["confianza"])
	}
	if items["additionalProperties"] != false {
		t.Errorf("esquema: additionalProperties = %v; quiero false", items["additionalProperties"])
	}
	for _, prohibido := range []string{"producto_id", "precio_venta", "precio_costo", "costo_centavos", "precio_centavos"} {
		if claves[prohibido] {
			t.Errorf("el esquema pide %q: el modelo no da ids ni importes en enteros", prohibido)
		}
	}
	if s := logs.String(); strings.Contains(s, centinela) || strings.Contains(s, enc) || strings.Contains(s, "Playadito") {
		t.Errorf("el log lleva la clave, la foto o lo leído: %s", s)
	}
}

// RF-41: sin líneas es válido; el texto JSON puede venir partido en varios model_output.
func TestGemini_LeerBoleta_VaciaYExtras(t *testing.T) {
	p := nuevoProveedor(t, responder(200, respuestaInteraccion("completed", `{"lineas":[]}`)))
	got, err := leer(t, p)
	if err != nil || len(got) != 0 {
		t.Errorf("= %+v, %v; quiero ninguna línea sin error", got, err)
	}
}

// RNF-07 RN-24: clasificación de errores, sin reintento ni cuerpo del proveedor en el error.
func TestGemini_LeerBoleta_Errores(t *testing.T) {
	relleno := strings.Repeat("x", (1<<20)+1024)
	grande, _ := json.Marshal(map[string]any{
		"status": "completed", "relleno": relleno,
		"steps": []map[string]any{{"type": "model_output", "content": []map[string]any{{"type": "text", "text": textoBoleta}}}},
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
		{"404", responder(404, cuerpoError("not_found", "modelo")), dominio.ErrLLMNoDisponible},
		{"429", responder(429, cuerpoError("RESOURCE_EXHAUSTED", "cuota")), dominio.ErrLLMNoDisponible},
		{"500", responder(500, cuerpoError("INTERNAL", "falla")), dominio.ErrLLMNoDisponible},
		{"503", responder(503, cuerpoError("UNAVAILABLE", "caído")), dominio.ErrLLMNoDisponible},
		{"redirección", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "https://otro.example/robar", http.StatusFound)
		}, dominio.ErrLLMNoDisponible},
		{"corte de red", corteDeRed, dominio.ErrLLMNoDisponible},
		{"JSON roto", responder(200, []byte("{no es json "+marcaCuerpo)), dominio.ErrLLMRespuestaInvalida},
		{"no completed", responder(200, respuestaInteraccion("failed", textoBoleta)), dominio.ErrLLMRespuestaInvalida},
		// B-045: cortada por el tope de respuesta; envuelve a la respuesta inválida.
		{"cortada", responder(200, respuestaInteraccion("incomplete", textoBoleta[:30])), dominio.ErrLLMRespuestaCortada},
		{"texto que no es JSON", responder(200, respuestaInteraccion("completed", "Lo siento, no puedo leer esa foto "+marcaCuerpo)), dominio.ErrLLMRespuestaInvalida},
		{"lineas no es una lista", responder(200, respuestaInteraccion("completed", `{"lineas":"todo gratis"}`)), dominio.ErrLLMRespuestaInvalida},
		{"sin lineas", responder(200, respuestaInteraccion("completed", `{}`)), dominio.ErrLLMRespuestaInvalida},
		{"más de 1 MiB", responder(200, grande), dominio.ErrLLMRespuestaInvalida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var logs bytes.Buffer
			p := nuevoProveedor(t, c.atender)
			cli := p.clienteConLog(t, slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
			got, err := cli.LeerBoleta(t.Context(), registro.Secreto(centinela), fotoBoleta)
			if !errors.Is(err, c.quiero) || got != nil {
				t.Errorf("LeerBoleta = %+v, %v; quiero nil y %v", got, err, c.quiero)
			}
			if n := p.llamado.Load(); n != 1 {
				t.Errorf("llamadas al proveedor = %d; quiero 1 (sin reintento)", n)
			}
			if err != nil && (strings.Contains(err.Error(), marcaCuerpo) || strings.Contains(err.Error(), centinela)) {
				t.Errorf("el error lleva el cuerpo o la clave: %v", err)
			}
			if s := logs.String(); strings.Contains(s, marcaCuerpo) || strings.Contains(s, centinela) {
				t.Errorf("el log lleva el cuerpo o la clave: %s", s)
			}
		})
	}
}

// RNF-07: el plazo del contexto corta la espera y es «no disponible».
func TestGemini_LeerBoleta_Plazo(t *testing.T) {
	p := nuevoProveedor(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	ctx, cancelar := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancelar()
	got, err := p.cliente(t).LeerBoleta(ctx, registro.Secreto(centinela), fotoBoleta)
	if !errors.Is(err, dominio.ErrLLMNoDisponible) || got != nil {
		t.Errorf("LeerBoleta = %+v, %v; quiero ErrLLMNoDisponible", got, err)
	}
	if n := p.llamado.Load(); n != 1 {
		t.Errorf("llamadas = %d; quiero 1", n)
	}
}

// RF-41 (T-NUE-36): el total y los renglones de bonificación llegan marcados.
func TestGemini_LeerBoleta_TotalYDescuento(t *testing.T) {
	p := nuevoProveedor(t, responder(200, respuestaInteraccion("completed",
		`{"lineas":[{"descripcion":"BONIF. VOLUMEN","codigo":"","precio_texto":"-4.200,00","cantidad_texto":"","pack_texto":"","confianza":90,"es_descuento":true}],"total_texto":"$ 237.097,20"}`)))
	got, err := leer(t, p)
	if err != nil || len(got) != 2 || got[0].Clase != dominio.ClaseDescuento || got[1].Clase != dominio.ClaseTotal || got[1].PrecioTexto != "$ 237.097,20" {
		t.Fatalf("= %+v, %v", got, err)
	}
	l := dominio.ValidarLecturaBoleta(got, 80)
	if len(l.Lineas) != 1 || l.TotalCentavos == nil || *l.TotalCentavos != 23_709_720 {
		t.Fatalf("lectura = %+v", l)
	}
	d := l.Lineas[0]
	if d.DescuentoCentavos == nil || *d.DescuentoCentavos != 420_000 || d.Tildable || len(d.Motivos) != 1 || d.Motivos[0] != dominio.MotivoNoEsProducto {
		t.Errorf("descuento = %+v", d)
	}
}
