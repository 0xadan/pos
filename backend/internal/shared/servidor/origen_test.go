// RNF-04 (solo 127.0.0.1) y deuda del ADR 0003 (hueco 8 de T-PC1-04):
// validar Host y Origin antes de la primera ruta. T-PC1-04 (a): pruebas a27 y
// a28 del plan. Firma fijada por estas pruebas:
//
//	ProtegerOrigen(addr string, h http.Handler, logger *slog.Logger) http.Handler
//
// (el plan no decía cómo recibe el logger para el Debug del rechazo).
package servidor_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/shared/servidor"
)

const (
	addrPrueba   = "127.0.0.1:43127"
	puertoPrueba = "43127"
)

// interno registra si el manejador protegido llegó a correr.
type interno struct{ llamado bool }

func (i *interno) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	i.llamado = true
	w.WriteHeader(http.StatusOK)
}

func loggerA(buf *bytes.Buffer, formato string) *slog.Logger {
	op := &slog.HandlerOptions{Level: slog.LevelDebug}
	if formato == "json" {
		return slog.New(slog.NewJSONHandler(buf, op))
	}
	return slog.New(slog.NewTextHandler(buf, op))
}

// ADR 0003, hueco 8 (a27): Host exacto 127.0.0.1:<puerto>; Origin, si viene,
// exacto http://127.0.0.1:<puerto>. Si no, 403 con el error JSON y el
// manejador interno no corre.
func TestProtegerOrigen_Casos(t *testing.T) {
	casos := []struct {
		nombre string
		metodo string
		host   string
		origin string // "" = sin Origin
		pasa   bool
	}{
		{"host correcto sin Origin", http.MethodGet, addrPrueba, "", true},
		{"host correcto con Origin correcto", http.MethodGet, addrPrueba, "http://" + addrPrueba, true},
		{"POST con host y Origin correctos", http.MethodPost, addrPrueba, "http://" + addrPrueba, true},
		{"host localhost", http.MethodGet, "localhost:" + puertoPrueba, "", false},
		{"host con otro puerto", http.MethodGet, "127.0.0.1:43128", "", false},
		{"host sin puerto", http.MethodGet, "127.0.0.1", "", false},
		{"host IPv6", http.MethodGet, "[::1]:" + puertoPrueba, "", false},
		{"host vacío", http.MethodGet, "", "", false},
		{"host ajeno", http.MethodGet, "evil.example", "", false},
		{"host 127.0.0.2", http.MethodGet, "127.0.0.2:" + puertoPrueba, "", false},
		{"Origin localhost", http.MethodGet, addrPrueba, "http://localhost:" + puertoPrueba, false},
		{"Origin https", http.MethodGet, addrPrueba, "https://" + addrPrueba, false},
		{"Origin null", http.MethodGet, addrPrueba, "null", false},
		{"Origin ajeno", http.MethodGet, addrPrueba, "http://evil.example", false},
		{"Origin ajeno en POST", http.MethodPost, addrPrueba, "http://evil.example", false},
		{"Origin sin puerto", http.MethodGet, addrPrueba, "http://127.0.0.1", false},
		{"Origin con otro puerto", http.MethodGet, addrPrueba, "http://127.0.0.1:43128", false},
		{"Origin con barra final", http.MethodGet, addrPrueba, "http://" + addrPrueba + "/", false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var log bytes.Buffer
			in := &interno{}
			h := servidor.ProtegerOrigen(addrPrueba, in, loggerA(&log, "texto"))

			r := httptest.NewRequest(c.metodo, "/salud", nil)
			r.Host = c.host
			if c.origin != "" {
				r.Header.Set("Origin", c.origin)
			}
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, r)

			if c.pasa {
				if rr.Code != http.StatusOK || !in.llamado {
					t.Errorf("código %d, interno llamado %v; quiero 200 y llamado", rr.Code, in.llamado)
				}
				return
			}
			if rr.Code != http.StatusForbidden {
				t.Errorf("código %d; quiero 403", rr.Code)
			}
			if in.llamado {
				t.Error("el manejador interno corrió en un pedido rechazado")
			}
			if mt, _, err := mime.ParseMediaType(rr.Header().Get("Content-Type")); err != nil || mt != "application/json" {
				t.Errorf("Content-Type = %q; quiero application/json", rr.Header().Get("Content-Type"))
			}
			var cuerpo struct {
				Error struct {
					Codigo  string `json:"codigo"`
					Mensaje string `json:"mensaje"`
				} `json:"error"`
			}
			dec := json.NewDecoder(rr.Body)
			dec.DisallowUnknownFields()
			if err := dec.Decode(&cuerpo); err != nil {
				t.Fatalf("cuerpo no es el JSON de error: %v", err)
			}
			if cuerpo.Error.Codigo != "origen_no_permitido" || cuerpo.Error.Mensaje != "Pedido rechazado." {
				t.Errorf("error = %+v; quiero {origen_no_permitido, \"Pedido rechazado.\"}", cuerpo.Error)
			}
		})
	}
}

// RNF-04, Acepta 3 (a28): el rechazo deja un Debug, pero sin encabezados completos
// (ni Cookie ni Authorization).
func TestProtegerOrigen_LogSinEncabezados(t *testing.T) {
	const (
		cookie = "sesion=centinela-cookie-8812"
		auth   = "Bearer centinela-auth-5531"
	)
	for _, formato := range []string{"texto", "json"} {
		t.Run(formato, func(t *testing.T) {
			var log bytes.Buffer
			h := servidor.ProtegerOrigen(addrPrueba, &interno{}, loggerA(&log, formato))
			r := httptest.NewRequest(http.MethodPost, "/salud", nil)
			r.Host = addrPrueba
			r.Header.Set("Origin", "http://evil.example")
			r.Header.Set("Cookie", cookie)
			r.Header.Set("Authorization", auth)
			rr := httptest.NewRecorder()
			h.ServeHTTP(rr, r)

			if rr.Code != http.StatusForbidden {
				t.Fatalf("código %d; quiero 403", rr.Code)
			}
			salida := log.String()
			if strings.TrimSpace(salida) == "" {
				t.Fatal("el rechazo no dejó ningún registro Debug")
			}
			if !strings.Contains(salida, "DEBUG") {
				t.Errorf("el registro del rechazo no es Debug:\n%s", salida)
			}
			for _, p := range []string{"centinela-cookie-8812", "centinela-auth-5531"} {
				if strings.Contains(salida, p) {
					t.Errorf("el registro del rechazo contiene un encabezado (%q):\n%s", p, salida)
				}
			}
		})
	}
}
