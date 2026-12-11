// T-PC3-06 (RF-55, RN-04, RN-13, 11.1 "Factura C", CP-23): golden ESC/POS de
// la Factura C, del ticket "en trámite" y de la venta completa (ticket +
// facturas seguidas, un corte cada una, sin pulso de cajón). Se generan con
// (solo estos):
//
//	go test ./internal/hardware/dominio -run 'TestGolden_Factura/' -args -actualizar
//
// y el volcado nuevo se revisa y se anota en 03-implementacion.md. Hasta que
// el implementador los genere, fallan con "falta ...bin" (a propósito): los
// textos clave (contiene) ya se verifican a mano, sin depender del golden.
package dominio_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"pos/backend/internal/hardware/dominio"
)

func factura(d func() dominio.DatosFactura, n int) func() ([]byte, error) {
	return func() ([]byte, error) { return dominio.ImpresoFactura(d(), n) }
}

func ticketEnTramite() dominio.DatosTicket {
	d := datosTransferencia()
	d.ComprobanteEnTramite = true
	return d
}

// datosTransferencia es el ticket Nº 123 pagado por transferencia (CP-07 sin
// efectivo): su Factura C es la de datosFacturaCF.
func datosTransferencia() dominio.DatosTicket {
	d := datosEfectivoVuelto()
	d.Pagos = []dominio.PagoTicket{{Medio: "Transferencia", MontoCentavos: 495000}}
	d.VueltoCentavos = 0
	return d
}

