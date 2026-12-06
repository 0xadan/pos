// RN-22 (efectivo esperado = fondo + efectivo de ventas + cobros CC en
// efectivo + ingresos − retiros − pagos a proveedores − gastos +
// devoluciones), RF-20 (cierre del turno), CP-15 (el retiro descuenta del
// arqueo), @PC-1 HU-18 "Ingreso de valores", HU-20 "Pago a proveedor",
// HU-06 (parcial: retiro de $50.000). Plan T-PC1-18, supuestos 4 (sin tope
// contra el esperado: puede dar negativo) y 10 (diferencia = contado −
// esperado: positivo Sobrante, negativo Faltante).
//
// Contrato que asumen estas pruebas (backend/internal/contabilidad/dominio):
//
//	// cierre.go
//	type ComponentesEsperado struct {
//		FondoFijoCentavos            dinero.Centavos
//		PagosEfectivoVentasCentavos  dinero.Centavos // neto de vuelto
//		CobrosCCEfectivoCentavos     dinero.Centavos
//		IngresosCentavos             dinero.Centavos
//		RetirosCentavos              dinero.Centavos // positivo; resta
//		PagosProveedorCentavos       dinero.Centavos // positivo; resta
//		GastosCentavos               dinero.Centavos // positivo; resta
//		DevolucionesEfectivoCentavos dinero.Centavos // ya negativas (como en PAGO); suma
//	}
//	func CalcularEsperado(c ComponentesEsperado) dinero.Centavos
//	func Diferencia(contado, esperado dinero.Centavos) dinero.Centavos // contado − esperado
package dominio_test

import (
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

// turnoCompleto es el turno del plan: fondo $50.000; venta en efectivo de
// $1.700 pagada con $2.000 (neto $1.700); venta fiado de $2.500 (no suma);
// cobro CC en efectivo de $3.000; Alt+I $10.000; R $5.000; Y $40.000.
// Esperado $19.700.
func turnoCompleto() dominio.ComponentesEsperado {
	return dominio.ComponentesEsperado{
		FondoFijoCentavos:           5_000_000,
		PagosEfectivoVentasCentavos: 170_000,
		CobrosCCEfectivoCentavos:    300_000,
		IngresosCentavos:            1_000_000,
		RetirosCentavos:             500_000,
		PagosProveedorCentavos:      4_000_000,
	}
}

// RN-22 CP-15 @PC-1 HU-18 HU-20 HU-06
func TestCalcularEsperado_RN22(t *testing.T) {
	casos := []struct {
		nombre string
		c      dominio.ComponentesEsperado
		want   dinero.Centavos
	}{
		{"todo en cero", dominio.ComponentesEsperado{}, 0},
		{"solo fondo $20.000", dominio.ComponentesEsperado{FondoFijoCentavos: 2_000_000}, 2_000_000},
		{
			"HU-18 fondo $20.000 + ingreso $10.000 \"Cambio del banco\" = $30.000",
			dominio.ComponentesEsperado{FondoFijoCentavos: 2_000_000, IngresosCentavos: 1_000_000},
			3_000_000,
		},
		{
			"HU-20 pago a \"Distribuidora Sur\" $40.000 baja el esperado $40.000",
			dominio.ComponentesEsperado{FondoFijoCentavos: 5_000_000, PagosProveedorCentavos: 4_000_000},
			1_000_000,
		},
		{
			"HU-06 CP-15 retiro $50.000 baja el esperado $50.000",
			dominio.ComponentesEsperado{FondoFijoCentavos: 2_000_000, PagosEfectivoVentasCentavos: 8_000_000, RetirosCentavos: 5_000_000},
			5_000_000,
		},
		{"turno completo = $19.700 (el fiado no suma)", turnoCompleto(), 1_970_000},
		{
			"gasto resta",
			dominio.ComponentesEsperado{FondoFijoCentavos: 2_000_000, GastosCentavos: 150_000},
			1_850_000,
		},
		{
			"devolución en efectivo (negativa en PAGO) resta",
			dominio.ComponentesEsperado{FondoFijoCentavos: 2_000_000, PagosEfectivoVentasCentavos: 500_000, DevolucionesEfectivoCentavos: -120_000},
			2_380_000,
		},
		{
			"supuesto 4: retiro mayor al esperado da negativo",
			dominio.ComponentesEsperado{FondoFijoCentavos: 2_000_000, RetirosCentavos: 2_500_000},
			-500_000,
		},
		{
			"las ocho componentes a la vez",
			dominio.ComponentesEsperado{
				FondoFijoCentavos:            5_000_000,
				PagosEfectivoVentasCentavos:  170_000,
				CobrosCCEfectivoCentavos:     300_000,
				IngresosCentavos:             1_000_000,
				RetirosCentavos:              500_000,
				PagosProveedorCentavos:       4_000_000,
				GastosCentavos:               150_000,
				DevolucionesEfectivoCentavos: -20_000,
			},
			1_800_000,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.CalcularEsperado(c.c); got != c.want {
				t.Errorf("CalcularEsperado(%+v) = %d; quiero %d", c.c, got, c.want)
			}
		})
	}
}

// RF-20, supuesto 10: diferencia = contado − esperado.
func TestDiferencia_ContadoMenosEsperado(t *testing.T) {
	casos := []struct {
		nombre            string
		contado, esperado dinero.Centavos
		want              dinero.Centavos
	}{
		{"Faltante: contado $19.500 sobre $19.700 = −$200", 1_950_000, 1_970_000, -20_000},
		{"Sobrante: contado $19.800 sobre $19.700 = +$100", 1_980_000, 1_970_000, 10_000},
		{"Sin diferencia: contado $19.700", 1_970_000, 1_970_000, 0},
		{"esperado negativo: contado $0 sobre −$5.000 = +$5.000", 0, -500_000, 500_000},
		{"contado $0 sobre $19.700 = −$19.700", 0, 1_970_000, -1_970_000},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := dominio.Diferencia(c.contado, c.esperado); got != c.want {
				t.Errorf("Diferencia(%d, %d) = %d; quiero %d", c.contado, c.esperado, got, c.want)
			}
		})
	}
}
