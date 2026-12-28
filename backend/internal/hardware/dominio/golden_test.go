// RF-04 RF-39 RF-47 CP-04 @PC-1 HU-04 "Venta en efectivo offline sin
// imprimir": bytes ESC/POS exactos contra archivos golden en testdata/escpos
// (los mismos que escribe FakeImpresora). Cada .bin tiene al lado su volcado
// legible .txt, versionado, que es lo que se revisa. Los golden solo se
// regeneran a mano:
//
//	go test ./internal/hardware/dominio -run TestGolden -args -actualizar
//
// y el volcado nuevo se revisa y se anota en docs/tareas/<ID>/03-implementacion.md
// antes de commitear. Además de comparar bytes, cada caso verifica a mano
// textos y comandos clave, para que un golden mal regenerado no pase.
// T-PC1-17.
package dominio_test

import (
	"bytes"
	"errors"
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/dinero"
)

var actualizar = flag.Bool("actualizar", false, "regenera testdata/escpos/*.bin y *.txt (revisar el volcado antes de commitear)")

var dirEscpos = filepath.Join("..", "..", "..", "..", "testdata", "escpos")

type casoGolden struct {
	nombre   string
	generar  func() ([]byte, error)
	ticket   bool     // empieza con ESC @ ESC t 19, termina con el corte y no abre el cajón
	contiene []string // textos (PC858) que tienen que estar, cada uno seguido de LF
}

func ticket48(d func() dominio.DatosTicket) func() ([]byte, error) {
	return func() ([]byte, error) { return dominio.ImpresoTicket(d(), 48) }
}

func casosGolden() []casoGolden {
	return []casoGolden{
		{
			nombre: "efectivo-vuelto", generar: ticket48(datosEfectivoVuelto), ticket: true,
			contiene: []string{
				"Almacén La Esquina", "Tel. 11 4444-5555",
				fila("Ticket Nº 123", "05/12/2026 14:30", 48), "Operador: Dueño",
				"Leche La Serenísima 1 L", fila("  3 x $1.000,00", "$3.000,00", 48),
				fila("TOTAL", "$4.950,00", 48), fila("Efectivo", "$5.000,00", 48), fila("Vuelto", "$50,00", 48),
				"Documento no válido como factura",
			},
		},
		{
			nombre: "pesable", generar: ticket48(datosPesable), ticket: true,
			contiene: []string{
				fila("  0,350 kg x $8.000,00/kg", "$2.800,00", 48),
				fila("  0,083 kg x $12.000,00/kg", "$1.000,00", 48),
				fila("TOTAL", "$3.800,00", 48),
			},
		},
		{
			nombre: "fiado-cliente-saldo", generar: ticket48(datosFiado), ticket: true,
			contiene: []string{
				fila("Fiado", "$6.900,00", 48), "Cliente: María Gómez", fila("Saldo", "$18.400,00", 48),
			},
		},
		{
			nombre: "mixto-efectivo-fiado", generar: ticket48(datosMixto), ticket: true,
			contiene: []string{
				fila("Descuento 10%", "-$500,00", 48), fila("TOTAL", "$4.500,00", 48),
				fila("Efectivo", "$3.000,00", 48), fila("Fiado", "$1.500,00", 48),
				"Cliente: Juan Pérez", fila("Saldo", "$1.500,00", 48),
			},
		},
		{
			nombre: "acentos-enie", generar: ticket48(datosAcentos), ticket: true,
			contiene: []string{
				"Fiambrería Ñandú", "Güemes 1234, Peñaflor", "Azúcar Ledesma 1 kg", "Ñoquis caseros ½ kg",
				"Pingüino de cerámica", "Té verde ? 20 saquitos", "Jabón de tocador ¡oferta!",
				"Documento no válido como factura",
			},
		},
		{
			nombre: "reimpresion", generar: ticket48(datosReimpresion), ticket: true,
			contiene: []string{"REIMPRESIÓN", fila("Ticket Nº 123", "05/12/2026 14:30", 48)},
		},
		{
			// T-NUE-02: la nota del ticket, al pie y partida por palabra.
			nombre: "ticket-con-nota", ticket: true,
			generar: ticket48(func() dominio.DatosTicket {
				d := datosEfectivoVuelto()
				d.Nota = "Retira a las 18 la vecina del 3.º B; guardar el pan aparte, en la bolsa de tela."
				return d
			}),
			contiene: []string{
				"Documento no válido como factura",
				"Nota: Retira a las 18 la vecina del 3.º B;", "guardar el pan aparte, en la bolsa de tela.",
			},
		},
		{
			// T-NUE-11: el mensaje al pie es lo último, después de la leyenda y de la nota.
			nombre: "ticket-mensaje-pie", ticket: true,
			generar: ticket48(func() dominio.DatosTicket {
				d := datosEfectivoVuelto()
				d.Nota = "Retira a las 18"
				d.Comercio.MensajePie = "¡Gracias por su compra, vuelva pronto!"
				return d
			}),
			contiene: []string{
				"Documento no válido como factura", "Nota: Retira a las 18", "¡Gracias por su compra, vuelva pronto!",
			},
		},
		{
			nombre:  "solo-pulso",
			generar: func() ([]byte, error) { return dominio.PulsoCajon(2) },
		},
		{
			nombre:  "pagina-prueba",
			generar: func() ([]byte, error) { return dominio.PaginaPrueba(comercioEjemplo, 48) },
			ticket:  true,
			contiene: []string{
				"Almacén La Esquina", "áéíóúüñÑ¿¡º$", "123456789012345678901234567890123456789012345678",
			},
		},
	}
}