// ventaTicketYFacturas: ticket PC-1 primero y después cada Factura C (RN-04),
// concatenados como un solo envío a la impresora: 3 cortes, sin pulso.
func ventaTicketYFacturas(n int, d dominio.DatosTicket) ([]byte, error) {
	var out []byte
	t, err := dominio.ImpresoTicket(d, n)
	if err != nil {
		return nil, err
	}
	out = append(out, t...)
	for _, f := range []dominio.DatosFactura{datosFacturaCF(), datosFacturaDNI()} {
		b, err := dominio.ImpresoFactura(f, n)
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	return out, nil
}

func casosGoldenFactura() []casoGolden {
	comunes := func(n int) []string {
		return []string{"Pérez Juan Carlos", "CUIT: 20123456786", "FACTURA C", "Cód. 011",
			fila("Nº 00002-00000123", "05/12/2026", n), "Según ticket Nº 123",
			fila("TOTAL", "$4.950,00", n), "CAE: 70123456789012", "Vto. CAE: 15/12/2026"}
	}
	return []casoGolden{
		{nombre: "factura-c-cf-42", generar: factura(datosFacturaCF, 42), ticket: true,
			contiene: append(comunes(42), "A CONSUMIDOR FINAL", "Cond. IVA: Consumidor Final", "Ing. Brutos: 901-123456-7",
				"Domicilio: Calle Falsa 123, Peñaflor", "Inicio de actividades: 01/03/2019", "Responsable Monotributo")},
		{nombre: "factura-c-cf-48", generar: factura(datosFacturaCF, 48), ticket: true,
			contiene: append(comunes(48), "A CONSUMIDOR FINAL", "Cond. IVA: Consumidor Final")},
		{nombre: "factura-c-dni-42", generar: factura(datosFacturaDNI, 42), ticket: true,
			contiene: []string{"A CONSUMIDOR FINAL", "DNI: 30123456", fila("Nº 00002-00000124", "05/12/2026", 42)}},
		{nombre: "factura-c-cuit-ri-48", generar: factura(datosFacturaCUITRI, 48), ticket: true,
			contiene: []string{"CUIT: 30712345678", "Cond. IVA: IVA Responsable Inscripto",
				fila("Nº 00002-00000125", "05/12/2026", 48), fila("TOTAL", "$12.345,00", 48)}},
		{nombre: "factura-c-sin-datos-emisor-42", generar: factura(datosFacturaSinDatosEmisor, 42), ticket: true,
			contiene: []string{"Pérez Juan Carlos", "CUIT: 20123456786", "Responsable Monotributo", "CAE: 70123456789012"}},
		{nombre: "ticket-en-tramite", generar: ticket48(ticketEnTramite), ticket: true,
			contiene: []string{"Documento no válido como factura", "Comprobante en trámite", fila("Transferencia", "$4.950,00", 48)}},
	}
}

// RF-55 RN-04 RN-13 11.1 CP-23.
func TestGolden_Factura(t *testing.T) {
	casos := casosGoldenFactura()
	casos = append(casos,
		casoGolden{nombre: "venta-ticket-y-facturas-42",
			generar:  func() ([]byte, error) { return ventaTicketYFacturas(42, datosTransferencia()) },
			contiene: []string{"Documento no válido como factura", "FACTURA C", fila("Nº 00002-00000123", "05/12/2026", 42), fila("Nº 00002-00000124", "05/12/2026", 42)}},
		// Enmienda 5: la reimpresión lleva el ticket con REIMPRESIÓN y la factura.
		casoGolden{nombre: "venta-reimpresion-y-factura-42",
			generar: func() ([]byte, error) {
				d := datosTransferencia()
				d.Reimpresion = true
				t, err := dominio.ImpresoTicket(d, 42)
				if err != nil {
					return nil, err
				}
				f, err := dominio.ImpresoFactura(datosFacturaCF(), 42)
				return append(t, f...), err
			},
			contiene: []string{"REIMPRESIÓN", "FACTURA C", "CAE: 70123456789012"}},
	)
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := c.generar()
			if err != nil {
				t.Fatalf("generar: %v", err)
			}
			if c.ticket {
				verificarContenido(t, c, got)
			} else {
				verificarVenta(t, c, got)
			}
			rutaBin := filepath.Join(dirEscpos, c.nombre+".bin")
			rutaTxt := filepath.Join(dirEscpos, c.nombre+".txt")
			if *actualizar {
				if err := os.WriteFile(rutaBin, got, 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(rutaTxt, []byte(volcar(got)), 0o644); err != nil {
					t.Fatal(err)
				}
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

// verificarVenta es verificarContenido para envíos con varios impresos: cada
// uno empieza con ESC @ ESC t 19 y termina con su corte; nunca hay pulso.
func verificarVenta(t *testing.T, c casoGolden, got []byte) {
	t.Helper()
	if !bytes.HasPrefix(got, prefijoTicket) || !bytes.HasSuffix(got, cmdCorte) {
		t.Errorf("tiene que empezar con ESC @ ESC t 19 y terminar con el corte:\n%s", volcar(got))
	}
	cortes := bytes.Count(got, cmdCorte)
	inicios := bytes.Count(got, prefijoTicket)
	if cortes < 2 || cortes != inicios {
		t.Errorf("un corte por impreso: %d cortes y %d inicios:\n%s", cortes, inicios, volcar(got))
	}
	if bytes.Contains(got, prefijoPulso) {
		t.Errorf("ni el ticket ni las facturas abren el cajón:\n%s", volcar(got))
	}
	for _, s := range c.contiene {
		if !bytes.Contains(got, pc858Ref(s+"\n")) {
			t.Errorf("falta la línea %q:\n%s", s, volcar(got))
		}
	}
}

// RN-04: el ticket sale primero y las facturas después, en orden.
func TestVentaTicketYFacturas_Orden(t *testing.T) {
	b, err := ventaTicketYFacturas(42, datosTransferencia())
	if err != nil {
		t.Fatal(err)
	}
	iT := bytes.Index(b, pc858Ref("Documento no válido como factura\n"))
	i1 := bytes.Index(b, pc858Ref(fila("Nº 00002-00000123", "05/12/2026", 42)+"\n"))
	i2 := bytes.Index(b, pc858Ref(fila("Nº 00002-00000124", "05/12/2026", 42)+"\n"))
	if !(iT >= 0 && iT < i1 && i1 < i2) {
		t.Errorf("orden esperado ticket < factura 123 < factura 124; índices %d %d %d", iT, i1, i2)
	}
}
