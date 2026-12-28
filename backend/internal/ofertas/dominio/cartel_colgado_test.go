// RF-16 (T-NUE-134, propuesta 0134, CP-95): cuándo se avisa «Sacá el cartel».
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
)

func TestCartelColgado_CuandoAvisa(t *testing.T) {
	zona, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		t.Fatal(err)
	}
	// La oferta termina el domingo 20/12 a las 23:59:59.999 de Buenos Aires.
	hasta := time.Date(2026, 12, 20, 23, 59, 59, 999e6, zona)
	impreso := time.Date(2026, 12, 18, 10, 0, 0, 0, zona)
	lunes := time.Date(2026, 12, 21, 8, 0, 0, 0, zona)
	sabado := time.Date(2026, 12, 19, 18, 30, 0, 0, zona)
	base := dominio.CartelColgado{OfertaID: 1, Estado: "ACTIVA", VigenciaHasta: hasta, ActualizadaEn: impreso, ImpresoEn: impreso}
	con := func(f func(*dominio.CartelColgado)) dominio.CartelColgado { c := base; f(&c); return c }
	casos := []struct {
		nombre  string
		c       dominio.CartelColgado
		ahora   time.Time
		avisa   bool
		termino time.Time
		dia     string
	}{
		{"vigente", base, sabado, false, time.Time{}, ""},
		{"vigente hasta el último instante", base, hasta, false, time.Time{}, ""},
		{"vencida", base, lunes, true, hasta, "2026-12-20"},
		{"terminada a mano antes de vencer", con(func(c *dominio.CartelColgado) { c.Estado, c.ActualizadaEn = "FINALIZADA", sabado }), sabado, true, sabado, "2026-12-19"},
		{"terminada a mano ya vencida: vale el día en que venció", con(func(c *dominio.CartelColgado) { c.Estado, c.ActualizadaEn = "FINALIZADA", lunes }), lunes, true, hasta, "2026-12-20"},
		{"vencida a las 00:00: el último día es el anterior", con(func(c *dominio.CartelColgado) { c.VigenciaHasta = time.Date(2026, 12, 21, 0, 0, 0, 0, zona) }),
			lunes, true, time.Date(2026, 12, 21, 0, 0, 0, 0, zona), "2026-12-20"},
		{"en borrador no avisa", con(func(c *dominio.CartelColgado) { c.Estado = "BORRADOR" }), lunes, false, time.Time{}, ""},
	}
	for _, x := range casos {
		t.Run(x.nombre, func(t *testing.T) {
			a, ok := x.c.Aviso(x.ahora.UTC(), zona)
			if ok != x.avisa || !a.TerminoEn.Equal(x.termino) || a.TerminoDia != x.dia {
				t.Errorf("aviso = %+v, %v; quiero %v, %v y %q", a, ok, x.avisa, x.termino, x.dia)
			}
		})
	}
}
