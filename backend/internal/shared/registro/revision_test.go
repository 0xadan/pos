// Revisión T-PC1-03 (b), ronda 1 (RNF-04): más claves sensibles, query de
// URLs en texto libre y errores redactados en el registro.
package registro_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"testing"

	"pos/backend/internal/shared/registro"
)

func TestRevision_EsSensibleAmpliado(t *testing.T) {
	for _, k := range []string{
		"contraseña", "Contraseña", "private_key", "privateKey", "PRIVATE_KEY", "pass", "passwd", "pwd",
		"cookie", "Set-Cookie", "session", "sessionId", "clave privada", "mi token", "db pass",
	} {
		if !registro.EsSensible(k) {
			t.Errorf("EsSensible(%q) = false; quiero true", k)
		}
	}
	for _, k := range []string{"passaje", "compass", "keyboard", "private", "nombre del producto", "estado venta"} {
		if registro.EsSensible(k) {
			t.Errorf("EsSensible(%q) = true; quiero false", k)
		}
	}
}

func TestRevision_RedactarTextoURL(t *testing.T) {
	errURL := &url.Error{Op: "Post", URL: "https://api.mercadopago.com/v1/orders?access_token=SECRETO-U1&modo=test",
		Err: errors.New("dial tcp: i/o timeout")}
	casos := []struct {
		nombre, entrada string
		ocultos         []string
		visibles        []string
	}{
		{"url.Error", errURL.Error(), []string{"SECRETO-U1"}, []string{"modo=test", "i/o timeout", "api.mercadopago.com"}},
		{"url=…?token=", "fallo url=https://x.example/y?token=SECRETO-U2", []string{"SECRETO-U2"}, []string{"x.example/y"}},
		{"varias claves", "GET http://h/p?a=1&api_key=SECRETO-U3&pin=SECRETO-U4#frag", []string{"SECRETO-U3", "SECRETO-U4"}, []string{"a=1", "#frag"}},
		{"clave codificada", "GET https://h/p?access%5Ftoken=SECRETO-U5", []string{"SECRETO-U5"}, nil},
		{"par no sensible antes", "pedido rechazado: token=SECRETO-U7 (estado: rechazado)", []string{"SECRETO-U7"}, []string{"pedido rechazado", "estado: rechazado"}},
		{"usuario y clave", "conectando a ftp://ana:SECRETO-U6@backup.example/dir", []string{"SECRETO-U6"}, []string{"backup.example"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := registro.RedactarTexto(c.entrada)
			for _, o := range c.ocultos {
				if strings.Contains(got, o) {
					t.Errorf("RedactarTexto(%q) = %q; filtra %q", c.entrada, got, o)
				}
			}
			for _, v := range append(c.visibles, registro.Redactado) {
				if !strings.Contains(got, v) {
					t.Errorf("RedactarTexto(%q) = %q; falta %q", c.entrada, got, v)
				}
			}
		})
	}
	neutro := "GET https://h/p?estado=ok&venta=15"
	if got := registro.RedactarTexto(neutro); got != neutro {
		t.Errorf("RedactarTexto(%q) = %q; quiero el texto igual", neutro, got)
	}
}

// RNF-04: los valores de tipo error pasan por RedactarTexto en el registro.
func TestRevision_LogRedactaErrores(t *testing.T) {
	for _, formato := range []string{"json", "texto"} {
		t.Run(formato, func(t *testing.T) {
			var buf bytes.Buffer
			lg, err := registro.Nuevo(&buf, formato, slog.LevelDebug)
			if err != nil {
				t.Fatal(err)
			}
			causa := fmt.Errorf("pedido rechazado: %w", errors.New("token=SECRETO-L1"))
			lg.Error("falló", "error", causa)
			lg.Info("grupo", slog.Group("mp", "err", errors.New("Authorization: Bearer SECRETO-L2")))
			if strings.Contains(buf.String(), "SECRETO-L") {
				t.Errorf("el registro filtra un secreto de un error:\n%s", buf.String())
			}
			if !strings.Contains(buf.String(), "pedido rechazado") {
				t.Errorf("el registro perdió el mensaje del error:\n%s", buf.String())
			}
		})
	}
}

// RNF-04: una clave con ñ también se redacta en texto libre.
func TestRevision_RedactarTextoClaveConEnie(t *testing.T) {
	for _, s := range []string{`contraseña=SECRETO-900`, `contraseña: SECRETO-900`, `{"contraseña":"SECRETO-900"}`} {
		if got := registro.RedactarTexto(s); strings.Contains(got, "SECRETO-900") {
			t.Errorf("RedactarTexto(%q) = %q", s, got)
		}
	}
}
