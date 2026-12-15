// T-DIS-04 (decisión 6): «Ticket promedio» del informe (RF-64), calculado en
// el backend con el redondeo de shared/dinero (mitad lejos de cero, RNF-12).
package dominio_test

import (
	"testing"

	"pos/backend/internal/pos/dominio"
)

// RF-64 T-DIS-04
func TestArmarInforme_TicketPromedio(t *testing.T) {
	venta := func(importe int64) dominio.VentaInforme {
		return ventaInf(t, mediodia(5), []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 1, 1, "Yerba", 1000, importe)})
	}
	casos := []struct {
		nombre  string
		ventas  []int64
		esperar int64
	}{
		{"sin ventas da cero", nil, 0},
		{"una venta", []int64{450_000}, 450_000},
		{"exacto", []int64{100_000, 300_000}, 200_000},
		{"medio centavo redondea hacia arriba", []int64{100, 101}, 101},
		{"menos de medio centavo baja", []int64{100, 100, 101}, 100},
		{"más de medio centavo sube", []int64{100, 101, 101}, 101},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var vs []dominio.VentaInforme
			for _, v := range c.ventas {
				vs = append(vs, venta(v))
			}
			inf := armar(t, vs)
			if int64(inf.TicketPromedioCentavos) != c.esperar {
				t.Errorf("ticket promedio = %d, quiero %d", inf.TicketPromedioCentavos, c.esperar)
			}
		})
	}
}

// RF-64 T-DIS-04: las devoluciones no cambian el promedio (es lo vendido por ticket).
func TestArmarInforme_TicketPromedioIgnoraDevoluciones(t *testing.T) {
	vi := ventaInf(t, mediodia(5), []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 1, 1, "Yerba", 2000, 200_000)})
	dev := devolver(t, vi, mediodia(6), dominio.PedidoDevolucion{Items: []dominio.ItemDevolucionSolicitado{{ItemID: 1, CantidadMilesimas: 1000}}})
	inf := armar(t, []dominio.VentaInforme{vi}, dev)
	if inf.TicketPromedioCentavos != 200_000 {
		t.Errorf("ticket promedio = %d, quiero 200000", inf.TicketPromedioCentavos)
	}
}

// RF-64 T-DIS-04: renglones impresos de cada vista, en el orden del JSON.
func TestFilasVistaInforme(t *testing.T) {
	inf := dominio.Informe{
		Dias:      []dominio.FilaDiaInforme{{Fecha: "2026-12-05", Tickets: 1, NetoCentavos: 100}, {Fecha: "2026-12-06", Tickets: 3, NetoCentavos: 300}},
		Medios:    []dominio.FilaMedioInforme{{Medio: dominio.MedioEfectivo, MontoCentavos: 50}, {Medio: dominio.MedioSenasEnvases, MontoCentavos: -5}},
		Productos: []dominio.FilaProductoInforme{{Nombre: "Jamón", CantidadMilesimas: 1250, Unidad: "kg", MontoCentavos: 70}, {Nombre: dominio.NombreDevolucionesSinDetalle, MontoCentavos: -3}},
		Rubros:    []dominio.FilaRubroInforme{{Nombre: "Almacén", MontoCentavos: 9}},
	}
	casos := []struct {
		vista string
		want  []dominio.FilaVistaInforme
	}{
		{"dia", []dominio.FilaVistaInforme{{Rotulo: "05/12/2026", Detalle: "1 venta", MontoCentavos: 100}, {Rotulo: "06/12/2026", Detalle: "3 ventas", MontoCentavos: 300}}},
		{"medio", []dominio.FilaVistaInforme{{Rotulo: "Efectivo", MontoCentavos: 50}, {Rotulo: "Señas y envases", MontoCentavos: -5}}},
		{"producto", []dominio.FilaVistaInforme{{Rotulo: "Jamón", Detalle: "1,25 kg", MontoCentavos: 70}, {Rotulo: dominio.NombreDevolucionesSinDetalle, MontoCentavos: -3}}},
		{"rubro", []dominio.FilaVistaInforme{{Rotulo: "Almacén", MontoCentavos: 9}}},
		{"otra", nil},
	}
	for _, c := range casos {
		t.Run(c.vista, func(t *testing.T) {
			got := dominio.FilasVistaInforme(inf, c.vista)
			if len(got) != len(c.want) {
				t.Fatalf("filas = %+v, quiero %+v", got, c.want)
			}
			for i := range got {
				if got[i] != c.want[i] {
					t.Errorf("fila %d = %+v, quiero %+v", i, got[i], c.want[i])
				}
			}
			if _, ok := dominio.TituloVistaInforme(c.vista); ok != (c.vista != "otra") {
				t.Errorf("TituloVistaInforme(%q) ok = %v", c.vista, ok)
			}
		})
	}
}

// RF-64, relevamiento completo 50: el Informe muestra el promedio en pesos enteros. Se redondea una sola vez desde
// el promedio exacto (VentasCentavos / Tickets / 100), mitad lejos de cero; nunca desde el ya redondeado al centavo.
func TestArmarInforme_TicketPromedioPesos(t *testing.T) {
	venta := func(importe int64) dominio.VentaInforme {
		return ventaInf(t, mediodia(5), []dominio.ItemVenta{itemInf(1, dominio.ItemProducto, 1, 1, "Yerba", 1000, importe)})
	}
	casos := []struct {
		nombre  string
		ventas  []int64
		esperar int64
	}{
		{"sin ventas da cero", nil, 0},
		{"exacto", []int64{276_300}, 2763},
		// 552.499 / 2 = 276.249,5 centavos = $2762,495: el exacto baja a 2762 (redondear antes al centavo daría
		// 276.250 y después 2763, el doble redondeo que se evita).
		{"2762,495 baja sin doble redondeo", []int64{276_249, 276_250}, 2762},
		{"2762,50 sube", []int64{276_250}, 2763},
		{"1,50 sube", []int64{150}, 2},
		{"1,495 promedio baja", []int64{149, 150}, 1},
		{"0,49 baja", []int64{49}, 0},
		{"lienzo 240.400 en 87 ventas", repetir(87, 240_400_00/87, 240_400_00%87), 2763},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var vs []dominio.VentaInforme
			for _, v := range c.ventas {
				vs = append(vs, venta(v))
			}
			inf := armar(t, vs)
			if int64(inf.TicketPromedioPesos) != c.esperar {
				t.Errorf("ticket promedio en pesos = %d, quiero %d", inf.TicketPromedioPesos, c.esperar)
			}
		})
	}
}

// repetir arma n importes que suman n×base + resto (el resto se reparte de a un centavo).
func repetir(n int, base, resto int64) []int64 {
	out := make([]int64, n)
	for i := range out {
		out[i] = base
		if int64(i) < resto {
			out[i]++
		}
	}
	return out
}
