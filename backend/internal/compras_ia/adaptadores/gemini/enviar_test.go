// RNF-04 RNF-07 PC-5 H6 (T-PC6-13): los 4 usos de Gemini (categorizar, boleta, conversador y
// quitar fondo) salen por el mismo camino: un solo intento, la clave solo en x-goog-api-key, nunca
// en la URL ni en los logs, y el error no lleva el cuerpo de la respuesta.
package gemini_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/compras_ia/adaptadores/gemini"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

func TestEnviar_LosCuatroUsosComparten(t *testing.T) {
	const secreto = "AIza-clave-secreta-de-prueba"
	var mu sync.Mutex
	var vistas []*http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		vistas = append(vistas, r.Clone(context.Background()))
		mu.Unlock()
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("CUERPO-DEL-ERROR-" + secreto))
	}))
	defer srv.Close()
	var log bytes.Buffer
	cli := gemini.Nuevo(gemini.Config{
		Endpoint: srv.URL + rutaAPI, Modelo: modelo, ModeloImagen: modeloImagen, APIRevision: revisionAPI, MaxOutputTokens: maxTokens,
	}, &http.Client{Timeout: 10 * time.Second}, slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	ctx := t.Context()
	clave := registro.Secreto(secreto)

	usos := map[string]func() error{
		"categorizar": func() error { _, err := cli.SugerirCategorias(ctx, clave, dominio.PedidoCategorizacion{}); return err },
		"boleta":      func() error { _, err := cli.LeerBoleta(ctx, clave, entradaImagen()); return err },
		"conversador": func() error {
			_, err := cli.Turno(ctx, clave, dominio.PedidoTurno{Instruccion: "hola"})
			return err
		},
		"fondo": func() error { _, err := cli.QuitarFondo(ctx, clave, entradaImagen()); return err },
	}
	for nombre, uso := range usos {
		mu.Lock()
		vistas = nil
		mu.Unlock()
		err := uso()
		if !errors.Is(err, dominio.ErrLLMNoDisponible) {
			t.Errorf("%s: error = %v; quiero ErrLLMNoDisponible", nombre, err)
		}
		if err != nil && strings.Contains(err.Error(), "CUERPO-DEL-ERROR") {
			t.Errorf("%s: el error lleva el cuerpo de la respuesta", nombre)
		}
		mu.Lock()
		n := len(vistas)
		mu.Unlock()
		if n != 1 {
			t.Fatalf("%s: %d pedidos; quiero 1 (sin reintento)", nombre, n)
		}
		r := vistas[0]
		if got := r.Header.Get("x-goog-api-key"); got != secreto {
			t.Errorf("%s: x-goog-api-key = %q", nombre, got)
		}
		if strings.Contains(r.URL.String(), secreto) || r.URL.RawQuery != "" {
			t.Errorf("%s: la clave o una query van en la URL: %s", nombre, r.URL)
		}
		if r.Method != http.MethodPost || r.Header.Get("Api-Revision") != revisionAPI {
			t.Errorf("%s: método %s, revisión %q", nombre, r.Method, r.Header.Get("Api-Revision"))
		}
	}
	if strings.Contains(log.String(), secreto) || strings.Contains(log.String(), "CUERPO-DEL-ERROR") {
		t.Errorf("el log lleva la clave o el cuerpo de la respuesta: %s", log.String())
	}
}
