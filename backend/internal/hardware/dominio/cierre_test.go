// Contenido impreso del Cierre X y del Cierre Z (propuesta 0010, hueco 3 c:
// totales y detalle de cada movimiento con concepto o proveedor), RF-20
// (cierre del turno), RN-22 (esperado), CP-45 (aviso de tickets en espera que
// pasan al turno siguiente), RF-50 RF-69 @PC-1 HU-18 HU-20. El X no muestra
// esperado, contado ni diferencia (supuesto 1); el Z sí, con "Sobrante",
// "Faltante" o "Sin diferencia" (supuesto 10). El número del Z es el id del
// turno (supuesto 15). "REIMPRESIÓN" solo en la reimpresión con F6.
// Plan T-PC1-18, tanda 1.
//
// Contrato que asumen estas pruebas (backend/internal/hardware/dominio/cierre.go):
//
//	type TipoCierre string
//	const (
//		CierreX TipoCierre = "CIERRE_X"
//		CierreZ TipoCierre = "CIERRE_Z"
//	)
//	type TotalMedio struct {          // ventas por medio (PAGO.medio de 7.2)
//		Medio         string          // "EFECTIVO", "FIADO", ...
//		MontoCentavos dinero.Centavos // efectivo neto de vuelto
//	}
//	type MovimientoCierre struct {
//		Tipo          string // "RETIRO", "INGRESO", "PAGO_PROVEEDOR", "GASTO"
//		MontoCentavos dinero.Centavos
//		Concepto      string
//		Proveedor     string
//	}
//	type DatosCierre struct {
//		Comercio                     Comercio
//		Tipo                         TipoCierre
//		TurnoID                      int64     // "CIERRE Z Nº 12"
//		Apertura                     time.Time // UTC
//		Hasta                        time.Time // X: momento del corte; Z: cierre (UTC)
//		Operador                     string
//		Reimpresion                  bool
//		FondoFijoCentavos            dinero.Centavos
//		CantidadVentas               int
//		VentasPorMedio               []TotalMedio
//		CobrosCCEfectivoCentavos     dinero.Centavos
//		IngresosCentavos             dinero.Centavos
//		RetirosCentavos              dinero.Centavos
//		PagosProveedorCentavos       dinero.Centavos
//		GastosCentavos               dinero.Centavos
//		DevolucionesEfectivoCentavos dinero.Centavos // negativas
//		Movimientos                  []MovimientoCierre
//		EsperadoCentavos             dinero.Centavos // solo Z
//		ContadoCentavos              dinero.Centavos // solo Z
//		DiferenciaCentavos           dinero.Centavos // solo Z (contado − esperado)
//		TicketsEnEspera              int             // solo Z
//	}
//	func ComponerCierre(d DatosCierre, columnas int) ([]Linea, error) // tipo desconocido o columnas ≠ 42/48: error
//	func ImpresoCierre(d DatosCierre, columnas int) ([]byte, error)   // CodificarLineas(ComponerCierre(...))
//
// Líneas fijadas (fila = dos columnas al ancho):
//
//	encabezado del comercio; "CIERRE X" | "CIERRE Z Nº 12" centrado y en negrita;
//	"REIMPRESIÓN" (centrado, solo reimpresión);
//	fila("Apertura", fecha); fila("Hasta", fecha) en X | fila("Cierre", fecha) en Z;
//	"Operador: Dueño"; fila("Fondo fijo", …); fila("Cantidad de ventas", "2");
//	fila("Ventas en efectivo", …); fila("Ventas fiado", …);
//	fila("Cobros cuenta corriente", …); fila("Ingresos", …); fila("Retiros", …);
//	fila("Pagos a proveedores", …); fila("Gastos", …) y
//	fila("Devoluciones en efectivo", "-$…") solo si no son cero;
//	por movimiento, una línea que empieza con "  ", lleva el concepto o el
//	proveedor y termina con su importe;
//	solo Z: fila("Efectivo esperado", …), fila("Efectivo contado", …) y
//	fila("Faltante", "$200,00") | fila("Sobrante", "$100,00") | "Sin diferencia";
//	"Hay 1 ticket en espera. Pasa al turno siguiente." / "Hay N tickets en espera…" solo si N > 0.
package dominio_test

import (
	"bytes"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/hardware/dominio"
)

