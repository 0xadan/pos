package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
)

// RF-85 b (T-NUE-82 y T-NUE-83): «habrías ganado sin ella» es el ritmo anterior por los días, al margen sin
// oferta; sin ventas previas no se informa. Sin compras no hay fecha de compra.
func TestResultado_SinOferta(t *testing.T) {
	e := nuevoEntorno(t)
	v := &ventasDetalle{vendido: 60_000} // 2 por día: un juego de 2 yogures
	e.svc.ConVentas(v, dominio.ConfigCombosPorDefecto())
	p := e.yogures("2 yogures")
	p.Estado = servicio.EstadoActiva
	o := e.crear(p)
	e.reloj.Avanzar(48 * time.Hour)

	res, err := e.svc.Resultado(e.ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Margen sin oferta de 2 yogures: 2×(1.900−1.100) = $1.600 (160.000 centavos).
	if res.Dias < 2 || res.SinOferta == nil || int64(*res.SinOferta) != 160_000*int64(res.Dias) {
		t.Fatalf("sin oferta = %v (%d días)", res.SinOferta, res.Dias)
	}
	v.vendido = 0
	if res, err = e.svc.Resultado(e.ctx, o.ID); err != nil || res.SinOferta != nil {
		t.Fatalf("sin ventas previas = %v (%v)", res.SinOferta, err)
	}
	fecha, err := e.svc.CostoCompraFecha(e.ctx, o.Oferta, o.Evaluacion)
	if err != nil || fecha != nil {
		t.Fatalf("sin compras = %v (%v)", fecha, err)
	}
}

// RF-85 b (AUD-I57): los días de «Cómo le fue» se frenan cuando la oferta se termina antes de su vigencia.
func TestResultado_TerminadaAntesNoSigueSumandoDias(t *testing.T) {
	e := nuevoEntorno(t)
	e.svc.ConVentas(&ventasDetalle{vendido: 60_000}, dominio.ConfigCombosPorDefecto())
	p := e.yogures("2 yogures")
	p.VigenciaHasta = p.VigenciaDesde.AddDate(0, 0, 30)
	p.Estado = servicio.EstadoActiva
	o := e.crear(p)
	e.reloj.Avanzar(4 * 24 * time.Hour)
	if _, err := e.svc.Finalizar(e.ctx, o.ID); err != nil {
		t.Fatal(err)
	}
	antes, err := e.svc.Resultado(e.ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(20 * 24 * time.Hour)
	despues, err := e.svc.Resultado(e.ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if antes.Dias == 0 || antes.SinOferta == nil || despues.SinOferta == nil {
		t.Fatalf("sin datos: %+v / %+v", antes, despues)
	}
	if despues.Dias != antes.Dias || *despues.SinOferta != *antes.SinOferta {
		t.Errorf("al terminar: %d días y %d sin ella; 20 días después: %d días y %d", antes.Dias, *antes.SinOferta, despues.Dias, *despues.SinOferta)
	}
}

// RF-14, RF-85 b (AUD-I57): una oferta de solo los miércoles cuenta los miércoles que rigió, aunque empiece a
// media tarde de un martes (y el miércoles local, no el UTC).
func TestResultado_PorDiasCuentaSoloLosQueRigio(t *testing.T) {
	zona := time.FixedZone("BA", -3*3600)
	e := nuevoEntorno(t)
	e.svc.ConVentas(&ventasDetalle{vendido: 60_000}, dominio.ConfigCombosPorDefecto())
	desde := e.reloj.Ahora().In(zona)
	for desde.Weekday() != time.Tuesday {
		desde = desde.AddDate(0, 0, 1)
	}
	desde = time.Date(desde.Year(), desde.Month(), desde.Day(), 18, 0, 0, 0, zona)
	p := e.yogures("2 yogures")
	p.VigenciaDesde, p.VigenciaHasta = desde.UTC(), desde.AddDate(0, 0, 60).UTC()
	p.DiasSemana, _ = dominio.MascaraDias([]int{3})
	p.Estado = servicio.EstadoActiva
	o := e.crear(p)

	for _, c := range []struct {
		nombre string
		cuando time.Time
		dias   int
	}{
		{"martes 22:00, todavía no rigió", desde.Add(4 * time.Hour), 0},
		{"primer miércoles 09:00", desde.Add(15 * time.Hour), 1},
		{"cuarto miércoles 09:00", desde.AddDate(0, 0, 21).Add(15 * time.Hour), 4},
		{"el lunes siguiente", desde.AddDate(0, 0, 27), 4},
	} {
		e.reloj.Avanzar(c.cuando.Sub(e.reloj.Ahora()))
		r, err := e.svc.Resultado(e.ctx, o.ID)
		if err != nil {
			t.Fatal(err)
		}
		if r.Dias != c.dias {
			t.Errorf("%s: %d días; quiero %d", c.nombre, r.Dias, c.dias)
		}
		if c.dias > 0 && (r.SinOferta == nil || int64(*r.SinOferta) != 160_000*int64(c.dias)) {
			t.Errorf("%s: sin ella = %v; quiero $1.600 por día", c.nombre, r.SinOferta)
		}
	}
}
