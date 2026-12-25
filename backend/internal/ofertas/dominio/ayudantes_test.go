package dominio_test

import (
	"strings"
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

// RF-16, PC-5 H5: un solo formateador de porcentajes, también con pb negativos.
func TestFormatearPorcentaje_Negativos_PC5H5(t *testing.T) {
	for pb, quiero := range map[dinero.PuntosBasicos]string{-1250: "-12,5 %", -1205: "-12,05 %", -500: "-5 %", 1250: "12,5 %", 0: "0 %", -5: "-0,05 %"} {
		if got := dominio.FormatearPorcentaje(pb); got != quiero {
			t.Errorf("FormatearPorcentaje(%d) = %q; quiero %q", pb, got, quiero)
		}
	}
}

// RF-16, PC-5 H5, ADR 0054 #7: cartel y publicación cuentan igual el último día
// (hasta es inclusiva: un hasta a las 00:00 AR termina el día anterior).
func TestVigencia_CartelYPublicacionCoinciden_PC5H5(t *testing.T) {
	zona := reloj.ZonaAR()
	desde := time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC) // 00:00 del 20/12 AR
	casos := []struct {
		nombre string
		hasta  time.Time
		dia    string // dd/mm del último día
	}{
		{"hasta a las 00:00 AR del 31/12 termina el 30", time.Date(2026, 12, 31, 3, 0, 0, 0, time.UTC), "30/12"},
		{"hasta 23:59:59 AR del 31/12", time.Date(2027, 1, 1, 2, 59, 59, 0, time.UTC), "31/12"},
		{"hasta a las 00:00 AR del 21/12: un solo día", time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC), "20/12"},
	}
	for _, c := range casos {
		o := dominio.Oferta{Titulo: "X", Tipo: dominio.TipoPrecio, PrecioCentavos: 100, VigenciaDesde: desde, VigenciaHasta: c.hasta,
			Items: []dominio.ItemOferta{{ProductoID: 1, Nombre: "Pan", Rol: dominio.RolItem, CantidadMilesimas: 1000}}}
		cartel, err := dominio.ArmarCartel(o, "", zona)
		if err != nil {
			t.Fatal(err)
		}
		pub := dominio.TextoVigencia(desde, c.hasta, 0, zona)
		if !strings.Contains(cartel.Vigencia, c.dia) && !strings.Contains(cartel.Vigencia, "Válida el 20/12") {
			t.Errorf("%s: cartel %q no termina el %s", c.nombre, cartel.Vigencia, c.dia)
		}
		if !strings.Contains(pub, c.dia) && !strings.Contains(pub, "solo el 20/12") {
			t.Errorf("%s: publicación %q no termina el %s", c.nombre, pub, c.dia)
		}
		unDia := c.dia == "20/12"
		if unDia != strings.HasPrefix(cartel.Vigencia, "Válida el") || unDia != strings.HasPrefix(pub, "Válido solo el") {
			t.Errorf("%s: cartel %q y publicación %q difieren en un día o rango", c.nombre, cartel.Vigencia, pub)
		}
	}
}