// casosGoldenCaja son los impresos de caja de T-PC1-18 (11.1, propuesta
// 0010, RF-50 RF-69 RF-20 @PC-1 HU-18 HU-20 HU-06), cada uno a 42 y 48
// columnas, con acentos y ñ por PC858. Son archivos nuevos: los golden de
// T-PC1-17 no cambian byte a byte. Para generarlos (solo estos):
//
//	go test ./internal/hardware/dominio -run 'TestGolden_Escpos/(retiro|ingreso|pago-proveedor|cierre-)' -args -actualizar
func casosGoldenCaja() []casoGolden {
	mov := func(d func() dominio.DatosMovimiento, n int) func() ([]byte, error) {
		return func() ([]byte, error) { return dominio.ImpresoMovimiento(d(), n) }
	}
	cie := func(d func() dominio.DatosCierre, n int) func() ([]byte, error) {
		return func() ([]byte, error) { return dominio.ImpresoCierre(d(), n) }
	}
	var casos []casoGolden
	for _, n := range []int{42, 48} {
		col := "-" + strconv.Itoa(n)
		comunes := append(lineasComunes(n), "Almacén La Esquina")
		casos = append(casos,
			casoGolden{
				nombre: "retiro" + col, generar: mov(datosRetiro, n), ticket: true,
				contiene: []string{"Almacén La Esquina", "RETIRO DE CAJA", "Operador: Dueño",
					fila("Monto", "$50.000,00", n), "Concepto: Depósito en el banco"},
			},
			casoGolden{
				nombre: "ingreso" + col, generar: mov(datosIngreso, n), ticket: true,
				contiene: []string{"INGRESO A CAJA", fila("Monto", "$10.000,00", n), "Concepto: Cambio del banco"},
			},
			casoGolden{
				nombre: "pago-proveedor" + col, generar: mov(datosPagoProveedor, n), ticket: true,
				contiene: []string{"PAGO A PROVEEDOR", fila("Monto", "$40.000,00", n),
					"Proveedor: Distribuidora Sur", "Concepto: Fact. 0001-123"},
			},
			casoGolden{
				nombre: "cierre-x" + col, generar: cie(datosCierreX, n), ticket: true,
				contiene: append([]string{"CIERRE X", fila("Hasta", "05/12/2026 20:15", n)}, comunes...),
			},
			casoGolden{
				nombre: "cierre-z-faltante" + col, generar: cie(datosCierreZ, n), ticket: true,
				contiene: append([]string{"CIERRE Z Nº 12", fila("Cierre", "05/12/2026 20:15", n),
					fila("Efectivo esperado", "$19.700,00", n), fila("Efectivo contado", "$19.500,00", n),
					fila("Faltante", "$200,00", n)}, comunes...),
			},
			casoGolden{
				nombre: "cierre-z-sobrante" + col, generar: cie(datosCierreZSobrante, n), ticket: true,
				contiene: append([]string{"CIERRE Z Nº 12", fila("Efectivo contado", "$19.800,00", n),
					fila("Sobrante", "$100,00", n)}, comunes...),
			},
			casoGolden{
				nombre: "cierre-z-reimpresion" + col, generar: cie(datosCierreZReimpresion, n), ticket: true,
				contiene: append([]string{"REIMPRESIÓN", "CIERRE Z Nº 12", fila("Faltante", "$200,00", n)}, comunes...),
			},
		)
	}
	return casos
}

