// Package redpruebas es solo para pruebas (auditoría B-057, ADR 0049): corta todo pedido HTTP que no vaya a la propia
// PC, para que ninguna prueba salga a internet (CLAUDE.md, «Pruebas automáticas»). Lo usan los TestMain de cmd/server y
// de los paquetes con clientes HTTP reales. El código de producción no lo importa.
package redpruebas

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type transporteSoloLoopback struct{ base http.RoundTripper }

func (t transporteSoloLoopback) RoundTrip(r *http.Request) (*http.Response, error) {
	switch r.URL.Hostname() {
	case "127.0.0.1", "::1", "localhost":
		return t.base.RoundTrip(r)
	}
	return nil, fmt.Errorf("prueba con host externo %q: solo loopback", r.URL.Host)
}

// SoloLoopback reemplaza http.DefaultTransport para todo el binario de pruebas. Se llama desde TestMain. Un cliente con
// su propio Transport no pasa por acá.
func SoloLoopback() {
	http.DefaultTransport = transporteSoloLoopback{base: http.DefaultTransport}
}

// Comprobar falla la prueba si un cliente sin Transport propio puede salir a internet, o si dejó de llegar a loopback.
func Comprobar(t *testing.T) {
	t.Helper()
	t.Run("rechaza un host externo", func(t *testing.T) {
		ctx, cancelar := context.WithTimeout(context.Background(), time.Second)
		defer cancelar()
		// TEST-NET-3: nunca se llega a conectar.
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://203.0.113.1/", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := (&http.Client{}).Do(req)
		if err == nil {
			resp.Body.Close()
		}
		if err == nil || !strings.Contains(err.Error(), "solo loopback") {
			t.Fatalf("error = %v; quiero el rechazo «solo loopback»", err)
		}
	})
	t.Run("deja pasar 127.0.0.1", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
		defer srv.Close()
		resp, err := (&http.Client{}).Get(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	})
}
