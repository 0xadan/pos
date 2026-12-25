// RN-22 RF-75 CP-93 HU-12 (T-NUE-133, propuesta 0132, ADR 0130): control de los lotes de tarjeta después del cierre.
package dominio_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

var cierreLunes = time.Date(2026, 12, 7, 23, 0, 0, 0, time.UTC)

// cierreLote es el lote 12 de la cuenta 1 en el turno n; declarado < 0 = sin anotar.
func cierreLote(n int64, esperado, declarado dinero.Centavos) dominio.CierreLote {
	c := dominio.CierreLote{ConciliacionID: 100 + n, TurnoID: n, Orden: n, CuentaCobroID: 1, CuentaNombre: "Posnet", Lote: "12",
		CantidadPagos: 2, EsperadoCentavos: esperado, Cierre: cierreLunes.AddDate(0, 0, int(n-1))}
	if declarado >= 0 {
		c.DeclaradoCentavos = &declarado
	}
	return c
}

func control(id int64, declarado, esperado dinero.Centavos, cerrado bool, conciliaciones ...int64) dominio.ControlLote {
	return dominio.ControlLote{ID: id, CuentaCobroID: 1, Lote: "12", EsperadoCentavos: esperado, DeclaradoCentavos: declarado,
		DiferenciaCentavos: declarado - esperado, Cerrado: cerrado, Conciliaciones: conciliaciones}
}

func resumenLote(l dominio.LoteTarjeta) string {
	monto := func(c *dinero.Centavos) string {
		if c == nil {
			return "-"
		}
		return fmt.Sprint(int64(*c))
	}
	return fmt.Sprintf("%d/%d/%s/%s/%t/%d", len(l.Cierres), l.EsperadoCentavos, monto(l.DeclaradoCentavos), monto(l.DiferenciaCentavos),
		l.PorControlar, l.Desde.Day())
}

func TestJuntarLotes_CP93(t *testing.T) {
	otraCuenta := cierreLote(2, 700, -1)
	otraCuenta.ConciliacionID, otraCuenta.CuentaCobroID = 900, 2
	otroLote := cierreLote(2, 700, -1)
	otroLote.ConciliacionID, otroLote.Lote = 901, "13"
	casos := []struct {
		nombre    string
		cierres   []dominio.CierreLote
		controles []dominio.ControlLote
		quiero    []string // cierres/esperado/declarado/diferencia/por controlar/día desde el que se cuenta
	}{
		{"sin anotar", []dominio.CierreLote{cierreLote(1, 5000, -1)}, nil, []string{"1/5000/-/-/true/7"}},
		{"anotado en el Z sin diferencia", []dominio.CierreLote{cierreLote(1, 5000, 5000)}, nil, []string{"1/5000/5000/0/false/7"}},
		{"anotado en el Z con diferencia", []dominio.CierreLote{cierreLote(1, 5000, 4500)}, nil, []string{"1/5000/4500/-500/true/7"}},
		{"turnos seguidos: un renglón con la suma", []dominio.CierreLote{cierreLote(1, 5000, -1), cierreLote(2, 3000, -1)}, nil,
			[]string{"2/8000/-/-/true/7"}},
		{"turnos salteados: dos renglones", []dominio.CierreLote{cierreLote(1, 5000, -1), cierreLote(3, 3000, -1)}, nil,
			[]string{"1/5000/-/-/true/7", "1/3000/-/-/true/9"}},
		{"otra cuenta u otro número no se juntan", []dominio.CierreLote{cierreLote(1, 5000, -1), otraCuenta, otroLote}, nil,
			[]string{"1/5000/-/-/true/7", "1/700/-/-/true/8", "1/700/-/-/true/8"}},
		{"el segundo sin anotar trae la suma y cuenta desde el segundo", []dominio.CierreLote{cierreLote(1, 5000, 5000), cierreLote(2, 3000, -1)}, nil,
			[]string{"2/8000/-/-/true/8"}},
		{"controlado y coincide", []dominio.CierreLote{cierreLote(1, 5000, -1), cierreLote(2, 3000, -1)},
			[]dominio.ControlLote{control(1, 8000, 8000, true, 101, 102)}, []string{"2/8000/8000/0/false/7"}},
		{"controlado con diferencia sigue en la lista", []dominio.CierreLote{cierreLote(1, 5000, -1)},
			[]dominio.ControlLote{control(1, 4000, 5000, false, 101)}, []string{"1/5000/4000/-1000/true/7"}},
		{"vale el último control", []dominio.CierreLote{cierreLote(1, 5000, -1)},
			[]dominio.ControlLote{control(1, 5000, 5000, true, 101), control(2, 4000, 5000, false, 101)}, []string{"1/5000/4000/-1000/true/7"}},
		{"un cierre nuevo lo devuelve con la suma nueva", []dominio.CierreLote{cierreLote(1, 5000, -1), cierreLote(2, 3000, 3000)},
			[]dominio.ControlLote{control(1, 5000, 5000, true, 101)}, []string{"2/8000/-/-/true/8"}},
		{"un cierre nuevo no reinicia la cuenta de uno que quedó con diferencia", []dominio.CierreLote{cierreLote(1, 5000, -1), cierreLote(2, 3000, -1)},
			[]dominio.ControlLote{control(1, 4000, 5000, false, 101)}, []string{"2/8000/-/-/true/7"}},
		{"igual si el Z del primero coincidía", []dominio.CierreLote{cierreLote(1, 5000, 5000), cierreLote(2, 3000, -1)},
			[]dominio.ControlLote{control(1, 4000, 5000, false, 101)}, []string{"2/8000/-/-/true/7"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var got []string
			for _, l := range dominio.JuntarLotes(c.cierres, c.controles) {
				got = append(got, resumenLote(l))
				if l.CantidadPagos != 2*len(l.Cierres) {
					t.Errorf("pagos = %d con %d cierres", l.CantidadPagos, len(l.Cierres))
				}
			}
			if strings.Join(got, " ") != strings.Join(c.quiero, " ") {
				t.Errorf("lotes = %q; quiero %q", got, c.quiero)
			}
		})
	}
}