var (
	aperturaTurno = time.Date(2026, 12, 5, 11, 0, 0, 0, time.UTC)  // 08:00 en Buenos Aires
	cierreTurno   = time.Date(2026, 12, 5, 23, 15, 0, 0, time.UTC) // 20:15 en Buenos Aires
)

// datosCierreZ es el turno "completo" del plan, cerrado con contado $19.500:
// fondo $50.000; venta en efectivo de $1.700 (pagada con $2.000); venta
// fiado de $2.500; cobro CC en efectivo de $3.000; Alt+I $10.000 "Cambio del
// banco" (HU-18); R $5.000; Y $40.000 a "Distribuidora Sur" (HU-20).
// Esperado $19.700, diferencia −$200 (Faltante). Dos tickets en espera.
func datosCierreZ() dominio.DatosCierre {
	return dominio.DatosCierre{
		Comercio:          comercioEjemplo,
		Tipo:              dominio.CierreZ,
		TurnoID:           12,
		Apertura:          aperturaTurno,
		Hasta:             cierreTurno,
		Operador:          "Dueño",
		FondoFijoCentavos: 5_000_000,
		CantidadVentas:    2,
		VentasPorMedio: []dominio.TotalMedio{
			{Medio: "EFECTIVO", MontoCentavos: 170_000},
			{Medio: "FIADO", MontoCentavos: 250_000},
		},
		CobrosCCEfectivoCentavos: 300_000,
		IngresosCentavos:         1_000_000,
		RetirosCentavos:          500_000,
		PagosProveedorCentavos:   4_000_000,
		Movimientos: []dominio.MovimientoCierre{
			{Tipo: "INGRESO", MontoCentavos: 1_000_000, Concepto: "Cambio del banco"},
			{Tipo: "RETIRO", MontoCentavos: 500_000, Concepto: "Depósito en el banco"},
			{Tipo: "PAGO_PROVEEDOR", MontoCentavos: 4_000_000, Proveedor: "Distribuidora Sur", Concepto: "Fact. 0001-123"},
		},
		EsperadoCentavos:   1_970_000,
		ContadoCentavos:    1_950_000,
		DiferenciaCentavos: -20_000,
		TicketsEnEspera:    2,
	}
}

// datosCierreZSobrante: el mismo turno con contado $19.800 (+$100).
func datosCierreZSobrante() dominio.DatosCierre {
	d := datosCierreZ()
	d.ContadoCentavos, d.DiferenciaCentavos = 1_980_000, 10_000
	return d
}

// datosCierreZReimpresion: el Z faltante reimpreso con F6.
func datosCierreZReimpresion() dominio.DatosCierre {
	d := datosCierreZ()
	d.Reimpresion = true
	return d
}

// datosCierreX: el mismo turno a las 20:15, sin cerrar. Lleva cargados
// esperado, contado y diferencia para probar que el X no los imprime.
func datosCierreX() dominio.DatosCierre {
	d := datosCierreZ()
	d.Tipo = dominio.CierreX
	return d
}

func componerCierre(t *testing.T, d dominio.DatosCierre, n int) []dominio.Linea {
	t.Helper()
	l, err := dominio.ComponerCierre(d, n)
	if err != nil {
		t.Fatalf("ComponerCierre(%d): %v", n, err)
	}
	return l
}

// lineasComunes son las que llevan X y Z del turno completo.
func lineasComunes(n int) []string {
	return []string{
		fila("Apertura", "05/12/2026 08:00", n),
		"Operador: Dueño",
		fila("Fondo fijo", "$50.000,00", n),
		fila("Cantidad de ventas", "2", n),
		fila("Ventas en efectivo", "$1.700,00", n),
		fila("Ventas fiado", "$2.500,00", n),
		fila("Cobros cuenta corriente", "$3.000,00", n),
		fila("Ingresos", "$10.000,00", n),
		fila("Retiros", "$5.000,00", n),
		fila("Pagos a proveedores", "$40.000,00", n),
	}
}

// lineaDetalle busca la línea de detalle de un movimiento: empieza con dos
// espacios, lleva el texto y termina con el importe.
func lineaDetalle(lineas []dominio.Linea, texto, importe string) int {
	return slices.IndexFunc(lineas, func(l dominio.Linea) bool {
		return strings.HasPrefix(l.Texto, "  ") && strings.Contains(l.Texto, texto) && strings.HasSuffix(l.Texto, importe)
	})
}

