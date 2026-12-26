package servicio_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-14: con días elegidos, la caja solo aplica la oferta esos días (el reloj de prueba arranca un martes).
func TestDias_LaCajaRespetaElDia(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.yogures("2 yogures")
	m, _ := dominio.MascaraDias([]int{3}) // miércoles
	p.DiasSemana = m
	o := e.crear(p)
	if o.Vigente || o.DiasSemana != m {
		t.Fatalf("el martes no rige: vigente %v, días %d", o.Vigente, o.DiasSemana)
	}
	if v, err := e.svc.VigentesParaCaja(e.ctx, nil); err != nil || len(v) != 0 {
		t.Fatalf("martes: %v, %v", v, err)
	}
	e.reloj.Avanzar(24 * time.Hour)
	if v, err := e.svc.VigentesParaCaja(e.ctx, nil); err != nil || len(v) != 1 || v[0].ID != o.ID {
		t.Fatalf("miércoles: %v, %v", v, err)
	}
}

type ventasDetalle struct {
	ventasFalsas
	vendido      dinero.Milesimas
	desde, hasta time.Time
}

func (v *ventasDetalle) VendidoPorOferta(context.Context) (map[int64]dinero.Milesimas, error) {
	return map[int64]dinero.Milesimas{1: 46_000}, nil
}

func (v *ventasDetalle) VendidoDeProducto(_ context.Context, _ int64, desde, hasta time.Time) (dinero.Milesimas, error) {
	v.desde, v.hasta = desde, hasta
	return v.vendido, nil
}

func (v *ventasDetalle) GananciaDeOfertas(_ context.Context, desde, hasta time.Time) (dinero.Centavos, bool, error) {
	v.desde, v.hasta = desde, hasta
	return 3_840_000, false, nil
}

// RF-85 b: «venías vendiendo» mira los 30 días previos al inicio y «necesitás» sale del margen con y sin oferta.
func TestRitmo_YResumenDeLista(t *testing.T) {
	e := nuevoEntorno(t)
	v := &ventasDetalle{vendido: 60_000} // 2 por día
	e.svc.ConVentas(v, dominio.ConfigCombosPorDefecto())
	p := e.yogures("2 yogures")
	_, r, _, _, err := e.svc.SimularConRitmo(e.ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	// Sin oferta el margen de 2 es 2×(1.900−1.100) = 1.600; con la oferta 3.500−2.200 = 1.300: 2×1600/1300 → 3.
	if r.VendiaPorDia != 2000 || r.NecesitaPorDia != 3000 || !v.hasta.Equal(p.VigenciaDesde) || !v.desde.Equal(p.VigenciaDesde.AddDate(0, 0, -30)) {
		t.Fatalf("ritmo = %+v (desde %v hasta %v)", r, v.desde, v.hasta)
	}
	res, err := e.svc.ResumenDeLista(e.ctx)
	if err != nil {
		t.Fatal(err)
	}
	// El mes en curso, en hora de Argentina.
	if res.GananciaMes != 3_840_000 || !slices.Equal([]int64{int64(res.Vendido[1])}, []int64{46_000}) ||
		!v.desde.Equal(time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)) || !v.hasta.Equal(time.Date(2027, 1, 1, 3, 0, 0, 0, time.UTC)) {
		t.Fatalf("resumen = %+v (desde %v hasta %v)", res, v.desde, v.hasta)
	}
}
