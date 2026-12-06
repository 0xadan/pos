// 11.1 "Ticket interno de retiro, ingreso o pago a proveedor: tipo, monto,
// concepto o proveedor, operador, fecha y hora", RF-50 (retiro R), RF-69
// (ingreso Alt+I), @PC-1 HU-20 (pago a proveedor Y), HU-18 ("Cambio del
// banco"), HU-06 (retiro de $50.000). Fecha y hora en Buenos Aires desde UTC;
// ninguna línea pasa del ancho (42/48); el impreso termina con el corte y
// nunca lleva el pulso del cajón (el pulso es otro evento, propuesta 0009).
// Plan T-PC1-18, tanda 1.
//
// Contrato que asumen estas pruebas (backend/internal/hardware/dominio/interno.go):
//
//	type DatosMovimiento struct {
//		Comercio      Comercio
//		Tipo          string          // MOVIMIENTO_CAJA.tipo: "RETIRO", "INGRESO", "PAGO_PROVEEDOR"
//		MontoCentavos dinero.Centavos
//		Concepto      string          // vacío: sin línea
//		Proveedor     string          // nombre; solo en PAGO_PROVEEDOR
//		Operador      string
//		FechaHora     time.Time       // UTC; se imprime dd/mm/aaaa hh:mm en Buenos Aires
//	}
//	func ComponerMovimiento(d DatosMovimiento, columnas int) ([]Linea, error) // tipo desconocido o columnas ≠ 42/48: error
//	func ImpresoMovimiento(d DatosMovimiento, columnas int) ([]byte, error)   // CodificarLineas(ComponerMovimiento(...))
//
// Líneas que tiene que tener (en este orden relativo: encabezado, título, monto):
//
//	encabezado del comercio (como el ticket)
//	"RETIRO DE CAJA" | "INGRESO A CAJA" | "PAGO A PROVEEDOR"  centrado y en negrita
//	una línea con "dd/mm/aaaa hh:mm"
//	"Operador: <nombre>"
//	fila("Monto", "$50.000,00")
//	"Proveedor: <nombre>"   (solo PAGO_PROVEEDOR)
//	"Concepto: <texto>"     (solo si hay concepto; si es largo, sigue en otro renglón)
package dominio_test

import (
	"bytes"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"pos/backend/internal/hardware/dominio"
)

// datosRetiro es HU-06 / RF-50: retiro de $50.000 a las 14:30 de Buenos Aires.
func datosRetiro() dominio.DatosMovimiento {
	return dominio.DatosMovimiento{
		Comercio:      comercioEjemplo,
		Tipo:          "RETIRO",
		MontoCentavos: 5_000_000,
		Concepto:      "Depósito en el banco",
		Operador:      "Dueño",
		FechaHora:     confirmada,
	}
}

// datosIngreso es HU-18 / RF-69: ingreso de $10.000 "Cambio del banco".
func datosIngreso() dominio.DatosMovimiento {
	return dominio.DatosMovimiento{
		Comercio:      comercioEjemplo,
		Tipo:          "INGRESO",
		MontoCentavos: 1_000_000,
		Concepto:      "Cambio del banco",
		Operador:      "Dueño",
		FechaHora:     confirmada,
	}
}

// datosPagoProveedor es HU-20: $40.000 a "Distribuidora Sur" con factura.
func datosPagoProveedor() dominio.DatosMovimiento {
	return dominio.DatosMovimiento{
		Comercio:      comercioEjemplo,
		Tipo:          "PAGO_PROVEEDOR",
		MontoCentavos: 4_000_000,
		Concepto:      "Fact. 0001-123",
		Proveedor:     "Distribuidora Sur",
		Operador:      "Dueño",
		FechaHora:     confirmada,
	}
}

func componerMov(t *testing.T, d dominio.DatosMovimiento, n int) []dominio.Linea {
	t.Helper()
	l, err := dominio.ComponerMovimiento(d, n)
	if err != nil {
		t.Fatalf("ComponerMovimiento(%d): %v", n, err)
	}
	return l
}

// anchoMaximo falla si alguna línea pasa de n caracteres.
func anchoMaximo(t *testing.T, lineas []dominio.Linea, n int) {
	t.Helper()
	for i, l := range lineas {
		if c := utf8.RuneCountInString(l.Texto); c > n {
			t.Errorf("línea %d tiene %d caracteres (máximo %d): %q", i, c, n, l.Texto)
		}
	}
}

func conPrefijo(lineas []dominio.Linea, prefijo string) int {
	return slices.IndexFunc(lineas, func(l dominio.Linea) bool { return strings.HasPrefix(l.Texto, prefijo) })
}

func conTexto(lineas []dominio.Linea, sub string) int {
	return slices.IndexFunc(lineas, func(l dominio.Linea) bool { return strings.Contains(l.Texto, sub) })
}

