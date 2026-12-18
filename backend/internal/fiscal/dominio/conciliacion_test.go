// RF-89 @PC-5 (T-PC5-08): el mes se toma en hora de Argentina (UTC−3, sin horario de verano).
package dominio

import (
	"testing"
	"time"
)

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

// PC-5 H7: el día y el mes se cortan a las 03:00:00Z con la zona única (reloj.ZonaAR).
func TestDiaYMes_BordeDe03UTC(t *testing.T) {
	casos := []struct {
		utc, dia string
		mes      Mes
	}{
		{"2026-12-16T02:59:59.999Z", "2026-12-15", "2026-12"},
		{"2026-12-16T03:00:00.000Z", "2026-12-16", "2026-12"},
		{"2026-12-01T02:59:59.999Z", "2026-11-30", "2026-11"},
		{"2026-12-01T03:00:00.000Z", "2026-12-01", "2026-12"},
	}
	for _, c := range casos {
		if got := dia(c.utc); got != c.dia {
			t.Errorf("dia(%s) = %s; quiero %s", c.utc, got, c.dia)
		}
		if got := MesDeInstante(c.utc); got != c.mes {
			t.Errorf("MesDeInstante(%s) = %s; quiero %s", c.utc, got, c.mes)
		}
	}
	if f := Mes("2026-11").Fin(); !f.Equal(time.Date(2026, 12, 1, 2, 59, 59, 999_000_000, time.UTC)) {
		t.Errorf("Fin de 2026-11 = %v", f)
	}
}

// H19 a y b: el lugar en la prioridad (ADR 0056 #3): doble_comprobante, cuit_distinto, rechazado, pendiente_vencido, monto_distinto.
func TestJuzgar_PrioridadDobleYCuitDistinto(t *testing.T) {
	ahora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	rech := ComprobanteConc{ID: 1, TipoCbte: 11, Estado: "RechazadaARCA", CUIT: "20111111112", Monto: 100}
	otro := ComprobanteConc{ID: 2, TipoCbte: 11, Estado: "FacturadaCAE", CUIT: "20111111112", Monto: 100}
	casos := []struct {
		nombre string
		cs     []ComprobanteConc
		quiero string
	}{
		{"doble gana a todo", []ComprobanteConc{rech, otro}, IncDobleComprobante},
		{"cuit distinto gana a rechazado", []ComprobanteConc{rech}, IncCuitDistinto},
	}
	for _, c := range casos {
		inc, _ := juzgar(Inconsistencia{CUIT: "20222222223"}, 100, c.cs, "2026-12", ahora, IncSinComprobante)
		if inc == nil || inc.Tipo != c.quiero {
			t.Errorf("%s: %+v; quiero %s", c.nombre, inc, c.quiero)
		}
	}
	rech.CUIT = "20222222223"
	if inc, _ := juzgar(Inconsistencia{CUIT: "20222222223"}, 100, []ComprobanteConc{rech}, "2026-12", ahora, IncSinComprobante); inc == nil || inc.Tipo != IncRechazado {
		t.Errorf("mismo CUIT: %+v; quiero rechazado", inc)
	}
}

// RF-89 HU-12 @PC-5 (T-PC5-08, tanda 0): el estado de las NC de una devolución; si hay varias, gana la peor.
func TestEstadoNCDevolucion(t *testing.T) {
	ahora := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	hace := func(h int) string { return ahora.Add(-time.Duration(h) * time.Hour).Format("2006-01-02T15:04:05.000Z") }
	conCAE := ComprobanteConc{TipoCbte: 13, Estado: "FacturadaCAE", CAE: "123", Creado: hace(100)}
	pend := func(h int) ComprobanteConc {
		return ComprobanteConc{TipoCbte: 13, Estado: "PendienteCAE", Creado: hace(h)}
	}
	rech := ComprobanteConc{TipoCbte: 13, Estado: "RechazadaARCA", Creado: hace(1)}
	casos := []struct {
		nombre string
		ncs    []ComprobanteConc
		quiero string
	}{
		{"sin NC", nil, ""},
		{"con CAE", []ComprobanteConc{conCAE}, "con_cae"},
		{"pendiente de 23 h", []ComprobanteConc{pend(23)}, "en_tramite"},
		{"pendiente de 24 h justas", []ComprobanteConc{pend(24)}, "en_tramite"},
		{"pendiente de 25 h", []ComprobanteConc{pend(25)}, "trabada"},
		{"rechazada", []ComprobanteConc{rech}, "trabada"},
		{"con CAE y rechazada", []ComprobanteConc{conCAE, rech}, "trabada"},
		{"con CAE y pendiente reciente", []ComprobanteConc{conCAE, pend(2)}, "en_tramite"},
		{"pendiente reciente y vencida", []ComprobanteConc{pend(2), pend(30)}, "trabada"},
	}
	for _, c := range casos {
		if got := estadoNCDevolucion(c.ncs, ahora); got != c.quiero {
			t.Errorf("%s: %q; quiero %q", c.nombre, got, c.quiero)
		}
	}
}
