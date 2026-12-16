package dominio

import (
	"errors"
	"strings"
	"testing"
)

// RF-09 RF-10 RF-11 (T-PC6-16)
func TestDecidirEntornoARCA_Tabla(t *testing.T) {
	const h, p, f = "homologacion", "produccion", "falso"
	const (
		okNoReg = iota
		okReg
		errDesc // ErrEntornoDesconocidoProduccion
		errDist // *ErrEntornoDistinto
	)
	casos := []struct {
		nombre           string
		virgen           bool
		guardado, actual string
		quiero           int
	}{}
	// Base virgen: arranca y registra solo si difiere.
	for _, g := range []string{"", h, p, f} {
		for _, a := range []string{h, p, f} {
			q := okReg
			if g == a {
				q = okNoReg
			}
			casos = append(casos, struct {
				nombre           string
				virgen           bool
				guardado, actual string
				quiero           int
			}{"virgen/" + g + "/" + a, true, g, a, q})
		}
	}
	// Base no virgen.
	for _, g := range []string{"", h, p, f} {
		for _, a := range []string{h, p, f} {
			q := errDist
			switch {
			case g == a:
				q = okNoReg
			case g == "" && a == p:
				q = errDesc
			case g == "":
				q = okReg
			}
			casos = append(casos, struct {
				nombre           string
				virgen           bool
				guardado, actual string
				quiero           int
			}{"noVirgen/" + g + "/" + a, false, g, a, q})
		}
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			reg, err := DecidirEntornoARCA(c.guardado, c.virgen, c.actual)
			switch c.quiero {
			case okNoReg, okReg:
				if err != nil {
					t.Fatalf("error inesperado: %v", err)
				}
				if reg != (c.quiero == okReg) {
					t.Fatalf("registrar = %v", reg)
				}
				return
			}
			if reg {
				t.Fatal("con error no debe registrar")
			}
			if !errors.Is(err, ErrEntornoARCA) {
				t.Fatalf("no es ErrEntornoARCA: %v", err)
			}
			var d *ErrEntornoDistinto
			if c.quiero == errDesc {
				if !errors.Is(err, ErrEntornoDesconocidoProduccion) || errors.As(err, &d) {
					t.Fatalf("esperaba ErrEntornoDesconocidoProduccion: %v", err)
				}
			} else {
				if !errors.As(err, &d) || d.Guardado != c.guardado || d.Actual != c.actual {
					t.Fatalf("esperaba ErrEntornoDistinto{%q,%q}: %v", c.guardado, c.actual, err)
				}
				if errors.Is(err, ErrEntornoDesconocidoProduccion) {
					t.Fatal("no debe ser ErrEntornoDesconocidoProduccion")
				}
			}
		})
	}
}

func TestDecidirEntornoARCA_ActualDesconocido(t *testing.T) {
	for _, virgen := range []bool{true, false} {
		for _, g := range []string{"", "homologacion", "produccion", "falso"} {
			reg, err := DecidirEntornoARCA(g, virgen, "otro")
			if reg || !errors.Is(err, ErrEntornoARCA) {
				t.Fatalf("virgen=%v guardado=%q: reg=%v err=%v", virgen, g, reg, err)
			}
		}
	}
}

func TestMensajeEntornoARCA(t *testing.T) {
	const h, p, f = "homologacion", "produccion", "falso"
	casos := []struct {
		nombre           string
		guardado, actual string
		contiene         []string
	}{
		{"prueba a produccion", h, p, []string{"docs/runbooks/produccion-arca.md", "paso 1", "cobros"}},
		{"falso a produccion", f, p, []string{"docs/runbooks/produccion-arca.md", "paso 1"}},
		{"vieja a produccion", "", p, []string{"docs/runbooks/produccion-arca.md", "paso 1"}},
		{"produccion a homologacion", p, h, []string{"POS_ARCA=produccion", "pos-server homologacion"}},
		{"produccion a falso", p, f, []string{"POS_ARCA=produccion", "pos-server homologacion"}},
		{"homologacion a falso", h, f, []string{h, f}},
		{"falso a homologacion", f, h, []string{h, f}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var err error
			if c.guardado == "" {
				_, err = DecidirEntornoARCA("", false, c.actual)
			} else {
				_, err = DecidirEntornoARCA(c.guardado, false, c.actual)
			}
			if err == nil {
				t.Fatal("esperaba error")
			}
			m := MensajeEntornoARCA(err)
			for _, s := range c.contiene {
				if !strings.Contains(m, s) {
					t.Errorf("el mensaje %q no contiene %q", m, s)
				}
			}
		})
	}
}