// RF-04 RF-39 RF-47 CP-04 @PC-1 HU-04; T-PC1-18: 11.1 RF-50 RF-69 RF-20 HU-18 HU-20; T-DIS-04: RF-64 (informe)
func TestGolden_Escpos(t *testing.T) {
	for _, c := range append(append(append(casosGolden(), casosGoldenCaja()...), casosGoldenCobroCC()...), append(casosGoldenInforme(), casosGoldenListado()...)...) {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := c.generar()
			if err != nil {
				t.Fatalf("generar: %v", err)
			}
			verificarContenido(t, c, got)

			rutaBin := filepath.Join(dirEscpos, c.nombre+".bin")
			rutaTxt := filepath.Join(dirEscpos, c.nombre+".txt")
			if *actualizar {
				if err := os.WriteFile(rutaBin, got, 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(rutaTxt, []byte(volcar(got)), 0o644); err != nil {
					t.Fatal(err)
				}
				t.Logf("actualizado %s: revisá %s antes de commitear", rutaBin, rutaTxt)
			}

			want, err := os.ReadFile(rutaBin)
			if errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("falta %s; generalo con -args -actualizar y revisá el volcado.\nVolcado actual:\n%s", rutaBin, volcar(got))
			}
			if err != nil {
				t.Fatal(err)
			}
			txt, err := os.ReadFile(rutaTxt)
			if err != nil {
				t.Fatalf("falta el volcado %s: %v", rutaTxt, err)
			}
			if volcar(want) != string(txt) {
				t.Errorf("%s no es el volcado de %s (se editó uno sin el otro)", rutaTxt, rutaBin)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("bytes distintos del golden %s.\n%s", rutaBin, diferenciaVolcados(volcar(got), volcar(want)))
			}
		})
	}
}

func verificarContenido(t *testing.T, c casoGolden, got []byte) {
	t.Helper()
	if c.ticket {
		if !bytes.HasPrefix(got, prefijoTicket) {
			t.Errorf("no empieza con ESC @ ESC t 19:\n%s", volcar(got))
		}
		if !bytes.HasSuffix(got, cmdCorte) || bytes.Count(got, cmdCorte) != 1 {
			t.Errorf("tiene que terminar con un solo corte parcial GS V 66 0:\n%s", volcar(got))
		}
		if bytes.Contains(got, prefijoPulso) {
			t.Errorf("el ticket no abre el cajón (el pulso es otro evento):\n%s", volcar(got))
		}
	}
	for _, s := range c.contiene {
		if !bytes.Contains(got, pc858Ref(s+"\n")) {
			t.Errorf("falta la línea %q:\n%s", s, volcar(got))
		}
	}
	if c.nombre == "solo-pulso" && !bytes.Equal(got, cmdPulsoPin2) {
		t.Errorf("solo-pulso = % x; quiero % x (ESC p 0 25 250, sin ESC @)", got, cmdPulsoPin2)
	}
}

// diferenciaVolcados muestra el primer renglón distinto y el volcado completo.
func diferenciaVolcados(got, want string) string {
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := 0; i < len(g) || i < len(w); i++ {
		var lg, lw string
		if i < len(g) {
			lg = g[i]
		}
		if i < len(w) {
			lw = w[i]
		}
		if lg != lw {
			return "primer renglón distinto (" + strconv.Itoa(i+1) + "):\n  obtenido: " + lg + "\n  golden:   " + lw +
				"\nvolcado obtenido:\n" + got
		}
	}
	return "mismo volcado; difieren bytes no visibles"
}

