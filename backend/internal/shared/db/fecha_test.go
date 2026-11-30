// RNF-15 (fechas en UTC) y hueco 14 de 01-analisis.md: las fechas se guardan
// como TEXT 2006-01-02T15:04:05.000Z, con milisegundos truncados, y el orden de
// texto es el orden temporal. T-PC1-03 (a).
package db_test

import (
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

var art = time.FixedZone("ART", -3*60*60)

// RNF-15: formato fijo, UTC, milisegundos truncados (nunca redondeados).
func TestFecha_Formato(t *testing.T) {
	casos := []struct {
		nombre string
		t      time.Time
		quiero string
	}{
		{"hora exacta", time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC), "2026-11-29T12:00:00.000Z"},
		{"con milisegundos", time.Date(2026, 11, 29, 12, 0, 0, 123_000_000, time.UTC), "2026-11-29T12:00:00.123Z"},
		{"ceros a la izquierda", time.Date(2026, 1, 2, 3, 4, 5, 6_000_000, time.UTC), "2026-01-02T03:04:05.006Z"},
		{"trunca microsegundos", time.Date(2026, 11, 29, 12, 0, 0, 500_600, time.UTC), "2026-11-29T12:00:00.000Z"},
		{"trunca, no redondea el cambio de año", time.Date(2026, 12, 31, 23, 59, 59, 999_999_999, time.UTC), "2026-12-31T23:59:59.999Z"},
		{"ART pasa a UTC y cambia de día", time.Date(2026, 11, 29, 21, 30, 0, 0, art), "2026-11-30T00:30:00.000Z"},
		{"hora local del sistema", time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC).In(time.Local), "2026-11-29T12:00:00.000Z"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := db.Fecha(c.t); got != c.quiero {
				t.Errorf("Fecha(%v) = %q; quiero %q", c.t, got, c.quiero)
			}
		})
	}
}

// RNF-15: ordenar por texto en SQL da el mismo orden que el tiempo.
func TestFecha_OrdenDeTextoEsTemporal(t *testing.T) {
	// Ordenadas en el tiempo; mezclan zonas y unidades que cambian de dígito.
	tiempos := []time.Time{
		time.Date(2025, 12, 31, 23, 59, 59, 999_000_000, time.UTC),
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 1, 0, 0, 0, 1_000_000, time.UTC),
		time.Date(2026, 1, 1, 0, 0, 0, 10_000_000, time.UTC),
		time.Date(2026, 1, 1, 0, 0, 0, 100_000_000, time.UTC),
		time.Date(2026, 1, 1, 0, 0, 9, 0, time.UTC),
		time.Date(2026, 1, 1, 0, 0, 10, 0, time.UTC),
		time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 1, 7, 0, 0, 0, art), // 10:00 UTC
		time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 1, 10, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 29, 22, 0, 0, 0, art), // 2026-11-30 01:00 UTC
		time.Date(2026, 11, 30, 2, 0, 0, 0, time.UTC),
	}
	for i := 1; i < len(tiempos); i++ {
		a, b := db.Fecha(tiempos[i-1]), db.Fecha(tiempos[i])
		if !(a < b) {
			t.Errorf("orden de texto roto: %q no es menor que %q (%v < %v)", a, b, tiempos[i-1], tiempos[i])
		}
	}
}

// RNF-15: LeerFecha(Fecha(t)) devuelve t truncado al milisegundo, en UTC.
func TestLeerFecha_IdaYVuelta(t *testing.T) {
	tiempos := []time.Time{
		time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 29, 12, 0, 0, 123_456_789, time.UTC),
		time.Date(2026, 12, 31, 23, 59, 59, 999_999_999, time.UTC),
		time.Date(2026, 11, 29, 21, 30, 0, 7_000_000, art),
		time.Date(2028, 2, 29, 0, 0, 0, 0, time.UTC),
	}
	for _, x := range tiempos {
		s := db.Fecha(x)
		got, err := db.LeerFecha(s)
		if err != nil {
			t.Errorf("LeerFecha(%q): %v", s, err)
			continue
		}
		if want := x.Truncate(time.Millisecond); !got.Equal(want) {
			t.Errorf("LeerFecha(Fecha(%v)) = %v; quiero %v", x, got, want)
		}
		if got.Location() != time.UTC {
			t.Errorf("LeerFecha(%q) en %v; quiero UTC", s, got.Location())
		}
	}
}

// RNF-15: solo se acepta el formato exacto de Fecha.
func TestLeerFecha_RechazaMalFormadas(t *testing.T) {
	// Control: la forma correcta se acepta (si no, los rechazos no prueban nada).
	if _, err := db.LeerFecha("2026-11-29T12:00:00.000Z"); err != nil {
		t.Fatalf("LeerFecha de una fecha válida: %v", err)
	}

	malas := []string{
		"",
		"2026-11-29",
		"2026-11-29T12:00:00Z",          // sin milisegundos
		"2026-11-29T12:00:00.00Z",       // dos dígitos
		"2026-11-29T12:00:00.0000Z",     // cuatro dígitos
		"2026-11-29T12:00:00.000",       // sin Z
		"2026-11-29T12:00:00.000-03:00", // con zona
		"2026-11-29T12:00:00.000+00:00",
		"2026-11-29 12:00:00.000Z", // espacio en lugar de T
		"2026-11-29t12:00:00.000z", // minúsculas
		" 2026-11-29T12:00:00.000Z",
		"2026-11-29T12:00:00.000Z\n",
		"2026-13-01T00:00:00.000Z", // mes 13
		"2026-02-30T00:00:00.000Z", // 30 de febrero
		"2026-11-29T24:00:00.000Z", // hora 24
		"29/11/2026 12:00",
	}
	for _, s := range malas {
		if got, err := db.LeerFecha(s); err == nil {
			t.Errorf("LeerFecha(%q) = %v sin error; quiero error", s, got)
		}
	}
}