var prefijosArqueo = []string{"Efectivo esperado", "Efectivo contado", "Faltante", "Sobrante", "Sin diferencia", "Diferencia"}

// propuesta 0010, RF-20 RN-22 CP-45 @PC-1 HU-18 HU-20
func TestComponerCierre(t *testing.T) {
	for _, n := range []int{42, 48} {
		col := strconv.Itoa(n)

		t.Run("Z faltante "+col, func(t *testing.T) {
			got := componerCierre(t, datosCierreZ(), n)
			anchoMaximo(t, got, n)
			if len(got) == 0 || got[0] != (dominio.Linea{Texto: "Almacén La Esquina", Alineacion: dominio.AlinearCentro, Negrita: true}) {
				t.Errorf("tiene que empezar con el encabezado del comercio:\n%s", mostrar(got))
			}
			iTit := indiceTexto(got, "CIERRE Z Nº 12")
			if iTit < 0 {
				t.Fatalf("falta \"CIERRE Z Nº 12\" (número = id del turno):\n%s", mostrar(got))
			}
			if l := got[iTit]; l.Alineacion != dominio.AlinearCentro || !l.Negrita {
				t.Errorf("el título va centrado y en negrita: %+v", l)
			}
			for _, s := range append(lineasComunes(n), fila("Cierre", "05/12/2026 20:15", n)) {
				if indiceTexto(got, s) < 0 {
					t.Errorf("falta %q:\n%s", s, mostrar(got))
				}
			}
			if i := indiceTexto(got, fila("Fondo fijo", "$50.000,00", n)); i >= 0 && i < iTit {
				t.Errorf("el fondo va después del título:\n%s", mostrar(got))
			}
			for _, m := range []struct{ texto, importe string }{
				{"Cambio del banco", "$10.000,00"},
				{"Depósito en el banco", "$5.000,00"},
				{"Distribuidora Sur", "$40.000,00"},
			} {
				if lineaDetalle(got, m.texto, m.importe) < 0 {
					t.Errorf("falta el detalle %q con %s:\n%s", m.texto, m.importe, mostrar(got))
				}
			}
			iEsp := indiceTexto(got, fila("Efectivo esperado", "$19.700,00", n))
			iCont := indiceTexto(got, fila("Efectivo contado", "$19.500,00", n))
			iDif := indiceTexto(got, fila("Faltante", "$200,00", n))
			if iEsp < 0 || iCont < 0 || iDif < 0 {
				t.Fatalf("faltan esperado $19.700, contado $19.500 o Faltante $200:\n%s", mostrar(got))
			}
			if !(iEsp < iCont && iCont < iDif) {
				t.Errorf("orden: esperado, contado, diferencia:\n%s", mostrar(got))
			}
			if conPrefijo(got, "Sobrante") >= 0 || indiceTexto(got, "Sin diferencia") >= 0 {
				t.Errorf("con faltante no va Sobrante ni Sin diferencia:\n%s", mostrar(got))
			}
			if conPrefijo(got, "Hay 2 tickets en espera") < 0 {
				t.Errorf("CP-45: falta \"Hay 2 tickets en espera\":\n%s", mostrar(got))
			}
			if indiceTexto(got, "REIMPRESIÓN") >= 0 {
				t.Errorf("el Z original no dice REIMPRESIÓN:\n%s", mostrar(got))
			}
			if conTexto(got, "Documento no válido como factura") >= 0 {
				t.Errorf("el cierre no es un ticket de venta:\n%s", mostrar(got))
			}
		})

		t.Run("Z sobrante "+col, func(t *testing.T) {
			got := componerCierre(t, datosCierreZSobrante(), n)
			anchoMaximo(t, got, n)
			for _, s := range []string{fila("Efectivo contado", "$19.800,00", n), fila("Sobrante", "$100,00", n)} {
				if indiceTexto(got, s) < 0 {
					t.Errorf("falta %q:\n%s", s, mostrar(got))
				}
			}
			if conPrefijo(got, "Faltante") >= 0 || indiceTexto(got, "Sin diferencia") >= 0 {
				t.Errorf("con sobrante no va Faltante ni Sin diferencia:\n%s", mostrar(got))
			}
		})

		t.Run("Z sin diferencia "+col, func(t *testing.T) {
			d := datosCierreZ()
			d.ContadoCentavos, d.DiferenciaCentavos = 1_970_000, 0
			got := componerCierre(t, d, n)
			if indiceTexto(got, "Sin diferencia") < 0 {
				t.Errorf("falta \"Sin diferencia\":\n%s", mostrar(got))
			}
			if conPrefijo(got, "Faltante") >= 0 || conPrefijo(got, "Sobrante") >= 0 {
				t.Errorf("sin diferencia no va Faltante ni Sobrante:\n%s", mostrar(got))
			}
		})

		t.Run("Z reimpresión "+col, func(t *testing.T) {
			got := componerCierre(t, datosCierreZReimpresion(), n)
			i := indiceTexto(got, "REIMPRESIÓN")
			if i < 0 {
				t.Fatalf("falta REIMPRESIÓN:\n%s", mostrar(got))
			}
			if got[i].Alineacion != dominio.AlinearCentro {
				t.Errorf("REIMPRESIÓN va centrado: %+v", got[i])
			}
			if indiceTexto(got, "CIERRE Z Nº 12") < 0 || indiceTexto(got, fila("Faltante", "$200,00", n)) < 0 {
				t.Errorf("la reimpresión tiene el mismo contenido del Z:\n%s", mostrar(got))
			}
		})

		t.Run("X sin esperado, contado ni diferencia "+col, func(t *testing.T) {
			got := componerCierre(t, datosCierreX(), n)
			anchoMaximo(t, got, n)
			i := indiceTexto(got, "CIERRE X")
			if i < 0 {
				t.Fatalf("falta \"CIERRE X\":\n%s", mostrar(got))
			}
			if l := got[i]; l.Alineacion != dominio.AlinearCentro || !l.Negrita {
				t.Errorf("el título va centrado y en negrita: %+v", l)
			}
			if conPrefijo(got, "CIERRE Z") >= 0 {
				t.Errorf("el X no dice CIERRE Z:\n%s", mostrar(got))
			}
			for _, s := range append(lineasComunes(n), fila("Hasta", "05/12/2026 20:15", n)) {
				if indiceTexto(got, s) < 0 {
					t.Errorf("falta %q:\n%s", s, mostrar(got))
				}
			}
			for _, p := range prefijosArqueo {
				if j := conPrefijo(got, p); j >= 0 {
					t.Errorf("supuesto 1: el X no muestra %q (arqueo ciego): %q", p, got[j].Texto)
				}
			}
			if conTexto(got, "$19.700,00") >= 0 || conTexto(got, "$19.500,00") >= 0 {
				t.Errorf("el X no imprime esperado ni contado:\n%s", mostrar(got))
			}
			if lineaDetalle(got, "Cambio del banco", "$10.000,00") < 0 {
				t.Errorf("el X lleva el detalle de movimientos:\n%s", mostrar(got))
			}
		})
	}

	t.Run("CP-45 sin tickets en espera no hay aviso", func(t *testing.T) {
		d := datosCierreZ()
		d.TicketsEnEspera = 0
		got := componerCierre(t, d, 48)
		if conTexto(got, "en espera") >= 0 {
			t.Errorf("con 0 tickets en espera no va el aviso:\n%s", mostrar(got))
		}
	})

	t.Run("CP-45 un ticket en espera en singular", func(t *testing.T) {
		d := datosCierreZ()
		d.TicketsEnEspera = 1
		got48 := componerCierre(t, d, 48)
		anchoMaximo(t, got48, 48)
		if indiceTexto(got48, "Hay 1 ticket en espera. Pasa al turno siguiente.") < 0 {
			t.Errorf("48 columnas: falta el aviso en singular:\n%s", mostrar(got48))
		}
		got42 := componerCierre(t, d, 42)
		anchoMaximo(t, got42, 42)
		i := conPrefijo(got42, "Hay 1 ticket en espera.")
		if i < 0 || i+1 >= len(got42) || got42[i].Texto+" "+got42[i+1].Texto != "Hay 1 ticket en espera. Pasa al turno siguiente." {
			t.Errorf("42 columnas: falta el aviso en singular:\n%s", mostrar(got42))
		}
	})

	t.Run("CP-45 tres tickets en espera", func(t *testing.T) {
		d := datosCierreZ()
		d.TicketsEnEspera = 3
		got := componerCierre(t, d, 42)
		anchoMaximo(t, got, 42)
		if conPrefijo(got, "Hay 3 tickets en espera") < 0 {
			t.Errorf("falta \"Hay 3 tickets en espera\":\n%s", mostrar(got))
		}
	})

	t.Run("gastos y devoluciones en efectivo solo si no son cero", func(t *testing.T) {
		got := componerCierre(t, datosCierreZ(), 48)
		if conPrefijo(got, "Gastos") >= 0 || conPrefijo(got, "Devoluciones") >= 0 {
			t.Errorf("en cero no van Gastos ni Devoluciones:\n%s", mostrar(got))
		}
		d := datosCierreZ()
		d.GastosCentavos = 150_000
		d.DevolucionesEfectivoCentavos = -120_000
		d.Movimientos = append(d.Movimientos, dominio.MovimientoCierre{Tipo: "GASTO", MontoCentavos: 150_000, Concepto: "Artículos de limpieza"})
		for _, n := range []int{42, 48} {
			got := componerCierre(t, d, n)
			for _, s := range []string{fila("Gastos", "$1.500,00", n), fila("Devoluciones en efectivo", "-$1.200,00", n)} {
				if indiceTexto(got, s) < 0 {
					t.Errorf("%d columnas: falta %q:\n%s", n, s, mostrar(got))
				}
			}
			if lineaDetalle(got, "Artículos de limpieza", "$1.500,00") < 0 {
				t.Errorf("%d columnas: falta el detalle del gasto:\n%s", n, mostrar(got))
			}
		}
	})

	t.Run("movimiento sin concepto: el detalle igual lleva su importe", func(t *testing.T) {
		d := datosCierreZ()
		d.Movimientos[1].Concepto = ""
		got := componerCierre(t, d, 48)
		if !slices.ContainsFunc(got, func(l dominio.Linea) bool {
			return strings.HasPrefix(l.Texto, "  ") && strings.HasSuffix(l.Texto, "$5.000,00")
		}) {
			t.Errorf("falta la línea de detalle del retiro sin concepto:\n%s", mostrar(got))
		}
	})

	t.Run("concepto y proveedor largos se cortan sin pasarse del ancho", func(t *testing.T) {
		d := datosCierreZ()
		d.Movimientos[0].Concepto = "Cambio del banco para el fin de semana largo con billetes chicos y monedas varia"
		d.Movimientos[2].Proveedor = strings.Repeat("Distribuidora ", 7) + "Sur S.R.L."
		for _, n := range []int{42, 48} {
			got := componerCierre(t, d, n)
			anchoMaximo(t, got, n)
			if lineaDetalle(got, "Cambio del banco", "$10.000,00") < 0 {
				t.Errorf("%d columnas: el importe del ingreso tiene que verse aunque el concepto sea largo:\n%s", n, mostrar(got))
			}
			if lineaDetalle(got, "Distribuidora", "$40.000,00") < 0 {
				t.Errorf("%d columnas: el importe del pago tiene que verse aunque el proveedor sea largo:\n%s", n, mostrar(got))
			}
		}
	})

	t.Run("bytes: ESC @ ESC t 19, un solo corte al final y sin ESC p", func(t *testing.T) {
		for _, d := range []dominio.DatosCierre{datosCierreX(), datosCierreZ(), datosCierreZReimpresion()} {
			for _, n := range []int{42, 48} {
				got, err := dominio.ImpresoCierre(d, n)
				if err != nil {
					t.Fatalf("ImpresoCierre(%s, %d): %v", d.Tipo, n, err)
				}
				if !bytes.Equal(got, dominio.CodificarLineas(componerCierre(t, d, n))) {
					t.Errorf("%s %d: ImpresoCierre ≠ CodificarLineas(ComponerCierre)", d.Tipo, n)
				}
				if !bytes.HasPrefix(got, prefijoTicket) || !bytes.HasSuffix(got, cmdCorte) || bytes.Count(got, cmdCorte) != 1 {
					t.Errorf("%s %d: inicio o corte incorrectos:\n%s", d.Tipo, n, volcar(got))
				}
				if bytes.Contains(got, prefijoPulso) {
					t.Errorf("%s %d: el cierre no abre el cajón:\n%s", d.Tipo, n, volcar(got))
				}
			}
		}
	})

	t.Run("errores: tipo desconocido y columnas inválidas", func(t *testing.T) {
		for _, tipo := range []dominio.TipoCierre{"", "X", "CIERRE_Y"} {
			d := datosCierreZ()
			d.Tipo = tipo
			if _, err := dominio.ComponerCierre(d, 48); err == nil {
				t.Errorf("tipo %q: quiero error", tipo)
			}
		}
		for _, n := range []int{0, 32, 40, 80} {
			if _, err := dominio.ComponerCierre(datosCierreZ(), n); !errors.Is(err, dominio.ErrColumnasInvalidas) {
				t.Errorf("ComponerCierre(%d) err = %v; quiero ErrColumnasInvalidas", n, err)
			}
		}
	})
}