// 11.1 RF-50 RF-69 @PC-1 HU-20 HU-18 HU-06
func TestComponerMovimiento(t *testing.T) {
	casos := []struct {
		nombre    string
		datos     func() dominio.DatosMovimiento
		titulo    string
		monto     string
		proveedor string // línea esperada o ""
		concepto  string // línea esperada o ""
	}{
		{"HU-06 RF-50 retiro", datosRetiro, "RETIRO DE CAJA", "$50.000,00", "", "Concepto: Depósito en el banco"},
		{"HU-18 RF-69 ingreso", datosIngreso, "INGRESO A CAJA", "$10.000,00", "", "Concepto: Cambio del banco"},
		{"HU-20 pago a proveedor", datosPagoProveedor, "PAGO A PROVEEDOR", "$40.000,00", "Proveedor: Distribuidora Sur", "Concepto: Fact. 0001-123"},
	}
	for _, c := range casos {
		for _, n := range []int{42, 48} {
			t.Run(c.nombre+" "+strconv.Itoa(n), func(t *testing.T) {
				got := componerMov(t, c.datos(), n)
				anchoMaximo(t, got, n)

				if len(got) == 0 || got[0] != (dominio.Linea{Texto: "Almacén La Esquina", Alineacion: dominio.AlinearCentro, Negrita: true}) {
					t.Errorf("tiene que empezar con el encabezado del comercio:\n%s", mostrar(got))
				}
				for _, s := range []string{"Av. Siempre Viva 742", "Tel. 11 4444-5555"} {
					if indiceTexto(got, s) < 0 {
						t.Errorf("falta %q del encabezado:\n%s", s, mostrar(got))
					}
				}
				iTit := indiceTexto(got, c.titulo)
				if iTit < 0 {
					t.Fatalf("falta el título %q:\n%s", c.titulo, mostrar(got))
				}
				if l := got[iTit]; l.Alineacion != dominio.AlinearCentro || !l.Negrita {
					t.Errorf("el título va centrado y en negrita: %+v", l)
				}
				if conTexto(got, "05/12/2026 14:30") < 0 {
					t.Errorf("falta la fecha y hora de Buenos Aires 05/12/2026 14:30:\n%s", mostrar(got))
				}
				if indiceTexto(got, "Operador: Dueño") < 0 {
					t.Errorf("falta el operador:\n%s", mostrar(got))
				}
				iMonto := indiceTexto(got, fila("Monto", c.monto, n))
				if iMonto < 0 {
					t.Fatalf("falta %q:\n%s", fila("Monto", c.monto, n), mostrar(got))
				}
				if iMonto < iTit {
					t.Errorf("el monto va después del título:\n%s", mostrar(got))
				}
				if c.proveedor != "" && indiceTexto(got, c.proveedor) < 0 {
					t.Errorf("falta %q:\n%s", c.proveedor, mostrar(got))
				}
				if c.proveedor == "" && conPrefijo(got, "Proveedor:") >= 0 {
					t.Errorf("sin proveedor no va la línea Proveedor:\n%s", mostrar(got))
				}
				if indiceTexto(got, c.concepto) < 0 {
					t.Errorf("falta %q:\n%s", c.concepto, mostrar(got))
				}
				for _, otro := range []string{"RETIRO DE CAJA", "INGRESO A CAJA", "PAGO A PROVEEDOR"} {
					if otro != c.titulo && indiceTexto(got, otro) >= 0 {
						t.Errorf("tiene el título de otro tipo %q:\n%s", otro, mostrar(got))
					}
				}
				if conTexto(got, "Documento no válido como factura") >= 0 || conTexto(got, "Ticket Nº") >= 0 {
					t.Errorf("el ticket interno no es un ticket de venta:\n%s", mostrar(got))
				}
			})
		}
	}

	t.Run("cruce de medianoche: 02:30 UTC son las 23:30 del día anterior", func(t *testing.T) {
		d := datosRetiro()
		d.FechaHora = time.Date(2026, 12, 6, 2, 30, 0, 0, time.UTC)
		got := componerMov(t, d, 48)
		if conTexto(got, "05/12/2026 23:30") < 0 {
			t.Errorf("quiero 05/12/2026 23:30 (Buenos Aires):\n%s", mostrar(got))
		}
		if conTexto(got, "06/12/2026") >= 0 {
			t.Errorf("imprimió la fecha UTC:\n%s", mostrar(got))
		}
	})

	t.Run("RF-50 concepto vacío no imprime su línea", func(t *testing.T) {
		for _, concepto := range []string{"", "   "} {
			d := datosRetiro()
			d.Concepto = concepto
			got := componerMov(t, d, 48)
			if conPrefijo(got, "Concepto") >= 0 {
				t.Errorf("concepto %q imprimió la línea:\n%s", concepto, mostrar(got))
			}
			if indiceTexto(got, fila("Monto", "$50.000,00", 48)) < 0 {
				t.Errorf("falta el monto:\n%s", mostrar(got))
			}
		}
	})

	t.Run("pago a proveedor sin concepto: proveedor sí, concepto no", func(t *testing.T) {
		d := datosPagoProveedor()
		d.Concepto = ""
		got := componerMov(t, d, 42)
		if indiceTexto(got, "Proveedor: Distribuidora Sur") < 0 || conPrefijo(got, "Concepto") >= 0 {
			t.Errorf("líneas:\n%s", mostrar(got))
		}
	})

	t.Run("concepto de 80 caracteres no pasa del ancho y no pierde palabras", func(t *testing.T) {
		d := datosIngreso()
		d.Concepto = "Cambio del banco para el fin de semana largo con billetes chicos y monedas varia"
		if utf8.RuneCountInString(d.Concepto) != 80 {
			t.Fatalf("el concepto de prueba tiene %d caracteres", utf8.RuneCountInString(d.Concepto))
		}
		for _, n := range []int{42, 48} {
			got := componerMov(t, d, n)
			anchoMaximo(t, got, n)
			var todo []string
			for _, l := range got {
				todo = append(todo, strings.Fields(l.Texto)...)
			}
			for _, p := range strings.Fields(d.Concepto) {
				if !slices.Contains(todo, p) {
					t.Errorf("%d columnas: falta la palabra %q del concepto:\n%s", n, p, mostrar(got))
				}
			}
			if conPrefijo(got, "Concepto: Cambio del banco") < 0 {
				t.Errorf("%d columnas: el concepto empieza con \"Concepto: \":\n%s", n, mostrar(got))
			}
		}
	})

	t.Run("proveedor de 100 caracteres no pasa del ancho", func(t *testing.T) {
		d := datosPagoProveedor()
		d.Proveedor = strings.Repeat("Distribuidora ", 7) + "Sur S.R.L."
		for _, n := range []int{42, 48} {
			got := componerMov(t, d, n)
			anchoMaximo(t, got, n)
			if conPrefijo(got, "Proveedor: Distribuidora") < 0 {
				t.Errorf("%d columnas: falta el proveedor:\n%s", n, mostrar(got))
			}
		}
	})

	t.Run("bytes: ESC @ ESC t 19, un solo corte al final y sin ESC p", func(t *testing.T) {
		for _, d := range []dominio.DatosMovimiento{datosRetiro(), datosIngreso(), datosPagoProveedor()} {
			for _, n := range []int{42, 48} {
				got, err := dominio.ImpresoMovimiento(d, n)
				if err != nil {
					t.Fatalf("ImpresoMovimiento(%s, %d): %v", d.Tipo, n, err)
				}
				lineas := componerMov(t, d, n)
				if !bytes.Equal(got, dominio.CodificarLineas(lineas)) {
					t.Errorf("%s %d: ImpresoMovimiento ≠ CodificarLineas(ComponerMovimiento)", d.Tipo, n)
				}
				if !bytes.HasPrefix(got, prefijoTicket) {
					t.Errorf("%s %d: no empieza con ESC @ ESC t 19:\n%s", d.Tipo, n, volcar(got))
				}
				if !bytes.HasSuffix(got, cmdCorte) || bytes.Count(got, cmdCorte) != 1 {
					t.Errorf("%s %d: tiene que terminar con un solo corte:\n%s", d.Tipo, n, volcar(got))
				}
				if bytes.Contains(got, prefijoPulso) {
					t.Errorf("%s %d: el ticket interno no lleva el pulso del cajón:\n%s", d.Tipo, n, volcar(got))
				}
			}
		}
	})

	t.Run("errores: tipo desconocido y columnas inválidas", func(t *testing.T) {
		for _, tipo := range []string{"", "PRESTAMO", "retiro"} {
			d := datosRetiro()
			d.Tipo = tipo
			if _, err := dominio.ComponerMovimiento(d, 48); err == nil {
				t.Errorf("tipo %q: quiero error", tipo)
			}
			if _, err := dominio.ImpresoMovimiento(d, 48); err == nil {
				t.Errorf("ImpresoMovimiento tipo %q: quiero error", tipo)
			}
		}
		for _, n := range []int{0, 32, 40, 80} {
			if _, err := dominio.ComponerMovimiento(datosRetiro(), n); !errors.Is(err, dominio.ErrColumnasInvalidas) {
				t.Errorf("ComponerMovimiento(%d) err = %v; quiero ErrColumnasInvalidas", n, err)
			}
		}
	})
}
