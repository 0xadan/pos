package main

import (
	"os"
	"path/filepath"
	"testing"
)

// RNF-04 / RN-21: el chequeo de secretos en la salida no confunde los dígitos al azar de una carpeta temporal con
// el PIN, y sigue encontrando el PIN en cualquier otro lugar.
func TestExponeSecreto_IgnoraRutasTemporales(t *testing.T) {
	ruta := filepath.Join(os.TempDir(), "pos-test.a7391b", "backups", "z-1.posbak")
	casos := []struct {
		nombre, texto string
		quiero        bool
	}{
		{"ruta temporal con los dígitos", "LISTO " + ruta, false},
		{"ruta temporal entre comillas", `msg="backup creado" ruta="` + ruta + `"`, false},
		{"PIN suelto", "pin=7391", true},
		{"PIN después de la ruta", "LISTO " + ruta + " pin 7391", true},
		{"PIN en otra ruta", "/srv/datos/7391/x", true},
		{"PIN pegado con coma", "ruta=" + ruta + ",pin=7391", true},
		{"PIN pegado con punto y coma", ruta + ";7391", true},
		{"PIN pegado con &", ruta + "&pin=7391", true},
		{"PIN pegado con dos puntos", ruta + ":7391", true},
		{"raíz sin límite", os.TempDir() + "foo7391", true},
		{"ruta temporal al final", "fin " + ruta, false},
		{"PIN pegado con un carácter multibyte", ruta + "→7391", true},
		{"sin PIN", "LISTO", false},
		// La hora y el puerto del registro JSON del servidor son dígitos al azar: no son una fuga.
		{"hora del registro con los dígitos", `{"time":"2026-12-19T00:29:55.417391Z","level":"INFO","msg":"apagado"}`, false},
		{"puerto del registro con los dígitos", `{"msg":"servidor escuchando","direccion":"127.0.0.1:37391","version":"dev"}`, false},
		{"PIN en el mensaje de una línea con hora", `{"time":"2026-12-19T00:29:55.41Z","msg":"pin 7391"}`, true},
		{"PIN en un campo time que no es una hora", `{"time":"7391"}`, true},
		{"PIN pegado después del puerto", `{"direccion":"127.0.0.1:40071","pin":"7391"}`, true},
		{"PIN como dirección que no es el puerto local", `{"direccion":"7391"}`, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := exponeSecreto(c.texto, "7391"); got != c.quiero {
				t.Errorf("exponeSecreto(%q) = %v; quiero %v", c.texto, got, c.quiero)
			}
		})
	}
	if exponeSecreto("7391", "") {
		t.Error("secreto vacío no puede dar positivo")
	}
}