// RN-22 RF-20 (ADR 0126): los cobros de cuenta anulados salen restando, solo si hubo. El efectivo va entre los renglones que
// suman el esperado; los de una cuenta, en su propio bloque, porque no son plata del cajón y ya restan en su cuenta.
func TestComponerCierre_CobrosAnulados(t *testing.T) {
	d := datosCierreX()
	if got := componerCierre(t, d, 42); conTexto(got, "nulados") >= 0 {
		t.Errorf("sin anulaciones no va el renglón:\n%s", mostrar(got))
	}
	for _, n := range []int{42, 48} {
		d.CobrosAnulados = []dominio.TotalCuenta{{MontoCentavos: 800_000}, {CuentaNombre: "Caja B", MontoCentavos: 300_000}}
		got := componerCierre(t, d, n)
		anchoMaximo(t, got, n)
		i := indiceTexto(got, fila("Cobros cuenta corriente", "$3.000,00", n))
		if i < 0 || got[i+1].Texto != fila("Cobros de cuenta anulados", "-$8.000,00", n) || !strings.HasPrefix(got[i+2].Texto, "Ingresos") {
			t.Errorf("debajo de los cobros va solo lo anulado en efectivo:\n%s", mostrar(got))
		}
		j := indiceTexto(got, fila("  Caja B", "-$3.000,00", n))
		if j < 0 || j > i || got[j-1].Texto != "Cobros de cuenta anulados" {
			t.Errorf("lo anulado de una cuenta va en su bloque, antes de los renglones del cajón:\n%s", mostrar(got))
		}
		d.CobrosAnulados = d.CobrosAnulados[1:]
		got = componerCierre(t, d, n)
		if i := indiceTexto(got, fila("Cobros cuenta corriente", "$3.000,00", n)); !strings.HasPrefix(got[i+1].Texto, "Ingresos") {
			t.Errorf("sin anulados en efectivo no va el renglón del cajón:\n%s", mostrar(got))
		}
	}
}