func TestNuevoControl_CP93(t *testing.T) {
	lote := dominio.JuntarLotes([]dominio.CierreLote{cierreLote(1, 5000, -1), cierreLote(2, 3000, -1)}, nil)[0]
	largo := strings.Repeat("ñ", 200)
	casos := []struct {
		nombre  string
		p       dominio.PedidoControlLote
		cerrado bool
		falla   string
	}{
		{"coincide", dominio.PedidoControlLote{DeclaradoCentavos: 8000}, true, ""},
		{"no coincide y queda abierto", dominio.PedidoControlLote{DeclaradoCentavos: 7000}, false, ""},
		{"se cierra con nota", dominio.PedidoControlLote{DeclaradoCentavos: 7000, CerrarConDiferencia: true, Nota: "  devolución en la terminal "}, true, ""},
		{"nota de 200", dominio.PedidoControlLote{DeclaradoCentavos: 7000, CerrarConDiferencia: true, Nota: largo}, true, ""},
		{"sin nota no se cierra", dominio.PedidoControlLote{DeclaradoCentavos: 7000, CerrarConDiferencia: true, Nota: "  "}, false, "Escribí por qué no coincide."},
		{"nota de 201", dominio.PedidoControlLote{DeclaradoCentavos: 7000, CerrarConDiferencia: true, Nota: largo + "ñ"}, false, "La nota puede tener hasta 200 letras."},
		{"negativo", dominio.PedidoControlLote{DeclaradoCentavos: -1}, false, "El total del lote tiene que estar entre $0 y $100.000.000."},
		{"muy grande", dominio.PedidoControlLote{DeclaradoCentavos: dinero.MaxImporteCentavos + 1}, false, "El total del lote tiene que estar entre $0 y $100.000.000."},
	}
	for _, c := range casos {
		got, err := dominio.NuevoControl(lote, c.p)
		if c.falla != "" {
			var e *dominio.Error
			if !errors.As(err, &e) || e.Codigo != dominio.CodigoDatosInvalidos || e.Mensaje != c.falla {
				t.Errorf("%s: error = %v; quiero %q", c.nombre, err, c.falla)
			}
			continue
		}
		if err != nil || got.Cerrado != c.cerrado || got.EsperadoCentavos != 8000 || got.DiferenciaCentavos != c.p.DeclaradoCentavos-8000 ||
			got.Nota != strings.TrimSpace(c.p.Nota) || len(got.Conciliaciones) != 2 {
			t.Errorf("%s: control = %+v, %v", c.nombre, got, err)
		}
	}
}

func TestAvisoLotes_RF75(t *testing.T) {
	lotes := dominio.JuntarLotes([]dominio.CierreLote{cierreLote(1, 5000, -1), cierreLote(3, 700, -1), cierreLote(5, 100, 100)}, nil)
	dias := func(d int, mas time.Duration) time.Time { return cierreLunes.AddDate(0, 0, d).Add(mas) }
	for _, c := range []struct {
		nombre string
		ahora  time.Time
		dias   int
		quiero string
	}{
		{"justo 3 días", dias(3, 0), 3, ""},
		{"pasados los 3 días", dias(3, time.Second), 3, "1 lote de tarjeta sin controlar."},
		{"los dos", dias(6, 0), 3, "2 lotes de tarjeta sin controlar."},
		{"con 10 días", dias(6, 0), 10, ""},
	} {
		a := dominio.AvisoLotes(lotes, c.dias, c.ahora)
		switch {
		case c.quiero == "" && a != nil, c.quiero != "" && (a == nil || a.Texto != c.quiero || a.Nivel != dominio.NivelAdvertencia ||
			a.Codigo != "LOTES_SIN_CONTROLAR" || a.Datos["cantidad"] == nil):
			t.Errorf("%s: aviso = %+v; quiero %q", c.nombre, a, c.quiero)
		}
	}
}
