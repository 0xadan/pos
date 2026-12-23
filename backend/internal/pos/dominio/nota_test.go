package dominio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/pos/dominio"
)

// RF-04 11.1: la nota se guarda en un renglón, hasta 120 letras y sin caracteres de control.
func TestNormalizarNota(t *testing.T) {
	largo := strings.Repeat("ñ", 120)
	for _, c := range []struct {
		entrada, quiero string
		falla           bool
	}{
		{"  retira\n a las  18 ", "retira a las 18", false},
		{"   ", "", false},
		{largo, largo, false},
		{largo + "x", "", true},
		{"corta\x1bm", "", true},
		{"\xff", "", true},
	} {
		got, err := dominio.NormalizarNota(c.entrada)
		if (err != nil) != c.falla {
			t.Errorf("NormalizarNota(%q) err = %v", c.entrada, err)
			continue
		}
		if texto := valor(got); texto != c.quiero || (got != nil) != (c.quiero != "") {
			t.Errorf("NormalizarNota(%q) = %q", c.entrada, texto)
		}
	}
	v := dominio.Venta{Estado: dominio.VentaConfirmada}
	nota := "tarde"
	if err := v.FijarNota(&nota); err == nil || v.Nota != nil {
		t.Errorf("FijarNota en Confirmada: %v, %v", err, v.Nota)
	}
}

func valor(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
