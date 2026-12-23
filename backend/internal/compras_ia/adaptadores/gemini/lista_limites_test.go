// RF-17 (auditoría M16): tope de salida propio de las listas y respuesta cortada. Solo httptest.
package gemini_test

import (
	"encoding/json"
	"errors"
	"testing"

	"pos/backend/internal/compras_ia/adaptadores/gemini"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

func TestGeminiLeerLista_TopeDeSalidaPropio(t *testing.T) {
	p := nuevoProveedor(t, responder(200, respuestaInteraccion("completed", textoLista)))
	cli := gemini.Nuevo(gemini.Config{Endpoint: p.srv.URL + rutaAPI, Modelo: modelo, MaxOutputTokens: 8192, ListaMaxOutputTokens: 65536}, nil, nil)
	if _, err := cli.LeerLista(t.Context(), registro.Secreto(centinela), dominio.DocumentoEntrada{MimeType: "application/pdf", Datos: []byte("%PDF-1.7")}); err != nil {
		t.Fatal(err)
	}
	var cuerpo struct {
		GenerationConfig struct {
			Max int `json:"max_output_tokens"`
		} `json:"generation_config"`
	}
	if err := json.Unmarshal(p.unPedido(t).cuerpo, &cuerpo); err != nil {
		t.Fatal(err)
	}
	if cuerpo.GenerationConfig.Max != 65536 {
		t.Errorf("max_output_tokens = %d; quiero el de las listas, 65536", cuerpo.GenerationConfig.Max)
	}
}

// «incomplete» es la respuesta que llegó cortada; sigue contando como respuesta inválida.
func TestGeminiLeerLista_Cortada(t *testing.T) {
	p := nuevoProveedor(t, responder(200, respuestaInteraccion("incomplete", textoLista[:30])))
	cli := gemini.Nuevo(gemini.Config{Endpoint: p.srv.URL + rutaAPI, Modelo: modelo}, nil, nil)
	_, err := cli.LeerLista(t.Context(), registro.Secreto(centinela), dominio.DocumentoEntrada{MimeType: "application/pdf", Datos: []byte("%PDF-1.7")})
	if !errors.Is(err, dominio.ErrLLMRespuestaCortada) || !errors.Is(err, dominio.ErrLLMRespuestaInvalida) {
		t.Errorf("err = %v; quiero ErrLLMRespuestaCortada", err)
	}
}
