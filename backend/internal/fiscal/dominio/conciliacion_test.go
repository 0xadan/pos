// RF-89 @PC-5 (T-PC5-08): el mes se toma en hora de Argentina (UTC−3, sin horario de verano).
package dominio

import "testing"

func TestMes_LimitesEnHoraArgentina(t *testing.T) {
	m, err := ParsearMes("2026-11")
	if err != nil {
		t.Fatal(err)
	}
	d, h := m.InstantesUTC()
	if d != "2026-11-01T03:00:00.000Z" || h != "2026-12-01T03:00:00.000Z" {
		t.Errorf("instantes = %s a %s", d, h)
	}
	if dd, hh := m.Dias(); dd != "2026-11-01" || hh != "2026-12-01" {
		t.Errorf("días = %s a %s", dd, hh)
	}
	casos := map[string]Mes{
		"2026-12-01T02:50:00.000Z": "2026-11", // 30/11 23:50 en Buenos Aires
		"2026-12-01T03:00:00.000Z": "2026-12",
		"2026-11-01T02:59:59.999Z": "2026-10",
		"2026-01-01T02:00:00.000Z": "2025-12",
	}
	for utc, quiero := range casos {
		if got := MesDeInstante(utc); got != quiero {
			t.Errorf("MesDeInstante(%s) = %s; quiero %s", utc, got, quiero)
		}
	}
}

func TestParsearMes_Invalidos(t *testing.T) {
	for _, s := range []string{"", "2026-00", "2026-13", "2026-1", "26-11", "1999-12", "2026-11-01", "2026/11", " 2026-11"} {
		if _, err := ParsearMes(s); err == nil {
			t.Errorf("ParsearMes(%q) aceptó", s)
		}
	}
	for _, s := range []string{"2000-01", "2026-12"} {
		if _, err := ParsearMes(s); err != nil {
			t.Errorf("ParsearMes(%q): %v", s, err)
		}
	}
}