// RF-20, RN-22, CP-39 @PC-1: rótulos 2/3/4 en ticket, ventas por cuenta en X/Z
// y lotes conciliados en Z/F6, a 42 y 48 columnas, sin alterar los 28 golden
// files existentes en testdata/escpos/.
//
// Contrato que asumen estas pruebas (backend/internal/hardware/dominio):
//
//	func NombreMedioTicket(medio string) string // EFECTIVO->Efectivo, TRANSFERENCIA->Transferencia, QR->QR, TARJETA->Tarjeta, FIADO->Fiado
//	type TotalCuenta struct { CuentaNombre string; MontoCentavos dinero.Centavos }
//	type LoteCierre struct {
//		CuentaNombre       string
//		Lote               string
//		EsperadoCentavos   dinero.Centavos
//		DeclaradoCentavos  *dinero.Centavos
//		DiferenciaCentavos *dinero.Centavos
//		Conciliado         bool
//	}
//	DatosCierre suma VentasPorCuenta []TotalCuenta y LotesTarjeta []LoteCierre.
func TestImpresion_TicketYCierresCuentaLote(t *testing.T) {
	for _, tc := range []struct {
		medio, want string
	}{
		{"EFECTIVO", "Efectivo"},
		{"TRANSFERENCIA", "Transferencia"},
		{"QR", "QR"},
		{"TARJETA", "Tarjeta"},
		{"FIADO", "Fiado"},
	} {
		if got := dominio.NombreMedioTicket(tc.medio); got != tc.want {
			t.Errorf("NombreMedioTicket(%q) = %q; quiero %q", tc.medio, got, tc.want)
		}
	}

	for _, n := range []int{42, 48} {
		col := strconv.Itoa(n)
		t.Run("ticket medios 2/3/4 y recargo tarjeta "+col, func(t *testing.T) {
			d := datosEfectivoVuelto()
			d.Ajustes = []dominio.AjusteTicket{{Descripcion: "Recargo tarjeta 3 cuotas", ImporteCentavos: 100_000}}
			d.TotalCentavos = 1_800_000
			d.VueltoCentavos = 0
			d.Pagos = []dominio.PagoTicket{
				{Medio: dominio.NombreMedioTicket("TRANSFERENCIA"), MontoCentavos: 500_000},
				{Medio: dominio.NombreMedioTicket("QR"), MontoCentavos: 200_000},
				{Medio: dominio.NombreMedioTicket("TARJETA"), MontoCentavos: 1_100_000},
			}
			got, err := dominio.ImpresoTicket(d, n)
			if err != nil {
				t.Fatalf("ImpresoTicket(%d): %v", n, err)
			}
			verificarContenido(t, casoGolden{
				nombre: "ticket-manual-" + col,
				ticket: true,
				contiene: []string{
					fila("Recargo tarjeta 3 cuotas", "$1.000,00", n),
					fila("Transferencia", "$5.000,00", n),
					fila("QR", "$2.000,00", n),
					fila("Tarjeta", "$11.000,00", n),
				},
			}, got)
		})

		t.Run("cierre X con ventas por cuenta y medios digitales "+col, func(t *testing.T) {
			d := datosCierreX()
			d.VentasPorMedio = append(d.VentasPorMedio,
				dominio.TotalMedio{Medio: "TRANSFERENCIA", MontoCentavos: 1_300_000},
				dominio.TotalMedio{Medio: "QR", MontoCentavos: 500_000},
				dominio.TotalMedio{Medio: "TARJETA", MontoCentavos: 2_300_000},
			)
			d.VentasPorCuenta = []dominio.TotalCuenta{
				{CuentaNombre: "MP Mostrador", MontoCentavos: 1_800_000},
				{CuentaNombre: "Posnet Caja", MontoCentavos: 2_300_000},
			}
			got, err := dominio.ImpresoCierre(d, n)
			if err != nil {
				t.Fatalf("ImpresoCierre X(%d): %v", n, err)
			}
			verificarContenido(t, casoGolden{
				nombre: "x-cuentas-" + col,
				ticket: true,
				contiene: []string{
					fila("Ventas por transferencia", "$13.000,00", n),
					fila("Ventas con QR", "$5.000,00", n),
					fila("Ventas con tarjeta", "$23.000,00", n),
					"Ventas por cuenta",
					fila("  MP Mostrador", "$18.000,00", n),
					fila("  Posnet Caja", "$23.000,00", n),
				},
			}, got)
		})

		t.Run("cierre Z y reimpresión F6 con cuentas y lotes conciliados "+col, func(t *testing.T) {
			decl1 := dinero.Centavos(1_450_000)
			dif1 := dinero.Centavos(-50_000)
			for _, reimp := range []bool{false, true} {
				d := datosCierreZ()
				d.Reimpresion = reimp
				d.VentasPorCuenta = []dominio.TotalCuenta{
					{CuentaNombre: "MP Mostrador", MontoCentavos: 1_300_000},
					{CuentaNombre: "Posnet Caja", MontoCentavos: 2_300_000},
				}
				d.LotesTarjeta = []dominio.LoteCierre{
					{
						CuentaNombre:       "Posnet Caja",
						Lote:               "001",
						EsperadoCentavos:   1_500_000,
						DeclaradoCentavos:  &decl1,
						DiferenciaCentavos: &dif1,
						Conciliado:         true,
					},
					{
						CuentaNombre:     "Posnet Caja",
						Lote:             "002",
						EsperadoCentavos: 800_000,
						Conciliado:       false,
					},
				}
				got, err := dominio.ImpresoCierre(d, n)
				if err != nil {
					t.Fatalf("ImpresoCierre Z(%d, reimp=%v): %v", n, reimp, err)
				}
				esperado := []string{
					"Ventas por cuenta",
					fila("  MP Mostrador", "$13.000,00", n),
					fila("  Posnet Caja", "$23.000,00", n),
					"Lotes de tarjeta",
					fila("  Posnet Caja Lote 001", "$14.500,00", n),
					fila("    Dif. -$500,00", "Conciliado", n),
					fila("  Posnet Caja Lote 002", "$8.000,00", n),
					"    Pendiente",
				}
				if reimp {
					esperado = append(esperado, "REIMPRESIÓN")
				}
				verificarContenido(t, casoGolden{
					nombre:   "z-cuentas-lotes-" + col,
					ticket:   true,
					contiene: esperado,
				}, got)
			}
		})
	}
}
