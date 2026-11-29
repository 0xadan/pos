// Pruebas del servidor HTTP: RNF-04 (solo 127.0.0.1) y criterio Acepta de
// T-PC1-01 (GET /salud responde 200).
package servidor_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/servidor"
)

// T-PC1-01 Acepta: GET /salud → 200 {"estado":"ok","version":"…"}.
func TestSalud(t *testing.T) {
	mux := servidor.NuevoMux("v-prueba")

	t.Run("GET 200 con JSON", func(t *testing.T) {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/salud", nil))
		if rr.Code != http.StatusOK {
			t.Fatalf("GET /salud = %d; quiero 200", rr.Code)
		}
		mt, _, err := mime.ParseMediaType(rr.Header().Get("Content-Type"))
		if err != nil || mt != "application/json" {
			t.Errorf("Content-Type = %q; quiero application/json", rr.Header().Get("Content-Type"))
		}
		var cuerpo map[string]any
		dec := json.NewDecoder(rr.Body)
		dec.UseNumber()
		if err := dec.Decode(&cuerpo); err != nil {
			t.Fatalf("cuerpo no es JSON: %v", err)
		}
		quiero := map[string]any{"estado": "ok", "version": "v-prueba"}
		if len(cuerpo) != len(quiero) || cuerpo["estado"] != "ok" || cuerpo["version"] != "v-prueba" {
			t.Errorf("cuerpo = %v; quiero %v", cuerpo, quiero)
		}
	})

	t.Run("HEAD 200", func(t *testing.T) {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest(http.MethodHead, "/salud", nil))
		if rr.Code != http.StatusOK {
			t.Errorf("HEAD /salud = %d; quiero 200", rr.Code)
		}
	})

	for _, metodo := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		t.Run(metodo+" 405 con Allow", func(t *testing.T) {
			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, httptest.NewRequest(metodo, "/salud", nil))
			if rr.Code != http.StatusMethodNotAllowed {
				t.Fatalf("%s /salud = %d; quiero 405", metodo, rr.Code)
			}
			if allow := rr.Header().Get("Allow"); !strings.Contains(allow, http.MethodGet) {
				t.Errorf("Allow = %q; quiero que incluya GET", allow)
			}
		})
	}

	t.Run("ruta desconocida 404", func(t *testing.T) {
		rr := httptest.NewRecorder()
		mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/no-existe", nil))
		if rr.Code != http.StatusNotFound {
			t.Errorf("GET /no-existe = %d; quiero 404", rr.Code)
		}
	})
}

// RNF-04: Escuchar abre solo en 127.0.0.1 y rechaza cualquier otra dirección.
func TestEscucharSoloLoopback(t *testing.T) {
	t.Run("acepta 127.0.0.1:0", func(t *testing.T) {
		ln, err := servidor.Escuchar("127.0.0.1:0")
		if err != nil {
			t.Fatalf("Escuchar(127.0.0.1:0): %v", err)
		}
		if ln == nil {
			t.Fatal("Escuchar(127.0.0.1:0) devolvió listener nil sin error")
		}
		defer ln.Close()
		tcp, ok := ln.Addr().(*net.TCPAddr)
		if !ok {
			t.Fatalf("Addr = %T; quiero *net.TCPAddr", ln.Addr())
		}
		if !tcp.IP.Equal(net.IPv4(127, 0, 0, 1)) || tcp.Port == 0 {
			t.Errorf("escucha en %v; quiero 127.0.0.1 con puerto asignado", tcp)
		}
	})

	rechazadas := []string{
		"0.0.0.0:0", // guardarrailes:permitir caso rechazado a propósito (RNF-04)
		":0",        // guardarrailes:permitir caso rechazado a propósito (RNF-04)
		"localhost:0",
		"[::1]:0",
		"[::]:0",
		"127.0.0.2:0",
		"127.0.0.1",
	}
	for _, d := range rechazadas {
		t.Run("rechaza "+d, func(t *testing.T) {
			ln, err := servidor.Escuchar(d)
			if ln != nil {
				ln.Close()
			}
			if err == nil {
				t.Errorf("Escuchar(%q) no devolvió error", d)
			}
		})
	}
}

// RNF-04: el http.Server lleva timeouts y su ErrorLog va por slog.
func TestNuevoServidor(t *testing.T) {
	var buf bytes.Buffer
	lg := slog.New(slog.NewTextHandler(&buf, nil))
	mux := servidor.NuevoMux("v-prueba")
	srv := servidor.Nuevo(mux, lg)
	if srv == nil {
		t.Fatal("Nuevo devolvió nil")
	}
	if srv.Handler == nil {
		t.Error("Handler nil")
	}
	tiempos := []struct {
		nombre string
		got    time.Duration
		quiero time.Duration
	}{
		{"ReadHeaderTimeout", srv.ReadHeaderTimeout, 5 * time.Second},
		{"ReadTimeout", srv.ReadTimeout, 15 * time.Second},
		{"IdleTimeout", srv.IdleTimeout, 60 * time.Second},
	}
	for _, c := range tiempos {
		if c.got != c.quiero {
			t.Errorf("%s = %v; quiero %v", c.nombre, c.got, c.quiero)
		}
	}
	if srv.ErrorLog == nil {
		t.Fatal("ErrorLog nil; quiero un *log.Logger sobre slog")
	}
	srv.ErrorLog.Print("error de prueba del servidor")
	if !strings.Contains(buf.String(), "error de prueba del servidor") {
		t.Errorf("ErrorLog no escribe por el slog recibido; salida: %q", buf.String())
	}
}
