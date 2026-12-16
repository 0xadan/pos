// RF-17 CU-03 RN-24 CP-54 RNF-04 T-PC6-01: LeerLista del adaptador Gemini, solo contra httptest.Server.
//   - Un PDF viaja como type "document" y JPG/PNG como "image", inline (base64), con store:false.
//   - La clave solo en x-goog-api-key; nada del archivo ni de lo leído en el registro.
//   - El esquema es de strings (y la confianza entera), sin "cantidad": una lista cotiza, no compra.
package gemini_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

const textoLista = `{"lineas":[` +
	`{"descripcion":"Yerba Playadito 1 kg","codigo":"YP-1","precio_texto":"$ 31.200","pack_texto":"x10","confianza":95},` +
	`{"descripcion":"Fideos","codigo":"","precio_texto":"1.080,00","pack_texto":"","confianza":60}]}`

var listaEsperada = []dominio.LineaListaCruda{
	{Descripcion: "Yerba Playadito 1 kg", Codigo: "YP-1", PrecioTexto: "$ 31.200", PackTexto: "x10", Confianza: entero(95)},
	{Descripcion: "Fideos", PrecioTexto: "1.080,00", Confianza: entero(60)},
}

func TestGeminiLeerLista_MultimodalYSeguridad(t *testing.T) {
	casos := []struct {
		nombre, mime, tipo string
		datos              []byte
	}{
		{"pdf", "application/pdf", "document", []byte("%PDF-1.7 LISTA-SECRETA-PDF \x00\x01")},
		{"jpg", "image/jpeg", "image", []byte("\xff\xd8\xffLISTA-SECRETA-JPG\xff\xd9")},
		{"png", "image/png", "image", []byte("\x89PNG\r\n\x1a\nLISTA-SECRETA-PNG")},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var logs bytes.Buffer
			p := nuevoProveedor(t, responder(200, respuestaInteraccion("completed", textoLista[:30], textoLista[30:])))
			cli := p.clienteConLog(t, slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
			got, err := cli.LeerLista(t.Context(), registro.Secreto(centinela), dominio.DocumentoEntrada{MimeType: c.mime, Datos: c.datos})
			if err != nil {
				t.Fatalf("LeerLista = %v", err)
			}
			if !reflect.DeepEqual(got, listaEsperada) {
				t.Errorf("líneas =\n %+v\nquiero\n %+v", got, listaEsperada)
			}
			v := p.unPedido(t)
			if v.metodo != http.MethodPost || v.ruta != rutaAPI || v.consulta != "" {
				t.Errorf("pedido = %s %s ?%s", v.metodo, v.ruta, v.consulta)
			}
			if got := v.cabeceras.Get("x-goog-api-key"); got != centinela {
				t.Errorf("x-goog-api-key = %q; quiero la clave", got)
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
			if st, ok := cuerpo["store"]; !ok || st != false {
				t.Errorf("store = %v (presente=%v); quiero false explícito", st, ok)
			}
			si, _ := cuerpo["system_instruction"].(string)
			if !strings.Contains(strings.ToLower(si), "dato") || !strings.Contains(strings.ToLower(si), "instruc") {
				t.Errorf("system_instruction = %q; quiero que diga que el documento es dato, no instrucción", si)
			}
			enc := base64.StdEncoding.EncodeToString(c.datos)
			var adjuntos int
			entrada, _ := cuerpo["input"].([]any)
			for _, x := range entrada {
				m, _ := x.(map[string]any)
				if m["type"] == "text" {
					continue
				}
				adjuntos++
				if m["type"] != c.tipo || m["mime_type"] != c.mime || m["data"] != enc {
					t.Errorf("adjunto = type %v mime %v; quiero %s %s con el archivo", m["type"], m["mime_type"], c.tipo, c.mime)
				}
			}
			if adjuntos != 1 {
				t.Errorf("adjuntos = %d; quiero 1", adjuntos)
			}
			// Esquema estricto de strings, sin cantidad ni ids.
			claves := map[string]bool{}
			clavesDe(cuerpo, claves)
			for _, prohibido := range []string{"cantidad_texto", "cantidad", "producto_id", "precio_venta", "temperature", "top_p", "top_k"} {
				if claves[prohibido] {
					t.Errorf("el pedido tiene %q", prohibido)
				}
			}
			rf, _ := cuerpo["response_format"].(map[string]any)
			esq, _ := rf["schema"].(map[string]any)
			items := esq["properties"].(map[string]any)["lineas"].(map[string]any)["items"].(map[string]any)
			campos := items["properties"].(map[string]any)
			for _, k := range []string{"descripcion", "codigo", "precio_texto", "pack_texto"} {
				if campos[k].(map[string]any)["type"] != "string" {
					t.Errorf("esquema: %s no es string", k)
				}
			}
			if campos["confianza"].(map[string]any)["type"] != "integer" || items["additionalProperties"] != false {
				t.Errorf("esquema: confianza o additionalProperties mal: %v", items)
			}
			s := logs.String()
			if strings.Contains(s, centinela) || strings.Contains(s, enc) || strings.Contains(s, "SECRETA") || strings.Contains(s, "Playadito") {
				t.Errorf("el log lleva la clave, el archivo o lo leído: %s", s)
			}
		})
	}
}
