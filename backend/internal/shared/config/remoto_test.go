// T-AND1-01 tanda 1: entrada remota (plan, «Arranque»; RNF-04). La caja no
// depende de esto: un valor malo apaga el acceso con un motivo y no corta la carga.
//
// Contrato: Config.OrigenRemoto, Config.DireccionRemota y Config.MotivoRemoto.
// Apagado = OrigenRemoto y DireccionRemota vacíos; MotivoRemoto solo si hay un valor malo.
package config_test

import (
	"testing"

	"pos/backend/internal/shared/config"
)

// RNF-04: sin POS_ORIGEN_REMOTO no hay segundo puerto ni motivo (aunque venga la dirección sola).
func TestRemoto_SinOrigenApagado(t *testing.T) {
	for _, env := range []map[string]string{nil, {"POS_DIRECCION_REMOTA": "127.0.0.1:7071"}} {
		c, err := config.Cargar(entorno(env))
		if err != nil {
			t.Fatalf("%v: %v", env, err)
		}
		if c.OrigenRemoto != "" || c.DireccionRemota != "" || c.MotivoRemoto != "" {
			t.Errorf("%v: origen %q, dirección %q, motivo %q; quiero todo vacío", env, c.OrigenRemoto, c.DireccionRemota, c.MotivoRemoto)
		}
	}
}

// RF-23: valores buenos. La dirección por defecto es 127.0.0.1:7071.
func TestRemoto_Encendido(t *testing.T) {
	casos := []struct{ origen, dir, quieroDir string }{
		{"https://pc.prueba.ts.net", "", "127.0.0.1:7071"},
		{"https://pc.prueba.ts.net", "127.0.0.1:9000", "127.0.0.1:9000"},
		{"https://pc.prueba.ts.net:8443", "", "127.0.0.1:7071"},
		{"http://127.0.0.1:7081", "127.0.0.1:7081", "127.0.0.1:7081"}, // desarrollo y e2e
	}
	for _, c := range casos {
		got, err := config.Cargar(entorno(map[string]string{"POS_ORIGEN_REMOTO": c.origen, "POS_DIRECCION_REMOTA": c.dir}))
		if err != nil {
			t.Fatalf("%+v: %v", c, err)
		}
		if got.OrigenRemoto != c.origen || got.DireccionRemota != c.quieroDir || got.MotivoRemoto != "" {
			t.Errorf("%+v: origen %q, dirección %q, motivo %q", c, got.OrigenRemoto, got.DireccionRemota, got.MotivoRemoto)
		}
	}
}

// RNF-04: un valor malo apaga el acceso, con motivo y sin error de carga.
func TestRemoto_ValorMaloApagaSinError(t *testing.T) {
	const bueno = "https://pc.prueba.ts.net"
	casos := []struct{ nombre, origen, dir string }{
		{"origen con ruta", bueno + "/pos", ""},
		{"origen con barra final", bueno + "/", ""},
		{"origen con consulta", bueno + "?a=1", ""},
		{"sin esquema", "pc.prueba.ts.net", ""},
		{"esquema sin host", "https://", ""},
		{"http fuera de loopback", "http://pc.prueba.ts.net", ""},
		{"http localhost", "http://localhost:7071", ""},
		{"http sin puerto", "http://127.0.0.1", ""},
		{"dirección en todas las interfaces", bueno, "0.0.0.0:7071"}, // guardarrailes:permitir caso rechazado a propósito (RNF-04)
		{"dirección de LAN", bueno, "192.168.0.10:7071"},
		{"dirección de Tailscale", bueno, "100.64.0.1:7071"},
		{"dirección sin host", bueno, ":7071"},
		{"dirección sin puerto", bueno, "127.0.0.1"},
		{"igual a la local", bueno, "127.0.0.1:7070"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := config.Cargar(entorno(map[string]string{"POS_ORIGEN_REMOTO": c.origen, "POS_DIRECCION_REMOTA": c.dir}))
			if err != nil {
				t.Fatalf("Cargar = %v; el acceso remoto no puede cortar el arranque", err)
			}
			if got.OrigenRemoto != "" || got.DireccionRemota != "" || got.MotivoRemoto == "" {
				t.Errorf("origen %q, dirección %q, motivo %q; quiero apagado con motivo", got.OrigenRemoto, got.DireccionRemota, got.MotivoRemoto)
			}
			if got.Direccion != config.DireccionPorDefecto {
				t.Errorf("la dirección de la caja cambió: %q", got.Direccion)
			}
		})
	}
}
