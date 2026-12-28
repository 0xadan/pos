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

// RF-02 CP-98 (propuesta 0138): la seña tiene hasta 30 letras y se pone en el ticket abierto o en espera.
func TestFijarSena(t *testing.T) {
	largo := strings.Repeat("ñ", 30)
	if got, err := dominio.NormalizarSena(" " + largo + "\n"); err != nil || valor(got) != largo {
		t.Errorf("30 letras = %q, %v", valor(got), err)
	}
	if _, err := dominio.NormalizarSena(largo + "x"); err == nil || !strings.Contains(err.Error(), "La seña puede tener hasta 30 letras.") {
		t.Errorf("31 letras: %v", err)
	}
	sena := "campera roja"
	for _, e := range []dominio.EstadoVenta{dominio.VentaEnCurso, dominio.VentaPausada, dominio.VentaEsperandoPago,
		dominio.VentaConfirmada, dominio.VentaDevueltaParcial, dominio.VentaAnulada, dominio.VentaCancelada} {
		v := dominio.Venta{Estado: e}
		err := v.FijarSena(&sena)
		if quiero := e == dominio.VentaEnCurso || e == dominio.VentaPausada; (err == nil) != quiero || (v.Sena != nil) != quiero {
			t.Errorf("FijarSena en %s: %v, %q", e, err, valor(v.Sena))
		}
	}
}

func valor(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
