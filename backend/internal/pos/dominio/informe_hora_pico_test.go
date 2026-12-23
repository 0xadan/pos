package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pos/dominio"
)

// RF-64: franja de dos horas (hora argentina, UTC-3) con más ventas netas del período.
func TestInforme_HoraPico_RF64(t *testing.T) {
	aLas := func(hora, min int) time.Time { return time.Date(2026, 12, 10, hora+3, min, 0, 0, time.UTC) }
	venta := func(f time.Time, importe int64) dominio.VentaInforme {
		return ventaInf(t, f, []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 1, 1, "Yerba", 1000, importe)},
			tramo(dominio.MedioEfectivo, importe))
	}
	casos := []struct {
		nombre       string
		ventas       []dominio.VentaInforme
		desde, hasta int
		pb           int64
	}{
		{"dos horas seguidas suman", []dominio.VentaInforme{venta(aLas(9, 0), 40_000), venta(aLas(18, 10), 30_000), venta(aLas(19, 59), 30_000)}, 18, 20, 6000},
		{"una sola hora: empieza en ella", []dominio.VentaInforme{venta(aLas(18, 30), 10_000)}, 18, 20, 10_000},
		{"empate: la más temprana", []dominio.VentaInforme{venta(aLas(8, 0), 10_000), venta(aLas(20, 0), 10_000)}, 8, 10, 5000},
		{"las 23 entran en 22 a 24", []dominio.VentaInforme{venta(aLas(23, 30), 10_000)}, 22, 24, 10_000},
		{"las 0", []dominio.VentaInforme{venta(aLas(0, 5), 10_000)}, 0, 2, 10_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			h := armar(t, c.ventas).HoraPico
			if h == nil || h.HoraDesde != c.desde || h.HoraHasta != c.hasta || int64(h.PorcentajePB) != c.pb {
				t.Fatalf("hora pico = %+v; quiero %d a %d, %d pb", h, c.desde, c.hasta, c.pb)
			}
		})
	}
	if h := armar(t, nil).HoraPico; h != nil {
		t.Fatalf("sin ventas = %+v; quiero nil", h)
	}
}

// RF-64 RF-38: la devolución resta en la hora en que se hizo, como en el informe; con neto <= 0 no hay hora pico.
func TestInforme_HoraPicoConDevolucion_RF64(t *testing.T) {
	aLas := func(hora int) time.Time { return time.Date(2026, 12, 10, hora+3, 0, 0, 0, time.UTC) }
	v1 := ventaInf(t, aLas(10), []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 1, 1, "Yerba", 1000, 50_000)}, tramo(dominio.MedioEfectivo, 50_000))
	v2 := ventaInf(t, aLas(17), []dominio.ItemVenta{itemInf(2, dominio.ItemProducto, 1, 1, "Yerba", 1000, 30_000)}, tramo(dominio.MedioEfectivo, 30_000))
	dev := devolver(t, v1, aLas(10), dominio.PedidoDevolucion{Total: true})

	h := armar(t, []dominio.VentaInforme{v1, v2}, dev).HoraPico
	if h == nil || h.HoraDesde != 17 || h.PorcentajePB != 10_000 {
		t.Fatalf("hora pico = %+v; quiero 17 a 19, 100 %%", h)
	}
	if h := armar(t, []dominio.VentaInforme{v1}, dev).HoraPico; h != nil {
		t.Fatalf("todo devuelto = %+v; quiero nil", h)
	}
}

// RF-64: cantidad de cobros por medio; la devolución no cuenta y un medio devuelto entero conserva su cobro.
func TestInforme_CobrosPorMedio_RF64(t *testing.T) {
	v1 := ventaInf(t, mediodia(10), []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 1, 1, "Yerba", 1000, 50_000)},
		tramo(dominio.MedioQR, 20_000), tramo(dominio.MedioTransferencia, 30_000))
	v2 := ventaInf(t, mediodia(10), []dominio.ItemVenta{itemInf(2, dominio.ItemProducto, 1, 1, "Yerba", 1000, 10_000)},
		tramo(dominio.MedioQR, 10_000))
	v3 := ventaInf(t, mediodia(10), []dominio.ItemVenta{itemInf(3, dominio.ItemProducto, 1, 1, "Yerba", 1000, 5_000)},
		tramo(dominio.MedioTarjeta, 5_000))
	dev := devolver(t, v3, mediodia(10), dominio.PedidoDevolucion{Total: true})

	got := map[dominio.MedioPago]int{}
	for _, f := range armar(t, []dominio.VentaInforme{v1, v2, v3}, dev).Medios {
		got[f.Medio] = f.Cobros
	}
	quiero := map[dominio.MedioPago]int{dominio.MedioQR: 2, dominio.MedioTransferencia: 1, dominio.MedioTarjeta: 1}
	for m, n := range quiero {
		if got[m] != n {
			t.Errorf("%s: %d cobros; quiero %d (%v)", m, got[m], n, got)
		}
	}
}

// Se prueban las 23 franjas: la venta de las 17 devuelta a las 18 deja a 16-18 con 100 netos, más que 10-12.
func TestInforme_HoraPicoTodasLasFranjas_RF64(t *testing.T) {
	aLas := func(hora int) time.Time { return time.Date(2026, 12, 10, hora+3, 0, 0, 0, time.UTC) }
	v1 := ventaInf(t, aLas(17), []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 1, 1, "Yerba", 1000, 10_000)}, tramo(dominio.MedioEfectivo, 10_000))
	v2 := ventaInf(t, aLas(10), []dominio.ItemVenta{itemInf(2, dominio.ItemProducto, 1, 1, "Yerba", 1000, 1_000)}, tramo(dominio.MedioEfectivo, 1_000))
	dev := devolver(t, v1, aLas(18), dominio.PedidoDevolucion{Total: true})
	h := armar(t, []dominio.VentaInforme{v1, v2}, dev).HoraPico
	if h == nil || h.HoraDesde != 16 || h.HoraHasta != 18 || h.PorcentajePB != 10_000 {
		t.Fatalf("hora pico = %+v; quiero 16 a 18", h)
	}
}
