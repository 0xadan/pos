// RF-82, RN-21, RN-24, T-NUE-156: elegir el modelo de la IA por la API, con POS_LLM=falso.
package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestModelosIA_PorHTTP(t *testing.T) {
	c := arrancarAsistente(t, true, true)
	pedir := func(metodo, ruta string, cuerpo any) (int, string) {
		s, b := c.pedir(metodo, ruta, cuerpo, c.origin)
		return s, string(b)
	}
	cambiar := func(cuerpo map[string]any) (int, string) { return pedir("PUT", "/api/ia/modelos", cuerpo) }

	const fabrica = `"modelo_texto":"gemini-3.5-flash-lite","modelo_imagen":"gemini-nano-banana-3"`
	if s, b := pedir("GET", "/api/ia/modelos", nil); s != http.StatusOK || !strings.Contains(b, `"fabrica":{`+fabrica+`}`) {
		t.Fatalf("modelos = %d %s", s, b)
	}
	if s, b := pedir("PUT", "/api/ia/modelos", map[string]any{"modelo_texto": "gemini-falso-nuevo"}); s != http.StatusConflict || !strings.Contains(b, "pin_requerido") {
		t.Fatalf("sin PIN = %d %s", s, b)
	}
	for _, x := range []struct {
		modelo, codigo string
		estado         int
	}{
		{"gemini-falso-roto", "modelo_no_sirve", 422},
		{"gemini-nada", "modelo_no_existe", 422},
		{"Con Espacio", "modelo_invalido", 400},
	} {
		if s, b := cambiar(map[string]any{"modelo_texto": x.modelo, "pin": pinBueno}); s != x.estado || !strings.Contains(b, x.codigo) {
			t.Errorf("%s = %d %s", x.modelo, s, b)
		}
	}
	if s, b := cambiar(map[string]any{"pin": pinBueno}); s != http.StatusBadRequest {
		t.Errorf("sin cambios = %d %s", s, b)
	}
	c.verificarDueno()
	s, b := pedir("GET", "/api/ia/modelos/disponibles", nil)
	if s != http.StatusOK || !strings.Contains(b, `"id":"gemini-falso-nuevo"`) || !strings.Contains(b, `"imagen":[`) {
		t.Fatalf("disponibles = %d %s", s, b)
	}
	if s, b = cambiar(map[string]any{"modelo_texto": "gemini-falso-nuevo", "pin": pinBueno}); s != http.StatusOK || !strings.Contains(b, `"modelo_texto":"gemini-falso-nuevo"`) {
		t.Fatalf("cambiar = %d %s", s, b)
	}
	if s, b = pedir("GET", "/api/asistente/estado", nil); s != http.StatusOK || !strings.Contains(b, "gemini-falso-nuevo") {
		t.Errorf("asistente/estado = %d %s", s, b)
	}
}

// Las lecturas nuevas del asistente corren contra los servicios reales.
func TestAsistente_LecturasNuevas(t *testing.T) {
	c := arrancarAsistente(t, true, true)
	c.verificarDueno()
	for pregunta, funcion := range map[string]string{
		"¿Qué falta reponer?":             "que_falta",
		"¿Qué vence esta semana?":         "vencimientos",
		"¿A qué hora se vende más?":       "ventas_por_hora_y_dia",
		"¿Cuánto hubo de mermas?":         "mermas",
		"¿Qué tengo que pagar?":           "pagos_pendientes",
		"¿Cuánto me deben de fiado?":      "fiado_totales",
		"¿Cómo voy contra el tope anual?": "facturado_vs_tope",
	} {
		r := c.preguntarOK(pregunta)
		if len(r.Pasos) != 1 || r.Pasos[0].Herramienta != funcion || r.Pasos[0].Estado != "OK" {
			t.Errorf("%s: %+v", pregunta, r.Pasos)
		}
	}
}
