// RF-17, RN-24 (T-PC6-01, revisión F4 ronda 1, puntos 5 y 6): el mapeo de errores de las listas.
package http

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/compras_ia/dominio"
)

func respuestaDe(t *testing.T, err error) (int, string, string) {
	t.Helper()
	var log strings.Builder
	m := &manejador{logger: slog.New(slog.NewTextHandler(&log, nil))}
	w := httptest.NewRecorder()
	m.responderErrorLista(w, err)
	cuerpo, _ := io.ReadAll(w.Result().Body)
	return w.Code, string(cuerpo), log.String()
}

func TestResponderErrorLista_TopeLecturas429(t *testing.T) {
	estado, cuerpo, _ := respuestaDe(t, fmt.Errorf("leer lista: %w", dominio.ErrTopeLecturasLista))
	if estado != http.StatusTooManyRequests || !strings.Contains(cuerpo, `"tope_lecturas"`) {
		t.Errorf("= %d %s; quiero 429 tope_lecturas", estado, cuerpo)
	}
}

func TestResponderErrorLista_ErrorDeDiscoNoFiltraLaRuta(t *testing.T) {
	err := fmt.Errorf("guardar archivo: %w", errors.New("open /datos-secretos/listas/pendientes/abc.pdf: no space left on device"))
	estado, cuerpo, log := respuestaDe(t, err)
	if estado != http.StatusInternalServerError || !strings.Contains(cuerpo, `"error_interno"`) {
		t.Errorf("= %d %s; quiero 500 error_interno", estado, cuerpo)
	}
	if strings.Contains(cuerpo, "/datos-secretos") || strings.Contains(cuerpo, "no space") {
		t.Errorf("la respuesta trae el texto del error: %s", cuerpo)
	}
	if !strings.Contains(log, "/datos-secretos") {
		t.Errorf("el detalle técnico tenía que ir al log: %s", log)
	}
}

// M16: una lista que la IA no llegó a terminar de leer tiene su propio mensaje.
func TestResponderErrorLista_Cortada(t *testing.T) {
	estado, cuerpo, _ := respuestaDe(t, fmt.Errorf("leer lista: %w", dominio.ErrLLMRespuestaCortada))
	if estado != http.StatusBadGateway || !strings.Contains(cuerpo, `"lista_cortada"`) || !strings.Contains(cuerpo, "por partes") {
		t.Errorf("= %d %s; quiero 502 lista_cortada", estado, cuerpo)
	}
}

// B-045: la boleta cortada tiene su mensaje, con el mismo código que la pantalla ya conoce.
func TestResponderErrorBoleta_Cortada(t *testing.T) {
	m := &manejador{logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	w := httptest.NewRecorder()
	m.responderErrorBoleta(w, fmt.Errorf("leer boleta: %w", dominio.ErrLLMRespuestaCortada))
	if c := w.Body.String(); w.Code != http.StatusBadGateway || !strings.Contains(c, `"ia_respuesta_invalida"`) || !strings.Contains(c, "por partes") {
		t.Errorf("= %d %s; quiero 502 con «por partes»", w.Code, c)
	}
}
