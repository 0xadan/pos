// RF-25 RN-07 CP-19 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a) y ADR 0049: ninguna
// prueba de cmd/server llega a Google. El adaptador real intenta los hosts de Google y el
// transporte solo-loopback de TestMain los corta; el servidor lo informa como «sin internet».
package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/backups/dominio"
	"pos/backend/internal/shared/config"
)

// registrador anota los hosts a los que se intenta salir y deja pasar el pedido al transporte
// de TestMain (que rechaza todo lo que no es loopback).
type registrador struct {
	base  http.RoundTripper
	mu    sync.Mutex
	hosts []string
}

func (r *registrador) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	r.hosts = append(r.hosts, req.URL.Hostname())
	r.mu.Unlock()
	return r.base.RoundTrip(req)
}

func (r *registrador) vistos() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.hosts...)
}

// registrar envuelve http.DefaultTransport durante la prueba (no corre en paralelo).
func registrarSalidas(t *testing.T) *registrador {
	t.Helper()
	anterior := http.DefaultTransport
	r := &registrador{base: anterior}
	http.DefaultTransport = r
	t.Cleanup(func() { http.DefaultTransport = anterior })
	return r
}

// RF-25 ADR 0049
func TestServidor_Drive_SoloLoopback(t *testing.T) {
	t.Run("las ayudas de cmd/server usan el Drive falso", func(t *testing.T) {
		if got := entorno(nil)("POS_DRIVE"); got != "falso" {
			t.Fatalf("entorno(nil)(POS_DRIVE) = %q; quiero falso", got)
		}
		if got := entorno(map[string]string{"POS_DRIVE": "google"})("POS_DRIVE"); got != "google" {
			t.Fatalf("con POS_DRIVE explícita = %q; quiero google", got)
		}
	})

	t.Run("el adaptador google intenta Google y el transporte solo-loopback lo corta", func(t *testing.T) {
		vistos := registrarSalidas(t)
		p := driveDe(config.DriveGoogle, t.TempDir(), nil, nil)
		ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancelar()
		if _, err := p.auth.PedirCodigo(ctx, "x.apps.googleusercontent.com"); !errors.Is(err, dominio.ErrSinRed) {
			t.Fatalf("PedirCodigo = %v; quiero ErrSinRed (el transporte solo-loopback corta la salida)", err)
		}
		hosts := vistos.vistos()
		if len(hosts) != 1 || hosts[0] != "oauth2.googleapis.com" {
			t.Errorf("hosts a los que intentó salir = %v; quiero [oauth2.googleapis.com]", hosts)
		}
	})

	t.Run("el falso no sale a ningún host", func(t *testing.T) {
		vistos := registrarSalidas(t)
		p := driveDe(config.DriveFalso, t.TempDir(), nil, nil)
		c, err := p.auth.PedirCodigo(t.Context(), "x")
		if err != nil || c.CodigoUsuario != "FALS-OK12" {
			t.Fatalf("PedirCodigo del falso = %+v, %v; quiero el código FALS-OK12", c, err)
		}
		if hosts := vistos.vistos(); len(hosts) != 0 {
			t.Errorf("el falso salió a %v", hosts)
		}
	})

	t.Run("servidor con POS_DRIVE=google: conectar da «sin internet» y no guarda nada", func(t *testing.T) {
		vistos := registrarSalidas(t)
		env, dir := envMigrada(t)
		fijarPINPrevio(t, env)
		tok := sembrarSesion(t, dir)
		env["POS_DRIVE"] = "google"
		e := arrancar(t, env)
		defer apagar(t, e)
		c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}, cookie: tok}
		origen := map[string]string{"Origin": "http://" + e.addr}

		s, b := c.pedir("POST", "/api/backups/drive/conectar",
			map[string]any{"pin": pinBueno, "client_id": "x.apps.googleusercontent.com", "client_secret": "secreto-de-prueba"}, origen)
		if s != http.StatusServiceUnavailable || !strings.Contains(string(b), "sin_internet") {
			t.Fatalf("POST conectar = %d %s; quiero 503 sin_internet", s, b)
		}
		if strings.Contains(string(b), "secreto-de-prueba") {
			t.Error("la respuesta lleva el client_secret")
		}
		for _, h := range vistos.vistos() {
			if h != "oauth2.googleapis.com" && h != "127.0.0.1" { // 127.0.0.1: el propio cliente de la prueba
				t.Errorf("salió a %q; solo oauth2.googleapis.com", h)
			}
		}
		s, b = c.pedir("GET", "/api/backups/drive", nil, nil)
		if s != http.StatusOK || !strings.Contains(string(b), `"estado":"DESCONECTADA"`) || !strings.Contains(string(b), `"tiene_cliente":false`) {
			t.Errorf("GET /api/backups/drive = %d %s; quiero DESCONECTADA sin cliente", s, b)
		}
	})

	t.Run("POS_DRIVE inválida no arranca", func(t *testing.T) {
		env, _ := envMigrada(t)
		env["POS_DRIVE"] = "dropbox"
		if salida := esperarError(t, env); !strings.Contains(salida, "POS_DRIVE") {
			t.Errorf("stderr no nombra POS_DRIVE:\n%s", salida)
		}
	})
}
