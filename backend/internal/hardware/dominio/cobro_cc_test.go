// RF-21 RF-47 (T-NUE-43): comprobante interno del cobro de cuenta, golden a 42 y 48 columnas.
//
//	go test ./internal/hardware/dominio -run 'TestGolden_Escpos/cobro-cc' -args -actualizar
package dominio_test

import (
	"strconv"

	"pos/backend/internal/hardware/dominio"
)

func datosCobroCC() dominio.DatosCobroCC {
	return dominio.DatosCobroCC{Comercio: comercioEjemplo, Cliente: "Marta Giménez", FechaHora: confirmada, Medio: "EFECTIVO",
		MontoCentavos: 1_000_000, RecibidoCentavos: 1_200_000, VueltoCentavos: 200_000, SaldoAnterior: 1_840_000, SaldoActual: 840_000}
}

func casosGoldenCobroCC() []casoGolden {
	var casos []casoGolden
	for _, n := range []int{42, 48} {
		casos = append(casos, casoGolden{
			nombre: "cobro-cc-" + strconv.Itoa(n), ticket: true,
			generar: func() ([]byte, error) { return dominio.ImpresoCobroCC(datosCobroCC(), n) },
			contiene: []string{"COMPROBANTE DE PAGO", "Documento no válido como factura", "Cliente: Marta Giménez",
				fila("Pagó con", "Efectivo", n), fila("Importe", "$10.000,00", n), fila("Vuelto", "$2.000,00", n),
				fila("Queda debiendo", "$8.400,00", n)},
		})
	}
	return casos
}