// RN-28.1 y 28.9 @AND-2: las ventas sin sistema van en su renglón, con el efectivo que ya se había contado.
func TestComponerCierre_VentasSinSistema(t *testing.T) {
	d := dominio.DatosCierre{Tipo: dominio.CierreX, TurnoID: 1, CantidadVentas: 5, SinSistemaCantidad: 3,
		SinSistemaCentavos: 2_130_000, SinSistemaEfectivoYaContadoCent: 2_000_000}
	texto := func() string {
		t.Helper()
		lineas, err := dominio.ComponerCierre(d, 42)
		if err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		for _, l := range lineas {
			b.WriteString(l.Texto + "\n")
		}
		return b.String()
	}
	got := texto()
	for _, quiero := range []string{"  Sin sistema (3)", "21.300,00", "  Efectivo ya contado antes", "20.000,00"} {
		if !strings.Contains(got, quiero) {
			t.Errorf("falta %q en:\n%s", quiero, got)
		}
	}
	d.SinSistemaCantidad, d.SinSistemaCentavos, d.SinSistemaEfectivoYaContadoCent = 0, 0, 0
	if got := texto(); strings.Contains(got, "istema") || strings.Contains(got, "ya contado") {
		t.Errorf("sin ventas no va el renglón:\n%s", got)
	}
}
