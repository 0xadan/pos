// RF-90, CP-70, sección 1.5 [S9]: paridad con frontend/src/lib/whatsapp.test.ts y enlaces wa.me.
package whatsapp_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"pos/backend/internal/shared/whatsapp"
)

type vectores struct {
	Validos []struct {
		Entrada  string `json:"entrada"`
		Esperado string `json:"esperado"`
	} `json:"validos"`
	Invalidos []string `json:"invalidos"`
}

func TestNormalizarTelefonoAR_ParidadYCP70(t *testing.T) {
	b, err := os.ReadFile("testdata/telefonos.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectores
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Validos) < 8 || len(v.Invalidos) < 5 {
		t.Fatalf("faltan vectores: %d válidos, %d inválidos", len(v.Validos), len(v.Invalidos))
	}
	for _, c := range v.Validos {
		if got := whatsapp.NormalizarTelefonoAR(c.Entrada); got != c.Esperado {
			t.Errorf("Normalizar(%q) = %q; quiero %q", c.Entrada, got, c.Esperado)
		}
	}
	for _, e := range v.Invalidos {
		if got := whatsapp.NormalizarTelefonoAR(e); got != "" {
			t.Errorf("Normalizar(%q) = %q; quiero vacío", e, got)
		}
	}
}

func TestEnlace_TextoEncodedYSinTelefono(t *testing.T) {
	casos := []struct{ texto, codificado string }{
		{"Hola mundo", "Hola%20mundo"},
		{"Café & Leche", "Caf%C3%A9%20%26%20Leche"},
		{"a+b=c#d$e", "a%2Bb%3Dc%23d%24e"},
		{"ñ — x", "%C3%B1%20%E2%80%94%20x"},
		{"l1\nl2", "l1%0Al2"},
		{"(ok)-_.!~*'", "(ok)-_.!~*'"},
	}
	for _, c := range casos {
		want := "https://wa.me/5491112345678?text=" + c.codificado
		if got := whatsapp.Enlace("011 15-1234-5678", c.texto); got != want {
			t.Errorf("Enlace(%q) = %q; quiero %q", c.texto, got, want)
		}
	}
	for _, tel := range []string{"", "abc", "123"} {
		got := whatsapp.Enlace(tel, "hola")
		if got != "" || strings.Contains(got, "wa.me/?text=") {
			t.Errorf("Enlace(%q) = %q; quiero vacío", tel, got)
		}
	}
}
