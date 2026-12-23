// RF-22, RF-51, RF-76: informes impresos a pedido. Golden en testdata/escpos/listado-*; se generan con
//
//	go test ./internal/hardware/dominio -run 'TestGolden_Escpos/listado-' -args -actualizar
package dominio_test

import (
	"time"

	"pos/backend/internal/hardware/dominio"
)

func casosGoldenListado() []casoGolden {
	dia := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	d := dominio.DatosListado{Titulo: "GANANCIA", Desde: dia, Hasta: dia, Impreso: time.Date(2026, 12, 5, 23, 15, 0, 0, time.UTC),
		Resumen: []dominio.FilaListado{{Rotulo: "Vendido", Valor: "$25.000,00"}},
		Filas:   []dominio.FilaListado{{Rotulo: "Jamón cocido Paladini", Detalle: "1,250 kg", Valor: "$2.970,00"}}}
	var casos []casoGolden
	for _, n := range []int{42, 48} {
		col := "-42"
		if n == 48 {
			col = "-48"
		}
		casos = append(casos, casoGolden{nombre: "listado-ganancia" + col, ticket: true,
			generar:  func() ([]byte, error) { return dominio.ImpresoListado(d, n) },
			contiene: []string{"GANANCIA", fila("Desde", "05/12/2026", n), fila("Vendido", "$25.000,00", n), "Jamón cocido Paladini", fila("  1,250 kg", "$2.970,00", n)}})
	}
	return casos
}
