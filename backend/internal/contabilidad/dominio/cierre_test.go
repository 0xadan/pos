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
//
//	// Conciliación de lotes de tarjeta (T-PC1-23):
//	type LoteTarjetaEsperado struct {
//		CuentaCobroID    int64
//		CuentaNombre     string
//		Lote             string
//		CantidadPagos    int
//		EsperadoCentavos dinero.Centavos
//	}
//	type DeclaracionLote struct {
//		CuentaCobroID     int64
//		Lote              string
//		DeclaradoCentavos *dinero.Centavos
//		Conciliado        bool
//	}
//	type ConciliacionLote struct {
//		CuentaCobroID      int64
//		CuentaNombre       string
//		Lote               string
//		CantidadPagos      int
//		EsperadoCentavos   dinero.Centavos
//		DeclaradoCentavos  *dinero.Centavos
//		DiferenciaCentavos *dinero.Centavos // declarado - esperado (nil si declarado == nil)
//		Conciliado         bool
//	}
//	type ResumenConciliacionLotes struct {
//		Lotes              []ConciliacionLote
//		LotesPendientes    int
//		LotesConDiferencia int
//	}
//	func ConciliarLotes(esperados []LoteTarjetaEsperado, declaraciones []DeclaracionLote) (ResumenConciliacionLotes, error)
package dominio_test

