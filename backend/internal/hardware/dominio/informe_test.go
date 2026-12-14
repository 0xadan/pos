// RF-64 T-DIS-04 (decisión 6): informe de ventas impreso desde el modal
// Informe. Título, vista, período, totales (con ticket promedio) y las filas
// de la vista; un solo corte y sin pulso de cajón. 42 y 48 columnas, PC858.
// Golden en testdata/escpos/informe-*.{bin,txt}; se generan con
//
//	go test ./internal/hardware/dominio -run 'TestGolden_Escpos/informe-' -args -actualizar
package dominio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/hardware/dominio"
)

func datosInformeMedio() dominio.DatosInformeVentas {
	return dominio.DatosInformeVentas{
		Vista:                  "Por medio",
		Desde:                  time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		Hasta:                  time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		Impreso:                time.Date(2026, 12, 5, 23, 15, 0, 0, time.UTC), // 20:15 en Buenos Aires
		Tickets:                4,
		VentasCentavos:         2_500_000,
		DevolucionesCentavos:   120_000,
		NetoCentavos:           2_380_000,
		TicketPromedioCentavos: 625_000,
		Filas: []dominio.FilaInformeVentas{
			{Rotulo: "Efectivo", MontoCentavos: 1_400_000},
			{Rotulo: "QR", MontoCentavos: 980_000},
		},
	}
}

func datosInformeProducto() dominio.DatosInformeVentas {
	d := datosInformeMedio()
	d.Vista = "Por producto"
	d.Hasta = time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	d.Filas = []dominio.FilaInformeVentas{
		{Rotulo: "Jamón cocido Paladini", Detalle: "1,250 kg", MontoCentavos: 1_500_000},
		{Rotulo: "Yerba Playadito 1 kg", Detalle: "2 u", MontoCentavos: 880_000},
	}
	return d
}

func datosInformeVacio() dominio.DatosInformeVentas {
	return dominio.DatosInformeVentas{
		Vista:   "Por rubro",
		Desde:   time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		Hasta:   time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC),
		Impreso: time.Date(2026, 12, 5, 23, 15, 0, 0, time.UTC),
	}
}

func casosGoldenInforme() []casoGolden {
	inf := func(d func() dominio.DatosInformeVentas, n int) func() ([]byte, error) {
		return func() ([]byte, error) { return dominio.ImpresoInformeVentas(d(), n) }
	}
	var casos []casoGolden
	for _, n := range []int{42, 48} {
		col := "-42"
		if n == 48 {
			col = "-48"
		}
		casos = append(casos,
			casoGolden{nombre: "informe-medio" + col, generar: inf(datosInformeMedio, n), ticket: true,
				contiene: []string{"INFORME DE VENTAS", "Por medio", fila("Desde", "05/12/2026", n),
					fila("Impreso", "05/12/2026 20:15", n), fila("Ventas", "4", n), fila("Neto", "$23.800,00", n),
					fila("Ticket promedio", "$6.250,00", n), fila("Efectivo", "$14.000,00", n), fila("QR", "$9.800,00", n)}},
			casoGolden{nombre: "informe-producto" + col, generar: inf(datosInformeProducto, n), ticket: true,
				contiene: []string{"Por producto", fila("Hasta", "11/12/2026", n), "Jamón cocido Paladini",
					fila("  1,250 kg", "$15.000,00", n), fila("  2 u", "$8.800,00", n)}},
			casoGolden{nombre: "informe-vacio" + col, generar: inf(datosInformeVacio, n), ticket: true,
				contiene: []string{"Por rubro", fila("Ventas", "0", n), fila("Ticket promedio", "$0,00", n), "Sin ventas en el período"}},
		)
	}
	return casos
}

// RF-64 T-DIS-04
func TestComponerInformeVentas_ColumnasInvalidas(t *testing.T) {
	if _, err := dominio.ComponerInformeVentas(datosInformeMedio(), 40); !errors.Is(err, dominio.ErrColumnasInvalidas) {
		t.Fatalf("err = %v, quiero ErrColumnasInvalidas", err)
	}
}