import (
	"errors"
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

// RF-20, RN-22 @PC-1: conciliación por (cuenta, lote) de tarjeta al cierre Z:
// diferencia = declarado − esperado (cero, negativa, positiva, pendiente sin
// declarar), conteo de lotes_pendientes y lotes_con_diferencia y validaciones.
func TestConciliacionLote_Diferencias(t *testing.T) {
	t.Run("cálculo de diferencias, pendientes y múltiples cuentas/lotes", func(t *testing.T) {
		esperados := []dominio.LoteTarjetaEsperado{
			{CuentaCobroID: 2, CuentaNombre: "Posnet Mostrador", Lote: "001", CantidadPagos: 3, EsperadoCentavos: 1_100_000},
			{CuentaCobroID: 2, CuentaNombre: "Posnet Mostrador", Lote: "002", CantidadPagos: 2, EsperadoCentavos: 500_000},
			{CuentaCobroID: 3, CuentaNombre: "Terminal Caja 2", Lote: "001", CantidadPagos: 1, EsperadoCentavos: 250_000},
			{CuentaCobroID: 3, CuentaNombre: "Terminal Caja 2", Lote: "004", CantidadPagos: 1, EsperadoCentavos: 400_000},
		}
		declaraciones := []dominio.DeclaracionLote{
			// Diferencia cero y conciliado.
			{CuentaCobroID: 2, Lote: "001", DeclaradoCentavos: ptr(dinero.Centavos(1_100_000)), Conciliado: true},
			// Diferencia negativa (-$500 = faltante), marcado conciliado con diferencia.
			{CuentaCobroID: 2, Lote: "002", DeclaradoCentavos: ptr(dinero.Centavos(450_000)), Conciliado: true},
			// Diferencia positiva (+$200 = sobrante), aún sin tilde conciliado.
			{CuentaCobroID: 3, Lote: "001", DeclaradoCentavos: ptr(dinero.Centavos(270_000)), Conciliado: false},
			// Lote (3, "004") omitido -> queda pendiente sin declarar.
		}

		res, err := dominio.ConciliarLotes(esperados, declaraciones)
		if err != nil {
			t.Fatalf("ConciliarLotes: %v", err)
		}
		if len(res.Lotes) != 4 {
			t.Fatalf("len(Lotes) = %d; quiero 4", len(res.Lotes))
		}
		if res.LotesPendientes != 2 {
			t.Errorf("LotesPendientes = %d; quiero 2 ((3,001) sin tilde y (3,004) sin declarar)", res.LotesPendientes)
		}
		if res.LotesConDiferencia != 2 {
			t.Errorf("LotesConDiferencia = %d; quiero 2 ((2,002) negativa y (3,001) positiva)", res.LotesConDiferencia)
		}

		// (2, "001"): cero
		l0 := res.Lotes[0]
		if l0.DeclaradoCentavos == nil || *l0.DeclaradoCentavos != 1_100_000 ||
			l0.DiferenciaCentavos == nil || *l0.DiferenciaCentavos != 0 || !l0.Conciliado {
			t.Errorf("lote (2,001) inesperado: %+v", l0)
		}
		// (2, "002"): negativa (-50_000)
		l1 := res.Lotes[1]
		if l1.DeclaradoCentavos == nil || *l1.DeclaradoCentavos != 450_000 ||
			l1.DiferenciaCentavos == nil || *l1.DiferenciaCentavos != -50_000 || !l1.Conciliado {
			t.Errorf("lote (2,002) inesperado: %+v", l1)
		}
		// (3, "001"): positiva (+20_000), mismo número de lote en otra cuenta, sin tilde
		l2 := res.Lotes[2]
		if l2.DeclaradoCentavos == nil || *l2.DeclaradoCentavos != 270_000 ||
			l2.DiferenciaCentavos == nil || *l2.DiferenciaCentavos != 20_000 || l2.Conciliado {
			t.Errorf("lote (3,001) inesperado: %+v", l2)
		}
		// (3, "004"): pendiente sin declarar (nil/nil/false)
		l3 := res.Lotes[3]
		if l3.DeclaradoCentavos != nil || l3.DiferenciaCentavos != nil || l3.Conciliado {
			t.Errorf("lote (3,004) pendiente inesperado: %+v", l3)
		}
	})

	t.Run("sin lotes esperados y lote explícito con DeclaradoCentavos=nil", func(t *testing.T) {
		vacio, err := dominio.ConciliarLotes(nil, nil)
		if err != nil {
			t.Fatalf("ConciliarLotes vacío: %v", err)
		}
		if len(vacio.Lotes) != 0 || vacio.LotesPendientes != 0 || vacio.LotesConDiferencia != 0 {
			t.Errorf("resumen vacío inesperado: %+v", vacio)
		}

		res, err := dominio.ConciliarLotes(
			[]dominio.LoteTarjetaEsperado{{CuentaCobroID: 2, CuentaNombre: "Posnet", Lote: "010", CantidadPagos: 1, EsperadoCentavos: 300_000}},
			[]dominio.DeclaracionLote{{CuentaCobroID: 2, Lote: "010", DeclaradoCentavos: nil, Conciliado: false}},
		)
		if err != nil {
			t.Fatalf("ConciliarLotes pendiente explícito: %v", err)
		}
		if res.LotesPendientes != 1 || res.LotesConDiferencia != 0 ||
			res.Lotes[0].DeclaradoCentavos != nil || res.Lotes[0].DiferenciaCentavos != nil {
			t.Errorf("pendiente explícito inesperado: %+v", res)
		}
	})

	t.Run("rechaza declaraciones inválidas", func(t *testing.T) {
		esp := []dominio.LoteTarjetaEsperado{
			{CuentaCobroID: 2, CuentaNombre: "Posnet", Lote: "001", CantidadPagos: 1, EsperadoCentavos: 500_000},
		}
		casos := []struct {
			nombre string
			decl   []dominio.DeclaracionLote
		}{
			{
				nombre: "conciliado sin declarado",
				decl:   []dominio.DeclaracionLote{{CuentaCobroID: 2, Lote: "001", DeclaradoCentavos: nil, Conciliado: true}},
			},
			{
				nombre: "declarado negativo",
				decl:   []dominio.DeclaracionLote{{CuentaCobroID: 2, Lote: "001", DeclaradoCentavos: ptr(dinero.Centavos(-1)), Conciliado: false}},
			},
			{
				nombre: "declarado supera tope MaxImporteCentavos",
				decl:   []dominio.DeclaracionLote{{CuentaCobroID: 2, Lote: "001", DeclaradoCentavos: ptr(dinero.MaxImporteCentavos + 1), Conciliado: false}},
			},
			{
				nombre: "lote inexistente en el turno",
				decl:   []dominio.DeclaracionLote{{CuentaCobroID: 2, Lote: "999", DeclaradoCentavos: ptr(dinero.Centavos(500_000)), Conciliado: true}},
			},
			{
				nombre: "mismo (cuenta, lote) repetido",
				decl: []dominio.DeclaracionLote{
					{CuentaCobroID: 2, Lote: "001", DeclaradoCentavos: ptr(dinero.Centavos(500_000)), Conciliado: true},
					{CuentaCobroID: 2, Lote: "001", DeclaradoCentavos: ptr(dinero.Centavos(500_000)), Conciliado: true},
				},
			},
		}
		for _, c := range casos {
			t.Run(c.nombre, func(t *testing.T) {
				_, err := dominio.ConciliarLotes(esp, c.decl)
				var de *dominio.Error
				if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos {
					t.Fatalf("ConciliarLotes(%s) = %v; quiero Error(%s)", c.nombre, err, dominio.CodigoDatosInvalidos)
				}
			})
		}
	})
}
